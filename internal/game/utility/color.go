// Package utility
package utility

import "charm.land/tone"

type ColorTrack struct {
	tracker int
}

var Colors []tone.Key = []tone.Key{
	tone.Hazy,
	tone.Blush,
	tone.Bok,
	tone.Salt,
	tone.Uni,
	tone.Sardine,
	tone.Lichen,
	tone.Mauve,
	tone.Tuna,
	tone.Yam,
	tone.Cheeky,
}

func (t *ColorTrack) GetNextColor() tone.Key {
	color := Colors[t.tracker%len(Colors)]
	t.tracker++
	return color
}

func NewColorTracker() *ColorTrack {
	return &ColorTrack{
		tracker: 2,
	}
}
