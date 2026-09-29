package wikitm

import "testing"

func TestStartsWithUnit(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"kg", true}, {"kg.", true}, {"kgx", false}, {"m", true}, {"mol", true},
		{"µm", true}, {"&micro;m", true}, {"&#181;m", true}, {"&#xB5;m", true}, {"&#00181;m", true},
		{"MB", true}, {"Kbps", true}, {"Gflops", true}, {"€", true}, {"M€", true}, {"&euro;", true},
		{"°C", true}, {"&deg;F", true}, {"%", true}, {"NE", true}, {"NX", false}, {"px", true},
		{"apples", false}, {"", false}, {"kΩ", true}, {"&Omega;", true},
	}
	for _, tt := range tests {
		if got := startsWithUnit(tt.in); got != tt.want {
			t.Errorf("startsWithUnit(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
