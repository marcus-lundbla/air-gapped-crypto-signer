package airgapped

import "fmt"

// Input describes a previous output that funds a new transaction.
// The Outpoint is the transaction identifier and output index, and Amount
// is expressed in atomic units of the asset.
type Input struct {
	Outpoint string `json:"outpoint"`
	Amount   uint64 `json:"amount"`
	Address  string `json:"address"`
}

type Output struct {
	Address string `json:"address"`
	Amount  uint64 `json:"amount"`
}

