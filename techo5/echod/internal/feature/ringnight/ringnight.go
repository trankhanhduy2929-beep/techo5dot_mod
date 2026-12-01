// Package ringnight dims the LED ring while the room is dark: the light sensor every Dot and Echo
// 2nd gen has, read every few seconds, sets a scale on every frame the ring draws. The wake word,
// the thinking and replying effects and Home Assistant's own light all go down with it, so a device
// in a bedroom does not light the room at three in the morning.
//
// It is a setting (config.Ring.NightDim), on by default, and a board with no light sensor simply
// keeps the ring as drawn. It scales what the ring writes; it does not change the light Home
// Assistant believes it set.
package ringnight

import (
	"context"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/component"
	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/led"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/metrics"
)

func init() {
	component.Register(component.Device, Get(), component.Order(25))
}

const (
	// every is how often the sensor is read. The ring changes slowly by design; a passing shadow
	// must not make it flicker.
	every = 5 * time.Second

	// dimFloor is how bright the ring is in the dark, as a fraction of what was drawn. Enough to
	// see that the device heard, not enough to light a room.
	dimFloor = 0.2

	// darkLux and brightLux are the ends of the curve: at or under darkLux the ring is at the
	// floor, at or over brightLux as drawn. The sensor reads a dark room as 0, 1 or 2.
	darkLux   = 2.0
	brightLux = 200.0
)

type Feature struct {
	path string

	mu   sync.Mutex
	avg  float64
	have bool
}

var (
	once   sync.Once
	shared *Feature
)

func Get() *Feature {
	once.Do(func() { shared = &Feature{} })
	return shared
}

func (f *Feature) Name() string { return "ring night dim" }

// Start finds the sensor once. A board without one (the Dot 3) keeps its ring as drawn.
func (f *Feature) Start(context.Context) error {
	f.path = metrics.Reader{}.LuxPath()
	if f.path == "" {
		slog.Info("ring night dim: no light sensor on this board; the ring is not dimmed")
		return nil
	}
	slog.Info("ring night dim", "sensor", f.path)
	return nil
}

func (f *Feature) Run(ctx context.Context) error {
	if f.path == "" {
		<-ctx.Done()
		return nil
	}
	t := time.NewTicker(every)
	defer t.Stop()
	defer led.Get().SetDim(1)
	f.look()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			f.look()
		}
	}
}

// look applies the room's brightness to the ring, or puts it back when the setting is off.
func (f *Feature) look() {
	if !config.Get().Ring.NightDim {
		led.Get().SetDim(1)
		return
	}
	r := metrics.Reader{}.Lux(f.path)
	if !r.Known {
		return
	}
	f.mu.Lock()
	if !f.have {
		f.avg, f.have = r.Value, true
	} else {
		// A slow average: the sensor is sampled often enough to follow a lamp being switched, and
		// too often to follow somebody walking past it.
		f.avg = f.avg*0.8 + r.Value*0.2
	}
	lux := f.avg
	f.mu.Unlock()
	led.Get().SetDim(dimForLux(lux))
}

// dimForLux is the scale for a room's brightness: the floor in the dark, rising along a log curve to
// full at brightLux. The curve is the one the screens use for auto-brightness, because a room's
// light is perceived that way too.
func dimForLux(lux float64) float64 {
	if lux <= darkLux {
		return dimFloor
	}
	if lux >= brightLux {
		return 1
	}
	f := dimFloor + (1-dimFloor)*math.Log10(lux/darkLux)/math.Log10(brightLux/darkLux)
	return math.Max(dimFloor, math.Min(1, f))
}
