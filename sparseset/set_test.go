package sparseset

import "testing"

func TestSetInsertLookupOverwriteAndRemove(t *testing.T) {
	set := New[string](1)
	first := NewEntity(300, 1)
	second := NewEntity(2, 1)

	set.Insert(first, "first")
	set.Insert(second, "second")
	if got := set.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}

	set.Insert(first, "updated")
	if got := *set.Get(first); got != "updated" {
		t.Fatalf("Get(first) = %q, want updated", got)
	}
	if got := len(set.Entities()); got != 2 {
		t.Fatalf("entity count after overwrite = %d, want 2", got)
	}

	stale := NewEntity(first.Index(), first.Generation()+1)
	if set.Has(stale) || set.Get(stale) != nil {
		t.Fatal("set should not match an entity with a different generation")
	}
	set.Remove(stale)
	if !set.Has(first) {
		t.Fatal("removing a stale handle should not remove the live component")
	}

	set.Remove(first)
	if set.Has(first) || set.Len() != 1 {
		t.Fatal("removing first should leave only second")
	}
	if got := *set.Get(second); got != "second" {
		t.Fatalf("Get(second) after swap removal = %q, want second", got)
	}
}

func TestSetClearRemovesComponentsAndAllowsReuse(t *testing.T) {
	set := New[*int](2)
	first, second := NewEntity(1, 1), NewEntity(2, 1)
	value := 42
	set.Insert(first, &value)
	set.Insert(second, &value)
	values := set.Values()

	set.Clear()
	if got := set.Len(); got != 0 {
		t.Fatalf("Len() after Clear() = %d, want 0", got)
	}
	if set.Has(first) || set.Has(second) {
		t.Fatal("Clear() should remove all entity mappings")
	}
	if values[0] != nil || values[1] != nil {
		t.Fatal("Clear() should zero stored component values")
	}

	set.Insert(first, &value)
	if got := set.Len(); got != 1 || !set.Has(first) {
		t.Fatalf("set should be reusable after Clear(); Len() = %d", got)
	}
}

func TestSetRemoveMissingEntityIsSafe(t *testing.T) {
	set := New[int](0)
	set.Remove(NewEntity(10, 1))
	if set.Len() != 0 {
		t.Fatalf("Len() after removing missing entity = %d, want 0", set.Len())
	}
}
