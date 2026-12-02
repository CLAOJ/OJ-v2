package bridge

import (
	"testing"

	"github.com/CLAOJ/claoj/models"
)

func TestContestPoints(t *testing.T) {
	full := models.ContestProblem{Points: 100, Partial: true}
	allOrNothing := models.ContestProblem{Points: 100, Partial: false}
	cases := []struct {
		pts, total float64
		cp         models.ContestProblem
		want       float64
	}{
		{20, 20, full, 100},
		{5, 20, full, 25},
		{0, 0, full, 0},
		{20, 20, allOrNothing, 100},
		{19, 20, allOrNothing, 0},
	}
	for _, c := range cases {
		if got := contestPoints(c.pts, c.total, c.cp); got != c.want {
			t.Errorf("contestPoints(%v,%v,%+v)=%v want %v", c.pts, c.total, c.cp, got, c.want)
		}
	}
}
