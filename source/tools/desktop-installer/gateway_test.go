package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSoleGatewayNeedsOneAnswer(t *testing.T) {
	one := []endpoint{{Gateway: "169.254.105.44", Local: "169.254.30.82"}}
	if got := soleGateway(one, ""); got != "169.254.105.44" {
		t.Fatal(got)
	}
	if got := soleGateway(one, "169.254.30.82"); got != "169.254.105.44" {
		t.Fatal(got)
	}
	if got := soleGateway(one, "169.254.9.9"); got != "" {
		t.Fatalf("a gateway on another adapter was used: %s", got)
	}
	two := append(one, endpoint{Gateway: "169.254.86.23", Local: "169.254.30.82"})
	if got := soleGateway(two, ""); got != "" {
		t.Fatalf("two gateways answered, none should be chosen: %s", got)
	}
	if got := soleGateway(nil, ""); got != "" {
		t.Fatal(got)
	}
}

func TestBlankGatewayStaysAutomatic(t *testing.T) {
	in := request{Gateway: "  "}
	in.normalizeAddresses()
	if in.Gateway != "" {
		t.Fatalf("a blank gateway became %q", in.Gateway)
	}
	if !strings.Contains(gatewayLabel(""), "automatic") || gatewayLabel("169.254.86.23") != "169.254.86.23" {
		t.Fatal("unexpected gateway label")
	}
}

func TestInspectionAcceptsAutomaticGatewayAndRefusesTheHeadUnitPair(t *testing.T) {
	const version = "NBTevo_N18032I"
	fixture := compatibilityFixture{
		identifyOnly: identifyOnly{version, t},
		app:          []byte("app framework"), core: []byte("core framework"),
		display: "- resolution: x=1280, y=480\n",
	}
	saved := profiles[version]
	profiles[version] = frameworkPair{digest(fixture.app), digest(fixture.core)}
	defer func() { profiles[version] = saved }()
	unused := func(_, _ string) (string, error) {
		t.Fatal("an automatic gateway must not be probed from the computer")
		return "", nil
	}
	got := inspect(fixture, vehicleInput{Head: "169.254.199.99"}, unused)
	if !got.Ready || got.gatewayUnavailable {
		t.Fatalf("automatic gateway should be ready: %+v", got)
	}
	answers := func(_, _ string) (string, error) { return "", nil }
	for _, pair := range [][2]string{{"169.254.199.99", "169.254.199.119"}, {"169.254.199.119", "169.254.199.99"}} {
		got := inspect(fixture, vehicleInput{Head: pair[0], Gateway: pair[1]}, answers)
		if got.Ready || !strings.Contains(got.Result, "both the head unit") {
			t.Fatalf("head-unit address accepted as gateway: %+v", got)
		}
	}
	if got := inspect(fixture, vehicleInput{Head: "169.254.199.99", Gateway: "169.254.105.44"}, answers); !got.Ready {
		t.Fatalf("a real gateway was refused: %+v", got)
	}
}

func TestInstallWritesAutomaticOrTypedGateway(t *testing.T) {
	selection, err := choose([]string{"LaunchDeck"})
	if err != nil {
		t.Fatal(err)
	}
	for gateway, want := range map[string]string{"": "auto\n", "169.254.105.44": "169.254.105.44\n"} {
		dir := t.TempDir()
		if _, err := install(shellFixture{dir: dir}, gateway, panel{1280, 480}, false, selection...); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "Plugins", "LaunchDeck", "gateway-ip.txt"))
		if err != nil || string(got) != want {
			t.Fatalf("gateway %q wrote %q, %v", gateway, got, err)
		}
	}
	if _, err := install(shellFixture{dir: t.TempDir()}, "8.8.8.8", panel{1280, 480}, false, selection...); err == nil {
		t.Fatal("a public gateway address was accepted")
	}
}
