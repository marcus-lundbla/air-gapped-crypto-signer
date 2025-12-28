package airgapped

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Engine performs deterministic offline review and signing. It holds no
// network capability and never persists key material.
type Engine struct {
	assetKey []byte
}

func NewEngine(key []byte) (*Engine, error) {
	if len(key) < 16 {
		return nil, fmt.Errorf("signing key must be at least 16 bytes")
	}
	copied := make([]byte, len(key))
	copy(copied, key)
	return &Engine{assetKey: copied}, nil
}

