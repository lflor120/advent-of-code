package main

import "testing"

func TestSortedByFurthestColor(t *testing.T) {
	testCases := []struct {
		desc	string
		input string
		want string
		
	}{
		{
			desc: "simple",
			input: "rybryb",
			want: "rrbbyy",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			got, err := sortByFurthestColor(tC.input)	
			if err != nil {
				t.Error(err)
			}
			if got != tC.want {
				t.Errorf("expected: %s got: %s", tC.want, got)
			}
		})
	}
}
