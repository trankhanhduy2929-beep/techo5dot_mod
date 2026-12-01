package config

import "slices"

// Buttons is what the action button's second and third press do on the device itself, without Home
// Assistant: a Dot has a ring and a speaker to answer with, and the shop's own radio is played by the
// second press (feature/shortcuts).
type Buttons struct {
	// Double is what two taps do. Radio is the Dot's own: it starts the first station kept on the
	// device, or stops what is playing.
	Double ButtonAction `json:"double,omitempty"`

	// Triple is what three taps do. None leaves it free: three taps are then two taps followed by a
	// third, and the double press runs as soon as the second tap is known.
	Triple ButtonAction `json:"triple,omitempty"`
}

// ButtonAction is what a multi-press of the action button does.
type ButtonAction string

const (
	ButtonNone      ButtonAction = ""
	ButtonRadio     ButtonAction = "radio"      // the device's own radio on or off
	ButtonRadioNext ButtonAction = "radio_next" // the next station kept on the device
	ButtonPlayPause ButtonAction = "play_pause" // what the device is playing
	ButtonNext      ButtonAction = "next"
	ButtonPrevious  ButtonAction = "previous"
	ButtonLight     ButtonAction = "light" // the LED ring
	ButtonSetup     ButtonAction = "setup" // the setup page on the current network
	ButtonDND       ButtonAction = "do_not_disturb"
	ButtonBluetooth ButtonAction = "bluetooth_pairing"
	ButtonMute      ButtonAction = "mute"
	ButtonSleep30   ButtonAction = "sleep_30"
	ButtonSleep60   ButtonAction = "sleep_60"
)

// ButtonActions is every action, in the order a list shows them.
func ButtonActions() []ButtonAction {
	return []ButtonAction{ButtonNone, ButtonRadio, ButtonRadioNext, ButtonPlayPause, ButtonNext,
		ButtonPrevious, ButtonLight, ButtonSetup, ButtonDND, ButtonBluetooth, ButtonMute,
		ButtonSleep30, ButtonSleep60}
}

// Label is how a list names an action.
func (a ButtonAction) Label() string {
	switch a {
	case ButtonRadio:
		return "Radio on/off"
	case ButtonRadioNext:
		return "Next radio station"
	case ButtonPlayPause:
		return "Play/pause"
	case ButtonNext:
		return "Next track"
	case ButtonPrevious:
		return "Previous track"
	case ButtonLight:
		return "LED ring on/off"
	case ButtonSetup:
		return "Open setup page"
	case ButtonDND:
		return "Do not disturb on/off"
	case ButtonBluetooth:
		return "Bluetooth pairing on/off"
	case ButtonMute:
		return "Microphone mute on/off"
	case ButtonSleep30:
		return "Sleep in 30 minutes"
	case ButtonSleep60:
		return "Sleep in 1 hour"
	}
	return "Nothing"
}

// Valid is whether v is an action this build has.
func (a ButtonAction) Valid() bool { return slices.Contains(ButtonActions(), a) }

func defaultButtons() Buttons {
	// Two taps started the radio before there was a setting for it, so a device that has never been
	// set behaves as it always has.
	return Buttons{Double: ButtonRadio, Triple: ButtonNone}
}

type ButtonsWriter struct{ st *Store }

// Set saves both presses at once: they are one choice about one button.
func (w ButtonsWriter) Set(v Buttons) error {
	return w.st.Update(func(c *Config) { c.Buttons = v })
}
