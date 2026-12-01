package wifimotion

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	r, ok := Parse("RCPI RX0 = 150\nAGE = 788\nFRAMES = 41\nKIND = 1\n")
	if !ok || r.RCPI != 150 || r.Frames != 41 || r.Kind != 1 {
		t.Fatalf("Parse = %+v, %v", r, ok)
	}
	if _, ok := Parse("ERROR = no frame yet\n"); ok {
		t.Error("no frame parsed as a reading")
	}
	if _, ok := Parse("RCPI RX0 = 0\nFRAMES = 1\n"); ok {
		t.Error("RCPI 0 parsed as a reading")
	}
}

// The first five readings of a kind set its level; after that a reading is its distance from it.
func TestKindNorm(t *testing.T) {
	var k KindNorm
	for i := 0; i < 5; i++ {
		if _, ok := k.Norm(100, 1, int64(i*100)); ok {
			t.Fatalf("reading %d used before its kind's level was set", i)
		}
	}
	v, ok := k.Norm(104, 1, 600)
	if !ok {
		t.Fatal("the sixth reading was not used")
	}
	if v < 3 || v > 5 {
		t.Errorf("distance = %v, want about 4", v)
	}
}

// A still room's scatter is under the threshold; a walk is over it after ten of the last twenty,
// and it holds after the walk.
func TestDetector(t *testing.T) {
	var d Detector
	now := int64(1000)
	for i := 0; i < Window; i++ {
		if d.Feed(0, now, 5, Hold) {
			t.Fatal("a perfectly still room reported motion")
		}
		now += 100
	}
	moved := false
	for i := 0; i < Window; i++ {
		v := 2.0
		if i%2 == 0 {
			v = -2
		}
		if d.Feed(v, now, 5, Hold) {
			if i < Window/2-1 {
				t.Fatalf("motion after %d of a %d window", i+1, Window)
			}
			moved = true
			break
		}
		now += 100
	}
	if !moved {
		t.Fatal("a walk over the threshold was not reported")
	}
	// The hold is measured from the last motion; outside it the detector is off even with a still room.
	hold := int64(Hold / time.Millisecond)
	d.Reset()
	d.n = Window
	d.last = now - hold + 100
	if !d.Feed(0, now, 5, Hold) {
		t.Error("motion inside the hold was off")
	}
	d.Reset()
	d.n = Window
	d.last = now - hold - 1
	if d.Feed(0, now, 5, Hold) {
		t.Error("motion outside the hold was on")
	}
}
