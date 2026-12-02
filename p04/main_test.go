package main

import "testing"

func Test_run(t *testing.T) {
	tests := []struct {
		fileName string
		expected int
	}{
		{ fileName: "test1.txt", expected: 32 },
		{ fileName: "test2.txt", expected: 33 },
		{ fileName: "test3.txt", expected: 55 },
		{ fileName: "test4.txt", expected: 103 },
	}

	for _, test := range tests {
		t.Run(test.fileName, func (t *testing.T) {
			distance := run(test.fileName)
			if distance != test.expected {
				t.Errorf("incorrect result: expected %d got %d", test.expected, distance)
			}
		})
	}
}
