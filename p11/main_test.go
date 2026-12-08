package main

import "testing"

func Test_main(t *testing.T) {
	tests := []struct {
		fileName string
		expected string
	}{
		{fileName: "test1.txt", expected: "6"},
		{fileName: "test2.txt", expected: "17"},
	}

	for _, test := range tests {
		t.Run(test.fileName, func(t *testing.T) {
			result := run(test.fileName)
			if result != test.expected {
				t.Errorf("incorrect result: expected %s, got %s", test.expected, result)
			}
		})
	}
}
