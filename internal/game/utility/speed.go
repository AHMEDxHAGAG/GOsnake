// Package utility
package utility

import "time"

type Speed = time.Duration

func NewSpeed() Speed {
	return 100
}

func SpeedUp(s Speed) Speed {
	if s > 50 {
		s -= 3
	}
	return s
}
