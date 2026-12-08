package main

import "testing"

func Test_main(t *testing.T) {
	x, y := run("test.txt")
	xExpected := 10185
	yExpected := 13797
	if x != xExpected || y != yExpected {
		t.Errorf("incorrect result: expected (%d,%d), got (%d,%d)", xExpected, yExpected, x, y)
	}
}
