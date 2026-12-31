// Interface pratiği: farklı şekiller tek bir Shape arayüzünü uygular.
package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

type Rectangle struct{ W, H float64 }
type Circle struct{ R float64 }
type Triangle struct{ A, B, C float64 }

func (r Rectangle) Area() float64      { return r.W * r.H }
func (r Rectangle) Perimeter() float64 { return 2 * (r.W + r.H) }
func (Rectangle) Name() string         { return "dikdörtgen" }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }
func (Circle) Name() string         { return "daire" }

// Area Heron formülüyle hesaplanır.
func (t Triangle) Area() float64 {
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }
func (Triangle) Name() string         { return "üçgen" }

// TotalArea, somut tipi bilmeden herhangi bir Shape listesiyle çalışır.
func TotalArea(shapes ...Shape) float64 {
	var sum float64
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func main() {
	shapes := []Shape{Rectangle{3, 4}, Circle{1}, Triangle{3, 4, 5}}
	for _, s := range shapes {
		fmt.Printf("%-11s alan=%7.2f çevre=%7.2f\n", s.Name(), s.Area(), s.Perimeter())
	}
	fmt.Printf("toplam alan: %.2f\n", TotalArea(shapes...))
}
