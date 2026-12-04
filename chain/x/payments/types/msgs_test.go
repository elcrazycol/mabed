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
