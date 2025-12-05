package split

import "testing"

var testSplit = []struct {
	input   string
	wantOne int
	wantTwo int
}{
	{"11-22", 11, 22},
	{"95-115", 95, 115},
	{"998-1012", 998, 1012},
	{"1188511880-1188511890", 1188511880, 1188511890},
	{"222220-222224", 222220, 222224},
	{"1-16", 1, 16},
}

func TestSplitStringToNumber(t *testing.T) {
	for _, v := range testSplit {
		got, _ := SplitStringToNumber(v.input)

		if got[0] != v.wantOne || got[1] != v.wantTwo {
			t.Errorf("SplitStringToNumber(%q) = %v, %v", v.input, got[0], got[1])
		}
	}
}
