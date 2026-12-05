package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterLegacyAminoCodec(_ *codec.LegacyAmino) {}

func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations((*sdk.Msg)(nil),
		&MsgTransfer{},
		&MsgCreateIntent{},
		&MsgPayIntent{},
		&MsgSettleIntent{},
		&MsgRefundIntent{},
		&MsgCancelIntent{},
		&MsgCreateEscrow{},
		&MsgReleaseEscrow{},
		&MsgRefundEscrow{},
		&MsgCreateMandate{},
		&MsgChargeMandate{},
		&MsgRevokeMandate{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}
