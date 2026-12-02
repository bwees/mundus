package hass

import (
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bwees/mundus/server/internal/config"
	"github.com/bwees/mundus/server/internal/robot"
)

func TestDryingStateFollowsWorkStatus(t *testing.T) {
	b := New(config.Config{PollInterval: 10 * time.Second}, nil, nil, nil, nil, nil)

	if got := b.dryingState(robot.WorkStatusDryingMop); got != "ON" {
		t.Fatalf("dryingState = %q, want ON", got)
	}
	if got := b.dryingState(2); got != "OFF" {
		t.Fatalf("dryingState = %q, want OFF", got)
	}
}

func TestFaultPayload(t *testing.T) {
	none := newFaultPayload(robot.State{})
	if none.Problem != "OFF" || none.Description != noFault || none.Faults == nil || none.ErrorCodes == nil {
		t.Fatalf("no faults: got %+v", none)
	}

	p := newFaultPayload(robot.State{Faults: []string{"LeaveGround", "RollBrushStucked"}})
	if p.Problem != "ON" {
		t.Fatalf("problem = %q, want ON", p.Problem)
	}
	if want := "Wheels off the ground, Main brush stuck"; p.Description != want {
		t.Fatalf("description = %q, want %q", p.Description, want)
	}
}

func TestFaultDescriptionFitsHAState(t *testing.T) {
	faults := make([]string, 20)
	for i := range faults {
		faults[i] = "CombinedBaseSewageWaterBoxUninstall"
	}
	p := newFaultPayload(robot.State{Faults: faults})
	if len(p.Description) > maxStateLen {
		t.Fatalf("description is %d bytes, want <= %d", len(p.Description), maxStateLen)
	}
	if !utf8.ValidString(p.Description) {
		t.Fatalf("description is not valid UTF-8: %q", p.Description)
	}
	if len(p.Faults) != len(faults) {
		t.Fatalf("faults attribute has %d entries, want %d", len(p.Faults), len(faults))
	}
}

func TestDryingStateReflectsJustIssuedCommand(t *testing.T) {
	b := New(config.Config{PollInterval: 10 * time.Second}, nil, nil, nil, nil, nil)
	b.dryingState(2)
	b.drying.Expect(true)

	if got := b.dryingState(2); got != "ON" {
		t.Fatalf("dryingState = %q, want ON before the device catches up", got)
	}
	if got := b.dryingState(robot.WorkStatusDryingMop); got != "ON" {
		t.Fatalf("dryingState = %q, want ON", got)
	}
}
