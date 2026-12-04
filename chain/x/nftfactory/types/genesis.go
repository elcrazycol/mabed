package types

// DefaultGenesis returns the default genesis state for the NFT factory.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Classes: []ClassInfo{},
		Nfts:    []NFTRecord{},
		Params:  DefaultParams(),
	}
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	known := make(map[string]struct{}, len(gs.Classes))
	for _, class := range gs.Classes {
		if _, _, err := ParseClassID(class.ClassId); err != nil {
			return err
		}
		if class.Creator.Empty() || class.Admin.Empty() {
			return ErrUnauthorized.Wrapf("collection %s has no creator or admin", class.ClassId)
		}
		if err := ValidateClassMetadata(class.Name, class.Symbol, class.Description, class.Uri, class.UriHash, gs.Params); err != nil {
			return err
		}
		if _, dup := known[class.ClassId]; dup {
			return ErrClassExists.Wrap(class.ClassId)
		}
		known[class.ClassId] = struct{}{}
	}

	seen := make(map[string]struct{}, len(gs.Nfts))
	for _, token := range gs.Nfts {
		if _, ok := known[token.ClassId]; !ok {
			return ErrClassNotFound.Wrapf("nft genesis references unregistered collection %s", token.ClassId)
		}
		if err := ValidateNFTID(token.NftId, gs.Params); err != nil {
			return err
		}
		if token.Owner.Empty() {
			return ErrUnauthorized.Wrap("nft genesis record has an empty owner")
		}
		key := token.ClassId + "/" + token.NftId
		if _, dup := seen[key]; dup {
			return ErrNFTExists.Wrap(key)
		}
		seen[key] = struct{}{}
	}
	return nil
}
