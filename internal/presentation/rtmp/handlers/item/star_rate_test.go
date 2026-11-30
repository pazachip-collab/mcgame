// Open-sourced by BaoLT

// Star upgrade success rate must match the client's EQUIPT_STAR_SUCCESS[starNum + 1].
package item

import "testing"

func TestStarCalcSuccessRate_MatchesClientIndex(t *testing.T) {
	cases := []struct {
		currentStar, stones, want int
	}{
		{currentStar: 0, stones: 5, want: 100},
		{currentStar: 2, stones: 5, want: 90},
		{currentStar: 3, stones: 5, want: 80},
		{currentStar: 7, stones: 5, want: 30},
		{currentStar: 9, stones: 5, want: 30},
		{currentStar: 3, stones: 1, want: 16},
		{currentStar: 10, stones: 5, want: 0},
	}
	for _, c := range cases {
		if got := starCalcSuccessRate(c.currentStar, c.stones); got != c.want {
			t.Fatalf("starCalcSuccessRate(%d, %d) = %d, want %d", c.currentStar, c.stones, got, c.want)
		}
	}
}
