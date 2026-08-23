package flow

import "fmt"

// entropyLedger records (s2-s1)/R against the total-pressure ratio so
// later cross-rule checks can reuse the first evaluation.
var entropyLedger map[string]float64

func entropyKey(p02p01 float64) string {
	return fmt.Sprintf("p02p01=%.9f", p02p01)
}

// tagEntropy stores the entropy rise and returns it.
func tagEntropy(p02p01, ds float64) float64 {
	key := entropyKey(p02p01)
	entropyLedger[key] = ds
	return ds
}
