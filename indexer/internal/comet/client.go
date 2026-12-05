// Package comet is a tiny JSON-RPC client for the CometBFT endpoints the
// indexer needs. It intentionally avoids importing the node's Go modules so the
// sidecar can be built and versioned independently.
package comet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"
)

type Client struct {
	url    string
	http   *http.Client
	nextID atomic.Uint64
}

func New(url string) *Client {
	return &Client{
		url: url,
		http: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

func (c *Client) call(ctx context.Context, method string, params any, out any) error {
	id := fmt.Sprintf("mabed-indexer-%d", c.nextID.Add(1))
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("comet %s: %w", method, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("comet %s: read: %w", method, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("comet %s: http %d: %s", method, resp.StatusCode, truncate(string(raw), 300))
	}
	var envelope rpcResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("comet %s: decode: %w", method, err)
	}
	if envelope.Error != nil {
		return fmt.Errorf("comet %s: rpc %d: %s", method, envelope.Error.Code, envelope.Error.Message)
	}
	if len(envelope.Result) == 0 {
		return fmt.Errorf("comet %s: empty result", method)
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return fmt.Errorf("comet %s: result: %w", method, err)
	}
	return nil
}

type Status struct {
	NodeInfo struct {
		Network string `json:"network"`
	} `json:"node_info"`
	SyncInfo struct {
		LatestBlockHeight string `json:"latest_block_height"`
		CatchingUp        bool   `json:"catching_up"`
	} `json:"sync_info"`
}

func (c *Client) Status(ctx context.Context) (Status, error) {
	var status Status
	err := c.call(ctx, "status", nil, &status)
	return status, err
}

type Block struct {
	BlockID struct {
		Hash string `json:"hash"`
	} `json:"block_id"`
	Block struct {
		Header struct {
			ChainID string    `json:"chain_id"`
			Height  string    `json:"height"`
			Time    time.Time `json:"time"`
			LastID  struct {
				Hash string `json:"hash"`
			} `json:"last_block_id"`
		} `json:"header"`
		Data struct {
			Txs []string `json:"txs"`
		} `json:"data"`
	} `json:"block"`
}

func (c *Client) Block(ctx context.Context, height int64) (Block, error) {
	var block Block
	params := map[string]string{"height": fmt.Sprintf("%d", height)}
	err := c.call(ctx, "block", params, &block)
	return block, err
}

type Attribute struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Event struct {
	Type       string      `json:"type"`
	Attributes []Attribute `json:"attributes"`
}

type TxResult struct {
	Code      int     `json:"code"`
	GasWanted string  `json:"gas_wanted"`
	GasUsed   string  `json:"gas_used"`
	Events    []Event `json:"events"`
}

type BlockResults struct {
	Height              string     `json:"height"`
	TxsResults          []TxResult `json:"txs_results"`
	FinalizeBlockEvents []Event    `json:"finalize_block_events"`
	// Older CometBFT versions split events per phase. Keep them for safety.
	BeginBlockEvents []Event `json:"begin_block_events"`
	EndBlockEvents   []Event `json:"end_block_events"`
}

func (c *Client) BlockResults(ctx context.Context, height int64) (BlockResults, error) {
	var results BlockResults
	params := map[string]string{"height": fmt.Sprintf("%d", height)}
	err := c.call(ctx, "block_results", params, &results)
	return results, err
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "…"
}

type Genesis struct {
	Genesis struct {
		ChainID  string `json:"chain_id"`
		AppState struct {
			Bank struct {
				Balances []struct {
					Address string `json:"address"`
					Coins   []struct {
						Denom  string `json:"denom"`
						Amount string `json:"amount"`
					} `json:"coins"`
				} `json:"balances"`
			} `json:"bank"`
		} `json:"app_state"`
	} `json:"genesis"`
}

func (c *Client) Genesis(ctx context.Context) (Genesis, error) {
	var genesis Genesis
	err := c.call(ctx, "genesis", nil, &genesis)
	return genesis, err
}
