package model

import "time"

type Tx struct {
	Hash      string
	Index     int
	Code      int
	GasWanted int64
	GasUsed   int64
}

type StoredEvent struct {
	ID         string
	TxHash     string
	TxIndex    int
	EventIndex int
	Type       string
	Attributes map[string]string
}

type Transfer struct {
	ID         string
	Height     int64
	TxHash     string
	TxIndex    int
	EventIndex int
	Sender     string
	Recipient  string
	Amount     string
	Memo       string
	OrderID    string
	AppID      string
	BlockTime  time.Time
}

type Payment struct {
	ID         string
	Height     int64
	TxHash     string
	TxIndex    int
	EventIndex int
	Type       string
	ObjectType string
	ObjectID   string
	AppID      string
	Addresses  []string
	Data       map[string]any
	BlockTime  time.Time
}

type BalanceDelta struct {
	Address string
	Denom   string
	Amount  string
	Height  int64
}

// BlockRecord is everything the indexer learned from one committed block.
type BlockRecord struct {
	Height     int64
	Hash       string
	ParentHash string
	ChainID    string
	Time       time.Time
	Txs        []Tx
	Events     []StoredEvent
	Transfers  []Transfer
	Payments   []Payment
	Balances   []BalanceDelta
}

// Envelope is the shared JSON shape for webhooks and WebSocket subscribers.
func (p Payment) Envelope() map[string]any {
	return map[string]any{
		"id":         p.ID,
		"type":       p.Type,
		"height":     p.Height,
		"tx_hash":    p.TxHash,
		"block_time": p.BlockTime.UTC().Format(time.RFC3339),
		"data":       p.Data,
	}
}
