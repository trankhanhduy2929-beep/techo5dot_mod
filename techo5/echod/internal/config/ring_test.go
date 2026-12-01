package config

import "testing"

// A device nobody has set dims its ring in the dark; turning it off is kept.
func TestRingNightDim(t *testing.T) {
	st := load(t)
	if !st.Get().Ring.NightDim {
		t.Error("a new device does not dim the ring in the dark")
	}
	if err := st.Set().Ring().NightDim(false); err != nil {
		t.Fatalf("saving the ring night dim: %v", err)
	}
	if st.Get().Ring.NightDim {
		t.Error("the ring night dim was saved off and reads on")
	}
}
