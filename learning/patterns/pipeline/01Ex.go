package pipeline

import "fmt"

// ---------------------------------------------------------------------
// Deduplicating Stream Stage
// Build dedup(in <-chan string) <-chan string
// that drops consecutive duplicate strings while preserving order,
// closes its output when in closes, and avoids leaking if in is empty.
// ---------------------------------------------------------------------

// function to produce values
func gen(vals ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, v := range vals {
			out <- v
		}
	}()
	return out
}

func dedup(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		var prev string
		hasPrev := false
		for v := range in {
			if hasPrev && v == prev {
				continue
			}
			prev = v
			hasPrev = true
			out <- v
		}
	}()

	return out
}

func RunEx01() {
	c := gen("", "a", "b", "", "", "a", "a", "a", "c")
	out := dedup(c)

	for v := range out {
		fmt.Println(v)
	}

}
