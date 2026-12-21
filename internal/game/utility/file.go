// Package utility
package utility

import (
	"errors"
	"os"
	"strconv"
)

const PATH = ".goSnakeMaxScore"

func getPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		os.Exit(1)
	}
	return home + "/" + PATH
}

func GetMaxScore() int {
	maxScore, readErr := os.ReadFile(getPath())
	if errors.Is(readErr, os.ErrNotExist) {
		UpdateMaxScore(0)
		return 0
	}
	val, err := strconv.Atoi(string(maxScore))
	if err != nil {
		os.Exit(1)
	}
	return val
}

func UpdateMaxScore(maxScore int) {
	if err := os.WriteFile(getPath(), []byte(strconv.Itoa(maxScore)), 0o755); err != nil {
		os.Exit(1)
	}
}
