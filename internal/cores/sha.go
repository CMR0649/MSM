package cores

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

type sha256Hash struct{ hash.Hash }

func newSHA256() *sha256Hash      { return &sha256Hash{sha256.New()} }
func (h *sha256Hash) Sum() string { return hex.EncodeToString(h.Hash.Sum(nil)) }
