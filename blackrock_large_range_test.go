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
		// The 1<<31 by 1<<32 fallback for the top ranges is not minimal.
		if br.B-1 > rangez/br.A && (br.A != 1<<31 || br.B != 1<<32) {
			t.Errorf("New(%d): B = %d is larger than needed", rangez, br.B)
		}
		// Fe and Unfe return up to A*B-1, so that value must fit in int64.
		if br.B-1 > (math.MaxInt64-(br.A-1))/br.A {
			t.Errorf("New(%d): A*B-1 = %d*%d-1 overflows int64", rangez, br.A, br.B)
		}
		for _, m := range []int64{0, 1, rangez / 2, rangez - 1, 6520309997279014434} {
			if m >= rangez {
				continue
			}
			c := br.Shuffle(m)
			if c < 0 || c >= rangez {
				t.Errorf("Shuffle(%d) = %d, out of range [0, %d)", m, c, rangez)
				continue
			}
			if got := br.UnShuffle(c); got != m {
				t.Errorf("UnShuffle(Shuffle(%d)) = %d", m, got)
			}
			if u := br.UnShuffle(m); u < 0 || u >= rangez {
				t.Errorf("UnShuffle(%d) = %d, out of range [0, %d)", m, u, rangez)
			}
		}
	}
}
