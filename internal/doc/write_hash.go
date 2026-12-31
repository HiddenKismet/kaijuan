package doc

import "crypto/sha256"

func hashRaw(raw []byte) [32]byte {
	return sha256.Sum256(raw)
}
