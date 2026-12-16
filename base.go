package dice

import (
	crypto "crypto/rand"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"regexp"
	"strings"
)

// MaxRolls is the maximum number of rolls allowed for a request.
var MaxRolls uint64 = math.MaxUint64

// MaxDepth is the maximum number of replacement iterations allowed for a parse.
var MaxDepth int = 3

// NewRand returns a new ChaCha8 generator seeded from the system CSPRNG.
func NewRand() (*rand.Rand, error) {
	var seed [32]byte
	if _, err := crypto.Read(seed[:]); err != nil {
		return nil, err
	}
	return rand.New(rand.NewChaCha8(seed)), nil
}

// CryptoInt64 is a convenience function that returns a cryptographically random
// int64 using the system's CSPRNG. If there is a problem generating enough
// entropy it will return a non-nil error.
//
// This function was designed to seed random number generators with uniform
// random values.
func CryptoInt64() (int64, error) {
	i, err := crypto.Int(crypto.Reader, big.NewInt(math.MaxInt64))
	if err != nil {
		return i.Int64(), err
	}
	return i.Int64(), nil
}

// CryptoIntn is a convenience wrapper for emulating rand.IntN using
// crypto/rand. Panics if max <= 0, and any other errors encountered when
// generating the integer are passed through by err.
func CryptoIntn(max int) (n int, err error) {
	bigInt, err := crypto.Int(crypto.Reader, big.NewInt(int64(max)))
	n = int(bigInt.Int64())
	return
}

// quote returns the input string wrapped within quotation marks.
func quote(s string) string {
	var b strings.Builder
	write := b.WriteString
	write("\"")
	write(s)
	write("\"")
	return b.String()
}

// expression creates a math expression from an arbitrary set of interfaces,
// simplifying the result using the commutative property of addition.
func expression(i ...interface{}) string {
	raw := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(i...)), "+"), "[]")
	return strings.Replace(raw, "+-", "-", -1)
}

// FindNamedCaptureGroups finds string submatches within an input string based
// on a compiled Regexp and returns a map of the named capture groups with their
// captured submatches.
func FindNamedCaptureGroups(exp *regexp.Regexp, in string) map[string]string {
	submatches := exp.FindStringSubmatch(in)

	captures := make(map[string]string)
	for i, name := range exp.SubexpNames() {
		if i != 0 && name != "" {
			captures[name] = submatches[i]
		}
	}
	return captures
}

// Ptr returns a pointer to the passed value.
func Ptr[T any](v T) *T {
	return &v
}
