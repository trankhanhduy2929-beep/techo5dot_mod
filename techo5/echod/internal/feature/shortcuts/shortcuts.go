// Package shortcuts gives the action button's second and third press something to do on the device,
// without asking Home Assistant: the Dot has a ring and a speaker, and a press is quicker than a
// round trip. Two taps still start the device's own radio by default (feature/home, OwnToggle); the
// setup page chooses what each does.
//
// A triple press is also a double press: the button reports the double as soon as the second tap is
// let go, and only the third tap says it was not one. So when a triple action is chosen the double
// action waits out the window a third tap could come in; with no triple action it runs at once, as
// it always did.
package shortcuts

import (
	"log/slog"
	"sync"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/btaudio"
	"github.com/HuskerMinion/techo5/echod/internal/feature/home"
	"github.com/HuskerMinion/techo5/echod/internal/feature/light"
	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
	"github.com/HuskerMinion/techo5/echod/internal/feature/mute"
	"github.com/HuskerMinion/techo5/echod/internal/feature/phone"
	"github.com/HuskerMinion/techo5/echod/internal/feature/setup"
	"github.com/HuskerMinion/techo5/echod/internal/feature/voice"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/buttons"
	"github.com/HuskerMinion/techo5/echod/internal/lib/safe"
)

// tripleWait is how long a double press waits for the third tap that would make it a triple. The
// button calls two taps a double after doubleTap (400ms); a little more lets the third arrive.
const tripleWait = 450 * time.Millisecond

var (
	mu      sync.Mutex
	pending *time.Timer
	gen     uint64 // a stopped double whose timer has already fired must not run
)

func init() {
	buttons.Get().Events.Listen(on)
}

func on(e buttons.Event) {
	if e.Name != buttons.Action {
		return
	}
	if e.Kind != buttons.DoubleTap && e.Kind != buttons.TripleTap {
		return
	}
	// The two taps that started and stopped a recording of takes (feature/takes) are not a shortcut.
	if voice.MicTaken() {
		return
	}
	b := config.Get().Buttons
	switch e.Kind {
	case buttons.DoubleTap:
		if b.Triple == config.ButtonNone {
			run(b.Double, "double")
			return
		}
		mu.Lock()
		my := gen
		gen++
		pending = time.AfterFunc(tripleWait, func() {
			mu.Lock()
			current := gen
			pending = nil
			mu.Unlock()
			if current == my+1 {
				run(b.Double, "double")
			}
		})
		mu.Unlock()
	case buttons.TripleTap:
		mu.Lock()
		gen++
		if pending != nil {
			pending.Stop()
			pending = nil
		}
		mu.Unlock()
		run(b.Triple, "triple")
	}
}

// run does the chosen action. The first tap of the gesture has already started a turn (the talk
// button answers at once), so every shortcut gives that turn up first, as the double tap always did
// for the radio.
func run(a config.ButtonAction, gesture string) {
	if a == config.ButtonNone {
		safe.Go("button shortcut", func() { voice.Get().Cancel() })
		return
	}
	safe.Go("button shortcut", func() {
		voice.Get().Cancel()
		slog.Info("button shortcut", "gesture", gesture, "action", string(a))
		switch a {
		case config.ButtonRadio:
			home.Get().OwnToggle()
		case config.ButtonRadioNext:
			home.Get().NextOwn()
		case config.ButtonPlayPause:
			media.Get().Transport(media.TransportToggle)
		case config.ButtonNext:
			media.Get().Transport(media.TransportNext)
		case config.ButtonPrevious:
			media.Get().Transport(media.TransportPrevious)
		case config.ButtonLight:
			light.Get().Toggle()
		case config.ButtonSetup:
			setup.Get().Open()
		case config.ButtonDND:
			phone.Get().SetDoNotDisturb(!config.Get().Home.DoNotDisturb)
		case config.ButtonBluetooth:
			btaudio.Get().SetPairing(!btaudio.Get().Pairing())
		case config.ButtonMute:
			mute.Get().Toggle()
		case config.ButtonSleep30:
			media.Get().SetSleepTimer(30 * time.Minute)
		case config.ButtonSleep60:
			media.Get().SetSleepTimer(60 * time.Minute)
		default:
			slog.Warn("button shortcut: no such action", "action", string(a))
		}
	})
}
