package main

import (
	"bytes"
	"flag"
	"strings"
	"testing"
)

func TestParseFlags(t *testing.T) {
	var output bytes.Buffer
	value, err := parseFlags([]string{"--scenario", "fix-login", "--speed", "2", "--seed", "9", "--ascii", "--loop"}, &output)
	if err != nil {
		t.Fatal(err)
	}
	if value.scenario != "fix-login" || value.speed != 2 || value.seed != 9 || !value.ascii || !value.loop {
		t.Fatalf("unexpected options: %#v", value)
	}
}

func TestParseFlagsRejectsBadSpeed(t *testing.T) {
	for _, value := range []string{"0", "-1", "Inf"} {
		var output bytes.Buffer
		_, err := parseFlags([]string{"--speed", value}, &output)
		if err == nil {
			t.Fatalf("expected %q to fail", value)
		}
	}
}

func TestParseFlagsHelp(t *testing.T) {
	var output bytes.Buffer
	_, err := parseFlags([]string{"--help"}, &output)
	if err != flag.ErrHelp {
		t.Fatalf("expected flag.ErrHelp, got %v", err)
	}
	if !strings.Contains(output.String(), "Usage: fakecodex") {
		t.Fatalf("help output missing usage: %s", output.String())
	}
}

func TestLoopDefaultsOnAndOnceDisablesIt(t *testing.T) {
	var output bytes.Buffer
	value, err := parseFlags(nil, &output)
	if err != nil {
		t.Fatal(err)
	}
	if !value.loop {
		t.Fatal("loop should be enabled by default")
	}

	value, err = parseFlags([]string{"--once"}, &output)
	if err != nil {
		t.Fatal(err)
	}
	if value.loop {
		t.Fatal("--once did not disable looping")
	}
}
