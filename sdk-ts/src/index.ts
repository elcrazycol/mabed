/**
 * mabed-sdk — a thin, typed client for the Mabed chain.
 *
 * It registers the custom message types on top of CosmJS, so a developer can
 * create a protocol account and send a payment with an order id from the same
 * `SigningStargateClient` they already use for Cosmos.
 */
import {
  Bip39,
  EnglishMnemonic,
  Secp256k1,
  Secp256k1Signature,
  ripemd160,
  Slip10,
  Slip10Curve,
  sha256,
  stringToPath,
} from "@cosmjs/crypto";
import { fromBech32, toBech32, toHex } from "@cosmjs/encoding";
import {
  DirectSecp256k1HdWallet,
  Registry,
  type AccountData,
  type DirectSignResponse,
  type EncodeObject,
  type GeneratedType,
  type OfflineDirectSigner,
} from "@cosmjs/proto-signing";
import {
  QueryClient as StargateQueryClient,
  SigningStargateClient,
  coin,
  createProtobufRpcClient,
  defaultRegistryTypes,
  setupBankExtension,
  setupFeegrantExtension,
  type BankExtension,
  type DeliverTxResponse,
  type IndexedTx,
  type StdFee,
} from "@cosmjs/stargate";

import {
  MsgCancelRecovery,
  MsgCreateAccount,
  MsgExecuteRecovery,
  MsgInitiateRecovery,
  MsgSetGuardians,
  QueryClientImpl as AccountsQueryClient,
  type Account as AccountInfo,
  type Guardians as GuardianPolicy,
} from "./gen/mabed/accounts/v1/accounts.ts";
import {
  EscrowStatus,
  IntentStatus,
  MandateStatus,
  MsgCancelIntent,
  MsgChargeMandate,
  MsgCreateEscrow,
  MsgCreateIntent,
  MsgCreateMandate,
  MsgPayIntent,
  MsgRefundEscrow,
  MsgRefundIntent,
  MsgReleaseEscrow,
  MsgRevokeMandate,
  MsgSettleIntent,
  MsgTransfer,
  QueryClientImpl as PaymentsQueryClient,
} from "./gen/mabed/payments/v1/payments.ts";
import {
  MsgBurn,
  MsgCreateDenom,
  MsgFreezeAccount,
  MsgMint,
} from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
import {
  MsgBurnNFT,
  MsgCreateClass,
  MsgMintNFT,
  MsgTransferNFT,
} from "./gen/mabed/nftfactory/v1/nftfactory.ts";
import {
  AppStatus,
  MsgCreateApp,
  MsgSetAppStatus,
  MsgUpdateApp,
  QueryClientImpl as AppsQueryClient,
} from "./gen/mabed/apps/v1/apps.ts";
import {
  MsgProposeFeeToken,
  MsgReviewFeeToken,
  QueryClientImpl as FeesQueryClient,
} from "./gen/mabed/fees/v1/fees.ts";
import {
  MsgClaimName,
  MsgReleaseName,
  QueryClientImpl as NamesQueryClient,
  type Name as NameInfo,
} from "./gen/mabed/names/v1/names.ts";
import { QueryClientImpl as TokenFactoryQueryClient } from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
import { QueryClientImpl as NftFactoryQueryClient } from "./gen/mabed/nftfactory/v1/nftfactory.ts";
import { connectComet } from "@cosmjs/tendermint-rpc";
import { BasicAllowance } from "cosmjs-types/cosmos/feegrant/v1beta1/feegrant";
import { ServiceClientImpl as NodeQueryClient } from "cosmjs-types/cosmos/base/node/v1beta1/query";
import { Any } from "cosmjs-types/google/protobuf/any";

export const DENOM = "umbd";
export const DEFAULT_RPC = "http://127.0.0.1:26657";

export const TYPE_URL = {
  createAccount: "/mabed.accounts.v1.MsgCreateAccount",
  setGuardians: "/mabed.accounts.v1.MsgSetGuardians",
  initiateRecovery: "/mabed.accounts.v1.MsgInitiateRecovery",
  executeRecovery: "/mabed.accounts.v1.MsgExecuteRecovery",
  cancelRecovery: "/mabed.accounts.v1.MsgCancelRecovery",
  transfer: "/mabed.payments.v1.MsgTransfer",
  createIntent: "/mabed.payments.v1.MsgCreateIntent",
  payIntent: "/mabed.payments.v1.MsgPayIntent",
  settleIntent: "/mabed.payments.v1.MsgSettleIntent",
  refundIntent: "/mabed.payments.v1.MsgRefundIntent",
  cancelIntent: "/mabed.payments.v1.MsgCancelIntent",
  createEscrow: "/mabed.payments.v1.MsgCreateEscrow",
  releaseEscrow: "/mabed.payments.v1.MsgReleaseEscrow",
  refundEscrow: "/mabed.payments.v1.MsgRefundEscrow",
  createMandate: "/mabed.payments.v1.MsgCreateMandate",
  chargeMandate: "/mabed.payments.v1.MsgChargeMandate",
  revokeMandate: "/mabed.payments.v1.MsgRevokeMandate",
  createDenom: "/mabed.tokenfactory.v1.MsgCreateDenom",
  mint: "/mabed.tokenfactory.v1.MsgMint",
  burn: "/mabed.tokenfactory.v1.MsgBurn",
  freeze: "/mabed.tokenfactory.v1.MsgFreezeAccount",
  createClass: "/mabed.nftfactory.v1.MsgCreateClass",
  mintNft: "/mabed.nftfactory.v1.MsgMintNFT",
  burnNft: "/mabed.nftfactory.v1.MsgBurnNFT",
  transferNft: "/mabed.nftfactory.v1.MsgTransferNFT",
  createApp: "/mabed.apps.v1.MsgCreateApp",
  updateApp: "/mabed.apps.v1.MsgUpdateApp",
  setAppStatus: "/mabed.apps.v1.MsgSetAppStatus",
  proposeFeeToken: "/mabed.fees.v1.MsgProposeFeeToken",
  reviewFeeToken: "/mabed.fees.v1.MsgReviewFeeToken",
  claimName: "/mabed.names.v1.MsgClaimName",
  releaseName: "/mabed.names.v1.MsgReleaseName",
} as const;

/** Registers Mabed messages on a CosmJS registry. */
export function mabedRegistry(): Registry {
  const registry = new Registry(defaultRegistryTypes);
  registry.register(
    TYPE_URL.createAccount,
    MsgCreateAccount as unknown as GeneratedType,
  );
  registry.register(
    TYPE_URL.setGuardians,
    MsgSetGuardians as unknown as GeneratedType,
  );
  registry.register(
    TYPE_URL.initiateRecovery,
    MsgInitiateRecovery as unknown as GeneratedType,
  );
  registry.register(
    TYPE_URL.executeRecovery,
    MsgExecuteRecovery as unknown as GeneratedType,
  );
  registry.register(
    TYPE_URL.cancelRecovery,
    MsgCancelRecovery as unknown as GeneratedType,
  );
  registry.register(TYPE_URL.transfer, MsgTransfer as unknown as GeneratedType);
  registry.register(TYPE_URL.createIntent, MsgCreateIntent as unknown as GeneratedType);
  registry.register(TYPE_URL.payIntent, MsgPayIntent as unknown as GeneratedType);
  registry.register(TYPE_URL.settleIntent, MsgSettleIntent as unknown as GeneratedType);
  registry.register(TYPE_URL.refundIntent, MsgRefundIntent as unknown as GeneratedType);
  registry.register(TYPE_URL.cancelIntent, MsgCancelIntent as unknown as GeneratedType);
  registry.register(TYPE_URL.createEscrow, MsgCreateEscrow as unknown as GeneratedType);
  registry.register(TYPE_URL.releaseEscrow, MsgReleaseEscrow as unknown as GeneratedType);
  registry.register(TYPE_URL.refundEscrow, MsgRefundEscrow as unknown as GeneratedType);
  registry.register(TYPE_URL.createMandate, MsgCreateMandate as unknown as GeneratedType);
  registry.register(TYPE_URL.chargeMandate, MsgChargeMandate as unknown as GeneratedType);
  registry.register(TYPE_URL.revokeMandate, MsgRevokeMandate as unknown as GeneratedType);
  registry.register(TYPE_URL.createDenom, MsgCreateDenom as unknown as GeneratedType);
  registry.register(TYPE_URL.mint, MsgMint as unknown as GeneratedType);
  registry.register(TYPE_URL.burn, MsgBurn as unknown as GeneratedType);
  registry.register(TYPE_URL.freeze, MsgFreezeAccount as unknown as GeneratedType);
  registry.register(TYPE_URL.createClass, MsgCreateClass as unknown as GeneratedType);
  registry.register(TYPE_URL.mintNft, MsgMintNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.burnNft, MsgBurnNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.transferNft, MsgTransferNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.createApp, MsgCreateApp as unknown as GeneratedType);
  registry.register(TYPE_URL.updateApp, MsgUpdateApp as unknown as GeneratedType);
  registry.register(TYPE_URL.setAppStatus, MsgSetAppStatus as unknown as GeneratedType);
  registry.register(TYPE_URL.proposeFeeToken, MsgProposeFeeToken as unknown as GeneratedType);
  registry.register(TYPE_URL.reviewFeeToken, MsgReviewFeeToken as unknown as GeneratedType);
  registry.register(TYPE_URL.claimName, MsgClaimName as unknown as GeneratedType);
  registry.register(TYPE_URL.releaseName, MsgReleaseName as unknown as GeneratedType);
  return registry;
}

export interface MabedContext {
  wallet: DirectSecp256k1HdWallet;
  client: SigningStargateClient;
  /** The account address derived from the wallet's key. */
  address: string;
  /** Kept to derive the compressed public key for account creation. */
  mnemonic: string;
  /** Optional fee granter used for all transactions from this context. */
  feeGranter?: string;
  /** Asset used to pay fees; defaults to umbd. */
  feeAsset?: FeeAsset;
  /** Node minimum gas price in base units per gas, e.g. 0.003333. */
  gasPrice?: string;
  /** Estimate gas and use the result for transactions without an explicit fee. */
  autoFee?: boolean;
}

export interface ConnectOptions {
  rpc?: string;
  mnemonic: string;
  prefix?: string;
  /**
   * Sign as this address instead of the one derived from the mnemonic. Used
   * after on-chain key rotation, where the account address stays stable but
   * the active key changes.
   */
  signingAddress?: string;
  /** Optional fee granter applied to every transaction. */
  feeGranter?: string;
  /** Asset used to pay fees; defaults to umbd. */
  feeAsset?: FeeAsset;
  /** Node minimum gas price in base units per gas, e.g. 0.003333. */
  gasPrice?: string;
  /** Estimate gas and use the result for transactions without an explicit fee. */
  autoFee?: boolean;
}

/** Connects a signing client with Mabed message types registered. */
export async function connectMabed(options: ConnectOptions): Promise<MabedContext> {
  const wallet = await DirectSecp256k1HdWallet.fromMnemonic(options.mnemonic, {
    prefix: options.prefix ?? "mbd",
  });
  const [account] = await wallet.getAccounts();
  const signingAddress = options.signingAddress ?? account.address;
  let signer: OfflineDirectSigner = wallet;
  if (signingAddress !== account.address) {
    const signerAccount: AccountData = {
      address: signingAddress,
      algo: account.algo,
      pubkey: account.pubkey,
    };
    signer = {
      getAccounts: async () => [signerAccount],
      signDirect: async (
        _signerAddress: string,
        signDoc,
      ): Promise<DirectSignResponse> => {
        // The account lives at signingAddress, but the transaction is signed by
        // the current (rotated) key derived from the mnemonic.
        const signed = await wallet.signDirect(account.address, signDoc);
        return { signed: signed.signed, signature: signed.signature };
      },
    };
  }
  const client = await SigningStargateClient.connectWithSigner(
    options.rpc ?? DEFAULT_RPC,
    signer,
    { registry: mabedRegistry() },
  );
  return {
    wallet,
    client,
    address: signingAddress,
    mnemonic: options.mnemonic,
    feeGranter: options.feeGranter,
    feeAsset: options.feeAsset,
    gasPrice: options.gasPrice,
    autoFee: options.autoFee ?? true,
  };
}

/** Sets or clears the fee granter used by `feeFor` for this context. */
export function setFeeGranter(ctx: MabedContext, granter?: string): void {
  ctx.feeGranter = granter;
}

/** Selects the asset used to pay fees for this context. */
export function setFeeAsset(ctx: MabedContext, asset?: FeeAsset): void {
  ctx.feeAsset = asset;
}

/** Overrides the gas price derived from the node configuration. */
export function setGasPrice(ctx: MabedContext, price?: string): void {
  ctx.gasPrice = price;
}

/** Compressed secp256k1 public key for the standard Cosmos derivation path. */
export async function pubkeyFromMnemonic(mnemonic: string): Promise<Uint8Array> {
  const seed = await Bip39.mnemonicToSeed(new EnglishMnemonic(mnemonic));
  const { privkey } = Slip10.derivePath(
    Slip10Curve.Secp256k1,
    seed,
    stringToPath("m/44'/118'/0'/0/0"),
  );
  const { pubkey } = Secp256k1.makeKeypair(privkey);
  return Secp256k1.compressPubkey(pubkey);
}

/** Resolves a bech32 address from a mnemonic without connecting. */
export async function addressFromMnemonic(
  mnemonic: string,
  prefix = "mbd",
): Promise<string> {
  const wallet = await DirectSecp256k1HdWallet.fromMnemonic(mnemonic, { prefix });
  const [account] = await wallet.getAccounts();
  return account.address;
}

export interface FeeAsset {
  denom: string;
  /** Price in umbd per whole token unit. umbd is always 1. */
  priceUmbd?: string;
  /** Display decimals for the denom. */
  decimals?: number;
}

/** Default gas limit. */
export const DEFAULT_GAS_LIMIT = "300000";

/** Default fee: a fixed, predictable 0.001 MBD worth of umbd. */
export const DEFAULT_FEE_AMOUNT = "1000";

/** Default fee: a fixed, predictable 0.001 MBD worth of umbd. */
export function defaultFee(): StdFee {
  return { amount: [coin(DEFAULT_FEE_AMOUNT, DENOM)], gas: DEFAULT_GAS_LIMIT };
}

/** Default fee for a context's gas price and fee asset. */
export function defaultFeeFor(ctx?: MabedContext): StdFee {
  const gasLimit = Number(DEFAULT_GAS_LIMIT);
  const gasPrice = ctx?.gasPrice ?? DEFAULT_GAS_PRICE_UMBD;
  const feeUmbd = Math.max(1, Math.ceil(Number(gasPrice) * gasLimit));
  const asset = ctx?.feeGranter ? undefined : ctx?.feeAsset;
  const denom = asset?.denom ?? DENOM;
  const amount =
    denom === DENOM ? String(feeUmbd) : tokenFeeAmount(feeUmbd, asset);
  return { amount: [coin(amount, denom)], gas: DEFAULT_GAS_LIMIT };
}

/** Applies the context's fee granter, unless the caller set one explicitly. */
export function feeFor(ctx: MabedContext, fee?: StdFee): StdFee {
  const base = fee ?? defaultFee();
  if (!ctx.feeGranter || base.granter) return base;
  return { ...base, granter: ctx.feeGranter };
}

/** Network gas price used to turn a gas limit into a fee, in umbd per gas. */
export const DEFAULT_GAS_PRICE_UMBD = "0.003333";

export interface FeeEstimate {
  fee: StdFee;
  gasUsed: number;
  gasLimit: number;
  feeAmount: string;
  feeDenom: string;
  /** False when simulation failed and the default fee was used. */
  estimated: boolean;
}

/**
 * Simulates messages and turns the gas estimate into a fee. The gas limit gets
 * a 35% buffer plus 5k gas, and the fee is rounded up to whole base units.
 */
export async function estimateFee(
  ctx: MabedContext,
  messages: readonly EncodeObject[],
  options?: { memo?: string; gasPrice?: string; feeAsset?: FeeAsset },
): Promise<FeeEstimate> {
  const gasUsed = await ctx.client.simulate(
    ctx.address,
    messages as EncodeObject[],
    options?.memo ?? "",
  );
  const gasLimit = Math.max(100_000, Math.ceil(gasUsed * 1.35) + 5_000);
  const gasPrice =
    options?.gasPrice ?? ctx.gasPrice ?? DEFAULT_GAS_PRICE_UMBD;
  const feeUmbd = Math.max(1, Math.ceil(Number(gasPrice) * gasLimit));
  // A fee grant is denominated in one asset, usually umbd; sponsored fees must
  // stay in that asset or the chain rejects the allowance.
  const asset = ctx.feeGranter
    ? undefined
    : options?.feeAsset ?? ctx.feeAsset;
  const feeDenom = asset?.denom ?? DENOM;
  const feeAmount =
    feeDenom === DENOM ? String(feeUmbd) : tokenFeeAmount(feeUmbd, asset);
  const fee: StdFee = {
    amount: [coin(feeAmount, feeDenom)],
    gas: String(gasLimit),
  };
  return {
    fee,
    gasUsed,
    gasLimit,
    feeAmount,
    feeDenom,
    estimated: true,
  };
}

/**
 * Converts an umbd fee into a token amount. `priceUmbd` is the value of one
 * whole token unit, so the result is rounded up in the token's base units.
 */
function tokenFeeAmount(feeUmbd: number, asset?: FeeAsset): string {
  const price = Number(asset?.priceUmbd ?? "0");
  const decimals = asset?.decimals ?? 6;
  if (!Number.isFinite(price) || price <= 0) return String(feeUmbd);
  return Math.max(
    1,
    Math.ceil((feeUmbd / price) * 10 ** decimals),
  ).toString();
}

function isFeeGrantFailure(error: unknown): boolean {
  const message =
    error instanceof Error
      ? `${error.message} ${(error as { rawLog?: string }).rawLog ?? ""}`
      : String(error);
  const lower = message.toLowerCase();
  return (
    lower.includes("feegrant") ||
    lower.includes("fee grant") ||
    lower.includes("fee allowance") ||
    lower.includes("does not allow to pay fees") ||
    lower.includes("allowance")
  );
}

/**
 * Broadcasts with the context fee granter, falling back to the user's balance
 * when the grant has expired or run out. Without an explicit fee it estimates
 * gas when `ctx.autoFee` is enabled.
 */
export async function broadcastTx(
  ctx: MabedContext,
  messages: readonly EncodeObject[],
  fee?: StdFee,
  memo = "",
): Promise<DeliverTxResponse> {
  let txFee = fee;
  if (!txFee) {
    if (ctx.autoFee) {
      try {
        txFee = (
          await estimateFee(ctx, messages, {
            memo,
            feeAsset: ctx.feeAsset,
            gasPrice: ctx.gasPrice,
          })
        ).fee;
      } catch {
        txFee = defaultFeeFor(ctx);
      }
    } else {
      txFee = defaultFeeFor(ctx);
    }
  }

  const send = async (withGranter: boolean) => {
    const prepared = withGranter ? feeFor(ctx, txFee) : txFee;
    return ctx.client.signAndBroadcast(ctx.address, messages, prepared, memo);
  };

  try {
    return await send(Boolean(ctx.feeGranter));
  } catch (error) {
    if (!ctx.feeGranter || !isFeeGrantFailure(error)) throw error;
    setFeeGranter(ctx);
    return send(false);
  }
}

/** Claims a globally unique @name for the signing account. */
export async function claimName(
  ctx: MabedContext,
  name: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  return broadcastTx(ctx, [
      {
        typeUrl: TYPE_URL.claimName,
        value: { owner: fromBech32(ctx.address).data, name },
      },
    ], fee);
}

/** Releases the signing account's current @name. */
export async function releaseName(
  ctx: MabedContext,
  name: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  return broadcastTx(ctx, [
      {
        typeUrl: TYPE_URL.releaseName,
        value: { owner: fromBech32(ctx.address).data, name },
      },
    ], fee);
}

/**
 * Creates the protocol account for the wallet's key.
 *
 * The account address is derived from the key, so the signer proves possession
 * before the chain writes any state. A non-zero fee is required (or a sponsor).
 */
export async function createAccount(
  ctx: MabedContext,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const pubkey = await pubkeyFromMnemonic(ctx.mnemonic);
  const msg = {
    creator: fromBech32(ctx.address).data,
    initialPubkey: pubkey,
    guardians: { keys: [], threshold: 0, timelockSeconds: 0 },
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.createAccount, value: msg }], fee);
}

/**
 * Replaces the account's guardian policy. The authority is the account itself,
 * so the active key must sign the transaction.
 */
export async function setGuardians(
  ctx: MabedContext,
  guardians: GuardianPolicy,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    account: fromBech32(ctx.address).data,
    guardians,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.setGuardians, value: msg }], fee);
}

/** Canonical bytes a guardian signs to approve a recovery (matches x/accounts). */
export function recoverySignBytes(
  account: string,
  newPubkey: Uint8Array,
  recoveryId: Uint8Array,
): Uint8Array {
  const prefix = new TextEncoder().encode("mabed/accounts/v1/recovery");
  const fields = [fromBech32(account).data, newPubkey, recoveryId];
  const size =
    prefix.length +
    fields.reduce((total, field) => total + 4 + field.length, 0);
  const out = new Uint8Array(size);
  let offset = 0;
  out.set(prefix, offset);
  offset += prefix.length;
  for (const field of fields) {
    new DataView(out.buffer).setUint32(offset, field.length, false);
    offset += 4;
    out.set(field, offset);
    offset += field.length;
  }
  return out;
}

export interface RecoveryApprovalInput {
  guardianPubkey: Uint8Array;
  signature: Uint8Array;
}

/** Signs a recovery request with the wallet's active key. */
export async function signRecoveryApproval(
  mnemonic: string,
  account: string,
  newPubkey: Uint8Array,
  recoveryId: Uint8Array,
): Promise<RecoveryApprovalInput> {
  const seed = await Bip39.mnemonicToSeed(new EnglishMnemonic(mnemonic));
  const { privkey } = Slip10.derivePath(
    Slip10Curve.Secp256k1,
    seed,
    stringToPath("m/44'/118'/0'/0/0"),
  );
  const { pubkey } = Secp256k1.makeKeypair(privkey);
  const hash = sha256(recoverySignBytes(account, newPubkey, recoveryId));
  const signature = Secp256k1.createSignature(hash, privkey);
  return {
    guardianPubkey: Secp256k1.compressPubkey(pubkey),
    signature: new Secp256k1Signature(signature.r(), signature.s()).toFixedLength(),
  };
}

/** Verifies a guardian approval without touching the chain. */
export function verifyRecoveryApproval(
  account: string,
  newPubkey: Uint8Array,
  recoveryId: Uint8Array,
  approval: RecoveryApprovalInput,
): boolean {
  try {
    const hash = sha256(recoverySignBytes(account, newPubkey, recoveryId));
    return Secp256k1.verifySignature(
      Secp256k1Signature.fromFixedLength(approval.signature),
      hash,
      approval.guardianPubkey,
    );
  } catch {
    return false;
  }
}

export interface InitiateRecoveryOptions {
  account: string;
  newPubkey: Uint8Array;
  recoveryId: Uint8Array;
  approvals: RecoveryApprovalInput[];
  fee?: StdFee;
}

/** Starts a guardian-approved key rotation. The sender pays the fee. */
export async function initiateRecovery(
  ctx: MabedContext,
  options: InitiateRecoveryOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    sender: fromBech32(ctx.address).data,
    account: fromBech32(options.account).data,
    newPubkey: options.newPubkey,
    recoveryId: options.recoveryId,
    approvals: options.approvals.map((approval) => ({
      guardianPubkey: approval.guardianPubkey,
      signature: approval.signature,
    })),
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.initiateRecovery, value: msg }], options.fee);
}

/** Executes a pending recovery after its timelock. */
export async function executeRecovery(
  ctx: MabedContext,
  account: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = {
    sender: fromBech32(ctx.address).data,
    account: fromBech32(account).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.executeRecovery, value: msg }], fee);
}

/** Cancels a pending recovery as the account authority. */
export async function cancelRecovery(
  ctx: MabedContext,
  account: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    account: fromBech32(account).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.cancelRecovery, value: msg }], fee);
}

export interface TransferOptions {
  to: string;
  amount: string;
  denom?: string;
  memo?: string;
  /** Idempotency key: the same id can only be used once per sender. */
  orderId?: string;
  fee?: StdFee;
}

/**
 * Sends a payment. Unlike a bare bank send, the message carries a memo and an
 * order id, so a retried request cannot charge twice.
 */
export async function transfer(
  ctx: MabedContext,
  options: TransferOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    sender: fromBech32(ctx.address).data,
    recipient: fromBech32(options.to).data,
    amount: [
      { denom: options.denom ?? DENOM, amount: options.amount },
    ],
    memo: options.memo ?? "",
    orderId: options.orderId ?? "",
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.transfer, value: msg }], options.fee);
}

/** Waits until a transaction is indexed and returns it. */
export async function waitForTx(
  client: SigningStargateClient,
  hash: string,
  timeoutMs = 20_000,
): Promise<IndexedTx> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const tx = await client.getTx(hash);
    if (tx) {
      return tx;
    }
    await new Promise((resolve) => setTimeout(resolve, 300));
  }
  throw new Error(`transaction ${hash} was not included within ${timeoutMs}ms`);
}

/** Formats a coin for human output. */
export function formatCoin(amount: string, denom = DENOM): string {
  return `${amount} ${denom}`;
}


// ---------------------------------------------------------------------------
// Fee estimates
// ---------------------------------------------------------------------------

export async function estimateTransfer(
  ctx: MabedContext,
  options: TransferOptions,
): Promise<FeeEstimate> {
  return estimateFee(
    ctx,
    [
      {
        typeUrl: TYPE_URL.transfer,
        value: {
          sender: fromBech32(ctx.address).data,
          recipient: fromBech32(options.to).data,
          amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
          memo: options.memo ?? "",
          orderId: options.orderId ?? "",
        },
      },
    ],
    { memo: options.memo },
  );
}

export async function estimatePayIntent(
  ctx: MabedContext,
  options: PayIntentOptions,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.payIntent,
      value: {
        payer: fromBech32(ctx.address).data,
        intentId: options.intentId,
        amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
      },
    },
  ]);
}

export async function estimateCreateIntent(
  ctx: MabedContext,
  options: CreateIntentOptions,
): Promise<FeeEstimate> {
  return estimateFee(
    ctx,
    [
      {
        typeUrl: TYPE_URL.createIntent,
        value: {
          payee: fromBech32(ctx.address).data,
          payer: options.payer ? fromBech32(options.payer).data : new Uint8Array(),
          amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
          memo: options.memo ?? "",
          metadata: options.metadata ?? "",
          orderId: options.orderId,
          appId: options.appId ?? "",
          ttlSeconds: options.ttlSeconds ?? 3600,
          instant: options.instant ?? false,
        },
      },
    ],
    { memo: options.memo },
  );
}

export async function estimateCreateMandate(
  ctx: MabedContext,
  options: CreateMandateOptions,
): Promise<FeeEstimate> {
  return estimateFee(
    ctx,
    [
      {
        typeUrl: TYPE_URL.createMandate,
        value: {
          owner: fromBech32(ctx.address).data,
          payee: fromBech32(options.payee).data,
          denom: options.denom ?? DENOM,
          limitPerPeriod: options.limitPerPeriod,
          periodSeconds: options.periodSeconds ?? 30 * 24 * 60 * 60,
          maxCharges: options.maxCharges ?? 0,
          memo: options.memo ?? "",
          appId: options.appId ?? "",
          orderId: options.orderId,
          expiresAt: options.expiresAt ?? 0,
        },
      },
    ],
    { memo: options.memo },
  );
}

export async function estimateCreateAccount(
  ctx: MabedContext,
): Promise<FeeEstimate> {
  const pubkey = await pubkeyFromMnemonic(ctx.mnemonic);
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.createAccount,
      value: {
        creator: fromBech32(ctx.address).data,
        initialPubkey: pubkey,
        guardians: { keys: [], threshold: 0, timelockSeconds: 0 },
      },
    },
  ]);
}

export async function estimateClaimName(
  ctx: MabedContext,
  name: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.claimName,
      value: { owner: fromBech32(ctx.address).data, name },
    },
  ]);
}

export async function estimateSetGuardians(
  ctx: MabedContext,
  guardians: GuardianPolicy,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.setGuardians,
      value: {
        authority: fromBech32(ctx.address).data,
        account: fromBech32(ctx.address).data,
        guardians,
      },
    },
  ]);
}

export async function estimateInitiateRecovery(
  ctx: MabedContext,
  options: InitiateRecoveryOptions,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.initiateRecovery,
      value: {
        sender: fromBech32(ctx.address).data,
        account: fromBech32(options.account).data,
        newPubkey: options.newPubkey,
        recoveryId: options.recoveryId,
        approvals: options.approvals.map((approval) => ({
          guardianPubkey: approval.guardianPubkey,
          signature: approval.signature,
        })),
      },
    },
  ]);
}

export async function estimateExecuteRecovery(
  ctx: MabedContext,
  account: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.executeRecovery,
      value: {
        sender: fromBech32(ctx.address).data,
        account: fromBech32(account).data,
      },
    },
  ]);
}

export async function estimateCancelRecovery(
  ctx: MabedContext,
  account: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.cancelRecovery,
      value: {
        authority: fromBech32(ctx.address).data,
        account: fromBech32(account).data,
      },
    },
  ]);
}

export async function estimateSettleIntent(
  ctx: MabedContext,
  intentId: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    { typeUrl: TYPE_URL.settleIntent, value: { payee: fromBech32(ctx.address).data, intentId } },
  ]);
}

export async function estimateRefundIntent(
  ctx: MabedContext,
  intentId: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    { typeUrl: TYPE_URL.refundIntent, value: { payee: fromBech32(ctx.address).data, intentId, reason: "" } },
  ]);
}

export async function estimateCancelIntent(
  ctx: MabedContext,
  intentId: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    { typeUrl: TYPE_URL.cancelIntent, value: { payee: fromBech32(ctx.address).data, intentId } },
  ]);
}

export async function estimateRevokeMandate(
  ctx: MabedContext,
  mandateId: string,
): Promise<FeeEstimate> {
  return estimateFee(ctx, [
    {
      typeUrl: TYPE_URL.revokeMandate,
      value: { owner: fromBech32(ctx.address).data, mandateId },
    },
  ]);
}

// ---------------------------------------------------------------------------
// Token factory
// ---------------------------------------------------------------------------

/** Canonical denom of an app token. */
export function denomFor(address: string, subdenom: string): string {
  return `factory/${address}/${subdenom}`;
}

export interface CreateTokenOptions {
  subdenom: string;
  name: string;
  symbol: string;
  decimals?: number;
  description?: string;
  uri?: string;
  /** Defaults to the creator. */
  admin?: string;
  /** Links the token to an app namespace. */
  appId?: string;
  fee?: StdFee;
}

/**
 * Creates an app token. The transaction must carry a non-zero fee, which keeps
 * token creation from being free state bloat.
 */
export async function createToken(
  ctx: MabedContext,
  options: CreateTokenOptions,
): Promise<{ denom: string; response: DeliverTxResponse }> {
  const msg = {
    creator: fromBech32(ctx.address).data,
    subdenom: options.subdenom,
    name: options.name,
    symbol: options.symbol,
    decimals: options.decimals ?? 6,
    description: options.description ?? "",
    uri: options.uri ?? "",
    admin: fromBech32(options.admin ?? ctx.address).data,
    appId: options.appId ?? "",
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createDenom, value: msg }], options.fee);
  return { denom: denomFor(ctx.address, options.subdenom), response };
}

export interface MintTokenOptions {
  denom: string;
  amount: string;
  recipient: string;
  fee?: StdFee;
}

/** Mints tokens. The wallet must be the token admin. */
export async function mintToken(
  ctx: MabedContext,
  options: MintTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    amount: { denom: options.denom, amount: options.amount },
    recipient: fromBech32(options.recipient).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.mint, value: msg }], options.fee);
}

export interface BurnTokenOptions {
  denom: string;
  amount: string;
  from: string;
  fee?: StdFee;
}

/** Burns tokens held by an account. The wallet must be the token admin. */
export async function burnToken(
  ctx: MabedContext,
  options: BurnTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    amount: { denom: options.denom, amount: options.amount },
    from: fromBech32(options.from).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.burn, value: msg }], options.fee);
}

export interface FreezeTokenOptions {
  denom: string;
  account: string;
  frozen: boolean;
  fee?: StdFee;
}

/** Freezes or unfreezes an account for a token. The wallet must be the admin. */
export async function freezeToken(
  ctx: MabedContext,
  options: FreezeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    account: fromBech32(options.account).data,
    frozen: options.frozen,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.freeze, value: msg }], options.fee);
}

// ---------------------------------------------------------------------------
// NFT factory
// ---------------------------------------------------------------------------

/** Canonical id of an NFT collection. */
export function classIdFor(address: string, subdenom: string): string {
  return `class/${address}/${subdenom}`;
}

export interface CreateNftCollectionOptions {
  subdenom: string;
  name: string;
  symbol: string;
  description?: string;
  uri?: string;
  uriHash?: string;
  /** Defaults to the creator. */
  admin?: string;
  /** Links the collection to an app namespace. */
  appId?: string;
  fee?: StdFee;
}

/** Creates an NFT collection. The transaction must carry a non-zero fee. */
export async function createNftCollection(
  ctx: MabedContext,
  options: CreateNftCollectionOptions,
): Promise<{ classId: string; response: DeliverTxResponse }> {
  const msg = {
    creator: fromBech32(ctx.address).data,
    subdenom: options.subdenom,
    name: options.name,
    symbol: options.symbol,
    description: options.description ?? "",
    uri: options.uri ?? "",
    uriHash: options.uriHash ?? "",
    admin: fromBech32(options.admin ?? ctx.address).data,
    appId: options.appId ?? "",
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createClass, value: msg }], options.fee);
  return { classId: classIdFor(ctx.address, options.subdenom), response };
}

export interface MintNftOptions {
  classId: string;
  nftId: string;
  recipient: string;
  uri?: string;
  uriHash?: string;
  fee?: StdFee;
}

/** Mints an NFT. The wallet must be the collection admin. */
export async function mintNft(
  ctx: MabedContext,
  options: MintNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
    uri: options.uri ?? "",
    uriHash: options.uriHash ?? "",
    recipient: fromBech32(options.recipient).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.mintNft, value: msg }], options.fee);
}

export interface TransferNftOptions {
  classId: string;
  nftId: string;
  recipient: string;
  fee?: StdFee;
}

/** Transfers an NFT. The wallet must be the current owner. */
export async function transferNft(
  ctx: MabedContext,
  options: TransferNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
    recipient: fromBech32(options.recipient).data,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.transferNft, value: msg }], options.fee);
}

export interface BurnNftOptions {
  classId: string;
  nftId: string;
  fee?: StdFee;
}

/** Burns an NFT. The wallet must be the admin or the owner. */
export async function burnNft(
  ctx: MabedContext,
  options: BurnNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.burnNft, value: msg }], options.fee);
}

// ---------------------------------------------------------------------------
// App namespaces
// ---------------------------------------------------------------------------

/** Canonical id of an app namespace. */
export function appIdFor(address: string, slug: string): string {
  return `app/${address}/${slug}`;
}

export interface CreateAppOptions {
  slug: string;
  name: string;
  description?: string;
  uri?: string;
  fee?: StdFee;
}

/** Creates an app namespace. The transaction must carry a non-zero fee. */
export async function createApp(
  ctx: MabedContext,
  options: CreateAppOptions,
): Promise<{ appId: string; response: DeliverTxResponse }> {
  const msg = {
    owner: fromBech32(ctx.address).data,
    slug: options.slug,
    name: options.name,
    description: options.description ?? "",
    uri: options.uri ?? "",
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createApp, value: msg }], options.fee);
  return { appId: appIdFor(ctx.address, options.slug), response };
}

export interface UpdateAppOptions {
  appId: string;
  name: string;
  description?: string;
  uri?: string;
  fee?: StdFee;
}

export async function updateApp(
  ctx: MabedContext,
  options: UpdateAppOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    owner: fromBech32(ctx.address).data,
    appId: options.appId,
    name: options.name,
    description: options.description ?? "",
    uri: options.uri ?? "",
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.updateApp, value: msg }], options.fee);
}

export interface SetAppStatusOptions {
  appId: string;
  status: "active" | "frozen";
  fee?: StdFee;
}

/** Freezes or unfreezes an app. The wallet must be the app operator. */
export async function setAppStatus(
  ctx: MabedContext,
  options: SetAppStatusOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    appId: options.appId,
    status:
      options.status === "active"
        ? AppStatus.APP_STATUS_ACTIVE
        : AppStatus.APP_STATUS_FROZEN,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.setAppStatus, value: msg }], options.fee);
}


// ---------------------------------------------------------------------------
// Payments: intents, escrow and mandates
// ---------------------------------------------------------------------------

function shortId(prefix: string, ...parts: Uint8Array[]): string {
  const size = parts.reduce((total, part) => total + part.length, 0) + parts.length - 1;
  const joined = new Uint8Array(size);
  let offset = 0;
  parts.forEach((part, index) => {
    if (index > 0) joined[offset++] = 0;
    joined.set(part, offset);
    offset += part.length;
  });
  return prefix + toHex(sha256(joined)).slice(0, 32);
}

/** Deterministic intent id: same payee and order id always map to one intent. */
export function intentIdFor(payee: string, orderId: string): string {
  return shortId("pi_", fromBech32(payee).data, new TextEncoder().encode(orderId));
}

/** Deterministic escrow id: same payer and order id always map to one escrow. */
export function escrowIdFor(payer: string, orderId: string): string {
  return shortId("es_", fromBech32(payer).data, new TextEncoder().encode(orderId));
}

/** Deterministic mandate id: same owner and order id always map to one mandate. */
export function mandateIdFor(owner: string, orderId: string): string {
  return shortId("mn_", fromBech32(owner).data, new TextEncoder().encode(orderId));
}

export interface CreateIntentOptions {
  amount: string;
  denom?: string;
  memo?: string;
  /** Free-form JSON blob, stored with the intent. */
  metadata?: string;
  /** Merchant-side idempotency key. Required. */
  orderId: string;
  appId?: string;
  /** Time to live in seconds. Defaults to one hour. */
  ttlSeconds?: number;
  /** Restricts payment to a single address. */
  payer?: string;
  /** Releases the payment to the payee immediately instead of holding it. */
  instant?: boolean;
  fee?: StdFee;
}

/** Creates a payment intent. Retrying with the same order id is idempotent. */
export async function createIntent(
  ctx: MabedContext,
  options: CreateIntentOptions,
): Promise<{ intentId: string; response: DeliverTxResponse }> {
  const msg = {
    payee: fromBech32(ctx.address).data,
    payer: options.payer ? fromBech32(options.payer).data : new Uint8Array(),
    amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
    memo: options.memo ?? "",
    metadata: options.metadata ?? "",
    orderId: options.orderId,
    appId: options.appId ?? "",
    ttlSeconds: options.ttlSeconds ?? 3600,
    instant: options.instant ?? false,
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createIntent, value: msg }], options.fee);
  return { intentId: intentIdFor(ctx.address, options.orderId), response };
}

export interface PayIntentOptions {
  intentId: string;
  amount: string;
  denom?: string;
  fee?: StdFee;
}

/**
 * Pays an intent. Instant intents release the funds to the payee immediately;
 * regular intents are held by the module until the payee settles or refunds.
 */
export async function payIntent(
  ctx: MabedContext,
  options: PayIntentOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    payer: fromBech32(ctx.address).data,
    intentId: options.intentId,
    amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.payIntent, value: msg }], options.fee);
}

/** Releases a paid intent to the payee. */
export async function settleIntent(
  ctx: MabedContext,
  intentId: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { payee: fromBech32(ctx.address).data, intentId };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.settleIntent, value: msg }], fee);
}

/** Returns a paid intent to the payer. */
export async function refundIntent(
  ctx: MabedContext,
  intentId: string,
  reason = "",
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { payee: fromBech32(ctx.address).data, intentId, reason };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.refundIntent, value: msg }], fee);
}

/** Cancels an unpaid intent. */
export async function cancelIntent(
  ctx: MabedContext,
  intentId: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { payee: fromBech32(ctx.address).data, intentId };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.cancelIntent, value: msg }], fee);
}

export interface CreateEscrowOptions {
  payee: string;
  amount: string;
  denom?: string;
  memo?: string;
  /** Payer-side idempotency key. Required. */
  orderId: string;
  appId?: string;
  /** Time to live in seconds. Defaults to one day. */
  ttlSeconds?: number;
  fee?: StdFee;
}

/** Funds an escrow. Money leaves the payer immediately and is held by the module. */
export async function createEscrow(
  ctx: MabedContext,
  options: CreateEscrowOptions,
): Promise<{ escrowId: string; response: DeliverTxResponse }> {
  const msg = {
    payer: fromBech32(ctx.address).data,
    payee: fromBech32(options.payee).data,
    amount: [{ denom: options.denom ?? DENOM, amount: options.amount }],
    memo: options.memo ?? "",
    orderId: options.orderId,
    appId: options.appId ?? "",
    ttlSeconds: options.ttlSeconds ?? 86400,
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createEscrow, value: msg }], options.fee);
  return { escrowId: escrowIdFor(ctx.address, options.orderId), response };
}

/** Releases escrow funds to the payee. Only the payer can release. */
export async function releaseEscrow(
  ctx: MabedContext,
  escrowId: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { payer: fromBech32(ctx.address).data, escrowId };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.releaseEscrow, value: msg }], fee);
}

/** Refunds escrow funds. The payee can always refund; the payer only after expiry. */
export async function refundEscrow(
  ctx: MabedContext,
  escrowId: string,
  reason = "",
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { sender: fromBech32(ctx.address).data, escrowId, reason };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.refundEscrow, value: msg }], fee);
}

export interface CreateMandateOptions {
  payee: string;
  denom?: string;
  /** Maximum total charge per billing period, in base units. */
  limitPerPeriod: string;
  /** Billing period in seconds. Defaults to 30 days. */
  periodSeconds?: number;
  /** 0 means unlimited. */
  maxCharges?: number;
  memo?: string;
  appId?: string;
  /** Owner-side idempotency key. Required. */
  orderId: string;
  /** Unix seconds. 0 means no expiry. */
  expiresAt?: number;
  fee?: StdFee;
}

/** Creates a subscription mandate: a payee may pull funds up to a limit. */
export async function createMandate(
  ctx: MabedContext,
  options: CreateMandateOptions,
): Promise<{ mandateId: string; response: DeliverTxResponse }> {
  const msg = {
    owner: fromBech32(ctx.address).data,
    payee: fromBech32(options.payee).data,
    denom: options.denom ?? DENOM,
    limitPerPeriod: options.limitPerPeriod,
    periodSeconds: options.periodSeconds ?? 30 * 24 * 60 * 60,
    maxCharges: options.maxCharges ?? 0,
    memo: options.memo ?? "",
    appId: options.appId ?? "",
    orderId: options.orderId,
    expiresAt: options.expiresAt ?? 0,
  };
  const response = await broadcastTx(ctx, [{ typeUrl: TYPE_URL.createMandate, value: msg }], options.fee);
  return { mandateId: mandateIdFor(ctx.address, options.orderId), response };
}

/** Charges a mandate. Only the payee can charge; the order id is idempotent. */
export async function chargeMandate(
  ctx: MabedContext,
  options: { mandateId: string; amount: string; orderId: string; fee?: StdFee },
): Promise<DeliverTxResponse> {
  const msg = {
    payee: fromBech32(ctx.address).data,
    mandateId: options.mandateId,
    amount: options.amount,
    orderId: options.orderId,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.chargeMandate, value: msg }], options.fee);
}

/** Revokes a mandate. Only the owner can revoke. */
export async function revokeMandate(
  ctx: MabedContext,
  mandateId: string,
  fee?: StdFee,
): Promise<DeliverTxResponse> {
  const msg = { owner: fromBech32(ctx.address).data, mandateId };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.revokeMandate, value: msg }], fee);
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

/** Typed read-only clients for the Mabed modules. */
export interface MabedQueries {
  accounts: AccountsQueryClient;
  apps: AppsQueryClient;
  tokenfactory: TokenFactoryQueryClient;
  nftfactory: NftFactoryQueryClient;
  fees: FeesQueryClient;
  names: NamesQueryClient;
  payments: PaymentsQueryClient;
  node: NodeQueryClient;
  /** Bank balances and total supply. */
  bank: BankExtension["bank"];
  /** Fee grants created by a sponsor. */
  feegrant: ReturnType<typeof setupFeegrantExtension>["feegrant"];
  disconnect(): void;
}

/**
 * Connects read-only clients. Queries are separate from the signing client
 * because they do not need a key.
 */
export async function connectMabedQueries(rpc = DEFAULT_RPC): Promise<MabedQueries> {
  const cometClient = await connectComet(rpc);
  const queryClient = StargateQueryClient.withExtensions(
    cometClient,
    setupBankExtension,
    setupFeegrantExtension,
  );
  const rpcClient = createProtobufRpcClient(queryClient);
  return {
    accounts: new AccountsQueryClient(rpcClient),
    apps: new AppsQueryClient(rpcClient),
    tokenfactory: new TokenFactoryQueryClient(rpcClient),
    nftfactory: new NftFactoryQueryClient(rpcClient),
    fees: new FeesQueryClient(rpcClient),
    names: new NamesQueryClient(rpcClient),
    payments: new PaymentsQueryClient(rpcClient),
    node: new NodeQueryClient(rpcClient),
    bank: queryClient.bank,
    feegrant: queryClient.feegrant,
    disconnect: () => cometClient.disconnect(),
  };
}

/** Fee assets accepted by the chain, with prices in umbd per whole unit. */
export interface FeeParamsInfo {
  feeTokens: { denom: string; priceUmbd: string }[];
  maxFeeUmbd: string;
  operator?: string;
}

/** Reads the chain's fee-asset allowlist. umbd is always accepted. */
export async function loadFeeParams(
  queries: MabedQueries,
): Promise<FeeParamsInfo> {
  const response = await queries.fees.Params({});
  const params = response.params;
  return {
    feeTokens: (params?.feeTokens ?? []).map((token) => ({
      denom: token.denom,
      priceUmbd: token.priceUmbd,
    })),
    maxFeeUmbd: params?.maxFeeUmbd ?? "0",
    operator: params?.operator || undefined,
  };
}

/** Reads the node's configured minimum gas price in base units per gas. */
export async function loadMinGasPrice(
  queries: MabedQueries,
): Promise<string | undefined> {
  const response = await queries.node.Config({});
  const value = response.minimumGasPrice?.trim();
  if (!value) return undefined;
  const first = value.split(",")[0]?.trim() ?? "";
  const match = first.match(/^([0-9]+(?:\.[0-9]+)?)([a-zA-Z][a-zA-Z0-9/:._-]*)$/);
  if (!match) return undefined;
  return match[1];
}

/**
 * One fee allowance granted by a sponsor. Only BasicAllowance is decoded in
 * detail; other allowance types are returned with their type URL.
 */
export interface FeeGrantInfo {
  granter: string;
  grantee: string;
  typeUrl: string;
  spendLimit?: { denom: string; amount: string }[];
  /** Unix milliseconds. */
  expiration?: number;
}

/** Lists fee grants where `grantee` may charge fees to a sponsor. */
export async function loadFeeGrants(
  queries: MabedQueries,
  grantee: string,
): Promise<FeeGrantInfo[]> {
  const response = await queries.feegrant.allowances(grantee);
  return response.allowances.map((grant) => {
    const typeUrl = grant.allowance?.typeUrl ?? "";
    let spendLimit: FeeGrantInfo["spendLimit"];
    let expiration: number | undefined;
    if (typeUrl === "/cosmos.feegrant.v1beta1.BasicAllowance" && grant.allowance) {
      const basic = BasicAllowance.decode(grant.allowance.value);
      spendLimit = basic.spendLimit.map((value) => ({
        denom: value.denom,
        amount: String(value.amount),
      }));
      if (basic.expiration) {
        expiration =
          Number(basic.expiration.seconds) * 1000 +
          Math.floor(Number(basic.expiration.nanos) / 1_000_000);
      }
    }
    return {
      granter: grant.granter,
      grantee: grant.grantee,
      typeUrl,
      spendLimit,
      expiration,
    };
  });
}

/** Returns the first grant that is unexpired and can cover `feeAmount`. */
export function usableFeeGrant(
  grants: FeeGrantInfo[],
  feeAmount: string,
  denom = DENOM,
): FeeGrantInfo | undefined {
  const now = Date.now();
  return grants.find((grant) => {
    if (grant.expiration !== undefined && grant.expiration <= now) return false;
    const limit = grant.spendLimit?.find((coin) => coin.denom === denom);
    if (!grant.spendLimit || grant.spendLimit.length === 0) return true;
    return Boolean(limit && BigInt(limit.amount) >= BigInt(feeAmount));
  });
}

export interface GrantFeeAllowanceOptions {
  grantee: string;
  /** Total spend limit in base units. */
  spendLimit: string;
  denom?: string;
  /** Unix seconds. */
  expiresAt?: number;
  fee?: StdFee;
}

/** Grants a BasicAllowance so another account can pay this account's fees. */
export async function grantFeeAllowance(
  ctx: MabedContext,
  options: GrantFeeAllowanceOptions,
): Promise<DeliverTxResponse> {
  const allowance = Any.fromPartial({
    typeUrl: "/cosmos.feegrant.v1beta1.BasicAllowance",
    value: BasicAllowance.encode({
      spendLimit: [
        { denom: options.denom ?? DENOM, amount: options.spendLimit },
      ],
      expiration: options.expiresAt
        ? { seconds: BigInt(options.expiresAt), nanos: 0 }
        : undefined,
    }).finish(),
  });
  const msg = {
    granter: ctx.address,
    grantee: options.grantee,
    allowance,
  };
  return broadcastTx(ctx, [{ typeUrl: "/cosmos.feegrant.v1beta1.MsgGrantAllowance", value: msg }], options.fee);
}

/** Resolves @name to its on-chain record, or undefined when it is free. */
export async function resolveName(
  queries: MabedQueries,
  name: string,
): Promise<NameInfo | undefined> {
  try {
    const response = await queries.names.Name({ name });
    return response.name;
  } catch {
    return undefined;
  }
}

/** Returns the account's on-chain @name, or undefined when it has none. */
export async function nameOf(
  queries: MabedQueries,
  address: string,
): Promise<NameInfo | undefined> {
  try {
    const response = await queries.names.NameByOwner({
      owner: fromBech32(address).data,
    });
    return response.name;
  } catch {
    return undefined;
  }
}

/** Converts a bech32 address to the bytes the protobuf messages expect. */
export function addressToBytes(address: string): Uint8Array {
  return fromBech32(address).data;
}

/** Converts raw account bytes back to a bech32 address. */
export function addressFromBytes(bytes: Uint8Array, prefix = "mbd"): string {
  return toBech32(prefix, bytes);
}

/** Converts a compressed secp256k1 public key to its account address. */
export function addressFromPubkey(pubkey: Uint8Array, prefix = "mbd"): string {
  return toBech32(prefix, ripemd160(sha256(pubkey)));
}

/**
 * Module account address, matching cosmos-sdk's authtypes.NewModuleAddress:
 * the first 20 bytes of SHA256(moduleName), not the pubkey hash.
 */
export function moduleAddress(moduleName: string, prefix = "mbd"): string {
  const digest = sha256(new TextEncoder().encode(moduleName)).slice(0, 20);
  return toBech32(prefix, digest);
}

// Public types used by the dashboard and other clients.
export type { Account as AccountInfo, Guardians as GuardianPolicy } from "./gen/mabed/accounts/v1/accounts.ts";
export type { App as AppInfo, Params as AppParams } from "./gen/mabed/apps/v1/apps.ts";
export type { Name as NameInfo } from "./gen/mabed/names/v1/names.ts";
export type { DenomInfo as TokenInfo } from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
export type { ClassInfo as NftCollectionInfo, NFTRecord as NftRecordInfo } from "./gen/mabed/nftfactory/v1/nftfactory.ts";

// ---------------------------------------------------------------------------
// Fee allowlist proposals
// ---------------------------------------------------------------------------

export interface ProposeFeeTokenOptions {
  denom: string;
  /** Price in umbd per whole token unit. */
  priceUmbd: string;
  fee?: StdFee;
}

/** Token admin asks the operator to accept the token for transaction fees. */
export async function proposeFeeToken(
  ctx: MabedContext,
  options: ProposeFeeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    proposer: fromBech32(ctx.address).data,
    denom: options.denom,
    priceUmbd: options.priceUmbd,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.proposeFeeToken, value: msg }], options.fee);
}

export interface ReviewFeeTokenOptions {
  denom: string;
  approve: boolean;
  fee?: StdFee;
}

/** Operator approves or rejects a fee-token proposal. */
export async function reviewFeeToken(
  ctx: MabedContext,
  options: ReviewFeeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    approve: options.approve,
  };
  return broadcastTx(ctx, [{ typeUrl: TYPE_URL.reviewFeeToken, value: msg }], options.fee);
}

export type { FeeProposal as FeeProposalInfo, Params as FeesParams } from "./gen/mabed/fees/v1/fees.ts";
export type {
  PaymentIntent as IntentInfo,
  Escrow as EscrowInfo,
  Mandate as MandateInfo,
  MandateCharge as MandateChargeInfo,
} from "./gen/mabed/payments/v1/payments.ts";
export { IntentStatus, EscrowStatus, MandateStatus };

export * from "./indexer.ts";
export * from "./amounts.ts";
export * from "./links.ts";
export * from "./webhooks.ts";
