package main

import "testing"

func Test_main(t *testing.T) {
	result := run("test.txt")
	expected := 4268
	if result != expected {
		t.Errorf("incorrect result: expected %d got %d", expected, result)
	}
}
