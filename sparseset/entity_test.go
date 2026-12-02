package sparseset

import "testing"

func TestEntityPartsAndValidity(t *testing.T) {
	e := NewEntity(42, 7)
	if got := e.Index(); got != 42 {
		t.Errorf("Index() = %d, want 42", got)
	}
	if got := e.Generation(); got != 7 {
		t.Errorf("Generation() = %d, want 7", got)
	}
	if !e.IsValid() {
		t.Fatal("entity with a non-zero generation should be valid")
	}
	if NullEntity.IsValid() {
		t.Fatal("NullEntity should be invalid")
	}
}

func TestEntityPoolReusesFreedIndexWithNewGeneration(t *testing.T) {
	pool := NewEntityPool(1)
	first := pool.Spawn()

	pool.Free(first)
	pool.Free(first)
	if pool.IsAlive(first) {
		t.Fatal("freed entity should not be alive")
	}

	reused := pool.Spawn()
	if reused.Index() != first.Index() {
		t.Fatalf("reused index = %d, want %d", reused.Index(), first.Index())
	}
	if reused.Generation() == first.Generation() {
		t.Fatalf("reused generation = %d, want it to differ from %d", reused.Generation(), first.Generation())
	}
	if pool.IsAlive(first) {
		t.Fatal("stale handle should not be alive after index reuse")
	}
	if !pool.IsAlive(reused) {
		t.Fatal("new handle should be alive")
	}
}
