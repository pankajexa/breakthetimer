// Package seeds holds the exercises for Learn 05.
//
//	go test ./learn/05-randomness/...
package seeds

// Exercise 1: SameSeed creates two separate math/rand generators, both with
// rand.New(rand.NewSource(seed)), and reads n bytes from each with Read.
func SameSeed(seed int64, n int) (a, b []byte) {
	// TODO
	return nil, nil
}

// Exercise 2: out holds the first len(out) bytes read from
// rand.New(rand.NewSource(seed)) for some seed between from and to
// (inclusive). Find that seed. Return false if it isn't in the range.
func FindSeed(out []byte, from, to int64) (int64, bool) {
	// TODO
	return 0, false
}
