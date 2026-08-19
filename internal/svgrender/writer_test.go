package svgrender

import "testing"

func TestFmtNum(t *testing.T) {
	cases := []struct {
		in   float64
		prec int
		want string
	}{
		{1.23456, 2, "1.23"},
		{1.20001, 2, "1.2"},
		{1.00001, 2, "1"},
		{-0.0001, 2, "0"},
		{-1.5, 2, "-1.5"},
		{10, 2, "10"},
		{0.399, 3, "0.399"},
		{2.5, 0, "2"},
	}
	for _, c := range cases {
		if got := fmtNum(c.in, c.prec); got != c.want {
			t.Errorf("fmtNum(%v, %d) = %q, want %q", c.in, c.prec, got, c.want)
		}
	}
}
