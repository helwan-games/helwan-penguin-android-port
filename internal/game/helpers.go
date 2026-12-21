package game

import (
	"strconv"

	"github.com/helwan-linux/helwan-penguin/internal/input"
)

func itoa(n int) string {
	return strconv.Itoa(n)
}

func inputMode(s State) input.Mode {
	switch s {
	case StatePlaying:
		return input.ModePlaying
	case StateMenu:
		return input.ModeMenu
	}
	return input.ModeOther
}
