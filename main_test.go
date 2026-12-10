package main

import (
	"os"
	"strings"
	"testing"
)

// The About screen and the THIRD_PARTY_LICENSES link name the core version
// from a constant; it must be the one go.mod pins.
func TestCoreVersionMatchesGoMod(t *testing.T) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
		if len(f) >= 2 && f[0] == coreModule {
			if f[1] != coreVersion {
				t.Fatalf("go.mod pins %s %s, main.go says %s", coreModule, f[1], coreVersion)
			}
			return
		}
	}
	t.Fatalf("%s not required in go.mod", coreModule)
}
