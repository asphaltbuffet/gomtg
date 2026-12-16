package analysis

import "math"

// Draw describes seeing cards from the top of a shuffled Library, where some of
// its cards are copies the player wants. It expects 0 <= Copies <= Size and
// 0 <= Seen <= Size.
type Draw struct {
	Size   int // cards in the Library
	Copies int // cards in the Library that count as a hit
	Seen   int // cards drawn
}

// Exactly returns the chance that exactly n of the cards seen are hits.
func (d Draw) Exactly(n int) float64 {
	if n < d.fewest() || n > d.most() {
		return 0
	}

	// Hypergeometric distribution, in logs so that large libraries do not overflow.
	return math.Exp(logChoose(d.Copies, n) +
		logChoose(d.Size-d.Copies, d.Seen-n) -
		logChoose(d.Size, d.Seen))
}

// AtLeast returns the chance that n or more of the cards seen are hits.
func (d Draw) AtLeast(n int) float64 {
	if n <= d.fewest() {
		return 1
	}

	var sum float64
	for k := n; k <= d.most(); k++ {
		sum += d.Exactly(k)
	}

	return min(sum, 1) // rounding can push the sum just past 1
}

// fewest is the smallest possible number of hits: drawing more cards than there
// are misses forces some.
func (d Draw) fewest() int { return max(0, d.Seen-(d.Size-d.Copies)) }

// most is the largest possible number of hits.
func (d Draw) most() int { return min(d.Copies, d.Seen) }

// logChoose returns the natural log of the number of ways to pick k of n items.
func logChoose(n, k int) float64 {
	return logFactorial(n) - logFactorial(k) - logFactorial(n-k)
}

func logFactorial(n int) float64 {
	lg, _ := math.Lgamma(float64(n) + 1)
	return lg
}
