package cores

import (
	"crypto/sha1"
	"encoding/hex"
	"hash"
)

type sha1Hash struct{ hash.Hash }

func newSHA1() *sha1Hash        { return &sha1Hash{sha1.New()} }
func (h *sha1Hash) Sum() string { return hex.EncodeToString(h.Hash.Sum(nil)) }
