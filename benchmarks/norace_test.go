//go:build !race

package benchmarks_test

// raceEnabled reports whether the race detector is active, which adds a
// small constant number of allocations to every render.
const raceEnabled = false
