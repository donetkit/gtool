package garray

import "math"

// rangeLen counts inclusive steps using unsigned distances to avoid signed overflow.
func rangeLen(start, end, step int) int {
	if step == 0 {
		panic("invalid step value: 0")
	}
	if step > 0 && start > end || step < 0 && start < end {
		return 0
	}
	distance, stride := uint(end)-uint(start), uint(step)
	if step < 0 {
		distance, stride = -distance, -stride
	}
	n := distance / stride
	if n >= math.MaxInt {
		panic("array range too large")
	}
	return int(n) + 1
}
