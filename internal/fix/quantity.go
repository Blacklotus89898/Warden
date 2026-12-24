package fix

import (
	"fmt"
	"math/big"
	"strings"
)

const mib = 1 << 20

var units = []struct {
	suffix string
	bytes  int64
}{
	{"Ki", 1 << 10}, {"Mi", 1 << 20}, {"Gi", 1 << 30},
	{"k", 1000}, {"K", 1000}, {"M", 1000 * 1000}, {"G", 1000 * 1000 * 1000},
}

// ParseMi reads a Kubernetes memory quantity and returns it in MiB, rounded
// up. Only plain and decimal numbers with the units Warden expects in
// manifests; anything else is an error, never a guess.
func ParseMi(q string) (int64, error) {
	num, mult := q, int64(1)
	for _, u := range units {
		if strings.HasSuffix(q, u.suffix) {
			num, mult = strings.TrimSuffix(q, u.suffix), u.bytes
			break
		}
	}
	if num == "" || strings.ContainsAny(num, "eE+-") {
		return 0, fmt.Errorf("memory quantity %q not understood", q)
	}
	r, ok := new(big.Rat).SetString(num)
	if !ok || r.Sign() <= 0 {
		return 0, fmt.Errorf("memory quantity %q not understood", q)
	}
	r.Mul(r, new(big.Rat).SetInt64(mult))
	r.Quo(r, new(big.Rat).SetInt64(mib))
	n := new(big.Int).Quo(r.Num(), r.Denom())
	if new(big.Rat).SetInt(n).Cmp(r) < 0 {
		n.Add(n, big.NewInt(1))
	}
	if !n.IsInt64() {
		return 0, fmt.Errorf("memory quantity %q too large", q)
	}
	return n.Int64(), nil
}

// FormatMi writes MiB the way manifests usually do.
func FormatMi(mi int64) string {
	if mi%1024 == 0 {
		return fmt.Sprintf("%dGi", mi/1024)
	}
	return fmt.Sprintf("%dMi", mi)
}

// Raised is the raise-memory rule: 1.5x, rounded up to 64Mi, capped at the
// ceiling. False when the limit is already at or above the ceiling.
func Raised(cur, ceiling int64) (int64, bool) {
	if cur >= ceiling {
		return 0, false
	}
	n := (cur*3 + 1) / 2
	n = (n + 63) / 64 * 64
	if n > ceiling {
		n = ceiling
	}
	return n, true
}
