package types

import (
	"errors"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func testAddr(b byte) sdk.AccAddress {
	addr := make([]byte, 20)
	addr[0] = b
	return addr
}

func TestMsgTransferValidateBasic(t *testing.T) {
	amount := sdk.NewCoins(sdk.NewInt64Coin("umbd", 10))

	valid := &MsgTransfer{Sender: testAddr(1), Recipient: testAddr(2), Amount: amount}
	if err := valid.ValidateBasic(); err != nil {
		t.Fatalf("valid transfer rejected: %v", err)
	}

	cases := map[string]*MsgTransfer{
		"no sender":    {Recipient: testAddr(2), Amount: amount},
		"no recipient": {Sender: testAddr(1), Amount: amount},
		"zero amount":  {Sender: testAddr(1), Recipient: testAddr(2), Amount: sdk.NewCoins()},
		"long memo": {
			Sender: testAddr(1), Recipient: testAddr(2), Amount: amount,
			Memo: strings.Repeat("x", 300),
		},
		"long order id": {
			Sender: testAddr(1), Recipient: testAddr(2), Amount: amount,
			OrderId: strings.Repeat("x", MaxOrderIDLen+1),
		},
		"non-printable order id": {
			Sender: testAddr(1), Recipient: testAddr(2), Amount: amount,
			OrderId: "abc\x00def",
		},
	}

	for name, msg := range cases {
		if err := msg.ValidateBasic(); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
}

func TestMsgTransferValidateUsesParams(t *testing.T) {
	msg := &MsgTransfer{
		Sender:    testAddr(1),
		Recipient: testAddr(2),
		Amount:    sdk.NewCoins(sdk.NewInt64Coin("umbd", 10)),
		Memo:      strings.Repeat("x", 100),
	}
	strict := Params{MaxMemoBytes: 50}
	err := msg.Validate(strict)
	if !errors.Is(err, ErrMemoTooLong) {
		t.Fatalf("got %v, want ErrMemoTooLong", err)
	}
}

func TestIntentValidation(t *testing.T) {
	amount := []sdk.Coin{sdk.NewInt64Coin("umbd", 2500)}
	valid := &MsgCreateIntent{
		Payee:      testAddr(1),
		Amount:     amount,
		OrderId:    "order-1",
		Memo:       "coffee",
		TtlSeconds: 3600,
	}
	if err := valid.ValidateBasic(); err != nil {
		t.Fatalf("valid intent rejected: %v", err)
	}

	cases := map[string]*MsgCreateIntent{
		"no payee":   {Amount: amount, OrderId: "o", TtlSeconds: 3600},
		"no amount":  {Payee: testAddr(1), OrderId: "o", TtlSeconds: 3600},
		"no order":   {Payee: testAddr(1), Amount: amount, TtlSeconds: 3600},
		"short ttl":  {Payee: testAddr(1), Amount: amount, OrderId: "o", TtlSeconds: 1},
		"long ttl":   {Payee: testAddr(1), Amount: amount, OrderId: "o", TtlSeconds: MaxTTLSeconds + 1},
		"long memo":  {Payee: testAddr(1), Amount: amount, OrderId: "o", TtlSeconds: 3600, Memo: strings.Repeat("x", 300)},
		"bad status": {},
	}
	for name, msg := range cases {
		if name == "bad status" {
			continue
		}
		if err := msg.ValidateBasic(); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}

	if err := (&MsgPayIntent{Payer: testAddr(1), IntentId: "pi_1", Amount: amount}).ValidateBasic(); err != nil {
		t.Fatalf("valid pay rejected: %v", err)
	}
	if err := (&MsgPayIntent{Payer: testAddr(1), IntentId: "pi_1", Amount: []sdk.Coin{sdk.NewInt64Coin("umbd", 0)}}).ValidateBasic(); err == nil {
		t.Fatal("zero pay amount accepted")
	}
	if err := (&MsgRefundIntent{Payee: testAddr(1), IntentId: "pi_1", Reason: strings.Repeat("x", MaxReasonBytes+1)}).ValidateBasic(); err == nil {
		t.Fatal("long refund reason accepted")
	}
}

func TestEscrowValidation(t *testing.T) {
	amount := []sdk.Coin{sdk.NewInt64Coin("umbd", 100)}
	valid := &MsgCreateEscrow{
		Payer:      testAddr(1),
		Payee:      testAddr(2),
		Amount:     amount,
		OrderId:    "escrow-1",
		TtlSeconds: 3600,
	}
	if err := valid.ValidateBasic(); err != nil {
		t.Fatalf("valid escrow rejected: %v", err)
	}
	self := *valid
	self.Payee = self.Payer
	if err := self.ValidateBasic(); err == nil {
		t.Fatal("self escrow accepted")
	}
	noOrder := *valid
	noOrder.OrderId = ""
	if err := noOrder.ValidateBasic(); err == nil {
		t.Fatal("escrow without order id accepted")
	}
	if err := (&MsgRefundEscrow{Sender: testAddr(1), EscrowId: "es_1"}).ValidateBasic(); err != nil {
		t.Fatalf("valid escrow refund rejected: %v", err)
	}
}

func TestMandateValidation(t *testing.T) {
	valid := &MsgCreateMandate{
		Owner:          testAddr(1),
		Payee:          testAddr(2),
		Denom:          "umbd",
		LimitPerPeriod: "2000",
		PeriodSeconds:  86400,
		OrderId:        "mandate-1",
	}
	if err := valid.ValidateBasic(); err != nil {
		t.Fatalf("valid mandate rejected: %v", err)
	}

	cases := map[string]func(*MsgCreateMandate){
		"no payee":      func(m *MsgCreateMandate) { m.Payee = nil },
		"self":          func(m *MsgCreateMandate) { m.Payee = m.Owner },
		"bad denom":     func(m *MsgCreateMandate) { m.Denom = "not a denom" },
		"bad limit":     func(m *MsgCreateMandate) { m.LimitPerPeriod = "0" },
		"short period":  func(m *MsgCreateMandate) { m.PeriodSeconds = 1 },
		"long period":   func(m *MsgCreateMandate) { m.PeriodSeconds = MaxMandatePeriodSeconds + 1 },
		"missing order": func(m *MsgCreateMandate) { m.OrderId = "" },
	}
	for name, mutate := range cases {
		msg := *valid
		mutate(&msg)
		if err := msg.ValidateBasic(); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}

	if err := (&MsgChargeMandate{Payee: testAddr(1), MandateId: "mn_1", Amount: "100", OrderId: "c1"}).ValidateBasic(); err != nil {
		t.Fatalf("valid charge rejected: %v", err)
	}
	if err := (&MsgChargeMandate{Payee: testAddr(1), MandateId: "mn_1", Amount: "0", OrderId: "c1"}).ValidateBasic(); err == nil {
		t.Fatal("zero charge accepted")
	}
	if err := (&MsgChargeMandate{Payee: testAddr(1), MandateId: "mn_1", Amount: "100", OrderId: ""}).ValidateBasic(); err == nil {
		t.Fatal("charge without order id accepted")
	}
}

func TestPaymentIDsAreDeterministic(t *testing.T) {
	payee := testAddr(1)
	if IntentID(payee, "a") != IntentID(payee, "a") {
		t.Fatal("intent id is not deterministic")
	}
	if IntentID(payee, "a") == IntentID(payee, "b") {
		t.Fatal("different order ids share an intent id")
	}
	if EscrowID(payee, "a") == MandateID(payee, "a") {
		t.Fatal("escrow and mandate ids collide")
	}
	if len(IntentID(payee, "a")) != len("pi_")+32 {
		t.Fatalf("unexpected intent id shape: %s", IntentID(payee, "a"))
	}
}

func TestGenesisValidation(t *testing.T) {
	genesis := DefaultGenesis()
	if err := genesis.Validate(); err != nil {
		t.Fatalf("default genesis rejected: %v", err)
	}

	intent := PaymentIntent{
		IntentId:  "pi_1",
		Payee:     testAddr(1),
		Amount:    sdk.NewCoins(sdk.NewInt64Coin("umbd", 100)),
		OrderId:   "o1",
		Status:    INTENT_STATUS_OPEN,
		ExpiresAt: 10,
	}
	genesis.Intents = []PaymentIntent{intent, intent}
	if err := genesis.Validate(); err == nil {
		t.Fatal("duplicate intents accepted")
	}

	genesis = DefaultGenesis()
	genesis.Escrows = []Escrow{{
		EscrowId: "es_1",
		Payer:    testAddr(1),
		Payee:    testAddr(2),
		Amount:   sdk.NewCoins(sdk.NewInt64Coin("umbd", 100)),
		Status:   ESCROW_STATUS_FUNDED,
	}}
	if err := genesis.Validate(); err != nil {
		t.Fatalf("valid escrow genesis rejected: %v", err)
	}

	genesis.MandateCharges = []MandateCharge{{
		MandateId: "missing",
		OrderId:   "c1",
		Amount:    sdk.NewInt64Coin("umbd", 10),
	}}
	if err := genesis.Validate(); err == nil {
		t.Fatal("charge for unknown mandate accepted")
	}
}
