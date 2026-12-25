package auth

import (
	"reflect"
	"testing"
)

func TestParseFellowshipCodes(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"alpha", []string{"alpha"}},
		{"alpha,beta", []string{"alpha", "beta"}},
		{`["alpha","beta"]`, []string{"alpha", "beta"}},
		{"alpha, alpha, beta", []string{"alpha", "beta"}},
		{" , , ", nil},
		{"[]", nil},
		{"[invalid", nil},
	}
	for _, c := range cases {
		got := ParseFellowshipCodes(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("ParseFellowshipCodes(%q)=%v want %v", c.in, got, c.want)
		}
	}
}
