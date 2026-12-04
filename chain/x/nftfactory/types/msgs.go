package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgCreateClass) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Creator} }
func (m *MsgMintNFT) GetSigners() []sdk.AccAddress     { return []sdk.AccAddress{m.Authority} }
func (m *MsgBurnNFT) GetSigners() []sdk.AccAddress     { return []sdk.AccAddress{m.Authority} }
func (m *MsgTransferNFT) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Authority} }

func (m *MsgCreateClass) ValidateBasic() error {
	if m.Creator.Empty() {
		return ErrUnauthorized.Wrap("creator is required")
	}
	params := DefaultParams()
	if err := ValidateSubdenom(m.Subdenom, params); err != nil {
		return err
	}
	if err := ValidateClassMetadata(m.Name, m.Symbol, m.Description, m.Uri, m.UriHash, params); err != nil {
		return err
	}
	if len(ClassIDFor(m.Creator, m.Subdenom)) > MaxClassIDLength {
		return ErrInvalidClassID.Wrap("resulting collection id is too long")
	}
	if len(m.AppId) > 128 {
		return ErrInvalidClassID.Wrap("app id is too long")
	}
	return nil
}

func (m *MsgMintNFT) ValidateBasic() error {
	if m.Authority.Empty() || m.Recipient.Empty() {
		return ErrUnauthorized.Wrap("authority and recipient are required")
	}
	if m.ClassId == "" {
		return ErrInvalidClassID.Wrap("collection id is required")
	}
	if err := ValidateNFTID(m.NftId, DefaultParams()); err != nil {
		return err
	}
	if len(m.Uri) > int(DefaultParams().MaxUriLength) {
		return ErrInvalidMetadata.Wrap("uri is too long")
	}
	return nil
}

func (m *MsgBurnNFT) ValidateBasic() error {
	if m.Authority.Empty() {
		return ErrUnauthorized.Wrap("authority is required")
	}
	if m.ClassId == "" || m.NftId == "" {
		return ErrInvalidNFTID.Wrap("collection id and nft id are required")
	}
	return nil
}

func (m *MsgTransferNFT) ValidateBasic() error {
	if m.Authority.Empty() || m.Recipient.Empty() {
		return ErrUnauthorized.Wrap("authority and recipient are required")
	}
	if m.ClassId == "" || m.NftId == "" {
		return ErrInvalidNFTID.Wrap("collection id and nft id are required")
	}
	return nil
}
