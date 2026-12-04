package runtime

import (
	"math/rand"
	"strconv"
	"testing"
)

// TestVMJoinKeepsHandedOutStrings drives join with a random mix of
// extending recent results, extending older ones, joining unrelated
// strings and joining a string with itself, and checks after every step
// that each string join ever returned still has the bytes it had: the
// in-place append (joinSlots) must never write over a string handed out
// (W-17 stage 9B; REQ-001).
func TestVMJoinKeepsHandedOutStrings(t *testing.T) {
	h, err := newHeap(64)
	if err != nil {
		t.Fatal(err)
	}
	s := &vmState{h: h}
	type kept struct{ got, want string }
	var all []kept
	rng := rand.New(rand.NewSource(1))
	live := []string{"a", "bc"}
	for step := 0; step < 4000; step++ {
		var a, b string
		switch r := rng.Intn(10); {
		case r < 5: // extend one of the last results
			a = live[len(live)-1-rng.Intn(min(len(live), 6))]
			b = strconv.Itoa(step)
		case r < 7: // extend an old one
			a = live[rng.Intn(len(live))]
			b = "x"
		case r < 8: // join a string with itself
			a = live[len(live)-1]
			b = a
		default: // unrelated
			a, b = "k", strconv.Itoa(step)
		}
		want := a + b
		got := s.join(a, b)
		if got.kind != valueString || got.text != want {
			t.Fatalf("step %d: join(%q, %q) = %q", step, a, b, got.text)
		}
		all = append(all, kept{got.text, want})
		live = append(live, got.text)
		if len(want) > 1<<14 {
			live = live[:2]
		}
		for i, k := range all {
			if k.got != k.want {
				t.Fatalf("step %d: the string of step %d changed to %q", step, i, k.got)
			}
		}
	}
}
