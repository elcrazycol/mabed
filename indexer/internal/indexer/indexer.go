package indexer

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/mabed/mabed/indexer/internal/comet"
	"github.com/mabed/mabed/indexer/internal/hub"
	"github.com/mabed/mabed/indexer/internal/model"
	"github.com/mabed/mabed/indexer/internal/store"
)

type Indexer struct {
	comet       *comet.Client
	store       *store.Store
	hub         *hub.Hub
	log         *slog.Logger
	startHeight int64
	interval    time.Duration
}

func New(client *comet.Client, st *store.Store, h *hub.Hub, log *slog.Logger, startHeight int64, interval time.Duration) *Indexer {
	return &Indexer{comet: client, store: st, hub: h, log: log, startHeight: startHeight, interval: interval}
}

// SeedBalances loads the genesis bank snapshot so replaying height 1 does not
// start every account at zero. It is a no-op once blocks exist.
func (ix *Indexer) SeedBalances(ctx context.Context) error {
	last, err := ix.store.LastHeight(ctx)
	if err != nil || last > 0 {
		return err
	}
	if ix.startHeight != 1 {
		ix.log.Warn("starting outside height 1 without a balance snapshot; balances are partial", "start_height", ix.startHeight)
		return nil
	}
	genesis, err := ix.comet.Genesis(ctx)
	if err != nil {
		return err
	}
	var balances []model.BalanceDelta
	for _, account := range genesis.Genesis.AppState.Bank.Balances {
		for _, coin := range account.Coins {
			balances = append(balances, model.BalanceDelta{
				Address: account.Address,
				Denom:   coin.Denom,
				Amount:  coin.Amount,
				Height:  0,
			})
		}
	}
	if err := ix.store.SeedBalances(ctx, balances, genesis.Genesis.ChainID); err != nil {
		return err
	}
	ix.log.Info("seeded genesis balances", "accounts", len(genesis.Genesis.AppState.Bank.Balances), "coins", len(balances))
	return nil
}

func (ix *Indexer) Run(ctx context.Context) error {
	next := ix.startHeight
	if last, err := ix.store.LastHeight(ctx); err != nil {
		return err
	} else if last > 0 {
		next = last + 1
	}
	ix.log.Info("indexer started", "next_height", next)
	initialized := next > 0

	for ctx.Err() == nil {
		status, err := ix.comet.Status(ctx)
		if err != nil {
			ix.log.Warn("comet status", "err", err)
			sleep(ctx, 2*time.Second)
			continue
		}
		latest, err := strconv.ParseInt(status.SyncInfo.LatestBlockHeight, 10, 64)
		if err != nil {
			ix.log.Warn("bad latest height", "height", status.SyncInfo.LatestBlockHeight)
			sleep(ctx, 2*time.Second)
			continue
		}
		if !initialized {
			next = latest + 1
			initialized = true
			ix.log.Info("starting at current head", "next_height", next)
		}
		if next > latest {
			sleep(ctx, ix.interval)
			continue
		}
		for height := next; height <= latest; height++ {
			record, payments, err := ix.build(ctx, height)
			if err != nil {
				ix.log.Warn("build block", "height", height, "err", err)
				sleep(ctx, 2*time.Second)
				break
			}
			inserted, err := ix.store.SaveBlock(ctx, record)
			if err != nil {
				ix.log.Error("save block", "height", height, "err", err)
				sleep(ctx, 2*time.Second)
				break
			}
			if inserted {
				ix.hub.Publish(payments)
				if height%100 == 0 || height < 10 {
					ix.log.Info("indexed block", "height", height, "txs", len(record.Txs), "payments", len(payments))
				}
			}
			next = height + 1
		}
	}
	return ctx.Err()
}

func (ix *Indexer) build(ctx context.Context, height int64) (model.BlockRecord, []model.Payment, error) {
	block, err := ix.comet.Block(ctx, height)
	if err != nil {
		return model.BlockRecord{}, nil, err
	}
	results, err := ix.comet.BlockResults(ctx, height)
	if err != nil {
		return model.BlockRecord{}, nil, err
	}
	blockTime := block.Block.Header.Time.UTC()
	record := model.BlockRecord{
		Height:     height,
		Hash:       block.BlockID.Hash,
		ParentHash: block.Block.Header.LastID.Hash,
		ChainID:    block.Block.Header.ChainID,
		Time:       blockTime,
	}
	// Transactions and their events.
	for index, raw := range block.Block.Data.Txs {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return model.BlockRecord{}, nil, fmt.Errorf("tx %d: %w", index, err)
		}
		sum := sha256.Sum256(decoded)
		hash := strings.ToUpper(hex.EncodeToString(sum[:]))
		tx := model.Tx{Hash: hash, Index: index}
		var events []comet.Event
		if index < len(results.TxsResults) {
			result := results.TxsResults[index]
			tx.Code = result.Code
			tx.GasWanted, _ = strconv.ParseInt(result.GasWanted, 10, 64)
			tx.GasUsed, _ = strconv.ParseInt(result.GasUsed, 10, 64)
			events = result.Events
		}
		record.Txs = append(record.Txs, tx)
		ix.processEvents(&record, events, height, hash, index, blockTime, tx.Code == 0)
	}

	// BeginBlock/EndBlock/FinalizeBlock events. Expiry and refunds live here.
	finalize := results.FinalizeBlockEvents
	if len(finalize) == 0 {
		finalize = append(finalize, results.BeginBlockEvents...)
		finalize = append(finalize, results.EndBlockEvents...)
	}
	ix.processEvents(&record, finalize, height, "", -1, blockTime, true)
	return record, record.Payments, nil
}

func (ix *Indexer) processEvents(
	record *model.BlockRecord,
	events []comet.Event,
	height int64,
	txHash string,
	txIndex int,
	blockTime time.Time,
	success bool,
) {
	// A MsgTransfer emits both a bank transfer and a richer custom event. Match
	// them so the transfer row keeps memo and order id.
	enrichment := make(map[string]map[string]string)
	for _, raw := range events {
		if raw.Type != "mabed.payments.v1.transfer" {
			continue
		}
		attrs := model.DecodeEvent(raw)
		key := transferKey(attrs)
		if key != "" {
			enrichment[key] = attrs
		}
	}

	for index, raw := range events {
		attrs := model.DecodeEvent(raw)
		event := model.Event{
			ID:         model.EventID(height, txHash, index, raw.Type, attrs),
			Height:     height,
			TxHash:     txHash,
			TxIndex:    txIndex,
			Index:      index,
			Type:       raw.Type,
			Attributes: attrs,
			BlockTime:  blockTime,
		}
		record.Events = append(record.Events, model.StoredEvent{
			ID: event.ID, TxHash: txHash, TxIndex: txIndex, EventIndex: index,
			Type: raw.Type, Attributes: attrs,
		})

		if raw.Type == "coin_spent" || raw.Type == "coin_received" {
			record.Balances = append(record.Balances, balanceDeltas(event)...)
		}
		if !success {
			continue
		}

		if raw.Type == "transfer" {
			if key := transferKey(attrs); key != "" {
				transfer := model.Transfer{
					ID: event.ID, Height: height, TxHash: txHash, TxIndex: txIndex, EventIndex: index,
					Sender: attrs["sender"], Recipient: attrs["recipient"], Amount: attrs["amount"],
					BlockTime: blockTime,
				}
				if extra, ok := enrichment[key]; ok {
					transfer.Memo = extra["memo"]
					transfer.OrderID = extra["order_id"]
					delete(enrichment, key)
				}
				record.Transfers = append(record.Transfers, transfer)
			}
		}

		if mapped, ok := model.MapPayment(event); ok {
			payment := model.Payment{
				ID: event.ID, Height: height, TxHash: txHash, TxIndex: txIndex, EventIndex: index,
				Type: mapped.WebhookType, ObjectType: mapped.ObjectType, ObjectID: mapped.ObjectID,
				AppID: mapped.AppID, Addresses: mapped.Addresses, Data: mapped.Data, BlockTime: blockTime,
			}
			record.Payments = append(record.Payments, payment)
		}
	}
}

func transferKey(attrs map[string]string) string {
	if attrs["sender"] == "" || attrs["recipient"] == "" || attrs["amount"] == "" {
		return ""
	}
	return attrs["sender"] + "|" + attrs["recipient"] + "|" + attrs["amount"]
}

func balanceDeltas(event model.Event) []model.BalanceDelta {
	addressKey, sign := "spender", "-"
	if event.Type == "coin_received" {
		addressKey, sign = "receiver", ""
	}
	address := event.Attributes[addressKey]
	if address == "" {
		return nil
	}
	coins, ok := model.ParseCoins(event.Attributes["amount"])
	if !ok {
		return nil
	}
	out := make([]model.BalanceDelta, 0, len(coins))
	for _, coin := range coins {
		out = append(out, model.BalanceDelta{
			Address: address, Denom: coin.Denom, Amount: sign + coin.Amount, Height: event.Height,
		})
	}
	return out
}

func sleep(ctx context.Context, duration time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(duration):
	}
}
