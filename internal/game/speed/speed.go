// Package speed
package speed

import "time"

type Speed = time.Duration

func New() Speed {
	return 100
}

func SpeedUp(s Speed) Speed {
	if s > 50 {
		s -= 3
	}
	return s
}
