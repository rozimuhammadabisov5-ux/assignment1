
package shapes

import (
	"math"
	"testing"
)

func checkValue(t *testing.T, name string, got, want float64) {
	t.Helper()

	if math.Abs(got-want) > 0.01 {
		t.Errorf("%s: expected %.2f, got %.2f", name, want, got)
	}
}

func TestRectangle(t *testing.T) {
	r := Rectangle{Width: 4, Height: 3}

	checkValue(t, "Area", r.Area(), 12)
	checkValue(t, "Perimeter", r.Perimeter(), 14)
}

func TestCircle(t *testing.T) {
	c := Circle{Radius: 1}

	checkValue(t, "Area", c.Area(), math.Pi)
	checkValue(t, "Perimeter", c.Perimeter(), 2*math.Pi)
}

func TestSquare(t *testing.T) {
	s := Square{Side: 2}

	checkValue(t, "Area", s.Area(), 4)
	checkValue(t, "Perimeter", s.Perimeter(), 8)
}

func TestTriangle(t *testing.T) {
	tr := Triangle{SideA: 3, SideB: 4, SideC: 5}

	checkValue(t, "Area", tr.Area(), 6)
	checkValue(t, "Perimeter", tr.Perimeter(), 12)
}

func TestShapeInterface(t *testing.T) {
	var shapes []Shape = []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	if len(shapes) != 4 {
		t.Errorf("Expected 4 shapes, got %d", len(shapes))
	}
}
