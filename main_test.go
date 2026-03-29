package main

import "testing"

func TestBucket(t *testing.T) {
	if bucket(30) != "short" {
		t.Fatal("expected short")
	}
	if bucket(90) != "medium" {
		t.Fatal("expected medium")
	}
	if bucket(500) != "long" {
		t.Fatal("expected long")
	}
}
