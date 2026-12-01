package main

import (
	"testing"
)

func Test_run(t *testing.T) {
	result := run("./test.txt")
	expected := 193050
	if result != expected {
		t.Error("incorrect result: expected 186276 got", result)
	}
}
