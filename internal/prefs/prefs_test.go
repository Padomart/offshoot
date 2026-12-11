package prefs

import "testing"

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p, err := Load(dir)
	if err != nil || p != (Prefs{}) {
		t.Fatalf("missing file: %+v, %v", p, err)
	}
	want := Prefs{Camera: "AB12", MenuBarOnly: true, LiveIdleMinutes: 5}
	if err := want.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}

func TestLiveIdle(t *testing.T) {
	for in, want := range map[int]int{0: 2, 2: 2, 5: 5, 10: 10, 7: 2, -1: 2} {
		if got := (Prefs{LiveIdleMinutes: in}).LiveIdleMins(); got != want {
			t.Errorf("LiveIdleMins of %d: %d, want %d", in, got, want)
		}
	}
	if d := (Prefs{LiveIdleMinutes: 10}).LiveIdle(); d.Minutes() != 10 {
		t.Errorf("LiveIdle: %v", d)
	}
}
