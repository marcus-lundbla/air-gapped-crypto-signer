package airgapped

import "fmt"

type Input struct {
	Outpoint string `json:"outpoint"`
	Amount   uint64 `json:"amount"`
	Address  string `json:"address"`
}

