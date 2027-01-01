package problem

import "testing"

func TestCheckLimits(t *testing.T) {
	for seconds, ok := range map[float64]bool{0.001: true, 0.25: true, 0.125: true, 1.337: true, 60: true, 0: false, -1: false, 0.0005: false, 0.2505: false, 60.001: false} {
		if (CheckTimeLimit(seconds) == nil) != ok {
			t.Errorf("time limit %v: want ok=%v", seconds, ok)
		}
	}
	for kb, ok := range map[int64]bool{1024: true, 1023: false, 0: false, -5: false} {
		if (CheckMemoryLimit(kb) == nil) != ok {
			t.Errorf("memory limit %v: want ok=%v", kb, ok)
		}
	}
}
