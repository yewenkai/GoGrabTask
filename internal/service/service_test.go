package service

import (
	"testing"
	"time"
)

func TestValidateTaskInput(t *testing.T) {
	start := time.Now()
	deadline := start.Add(time.Hour)
	if err := validateTaskInput("A real task", "Description", 3, "2026W30", &start, &deadline); err != nil {
		t.Fatalf("expected valid task input: %v", err)
	}
	if err := validateTaskInput("", "Description", 3, "2026W30", &start, &deadline); err == nil {
		t.Fatal("expected an empty title to fail")
	}
	if err := validateTaskInput("Task", "Description", 3, "2026-30", &start, &deadline); err == nil {
		t.Fatal("expected an invalid ISO week to fail")
	}
	if err := validateTaskInput("Task", "Description", 3, "2026W30", &deadline, &start); err == nil {
		t.Fatal("expected deadline before start to fail")
	}
}

func TestRandomPasswordMeetsPolicy(t *testing.T) {
	password, err := randomPassword(14)
	if err != nil {
		t.Fatalf("randomPassword returned an error: %v", err)
	}
	if len(password) != 14 {
		t.Fatalf("expected 14 characters, got %d", len(password))
	}
}
