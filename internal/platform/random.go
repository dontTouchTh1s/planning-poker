package platform

import (
	"crypto/rand"
	"log"
	"math/big"

	"planningpoker/internal/domain"
)

// RandomString returns n characters drawn from the shared identifier alphabet.
func RandomString(n int) string {
	b := make([]byte, n)
	max := big.NewInt(int64(len(domain.IDAlphabet)))
	for i := range b {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			log.Fatal("secure random source unavailable: ", err)
		}
		b[i] = domain.IDAlphabet[idx.Int64()]
	}
	return string(b)
}
