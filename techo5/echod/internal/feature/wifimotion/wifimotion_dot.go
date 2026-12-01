//go:build dot

package wifimotion

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"

	"github.com/HuskerMinion/techo5/echod/internal/component"
	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/layout"
)

func init() {
	if layout.Donut() {
		return // the Dot 3's driver needs another module (hassmic_rcpi4m), not in this image
	}
	component.Register(component.Device, Get(), component.Order(84))
}

const (
	// modulePath is where the rootfs carries the module (tools/linux/kmod). It is loaded the first
	// time the feature is switched on, and stays until the device restarts: the module has no exit.
	modulePath = "/usr/local/lib/hassmic_rcpi.ko"
	procPath   = "/proc/hassmic_rcpi"

	// poll is how often the module's answer is read. The detector wants ten readings a second, but it
	// only feeds on a new frame, so a faster poll costs nothing but a file read.
	poll = 100 * time.Millisecond
)

type Feature struct {
	sw     *esphome.Switch
	sens   *esphome.Number
	sensor *esphome.BinarySensor

	kick chan struct{}

	mu       sync.Mutex
	loaded   bool
	failed   bool
	start    time.Time
	kinds    KindNorm
	det      Detector
	lastFr   int64
	motion   bool
	lastOn   bool
	lastSens int
}

var (
	once   sync.Once
	shared *Feature
)

func Get() *Feature {
	once.Do(func() {
		f := &Feature{kick: make(chan struct{}, 1), lastFr: -1}
		f.sw = &esphome.Switch{
			Base: esphome.Base{ObjectID: "wifi_motion", Name: "Wi-Fi motion", Icon: "mdi:motion-sensor",
				Category: esphome.CategoryConfig},
			OnCommand: f.setOn,
		}
		f.sens = &esphome.Number{
			Base: esphome.Base{ObjectID: "wifi_motion_sensitivity", Name: "Wi-Fi motion sensitivity",
				Icon: "mdi:tune-vertical", Category: esphome.CategoryConfig},
			Min: config.MinWifiMotionSensitivity, Max: config.MaxWifiMotionSensitivity, Step: 1,
			Mode: esphome.NumberSlider,
		}
		f.sens.OnCommand = func(v float32) { f.setSens(int(v)) }
		f.sensor = &esphome.BinarySensor{
			Base:        esphome.Base{ObjectID: "wifi_motion_motion", Name: "Motion", Icon: "mdi:motion-sensor"},
			DeviceClass: "motion",
		}
		shared = f
	})
	return shared
}

func (f *Feature) Name() string { return "wifi motion" }

func (f *Feature) Entities() []esphome.Entity {
	return []esphome.Entity{f.sw, f.sens, f.sensor}
}

func (f *Feature) Start(context.Context) error {
	f.mu.Lock()
	f.start = time.Now()
	m := config.Get().WifiMotion
	f.lastOn, f.lastSens = m.On, m.Sens()
	f.mu.Unlock()
	f.sw.Set(m.On)
	f.sens.Set(float32(m.Sens()))
	f.sensor.Set(false)
	return nil
}

func (f *Feature) Run(ctx context.Context) error {
	t := time.NewTicker(poll)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			f.sensor.Set(false)
			return nil
		case <-t.C:
		case <-f.kick:
		}
		f.tick()
	}
}

func (f *Feature) tick() {
	m := config.Get().WifiMotion
	f.mu.Lock()
	if m.On != f.lastOn || m.Sens() != f.lastSens {
		f.lastOn, f.lastSens = m.On, m.Sens()
		f.sw.Set(m.On)
		f.sens.Set(float32(m.Sens()))
	}
	failed := f.failed
	f.mu.Unlock()
	if !m.On {
		f.stop()
		return
	}
	if failed {
		return
	}
	if !f.module() {
		return
	}
	f.pollOnce()
}

// stop forgets the detector and puts the sensor out; the module, once loaded, stays.
func (f *Feature) stop() {
	f.mu.Lock()
	was := f.motion
	f.motion = false
	f.det.Reset()
	f.kinds = KindNorm{}
	f.lastFr = -1
	f.mu.Unlock()
	if was {
		f.sensor.Set(false)
	}
}

// module makes sure /proc/hassmic_rcpi is there, loading the module the first time. A failure turns
// the feature off rather than trying every tick: the user can switch it on again after fixing it.
func (f *Feature) module() bool {
	f.mu.Lock()
	loaded := f.loaded
	f.mu.Unlock()
	if loaded {
		return true
	}
	if _, err := os.Stat(procPath); err == nil {
		f.mu.Lock()
		f.loaded = true
		f.mu.Unlock()
		return true
	}
	if _, err := os.Stat(modulePath); err != nil {
		f.fail(fmt.Errorf("the Wi-Fi motion module is not installed: %s", modulePath))
		return false
	}
	out, err := exec.Command("/sbin/insmod", modulePath).CombinedOutput()
	if err != nil {
		f.fail(fmt.Errorf("insmod: %v: %s", err, strings.TrimSpace(string(out))))
		return false
	}
	if _, err := os.Stat(procPath); err != nil {
		f.fail(fmt.Errorf("the module loaded but %s is not there", procPath))
		return false
	}
	f.mu.Lock()
	f.loaded = true
	f.mu.Unlock()
	slog.Info("wifi motion: module loaded")
	return true
}

func (f *Feature) fail(err error) {
	slog.Warn("wifi motion: off", "err", err)
	f.mu.Lock()
	f.failed = true
	f.motion = false
	f.mu.Unlock()
	f.sensor.Set(false)
	f.sw.Set(false)
	m := config.Get().WifiMotion
	if e := config.Set().WifiMotion().Set(config.WifiMotion{On: false, Sensitivity: m.Sens()}); e != nil {
		slog.Error("wifi motion: saving it off failed", "err", e)
	}
}

func (f *Feature) pollOnce() {
	b, err := os.ReadFile(procPath)
	if err != nil {
		return
	}
	r, ok := Parse(string(b))
	if !ok {
		return
	}
	f.mu.Lock()
	if r.Frames == f.lastFr {
		f.mu.Unlock()
		return
	}
	f.lastFr = r.Frames
	now := time.Since(f.start).Milliseconds()
	v, ok := f.kinds.Norm(r.RCPI, r.Kind, now)
	if !ok {
		f.mu.Unlock()
		return
	}
	m := f.det.Feed(v, now, config.Get().WifiMotion.Sens(), Hold)
	changed := m != f.motion
	f.motion = m
	f.mu.Unlock()
	if changed {
		f.sensor.Set(m)
		slog.Info("wifi motion", "moving", m)
	}
}

// setOn is the switch: from Home Assistant or the setup page.
func (f *Feature) setOn(on bool) {
	m := config.Get().WifiMotion
	if err := config.Set().WifiMotion().Set(config.WifiMotion{On: on, Sensitivity: m.Sens()}); err != nil {
		slog.Error("wifi motion: saving the switch failed", "err", err)
		f.sw.Set(!on)
		return
	}
	f.mu.Lock()
	f.failed = false
	f.mu.Unlock()
	f.sw.Set(on)
	slog.Info("setting changed", "setting", "wifi motion", "using", on)
	if on {
		f.poke()
	}
}

func (f *Feature) setSens(v int) {
	m := config.Get().WifiMotion
	m.Sensitivity = v
	if err := config.Set().WifiMotion().Set(m); err != nil {
		slog.Error("wifi motion: saving the sensitivity failed", "err", err)
		return
	}
	f.sens.Set(float32(m.Sens()))
	slog.Info("setting changed", "setting", "wifi motion sensitivity", "using", m.Sens())
}

func (f *Feature) poke() {
	select {
	case f.kick <- struct{}{}:
	default:
	}
}
