package main

import "testing"

func Test_main(t *testing.T) {
	expected := 48384
	result := run("test.txt")
	if result != expected {
		t.Errorf("incorrect result: expected %d, got %d", expected, result)
	}
}
