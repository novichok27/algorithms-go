package arrays

import (
	"testing"
)

func checkConsistent(t *testing.T, rs *RandomizedSet) {
	t.Helper()
	if len(rs.vals) != len(rs.idx) {
		t.Fatalf("len(vals) = %d, len(idx) = %d", len(rs.vals), len(rs.idx))
	}
	for i, v := range rs.vals {
		if rs.idx[v] != i {
			t.Fatalf("idx[%d] = %d, but vals[%d] = %d", v, rs.idx[v], i, v)
		}
	}
}

func TestRandomizedSet(t *testing.T) {
	rs := Constructor()

	if !rs.Insert(1) {
		t.Errorf("Insert(1) = false, want true")
	}

	if rs.Insert(1) {
		t.Errorf("Insert(1) again = true, want false (duplicate)")
	}

	checkConsistent(t, &rs)

	if !rs.Remove(1) {
		t.Errorf("remove 1 got False want True")
	}
	if rs.Remove(2) {
		t.Errorf("Remove(2) = true, want false (not in set)")
	}
	rs.Insert(1)
	rs.Insert(2)
	rs.Insert(3)
	rs.Remove(1)
	checkConsistent(t, &rs)
}
