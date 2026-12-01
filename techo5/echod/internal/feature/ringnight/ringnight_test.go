package ringnight

import (
	"math"
	"testing"
)

func TestDimForLux(t *testing.T) {
	cases := []struct {
		lux  float64
		want float64
	}{
		{0, dimFloor},
		{darkLux, dimFloor},
		{brightLux, 1},
		{1000, 1},
	}
	for _, c := range cases {
		if got := dimForLux(c.lux); math.Abs(got-c.want) > 0.001 {
			t.Errorf("dimForLux(%g) = %g, want %g", c.lux, got, c.want)
		}
	}
	mid := dimForLux(math.Sqrt(darkLux * brightLux))
	if mid <= dimFloor || mid >= 1 {
		t.Errorf("dimForLux at the middle = %g, want between %g and 1", mid, dimFloor)
	}
}
