package main

import (
	"strings"
	"testing"
)

func TestInspectionReportsNativeAndroidAuto(t *testing.T) {
	const version = "NBTevo_N18032I"
	fixture := compatibilityFixture{
		identifyOnly: identifyOnly{version, t},
		app:          []byte("app framework"), core: []byte("core framework"),
		display: "- resolution: x=1280, y=480\n",
	}
	saved := profiles[version]
	profiles[version] = frameworkPair{digest(fixture.app), digest(fixture.core)}
	defer func() { profiles[version] = saved }()
	input := vehicleInput{Head: "169.254.21.10", Gateway: "169.254.21.3"}
	answers := func(_, _ string) (string, error) { return input.Head, nil }
	if got := inspect(fixture, input, answers); !got.Ready || got.androidAuto || strings.Contains(got.Result, "Android Auto") {
		t.Fatalf("Android Auto reported on a unit without it: %+v", got)
	}
	fixture.androidAuto = true
	got := inspect(fixture, input, answers)
	if !got.Ready || !got.androidAuto || !strings.Contains(got.Result, "Without an active ENET link") {
		t.Fatalf("Android Auto was not reported: %+v", got)
	}
}
