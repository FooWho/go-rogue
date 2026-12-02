package engine

import "testing"

func TestPointAndVectorArithmetic(t *testing.T) {
	point := Point{X: 4, Y: -2}
	direction := Vector{X: -3, Y: 5}

	if got, want := point.Add(direction), (Point{X: 1, Y: 3}); got != want {
		t.Errorf("Add() = %#v, want %#v", got, want)
	}
	if got, want := point.Sub(Point{X: 1, Y: 3}), (Vector{X: 3, Y: -5}); got != want {
		t.Errorf("Sub() = %#v, want %#v", got, want)
	}
	if got, want := direction.Mul(-2), (Vector{X: 6, Y: -10}); got != want {
		t.Errorf("Mul() = %#v, want %#v", got, want)
	}
}
