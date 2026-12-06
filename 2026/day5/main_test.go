package main

import (
	"fmt"
	"testing"
)

func TestExecuteAction(t *testing.T) {
	tests := []struct {
		name   string
		start  int
		button string
		want   int
	}{
		// [A] append
		{"append on zero replaces", 0, "[3]", 3},
		{"append again", 3, "[3]", 33},
		{"append multi-digit", 12, "[3]", 123},

		// [*A] multiply
		{"multiply zero stays zero", 0, "[*2]", 0},
		{"multiply 123 by 2", 123, "[*2]", 246},

		// [/A] divide, rounded down
		{"divide 118 by 7", 118, "[/7]", 16},
		{"divide 16 by 7", 16, "[/7]", 2},
		{"divide zero", 0, "[/7]", 0},

		// [A->B] replace
		{"replace 1 with 8", 101, "[1->8]", 808},
		{"replace 0 on zero", 0, "[0->8]", 8},
		{"replace absent digit", 123, "[9->4]", 123},
		{"replace with leading zero", 101, "[1->0]", 0},

		// [oct]
		{"oct of 123", 123, "[oct]", 173},
		{"oct of 173", 173, "[oct]", 255},
		{"oct of zero", 0, "[oct]", 0},

		// [bksp]
		{"bksp 26", 26, "[bksp]", 2},
		{"bksp single digit", 2, "[bksp]", 0},
		{"bksp zero", 0, "[bksp]", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fmt.Println(tc.start, tc.button)
			res := executeAction(int(tc.start), tc.button)
			if res != int(tc.want) {
				t.Errorf("press(%d, %q) = %d, want %d", tc.start, tc.button, res, tc.want)
			}
		})
	}
}
