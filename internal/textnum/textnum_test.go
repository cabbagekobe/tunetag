package textnum

import "testing"

func TestAtoi(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0}, {"7", 7}, {" 12 ", 12}, {"12abc", 0}, {"-1", 0}, {"+3", 0}, {"3/12", 0}, {"99999999999999999999", 0},
	} {
		if got := Atoi(c.in); got != c.want {
			t.Errorf("Atoi(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestSlashed(t *testing.T) {
	for _, c := range []struct {
		in       string
		n, total int
	}{
		{"", 0, 0}, {"3", 3, 0}, {"3/12", 3, 12}, {" 3 / 12 ", 3, 12}, {"/12", 0, 12}, {"x/12", 0, 12},
	} {
		n, total := Slashed(c.in)
		if n != c.n || total != c.total {
			t.Errorf("Slashed(%q) = (%d, %d), want (%d, %d)", c.in, n, total, c.n, c.total)
		}
	}
}

func TestYear(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
	}{
		{"", 0}, {"200", 0}, {"2004", 2004}, {"2004-05-06", 2004}, {"20a4", 0}, {" 2004", 2004}, {" 2004-05-06", 2004},
	} {
		if got := Year(c.in); got != c.want {
			t.Errorf("Year(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestNumTotal(t *testing.T) {
	for _, c := range []struct {
		num, total string
		n, t       int
	}{
		{"", "", 0, 0},
		{"3", "12", 3, 12},
		{"3/12", "", 3, 12},
		{"3/12", "10", 3, 10},
		{"3/12", "0", 3, 12},
		{"3", "", 3, 0},
	} {
		n, tot := NumTotal(c.num, c.total)
		if n != c.n || tot != c.t {
			t.Errorf("NumTotal(%q, %q) = (%d, %d), want (%d, %d)", c.num, c.total, n, tot, c.n, c.t)
		}
	}
}
