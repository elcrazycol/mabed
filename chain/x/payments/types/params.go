package types

func DefaultParams() Params {
	return Params{MaxMemoBytes: DefaultMaxMemoBytes}
}

func (p Params) Validate() error {
	if p.MaxMemoBytes == 0 {
		return ErrMemoTooLong.Wrap("max_memo_bytes must be positive")
	}
	return nil
}
