// Package utility
package utility

import "time"

type Timer struct {
	curr time.Duration
	org  time.Duration
}

func NewTimer() *Timer {
	return &Timer{
		120 * time.Second,
		120 * time.Second,
	}
}

func (t *Timer) LevelTimeUp() {
	if t.org > 20*time.Second {
		t.org -= 5 * time.Second
	}
	t.curr = t.org
}
func (t *Timer) ReduceCurrTime(subt time.Duration) {
	t.curr -= subt
}
func (t *Timer) GetCurTimer() time.Duration {
	return t.curr
}

func (t *Timer) GetOrgTimer() time.Duration {
	return t.org
}
