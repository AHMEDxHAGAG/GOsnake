// Package utility
package utility

import "time"

type Speed = time.Duration

func NewSpeed() Speed {
	return 100 * time.Millisecond
}

func SpeedUp(s Speed) Speed {
	if s > (50 * time.Millisecond) {
		s -= (3 * time.Millisecond)
	}
	return s
}
