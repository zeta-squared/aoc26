package main

import "testing"

func Test_main(t *testing.T) {
	fileName := "test.txt"
	expected := "edebcaac"
	pass := run(fileName)
	if pass != expected {
		t.Errorf("incorrect result: expected %s, got %s", expected, pass)
	}
}
