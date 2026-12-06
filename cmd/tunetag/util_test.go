package main

import "testing"

func TestCheckSlashedFlag(t *testing.T) {
	for _, s := range []string{"3", "3/12", " 3 / 12 ", "0", "0/0"} {
		if err := checkSlashedFlag("track", s); err != nil {
			t.Errorf("checkSlashedFlag(%q) = %v, want nil", s, err)
		}
	}
	for _, s := range []string{"3of12", "12abc", "-1", "/12", "3/", "3/x", "1/2/3"} {
		if err := checkSlashedFlag("track", s); err == nil {
			t.Errorf("checkSlashedFlag(%q) = nil, want error", s)
		}
	}
}
