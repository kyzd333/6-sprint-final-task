package service

import (
	"errors"

	"app/pkg/morse"
)

var (
	ErrEmptyData = errors.New("empty input data")
)

// Convert Morse to Text or Text to Morse
// depend on input data
func Convert(data string) (string, error) {
	if len(data) == 0 {
		return "", ErrEmptyData
	}

	isMorse := true
	for _, ch := range data {
		if ch != ' ' && ch != '-' && ch != '.' {
			isMorse = false
			break
		}
	}

	if isMorse {
		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}
