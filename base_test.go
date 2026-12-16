package dice

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// Ensure csprngSource satisfies the rand.Source interface.
var _ = (rand.Source)(&csprngSource{})

// Set of basic range sizes.
var benchmarks = []struct {
	size int
}{
	{6},
	{20},
	{100},
}

func BenchmarkSource_Intn(b *testing.B) {
	b.ReportAllocs()
	for _, bmark := range benchmarks {
		b.Run(fmt.Sprintf("%d", bmark.size), func(b *testing.B) {
			for n := 0; n < b.N; n++ {
				Source.IntN(bmark.size)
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
