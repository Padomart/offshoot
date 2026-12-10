package prefs

import "testing"

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p, err := Load(dir)
	if err != nil || p != (Prefs{}) {
		t.Fatalf("missing file: %+v, %v", p, err)
	}
	want := Prefs{Camera: "AB12", MenuBarOnly: true}
	if err := want.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil || got != want {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
}
