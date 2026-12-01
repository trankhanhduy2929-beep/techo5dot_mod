// Package wifimotion turns the receive level of the frames from the access point into a motion
// sensor: somebody walking through the path between the Echo and the AP shadows and reflects it, and
// the level over the last two seconds scatters. It is a port of hassmic's detector, which was
// measured on the same hardware (docs: the kernel module writes /proc/hassmic_rcpi).
package wifimotion

import (
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	// Window is how many readings the scatter is taken over: 20 at the module's ten a second, two
	// seconds.
	Window = 20

	// Hold is how long motion stays on after the last movement, as a PIR's.
	Hold = 30 * time.Second

	// Kinds is how many frame kinds are tracked: the module's KIND (unicast or broadcast on the Dot 2)
	// because an AP sends each at its own power.
	Kinds = 16

	// kindDrift is the time constant a kind's level follows: slow, because it is the AP's power and
	// the room's walls, not a person.
	kindDrift = 30 * time.Second

	// thresholdAt5 is the scatter counted as motion at sensitivity 5; each step either way 15%.
	thresholdAt5 = 1.2

	// defaultSensitivity is the midpoint.
	defaultSensitivity = 5
)

// Reading is one /proc/hassmic_rcpi read: the level of the last frame from the access point, the
// frame counter (so a poll with no new frame is skipped), and its kind.
type Reading struct {
	RCPI   int
	Frames int64
	Kind   uint
}

// Parse reads the module's answer. ok is false for "no frame yet" or anything unexpected: a missing
// line is a module that is not up, not a reading to make up.
func Parse(s string) (r Reading, ok bool) {
	var haveRCPI, haveFrames bool
	for _, line := range strings.Split(s, "\n") {
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch key {
		case "RCPI RX0":
			v, err := strconv.Atoi(value)
			if err != nil || v <= 0 || v >= 255 {
				return Reading{}, false
			}
			r.RCPI, haveRCPI = v, true
		case "FRAMES":
			v, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return Reading{}, false
			}
			r.Frames, haveFrames = v, true
		case "KIND":
			v, err := strconv.ParseUint(value, 16, 8)
			if err != nil {
				return Reading{}, false
			}
			r.Kind = uint(v)
		}
	}
	return r, haveRCPI && haveFrames
}

// Detector is the scatter detector: one normalized reading per new frame, 10 a second while frames
// arrive.
type Detector struct {
	raw   [3]float64
	med   [Window]float64
	above [Window]bool
	n     int
	last  int64 // ms; zero until the first window says motion
}

// Reset forgets everything, for a feature switched off and on again.
func (d *Detector) Reset() { *d = Detector{} }

// Feed takes one reading's distance from its kind's level and reports whether the room is moving.
func (d *Detector) Feed(rcpi float64, nowMs int64, sensitivity int, hold time.Duration) bool {
	if sensitivity < 1 {
		sensitivity = defaultSensitivity
	}
	thr := thresholdAt5 * math.Pow(1.15, float64(defaultSensitivity-sensitivity))
	i := d.n
	d.n++
	d.raw[i%3] = rcpi
	if i < 2 {
		d.med[i%Window] = rcpi
	} else {
		d.med[i%Window] = median3(d.raw[0], d.raw[1], d.raw[2])
	}
	above := false
	if d.n >= Window {
		var sum, sq float64
		for _, v := range d.med {
			sum += v
			sq += v * v
		}
		mean := sum / Window
		variance := sq/Window - mean*mean
		above = variance > 0 && math.Sqrt(variance) > thr
	}
	d.above[i%Window] = above
	count := 0
	for _, a := range d.above {
		if a {
			count++
		}
	}
	if count >= Window/2 {
		d.last = nowMs
	}
	if d.last == 0 {
		return false
	}
	return time.Duration(nowMs-d.last)*time.Millisecond < hold
}

func median3(a, b, c float64) float64 {
	if a > b {
		a, b = b, a
	}
	if b > c {
		b, c = c, b
	}
	if a > b {
		a, b = b, a
	}
	return b
}

type kindSlot struct {
	key   uint
	n     int
	level float64
	last  int64
}

// KindNorm turns a raw RCPI into its distance from the running level of its kind. The first five
// readings of a kind only set the level; ok is false for those, because a distance from a level that
// is still being learned is noise.
type KindNorm struct {
	slots [Kinds]kindSlot
}

// Norm is the C detector's wm_kind_norm.
func (k *KindNorm) Norm(rcpi int, key uint, nowMs int64) (float64, bool) {
	var e *kindSlot
	empty, oldest := -1, -1
	for i := range k.slots {
		s := &k.slots[i]
		if s.n > 0 && s.key == key {
			e = s
			break
		}
		if s.n == 0 {
			if empty < 0 {
				empty = i
			}
			continue
		}
		if oldest < 0 || s.last < k.slots[oldest].last {
			oldest = i
		}
	}
	if e == nil {
		if empty >= 0 {
			e = &k.slots[empty]
		} else {
			e = &k.slots[oldest]
		}
		e.key, e.n = key, 0
	}
	a := 1.0
	if e.n > 0 {
		a = float64(nowMs-e.last) / float64(kindDrift/time.Millisecond)
	}
	if min := 1.0 / float64(e.n+1); a < min {
		a = min
	}
	if a > 1 {
		a = 1
	}
	out := float64(rcpi) - e.level
	ok := e.n >= 5
	e.level += (float64(rcpi) - e.level) * a
	e.last = nowMs
	e.n++
	return out, ok
}
