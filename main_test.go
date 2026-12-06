package main

import "testing"

func TestInfoNamesService(t *testing.T) {
	if info()["service"] != service {
		t.Fatalf("unexpected service name %q", info()["service"])
	}
}
