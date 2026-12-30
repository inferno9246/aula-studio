package main

import (
	"context"
	"os"
	"testing"
	"time"
)

// Validate the desktop socket separately from physical lighting. Avoid logging
// any application IDs, window titles or keyboard input.
func TestHW_NiriReadFocus(t *testing.T) {
	if os.Getenv("AULA_TEST_NIRI") != "1" {
		t.Skip("requires a running Niri session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	ready := make(chan bool, 1)
	go watchApplications(ctx, func(s applicationSnapshot) {
		if s.available && s.focused.AppID != "" {
			select {
			case ready <- true:
			default:
			}
		}
	})
	select {
	case <-ready:
		t.Log("received focused application from Niri")
	case <-ctx.Done():
		t.Fatal("no focused app received")
	}
}
