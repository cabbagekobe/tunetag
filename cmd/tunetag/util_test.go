package main

import "testing"

func TestCheckSlashedFlag(t *testing.T) {
	for _, s := range []string{"3", "3/12", "0", "0/0", "65535/65535"} {
		if err := checkSlashedFlag("track", s); err != nil {
			t.Errorf("checkSlashedFlag(%q) = %v, want nil", s, err)
		}
	}
	for _, s := range []string{
		"3of12", "12abc", "-1", "+3", "/12", "3/", "3/x", "1/2/3",
		" 3 / 12 ", "3 ", "65536", "3/70000", "99999999999999999999",
	} {
		if err := checkSlashedFlag("track", s); err == nil {
			t.Errorf("checkSlashedFlag(%q) = nil, want error", s)
		}
	}
}

func TestCheckYearFlag(t *testing.T) {
	for _, s := range []string{"2004", "2004-05-06"} {
		if err := checkYearFlag(s); err != nil {
			t.Errorf("checkYearFlag(%q) = %v, want nil", s, err)
		}
	}
	for _, s := range []string{"99", "20a4", "0000", "abcd"} {
		if err := checkYearFlag(s); err == nil {
			t.Errorf("checkYearFlag(%q) = nil, want error", s)
		}
	}
}
