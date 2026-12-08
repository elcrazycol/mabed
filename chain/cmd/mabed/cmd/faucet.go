package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"
)

// FaucetCmd runs a tiny development faucet that signs bank sends with the
// configured key. It is meant for devnets only: no auth, no captcha, just a
// per-address and per-IP cooldown.
func FaucetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "faucet",
		Short: "Development faucet commands",
	}
	cmd.AddCommand(faucetServeCmd())
	return cmd
}

func faucetServeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve a devnet faucet over HTTP",
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			if clientCtx.GetFromName() == "" {
				return fmt.Errorf("--from is required")
			}
			amountRaw, _ := cmd.Flags().GetString("amount")
			amount, err := sdk.ParseCoinsNormalized(amountRaw)
			if err != nil || amount.IsZero() {
				return fmt.Errorf("invalid --amount: %w", err)
			}
			feeRaw, _ := cmd.Flags().GetString("fee")
			fee, err := sdk.ParseCoinsNormalized(feeRaw)
			if err != nil {
				return fmt.Errorf("invalid --fee: %w", err)
			}
			cooldown, _ := cmd.Flags().GetDuration("cooldown")
			listen, _ := cmd.Flags().GetString("listen")
			apiURL, _ := cmd.Flags().GetString("api-url")
			grantRaw, _ := cmd.Flags().GetString("grant-limit")
			grantDays, _ := cmd.Flags().GetInt("grant-days")
			var grantLimit sdk.Coins
			if strings.TrimSpace(grantRaw) != "" {
				grantLimit, err = sdk.ParseCoinsNormalized(grantRaw)
				if err != nil {
					return fmt.Errorf("invalid --grant-limit: %w", err)
				}
			}

			baseFactory, err := tx.NewFactoryCLI(clientCtx, cmd.Flags())
			if err != nil {
				return err
			}
			baseFactory = baseFactory.WithGas(400000).WithFees(fee.String())

			f := &faucet{
				ctx:         context.Background(),
				clientCtx:   clientCtx,
				factory:     baseFactory,
				amount:      amount,
				cooldown:    cooldown,
				apiURL:      strings.TrimRight(apiURL, "/"),
				grantLimit:  grantLimit,
				grantExpiry: time.Duration(grantDays) * 24 * time.Hour,
				lastAddr:    make(map[string]time.Time),
				lastIP:      make(map[string]time.Time),
			}

			mux := http.NewServeMux()
			mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
				writeFaucetJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			})
			mux.HandleFunc("GET /faucet", f.handle)
			mux.HandleFunc("POST /faucet", f.handle)
			mux.HandleFunc("POST /sponsor", f.sponsor)

			log.Printf("faucet listening on http://%s (from %s, amount %s, cooldown %s)",
				listen, clientCtx.GetFromAddress(), amount, cooldown)
			log.Printf("fee grants: spend limit %q, api %s", grantLimit.String(), apiURL)
			server := &http.Server{
				Addr:              listen,
				Handler:           corsFaucet(mux),
				ReadHeaderTimeout: 5 * time.Second,
			}
			return server.ListenAndServe()
		},
	}
	cmd.Flags().String("listen", "127.0.0.1:8090", "HTTP listen address")
	cmd.Flags().String("api-url", "http://127.0.0.1:1317", "REST API used to check existing fee grants")
	cmd.Flags().String("amount", "1000000umbd", "coins sent per request")
	cmd.Flags().String("grant-limit", "100000umbd", "fee allowance per address (empty disables)")
	cmd.Flags().Int("grant-days", 30, "fee allowance lifetime in days")
	cmd.Flags().String("fee", "3000umbd", "transaction fee")
	cmd.Flags().Duration("cooldown", time.Minute, "per-address and per-IP cooldown")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

type faucet struct {
	ctx       context.Context
	clientCtx client.Context
	factory   tx.Factory
	amount    sdk.Coins
	cooldown  time.Duration

	apiURL      string
	grantLimit  sdk.Coins
	grantExpiry time.Duration

	mu       sync.Mutex
	lastAddr map[string]time.Time
	lastIP   map[string]time.Time
}

type faucetRequest struct {
	Address string `json:"address"`
}

func (f *faucet) handle(w http.ResponseWriter, r *http.Request) {
	var address string
	if r.Method == http.MethodGet {
		address = r.URL.Query().Get("address")
	} else {
		var body faucetRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			writeFaucetJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
			return
		}
		address = body.Address
	}
	address = strings.TrimSpace(address)
	to, err := sdk.AccAddressFromBech32(address)
	if err != nil {
		writeFaucetJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid bech32 address"})
		return
	}
	ip := clientIP(r)

	f.mu.Lock()
	if wait := f.cooldownLeft(f.lastAddr[address]); wait > 0 {
		f.mu.Unlock()
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(wait.Seconds())+1))
		writeFaucetJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": "address cooldown", "retry_after_seconds": int(wait.Seconds()) + 1,
		})
		return
	}
	if wait := f.cooldownLeft(f.lastIP[ip]); wait > 0 {
		f.mu.Unlock()
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(wait.Seconds())+1))
		writeFaucetJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": "ip cooldown", "retry_after_seconds": int(wait.Seconds()) + 1,
		})
		return
	}
	f.lastAddr[address] = time.Now()
	f.lastIP[ip] = time.Now()
	f.mu.Unlock()

	res, granted, err := f.send(to)
	if err != nil {
		writeFaucetJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	var grant any
	if granted {
		grant = map[string]any{
			"spend_limit": f.grantLimit.String(),
			"days":        int(f.grantExpiry.Hours() / 24),
		}
	}
	writeFaucetJSON(w, http.StatusOK, map[string]any{
		"address":   address,
		"amount":    f.amount.String(),
		"tx_hash":   res.TxHash,
		"code":      res.Code,
		"height":    res.Height,
		"fee_grant": grant,
	})
}

// sponsor grants a fee allowance without sending funds. It is used by the
// wallet's "request a sponsor" action on a devnet.
func (f *faucet) sponsor(w http.ResponseWriter, r *http.Request) {
	var body faucetRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		writeFaucetJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}
	address := strings.TrimSpace(body.Address)
	to, err := sdk.AccAddressFromBech32(address)
	if err != nil {
		writeFaucetJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid bech32 address"})
		return
	}
	if f.grantLimit == nil || f.grantLimit.IsZero() {
		writeFaucetJSON(w, http.StatusBadRequest, map[string]any{"error": "fee grants are disabled"})
		return
	}
	if f.hasGrant(to) {
		writeFaucetJSON(w, http.StatusOK, map[string]any{
			"address":   address,
			"exists":    true,
			"fee_grant": f.grantInfo(),
		})
		return
	}

	ip := clientIP(r)
	f.mu.Lock()
	if wait := f.cooldownLeft(f.lastAddr[address]); wait > 0 {
		f.mu.Unlock()
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(wait.Seconds())+1))
		writeFaucetJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": "address cooldown", "retry_after_seconds": int(wait.Seconds()) + 1,
		})
		return
	}
	if wait := f.cooldownLeft(f.lastIP[ip]); wait > 0 {
		f.mu.Unlock()
		w.Header().Set("Retry-After", fmt.Sprintf("%d", int(wait.Seconds())+1))
		writeFaucetJSON(w, http.StatusTooManyRequests, map[string]any{
			"error": "ip cooldown", "retry_after_seconds": int(wait.Seconds()) + 1,
		})
		return
	}
	f.lastAddr[address] = time.Now()
	f.lastIP[ip] = time.Now()
	f.mu.Unlock()

	res, err := f.grant(to)
	if err != nil {
		writeFaucetJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeFaucetJSON(w, http.StatusOK, map[string]any{
		"address":   address,
		"fee_grant": f.grantInfo(),
		"tx_hash":   res.TxHash,
		"code":      res.Code,
		"height":    res.Height,
	})
}

func (f *faucet) grantInfo() map[string]any {
	return map[string]any{
		"spend_limit": f.grantLimit.String(),
		"days":        int(f.grantExpiry.Hours() / 24),
		"expires_at":  time.Now().Add(f.grantExpiry).UTC().Format(time.RFC3339),
	}
}

func (f *faucet) cooldownLeft(last time.Time) time.Duration {
	if last.IsZero() {
		return 0
	}
	left := f.cooldown - time.Since(last)
	if left < 0 {
		return 0
	}
	return left
}

func (f *faucet) send(to sdk.AccAddress) (*sdk.TxResponse, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	from := f.clientCtx.GetFromAddress()
	msgs := []sdk.Msg{banktypes.NewMsgSend(from, to, f.amount)}
	granted := false
	if !f.hasGrant(to) {
		grant, err := f.allowanceMsg(from, to)
		if err != nil {
			return nil, false, err
		}
		msgs = append(msgs, grant)
		granted = true
	}
	res, err := f.broadcastLocked(msgs)
	return res, granted, err
}

func (f *faucet) grant(to sdk.AccAddress) (*sdk.TxResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	from := f.clientCtx.GetFromAddress()
	grant, err := f.allowanceMsg(from, to)
	if err != nil {
		return nil, err
	}
	return f.broadcastLocked([]sdk.Msg{grant})
}

func (f *faucet) allowanceMsg(from, to sdk.AccAddress) (sdk.Msg, error) {
	var expiration *time.Time
	if f.grantExpiry > 0 {
		exp := time.Now().Add(f.grantExpiry)
		expiration = &exp
	}
	allowance := &feegranttypes.BasicAllowance{
		SpendLimit: f.grantLimit,
		Expiration: expiration,
	}
	return feegranttypes.NewMsgGrantAllowance(allowance, from, to)
}

func (f *faucet) broadcastLocked(msgs []sdk.Msg) (*sdk.TxResponse, error) {
	from := f.clientCtx.GetFromAddress()
	num, seq, err := f.clientCtx.AccountRetriever.GetAccountNumberSequence(f.clientCtx, from)
	if err != nil {
		return nil, fmt.Errorf("account %s: %w", from, err)
	}
	factory := f.factory.WithAccountNumber(num).WithSequence(seq)
	builder, err := factory.BuildUnsignedTx(msgs...)
	if err != nil {
		return nil, err
	}
	if err := tx.Sign(f.ctx, factory, f.clientCtx.FromName, builder, true); err != nil {
		return nil, err
	}
	txBytes, err := f.clientCtx.TxConfig.TxEncoder()(builder.GetTx())
	if err != nil {
		return nil, err
	}
	res, err := f.clientCtx.BroadcastTx(txBytes)
	if err != nil {
		return nil, err
	}
	if res.Code != 0 {
		return nil, fmt.Errorf("tx rejected: code %d: %s", res.Code, res.RawLog)
	}
	return res, nil
}

// hasGrant reports whether the faucet already granted a fee allowance to the
// address. On any query failure it returns true: sending funds without a grant
// is better than failing the whole faucet request on a duplicate grant.
func (f *faucet) hasGrant(to sdk.AccAddress) bool {
	if f.apiURL == "" || f.grantLimit == nil || f.grantLimit.IsZero() {
		return true
	}
	url := fmt.Sprintf("%s/cosmos/feegrant/v1beta1/allowances/%s", f.apiURL, to.String())
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("feegrant query %s: %v", url, err)
		return true
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return false
	}
	if resp.StatusCode != http.StatusOK {
		log.Printf("feegrant query %s: HTTP %d", url, resp.StatusCode)
		return true
	}
	var body struct {
		Allowances []struct {
			Granter string `json:"granter"`
		} `json:"allowances"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return true
	}
	granter := f.clientCtx.GetFromAddress().String()
	for _, allowance := range body.Allowances {
		if allowance.Granter == granter {
			return true
		}
	}
	log.Printf("feegrant query %s: no grant from %s, granting", url, granter)
	return false
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeFaucetJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func corsFaucet(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
