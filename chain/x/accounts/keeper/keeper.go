package keeper

import (
	"bytes"
	"fmt"
	"time"

	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/accounts/types"
)

// Keeper stores account objects and their recovery state.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	authKeeper   types.AuthKeeper
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, authKeeper types.AuthKeeper, authority string) Keeper {
	if authKeeper == nil {
		panic("accounts: auth keeper is required")
	}
	return Keeper{
		cdc:          cdc,
		storeService: storeService,
		authKeeper:   authKeeper,
		authority:    authority,
	}
}

// ---------------------------------------------------------------------------
// store helpers
// ---------------------------------------------------------------------------

func storeKey(prefix, sub []byte) []byte {
	out := make([]byte, 0, len(prefix)+len(sub))
	out = append(out, prefix...)
	return append(out, sub...)
}

func (k Keeper) get(ctx sdk.Context, key []byte, dst proto.Message) (bool, error) {
	store := k.storeService.OpenKVStore(ctx)
	bz, err := store.Get(key)
	if err != nil {
		return false, err
	}
	if bz == nil {
		return false, nil
	}
	if err := k.cdc.Unmarshal(bz, dst); err != nil {
		return false, err
	}
	return true, nil
}

func (k Keeper) set(ctx sdk.Context, key []byte, msg proto.Message) error {
	store := k.storeService.OpenKVStore(ctx)
	bz, err := k.cdc.Marshal(msg)
	if err != nil {
		return err
	}
	return store.Set(key, bz)
}

func (k Keeper) del(ctx sdk.Context, key []byte) error {
	store := k.storeService.OpenKVStore(ctx)
	return store.Delete(key)
}

// ---------------------------------------------------------------------------
// accounts
// ---------------------------------------------------------------------------

func (k Keeper) GetAccount(ctx sdk.Context, addr sdk.AccAddress) (types.Account, bool) {
	var acc types.Account
	found, err := k.get(ctx, storeKey(types.AccountPrefix, addr), &acc)
	if err != nil {
		panic(fmt.Sprintf("accounts: failed to read account %s: %v", addr, err))
	}
	return acc, found
}

func (k Keeper) HasAccount(ctx sdk.Context, addr sdk.AccAddress) bool {
	_, found := k.GetAccount(ctx, addr)
	return found
}

func (k Keeper) SetAccount(ctx sdk.Context, acc types.Account) {
	if err := k.set(ctx, storeKey(types.AccountPrefix, acc.Address), &acc); err != nil {
		panic(fmt.Sprintf("accounts: failed to write account %s: %v", acc.Address, err))
	}
}

func (k Keeper) GetAccountByPubKey(ctx sdk.Context, pubkey []byte) (types.Account, bool) {
	store := k.storeService.OpenKVStore(ctx)
	addr, err := store.Get(storeKey(types.PubkeyIndexPrefix, pubkey))
	if err != nil {
		panic(fmt.Sprintf("accounts: failed to read pubkey index: %v", err))
	}
	if addr == nil {
		return types.Account{}, false
	}
	return k.GetAccount(ctx, sdk.AccAddress(addr))
}

func (k Keeper) setPubkeyIndex(ctx sdk.Context, pubkey []byte, addr sdk.AccAddress) {
	store := k.storeService.OpenKVStore(ctx)
	if err := store.Set(storeKey(types.PubkeyIndexPrefix, pubkey), addr); err != nil {
		panic(fmt.Sprintf("accounts: failed to write pubkey index: %v", err))
	}
}

func (k Keeper) deletePubkeyIndex(ctx sdk.Context, pubkey []byte) {
	store := k.storeService.OpenKVStore(ctx)
	if err := store.Delete(storeKey(types.PubkeyIndexPrefix, pubkey)); err != nil {
		panic(fmt.Sprintf("accounts: failed to delete pubkey index: %v", err))
	}
}

// CreateAccount creates the protocol account and the matching x/auth account.
// The transaction signer must be the key being registered, which proves
// possession before any state is written.
func (k Keeper) CreateAccount(ctx sdk.Context, creator sdk.AccAddress, initialPubKey []byte, guardians types.Guardians) (sdk.AccAddress, error) {
	pk, err := types.ParseSecp256k1PubKey(initialPubKey)
	if err != nil {
		return nil, err
	}
	addr := types.AddressFromPubKey(pk)
	if !addr.Equals(creator) {
		return nil, types.ErrAddressMismatch.Wrapf("creator is %s, key derives %s", creator, addr)
	}
	if k.HasAccount(ctx, addr) {
		return nil, types.ErrAccountExists.Wrap(addr.String())
	}

	params := k.GetParams(ctx)
	if err := guardians.Validate(params.MaxGuardians); err != nil {
		return nil, err
	}
	if len(guardians.Keys) > 0 {
		if guardians.TimelockSeconds == 0 {
			guardians.TimelockSeconds = types.DefaultTimelockSeconds
		}
		if guardians.TimelockSeconds < params.MinTimelockSeconds || guardians.TimelockSeconds > params.MaxTimelockSeconds {
			return nil, types.ErrInvalidTimelock.Wrapf("timelock must be between %d and %d seconds", params.MinTimelockSeconds, params.MaxTimelockSeconds)
		}
	}

	now := ctx.BlockTime().Unix()
	acc := types.Account{
		Address:      addr,
		Keys:         []types.Key{{Pubkey: initialPubKey, Role: types.KEY_ROLE_ACTIVE, AddedAt: now}},
		Guardians:    guardians,
		Sequence:     0,
		LogicVersion: types.LogicVersionV1,
		CreatedAt:    now,
		Status:       types.ACCOUNT_STATUS_ACTIVE,
	}
	k.SetAccount(ctx, acc)
	k.setPubkeyIndex(ctx, initialPubKey, addr)
	if err := k.syncAuthAccount(ctx, addr, pk); err != nil {
		return nil, err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.account_created",
		sdk.NewAttribute("address", addr.String()),
		sdk.NewAttribute("guardians", fmt.Sprintf("%d", len(guardians.Keys))),
		sdk.NewAttribute("threshold", fmt.Sprintf("%d", guardians.Threshold)),
	))
	return addr, nil
}

// syncAuthAccount keeps the standard auth account's public key equal to the
// account's active key, so the stock signature verifier accepts the signer.
func (k Keeper) syncAuthAccount(ctx sdk.Context, addr sdk.AccAddress, pk *secp256k1.PubKey) error {
	acc := k.authKeeper.GetAccount(ctx, addr)
	if acc == nil {
		acc = k.authKeeper.NewAccountWithAddress(ctx, addr)
	}
	acc.SetPubKey(pk)
	k.authKeeper.SetAccount(ctx, acc)
	return nil
}

// AddKey attaches a read-only key or rotates the active key.
func (k Keeper) AddKey(ctx sdk.Context, authority, account sdk.AccAddress, newPubKey []byte, role types.KeyRole) error {
	if !authority.Equals(account) {
		return types.ErrUnauthorized.Wrap("authority must be the account itself")
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return types.ErrAccountNotFound.Wrap(account.String())
	}
	pk, err := types.ParseSecp256k1PubKey(newPubKey)
	if err != nil {
		return err
	}

	if role == types.KEY_ROLE_ACTIVE {
		if err := k.rotateActive(ctx, &acc, newPubKey, pk); err != nil {
			return err
		}
		k.SetAccount(ctx, acc)
		ctx.EventManager().EmitEvent(sdk.NewEvent(
			"mabed.accounts.v1.key_rotated",
			sdk.NewAttribute("address", account.String()),
		))
		return nil
	}

	params := k.GetParams(ctx)
	if len(acc.Keys) >= int(params.MaxKeys) {
		return types.ErrTooManyKeys.Wrapf("at most %d keys", params.MaxKeys)
	}
	for _, key := range acc.Keys {
		if bytes.Equal(key.Pubkey, newPubKey) {
			return types.ErrKeyExists.Wrap("key is already attached")
		}
	}
	acc.Keys = append(acc.Keys, types.Key{Pubkey: newPubKey, Role: role, AddedAt: ctx.BlockTime().Unix()})
	k.SetAccount(ctx, acc)
	k.setPubkeyIndex(ctx, newPubKey, account)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.key_added",
		sdk.NewAttribute("address", account.String()),
		sdk.NewAttribute("role", role.String()),
	))
	return nil
}

func (k Keeper) RemoveKey(ctx sdk.Context, authority, account sdk.AccAddress, pubkey []byte) error {
	if !authority.Equals(account) {
		return types.ErrUnauthorized.Wrap("authority must be the account itself")
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return types.ErrAccountNotFound.Wrap(account.String())
	}

	for i, key := range acc.Keys {
		if !bytes.Equal(key.Pubkey, pubkey) {
			continue
		}
		if key.Role == types.KEY_ROLE_ACTIVE {
			return types.ErrCannotRemoveActive
		}
		acc.Keys = append(acc.Keys[:i], acc.Keys[i+1:]...)
		k.SetAccount(ctx, acc)
		k.deletePubkeyIndex(ctx, pubkey)
		ctx.EventManager().EmitEvent(sdk.NewEvent(
			"mabed.accounts.v1.key_removed",
			sdk.NewAttribute("address", account.String()),
		))
		return nil
	}
	return types.ErrKeyNotFound
}

func (k Keeper) SetGuardians(ctx sdk.Context, authority, account sdk.AccAddress, guardians types.Guardians) error {
	if !authority.Equals(account) {
		return types.ErrUnauthorized.Wrap("authority must be the account itself")
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return types.ErrAccountNotFound.Wrap(account.String())
	}
	params := k.GetParams(ctx)
	if err := guardians.Validate(params.MaxGuardians); err != nil {
		return err
	}
	if len(guardians.Keys) > 0 {
		if guardians.TimelockSeconds == 0 {
			guardians.TimelockSeconds = types.DefaultTimelockSeconds
		}
		if guardians.TimelockSeconds < params.MinTimelockSeconds || guardians.TimelockSeconds > params.MaxTimelockSeconds {
			return types.ErrInvalidTimelock.Wrapf("timelock must be between %d and %d seconds", params.MinTimelockSeconds, params.MaxTimelockSeconds)
		}
	}
	acc.Guardians = guardians
	k.SetAccount(ctx, acc)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.guardians_updated",
		sdk.NewAttribute("address", account.String()),
		sdk.NewAttribute("threshold", fmt.Sprintf("%d", guardians.Threshold)),
	))
	return nil
}

// rotateActive replaces the active key and repoints x/auth at the new public
// key. The account address never changes.
func (k Keeper) rotateActive(ctx sdk.Context, acc *types.Account, newPubKey []byte, pk *secp256k1.PubKey) error {
	idx := -1
	for i, key := range acc.Keys {
		if key.Role == types.KEY_ROLE_ACTIVE {
			idx = i
			break
		}
	}
	if idx < 0 {
		return types.ErrActiveKeyRequired
	}
	if bytes.Equal(acc.Keys[idx].Pubkey, newPubKey) {
		return types.ErrSameKey
	}
	for i, key := range acc.Keys {
		if i != idx && bytes.Equal(key.Pubkey, newPubKey) {
			return types.ErrKeyExists
		}
	}

	k.deletePubkeyIndex(ctx, acc.Keys[idx].Pubkey)
	k.setPubkeyIndex(ctx, newPubKey, acc.Address)
	acc.Keys[idx] = types.Key{Pubkey: newPubKey, Role: types.KEY_ROLE_ACTIVE, AddedAt: ctx.BlockTime().Unix()}
	return k.syncAuthAccount(ctx, acc.Address, pk)
}

// ---------------------------------------------------------------------------
// recovery
// ---------------------------------------------------------------------------

func (k Keeper) GetPendingRecovery(ctx sdk.Context, account sdk.AccAddress) (types.RecoveryRequest, bool) {
	var req types.RecoveryRequest
	found, err := k.get(ctx, storeKey(types.RecoveryPrefix, account), &req)
	if err != nil {
		panic(fmt.Sprintf("accounts: failed to read recovery: %v", err))
	}
	return req, found
}

func (k Keeper) InitiateRecovery(ctx sdk.Context, sender, account sdk.AccAddress, newPubKey, recoveryID []byte, approvals []types.GuardianApproval) (int64, error) {
	if len(recoveryID) < types.MinRecoveryIDLen || len(recoveryID) > types.MaxRecoveryIDLen {
		return 0, types.ErrInvalidRecoveryID.Wrapf("expected %d..%d bytes", types.MinRecoveryIDLen, types.MaxRecoveryIDLen)
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return 0, types.ErrAccountNotFound.Wrap(account.String())
	}
	if acc.Status != types.ACCOUNT_STATUS_ACTIVE {
		return 0, types.ErrAccountNotActive.Wrapf("status is %s", acc.Status)
	}
	if _, exists := k.GetPendingRecovery(ctx, account); exists {
		return 0, types.ErrRecoveryExists
	}
	if _, err := types.ParseSecp256k1PubKey(newPubKey); err != nil {
		return 0, err
	}
	for _, key := range acc.Keys {
		if key.Role == types.KEY_ROLE_ACTIVE && bytes.Equal(key.Pubkey, newPubKey) {
			return 0, types.ErrSameKey
		}
	}
	if acc.Guardians.Threshold == 0 || len(acc.Guardians.Keys) == 0 {
		return 0, types.ErrGuardiansInvalid.Wrap("account has no guardians")
	}

	signBytes := types.RecoverySignBytes(account, newPubKey, recoveryID)
	seen := make(map[string]struct{}, len(approvals))
	approved := 0
	for _, approval := range approvals {
		if _, dup := seen[string(approval.GuardianPubkey)]; dup {
			return 0, types.ErrDuplicateApproval
		}
		seen[string(approval.GuardianPubkey)] = struct{}{}

		if !containsKey(acc.Guardians.Keys, approval.GuardianPubkey) {
			return 0, types.ErrGuardianUnknown
		}
		guardianPK, err := types.ParseSecp256k1PubKey(approval.GuardianPubkey)
		if err != nil {
			return 0, err
		}
		if !guardianPK.VerifySignature(signBytes, approval.Signature) {
			return 0, types.ErrInvalidSignature.Wrapf("guardian %x", approval.GuardianPubkey[:6])
		}
		approved++
	}
	if approved < int(acc.Guardians.Threshold) {
		return 0, types.ErrThresholdNotMet.Wrapf("%d of %d approvals", approved, acc.Guardians.Threshold)
	}

	now := ctx.BlockTime()
	executeAfter := now.Add(time.Duration(acc.Guardians.TimelockSeconds) * time.Second)
	approvedKeys := make([][]byte, 0, len(approvals))
	for _, a := range approvals {
		approvedKeys = append(approvedKeys, a.GuardianPubkey)
	}
	req := types.RecoveryRequest{
		Account:      account,
		NewPubkey:    newPubKey,
		Approvals:    approvedKeys,
		RecoveryId:   recoveryID,
		ExecuteAfter: executeAfter.Unix(),
		CreatedAt:    now.Unix(),
	}
	if err := k.set(ctx, storeKey(types.RecoveryPrefix, account), &req); err != nil {
		return 0, err
	}
	acc.Status = types.ACCOUNT_STATUS_RECOVERING
	k.SetAccount(ctx, acc)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.recovery_initiated",
		sdk.NewAttribute("address", account.String()),
		sdk.NewAttribute("execute_after", fmt.Sprintf("%d", req.ExecuteAfter)),
	))
	return req.ExecuteAfter, nil
}

func (k Keeper) ExecuteRecovery(ctx sdk.Context, account sdk.AccAddress) error {
	req, found := k.GetPendingRecovery(ctx, account)
	if !found {
		return types.ErrRecoveryNotFound
	}
	if ctx.BlockTime().Unix() < req.ExecuteAfter {
		return types.ErrRecoveryNotReady.Wrapf("executable after %d", req.ExecuteAfter)
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return types.ErrAccountNotFound.Wrap(account.String())
	}
	pk, err := types.ParseSecp256k1PubKey(req.NewPubkey)
	if err != nil {
		return err
	}
	if err := k.rotateActive(ctx, &acc, req.NewPubkey, pk); err != nil {
		return err
	}
	acc.Status = types.ACCOUNT_STATUS_ACTIVE
	k.SetAccount(ctx, acc)
	if err := k.del(ctx, storeKey(types.RecoveryPrefix, account)); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.recovery_executed",
		sdk.NewAttribute("address", account.String()),
	))
	return nil
}

func (k Keeper) CancelRecovery(ctx sdk.Context, authority, account sdk.AccAddress) error {
	if !authority.Equals(account) {
		return types.ErrUnauthorized.Wrap("authority must be the account itself")
	}
	acc, found := k.GetAccount(ctx, account)
	if !found {
		return types.ErrAccountNotFound.Wrap(account.String())
	}
	if _, exists := k.GetPendingRecovery(ctx, account); !exists {
		return types.ErrRecoveryNotFound
	}
	if err := k.del(ctx, storeKey(types.RecoveryPrefix, account)); err != nil {
		return err
	}
	acc.Status = types.ACCOUNT_STATUS_ACTIVE
	k.SetAccount(ctx, acc)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.accounts.v1.recovery_cancelled",
		sdk.NewAttribute("address", account.String()),
	))
	return nil
}

func containsKey(keys [][]byte, target []byte) bool {
	for _, key := range keys {
		if bytes.Equal(key, target) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// params
// ---------------------------------------------------------------------------

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("accounts: failed to read params: %v", err))
	}
	if !found {
		return types.DefaultParams()
	}
	return p
}

func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if err := p.Validate(); err != nil {
		return err
	}
	return k.set(ctx, types.ParamsKey, &p)
}

// ---------------------------------------------------------------------------
// genesis
// ---------------------------------------------------------------------------

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, acc := range gs.Accounts {
		k.SetAccount(ctx, acc)
		for _, key := range acc.Keys {
			k.setPubkeyIndex(ctx, key.Pubkey, acc.Address)
		}
		var active *secp256k1.PubKey
		for _, key := range acc.Keys {
			if key.Role == types.KEY_ROLE_ACTIVE {
				pk, err := types.ParseSecp256k1PubKey(key.Pubkey)
				if err != nil {
					return err
				}
				active = pk
				break
			}
		}
		if active == nil {
			return errorsmod.Wrapf(types.ErrActiveKeyRequired, "account %s", acc.Address)
		}
		if err := k.syncAuthAccount(ctx, acc.Address, active); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	gs := &types.GenesisState{Params: k.GetParams(ctx)}

	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.AccountPrefix, storetypes.PrefixEndBytes(types.AccountPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	for ; it.Valid(); it.Next() {
		var acc types.Account
		if err := k.cdc.Unmarshal(it.Value(), &acc); err != nil {
			return nil, err
		}
		gs.Accounts = append(gs.Accounts, acc)
	}
	return gs, nil
}
