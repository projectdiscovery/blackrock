package blackrock

import (
	"math"
	"testing"
	"time"
)

// newWithTimeout calls New and fails the test instead of hanging forever.
func newWithTimeout(t *testing.T, rangez, seed int64) *BlackRock {
	t.Helper()
	done := make(chan *BlackRock, 1)
	go func() { done <- New(rangez, seed) }()
	select {
	case br := <-done:
		return br
	case <-time.After(5 * time.Second):
		t.Fatalf("New(%d, %d) did not return within 5s", rangez, seed)
		return nil
	}
}

// New must return for ranges close to math.MaxInt64, where A*B overflows int64.
func TestNewLargeRangeReturns(t *testing.T) {
	for _, rangez := range []int64{
		math.MaxInt64,
		math.MaxInt64 - 1,
		math.MaxInt64 - 2891526309, // smallest range that used to hang
		math.MaxInt64 - 2891526310, // largest range that already returned
		1 << 62,
	} {
		br := newWithTimeout(t, rangez, 1)
		if br.A <= 0 || br.B <= 0 {
			t.Fatalf("New(%d) = A %d, B %d, want both positive", rangez, br.A, br.B)
		}
		// A*B must exceed the range, and B must be the smallest such value.
		// Checked by division so the comparison itself cannot overflow.
		if br.B <= rangez/br.A {
			t.Errorf("New(%d): A*B = %d*%d does not exceed the range", rangez, br.A, br.B)
		}
		if br.B-1 > rangez/br.A {
			t.Errorf("New(%d): B = %d is larger than needed", rangez, br.B)
		}
		for _, m := range []int64{0, 1, rangez / 2, rangez - 1} {
			if c := br.Shuffle(m); c < 0 || c >= rangez {
				t.Errorf("Shuffle(%d) = %d, out of range [0, %d)", m, c, rangez)
			}
		}
	}
}
