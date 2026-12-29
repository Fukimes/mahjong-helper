package main

import (
	"github.com/EndlessCheng/mahjong-helper/platform/majsoul/tool"
	"testing"
)

func TestLiqiExitCodes(t *testing.T) {
	for _, tc := range []struct {
		diff tool.LiqiDiff
		want int
	}{
		{tool.LiqiDiff{}, 0},
		{tool.LiqiDiff{Modified: 1}, 2},
		{tool.LiqiDiff{Removed: 1}, 3},
		{tool.LiqiDiff{Modified: 1, MissingMembers: true}, 3},
	} {
		if code, _ := liqiStatus(tc.diff); code != tc.want {
			t.Errorf("%+v: got %d, want %d", tc.diff, code, tc.want)
		}
	}
}
