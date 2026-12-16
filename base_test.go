package dice

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// Set of basic range sizes.
var benchmarks = []struct {
	size int
}{
	{6},
	{20},
	{100},
}

func BenchmarkRand_IntN(b *testing.B) {
	rng := rand.New(rand.NewPCG(1, 2))
	b.ReportAllocs()
	for _, bmark := range benchmarks {
		b.Run(fmt.Sprintf("%d", bmark.size), func(b *testing.B) {
			for n := 0; n < b.N; n++ {
				rng.IntN(bmark.size)
			}
		})
	}
}

func BenchmarkCryptoIntn(b *testing.B) {
	b.ReportAllocs()
	for _, bmark := range benchmarks {
		b.Run(fmt.Sprintf("%d", bmark.size), func(b *testing.B) {
			for n := 0; n < b.N; n++ {
				CryptoIntn(bmark.size)
			}
		})
	}
}

func BenchmarkCryptoInt64(b *testing.B) {
	b.ReportAllocs()
	for n := 0; n < b.N; n++ {
		CryptoInt64()
	}
}
