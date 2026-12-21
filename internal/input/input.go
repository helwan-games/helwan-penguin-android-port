// Package input merges keyboard input with on-screen touch controls so the
// same game code works on desktop and on Android.
package input

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Mode int

const (
	ModePlaying Mode = iota // gameplay: held on-screen buttons
	ModeMenu                // title screen: arrows, difficulty, tap = Enter
	ModeOther               // pause / results / game over: tap = Enter
)

type button struct {
	x, y, w, h float64
	key        ebiten.Key
	label      string
}

var (
	playingButtons = []button{
		{20, 410, 110, 110, ebiten.KeyArrowLeft, "<"},
		{145, 410, 110, 110, ebiten.KeyArrowRight, ">"},
		{685, 410, 110, 110, ebiten.KeyF, "FIRE"},
		{820, 410, 120, 110, ebiten.KeySpace, "JUMP"},
		{880, 10, 70, 55, ebiten.KeyP, "II"},
	}
	menuButtons = []button{
		{20, 230, 110, 110, ebiten.KeyArrowLeft, "<"},
		{830, 230, 110, 110, ebiten.KeyArrowRight, ">"},
		{300, 90, 110, 50, ebiten.Key1, "EASY"},
		{425, 90, 110, 50, ebiten.Key2, "NORMAL"},
		{550, 90, 110, 50, ebiten.Key3, "HARD"},
	}

	virtual    = map[ebiten.Key]bool{}
	showTouch  bool // draw the overlay (always on Android, after first touch elsewhere)
	touchedOnce bool
)

// AlwaysShowTouchControls is called by the Android bridge.
func AlwaysShowTouchControls(v bool) { showTouch = v }

// IsKeyPressed is a drop-in replacement for ebiten.IsKeyPressed.
func IsKeyPressed(k ebiten.Key) bool {
	return ebiten.IsKeyPressed(k) || virtual[k]
}

func hit(b button, x, y int) bool {
	fx, fy := float64(x), float64(y)
	return fx >= b.x && fx <= b.x+b.w && fy >= b.y && fy <= b.y+b.h
}

// Update must run once at the start of every game frame.
func Update(mode Mode) {
	for k := range virtual {
		delete(virtual, k)
	}

	switch mode {
	case ModePlaying:
		for _, id := range ebiten.AppendTouchIDs(nil) {
			touchedOnce = true
			x, y := ebiten.TouchPosition(id)
			for _, b := range playingButtons {
				if hit(b, x, y) {
					virtual[b.key] = true
				}
			}
		}
	default:
		// Only fresh taps count, so a finger still held from gameplay does
		// not skip the results screen.
		for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
			touchedOnce = true
			x, y := ebiten.TouchPosition(id)
			handled := false
			if mode == ModeMenu {
				for _, b := range menuButtons {
					if hit(b, x, y) {
						virtual[b.key] = true
						handled = true
					}
				}
			}
			if !handled {
				virtual[ebiten.KeyEnter] = true
			}
		}
	}
}

// Draw paints the touch overlay on top of the frame.
func Draw(screen *ebiten.Image, mode Mode) {
	if !showTouch && !touchedOnce {
		return
	}
	var list []button
	switch mode {
	case ModePlaying:
		list = playingButtons
	case ModeMenu:
		list = menuButtons
	default:
		ebitenutil.DebugPrintAt(screen, "TAP TO CONTINUE", 400, 500)
		return
	}
	for _, b := range list {
		c := color.RGBA{255, 255, 255, 45}
		if virtual[b.key] {
			c = color.RGBA{255, 255, 255, 110}
		}
		ebitenutil.DrawRect(screen, b.x, b.y, b.w, b.h, c)
		ebitenutil.DebugPrintAt(screen, b.label,
			int(b.x+b.w/2)-len(b.label)*3, int(b.y+b.h/2)-8)
	}
}
