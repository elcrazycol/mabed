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

			baseFactory, err := tx.NewFactoryCLI(clientCtx, cmd.Flags())
			if err != nil {
				return err
			}
			baseFactory = baseFactory.WithGas(300000).WithFees(fee.String())

			f := &faucet{
				ctx:       context.Background(),
				clientCtx: clientCtx,
				factory:   baseFactory,
				amount:    amount,
				cooldown:  cooldown,
				lastAddr:  make(map[string]time.Time),
				lastIP:    make(map[string]time.Time),
			}

			mux := http.NewServeMux()
			mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
				writeFaucetJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			})
			mux.HandleFunc("GET /faucet", f.handle)
			mux.HandleFunc("POST /faucet", f.handle)

			log.Printf("faucet listening on http://%s (from %s, amount %s, cooldown %s)",
				listen, clientCtx.GetFromAddress(), amount, cooldown)
			server := &http.Server{
				Addr:              listen,
				Handler:           corsFaucet(mux),
				ReadHeaderTimeout: 5 * time.Second,
			}
			return server.ListenAndServe()
		},
	}
	cmd.Flags().String("listen", "127.0.0.1:8090", "HTTP listen address")
	cmd.Flags().String("amount", "1000000umbd", "coins sent per request")
	cmd.Flags().String("fee", "1000umbd", "transaction fee")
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

	res, err := f.send(to)
	if err != nil {
		writeFaucetJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeFaucetJSON(w, http.StatusOK, map[string]any{
		"address": address,
		"amount":  f.amount.String(),
		"tx_hash": res.TxHash,
		"code":    res.Code,
		"height":  res.Height,
	})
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

func (f *faucet) send(to sdk.AccAddress) (*sdk.TxResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	from := f.clientCtx.GetFromAddress()
	msg := banktypes.NewMsgSend(from, to, f.amount)
	num, seq, err := f.clientCtx.AccountRetriever.GetAccountNumberSequence(f.clientCtx, from)
	if err != nil {
		return nil, fmt.Errorf("account %s: %w", from, err)
	}
	factory := f.factory.WithAccountNumber(num).WithSequence(seq)
	builder, err := factory.BuildUnsignedTx(msg)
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
