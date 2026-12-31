package main

import (
	"math"
	"testing"
)

func TestArea(t *testing.T) {
	tests := []struct {
		name  string
		shape Shape
		area  float64
		perim float64
	}{
		{"kare", Rectangle{2, 2}, 4, 8},
		{"dikdörtgen", Rectangle{3, 4}, 12, 14},
		{"birim daire", Circle{1}, math.Pi, 2 * math.Pi},
		{"3-4-5 üçgen", Triangle{3, 4, 5}, 6, 12},
		{"sıfır daire", Circle{0}, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.Area(); math.Abs(got-tc.area) > 1e-9 {
				t.Errorf("Area = %v, beklenen %v", got, tc.area)
			}
			if got := tc.shape.Perimeter(); math.Abs(got-tc.perim) > 1e-9 {
				t.Errorf("Perimeter = %v, beklenen %v", got, tc.perim)
			}
		})
	}
}

func TestTotalArea(t *testing.T) {
	if got := TotalArea(Rectangle{1, 1}, Triangle{3, 4, 5}); got != 7 {
		t.Fatalf("TotalArea = %v, beklenen 7", got)
	}
	if got := TotalArea(); got != 0 {
		t.Fatalf("boş liste için 0 bekleniyordu")
	}
}
