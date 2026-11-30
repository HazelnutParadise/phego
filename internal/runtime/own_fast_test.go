package runtime

import "testing"

// TestOwnedAgreesWithPendingValues checks the constant-time ownership test
// against the full one: owned may be true only where pendingValues accepts
// the value and finds nothing to claim (REQ-026).
func TestOwnedAgreesWithPendingValues(t *testing.T) {
	h, err := newHeap(64)
	if err != nil {
		t.Fatal(err)
	}
	other, err := newHeap(64)
	if err != nil {
		t.Fatal(err)
	}
	mine := h.newArrayValue()
	theirs := other.newArrayValue()
	unclaimed := value{kind: valueArray, array: &phpArray{refcount: 1}}
	ownRef := value{kind: valueReference, ref: &reference{owner: h, refcount: 1}}
	foreignRef := value{kind: valueReference, ref: &reference{owner: other, refcount: 1}}
	freshRef := value{kind: valueReference, ref: &reference{refcount: 1}}
	class := &class{name: "C"}
	obj, err := h.newObject(class)
	if err != nil {
		t.Fatal(err)
	}
	foreignObj, err := other.newObject(class)
	if err != nil {
		t.Fatal(err)
	}
	freed := value{kind: valueObject, object: &object{owner: h, freed: true}}
	stale := value{kind: valueObject, object: &object{owner: h, handle: 1 << 40}}
	for _, c := range []struct {
		name string
		v    value
		want bool
	}{
		{"undefined", value{}, true},
		{"null", nullValue(), true},
		{"int", value{kind: valueInt, integer: 3}, true},
		{"string", stringValue("s"), true},
		{"own array", mine, true},
		{"foreign array", theirs, false},
		{"unclaimed array", unclaimed, false},
		{"nil array", value{kind: valueArray}, false},
		{"own reference", ownRef, true},
		{"foreign reference", foreignRef, false},
		{"unclaimed reference", freshRef, false},
		{"nil reference", value{kind: valueReference}, false},
		{"own object", obj, true},
		{"foreign object", foreignObj, false},
		{"freed object", freed, false},
		{"stale handle", stale, false},
		{"nil object", value{kind: valueObject}, false},
		{"nil resource", value{kind: valueResource}, false},
	} {
		got := h.owned(&c.v)
		if got != c.want {
			t.Errorf("%s: owned = %v, want %v", c.name, got, c.want)
		}
		pending, err := h.pendingValues(c.v)
		if got && (err != nil || len(pending) != 0) {
			t.Errorf("%s: owned, but pendingValues returned %d pending, err %v", c.name, len(pending), err)
		}
	}
}
