package site

import (
	"testing"

	"github.com/hsm-gustavo/termo-clone/site/views"
)

func TestScoreRepeatedLetters(t *testing.T) {
	tests := []struct {
		guess, answer string
		want          [5]views.Mark
	}{
		{"arara", "areia", [5]views.Mark{views.Exact, views.Exact, views.Absent, views.Absent, views.Exact}},
		{"cacas", "caças", [5]views.Mark{views.Exact, views.Exact, views.Exact, views.Exact, views.Exact}},
		{"sacas", "caças", [5]views.Mark{views.Absent, views.Exact, views.Exact, views.Exact, views.Exact}},
		{"mamas", "amplo", [5]views.Mark{views.Present, views.Present, views.Absent, views.Absent, views.Absent}},
	}
	for _, test := range tests {
		for i, tile := range score(test.guess, test.answer) {
			if tile.Mark != test.want[i] {
				t.Errorf("%q against %q, tile %d: got %v, want %v", test.guess, test.answer, i, tile.Mark, test.want[i])
			}
		}
	}
}
