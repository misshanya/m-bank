package errorz

import "errors"

var (
	NotEnoughBalance    = errors.New("not enough balance")
	TransactionNotFound = errors.New("transaction not found")
)
