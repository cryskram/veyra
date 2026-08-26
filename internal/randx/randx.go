// Package randx provides the deterministic generation foundation.
//
// All procedural randomness in Veyra is driven through an explicit seed.
// randx exposes a single derivation primitive (Derive) and a seedable
// random source (New). Per-subsystem named streams are NOT defined here yet;
// their keys are pinned in docs/adr/ADR-004 and the streams themselves land
// with their first consumer (Phase 1). This package only gives the tested
// foundation hook.
package randx

import (
	"hash/fnv"
	mathrand "math/rand/v2"
)

// Derive returns a stable sub-seed for a named subsystem derived from a base
// seed. Same (base, name) always produces the same value, across runs and
// platforms, so changing one subsystem's chain never reorders another's.
func Derive(base int64, name string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(name))
	n := uint64(base) ^ h.Sum64()

	// splitmix64 finalizer for good avalanche from a single input.
	n += 0x9e3779b97f4a7c15
	n = (n ^ (n >> 30)) * 0xbf58476d1ce4e5b9
	n = (n ^ (n >> 27)) * 0x94d049bb133111eb
	return int64(n ^ (n >> 31))
}

// New returns a deterministic pseudo-random source seeded by seed. Two New
// values from the same seed produce identical sequences.
func New(seed int64) *mathrand.Rand {
	// Use the two halves of a splitmix64 of the seed so both PCG words vary.
	s := uint64(seed)
	s = (s ^ (s >> 30)) * 0xbf58476d1ce4e5b9
	s = (s ^ (s >> 27)) * 0x94d049bb133111eb
	return mathrand.New(mathrand.NewPCG(s, uint64(seed)))
}
