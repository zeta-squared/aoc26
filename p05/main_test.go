package main

import (
	"testing"
)

func Test_run(t *testing.T) {
	tests := []struct{
		fileName string
		expected int
	}{
		{ fileName: "test1.txt", expected: 1 },
		{ fileName: "test2.txt", expected: 1 },
		{ fileName: "test3.txt", expected: 1 },
		{ fileName: "test4.txt", expected: 1 },
		{ fileName: "test5.txt", expected: 2 },
		{ fileName: "test6.txt", expected: 2 },
		{ fileName: "test7.txt", expected: 2 },
		{ fileName: "test8.txt", expected: 2 },
		{ fileName: "test9.txt", expected: 5 },
		{ fileName: "test10.txt", expected: 30 },
	}

	for _, test := range tests {
		t.Run(test.fileName, func(t *testing.T) {
			result := run(test.fileName)
			if result != test.expected {
				t.Errorf("incorrect result: expected %d, got %d", test.expected, result)
			}
		})
	}
}
