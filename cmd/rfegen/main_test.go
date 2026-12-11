package main

import "testing"

func TestGeneratedPackagesMatchAuthoredRFE(t *testing.T) {
	t.Chdir("../..")
	if err := generate(true); err != nil {
		t.Fatal(err)
	}
}
