// Package bridge is the Android entry point built by ebitenmobile.
package bridge

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/mobile"

	"github.com/helwan-linux/helwan-penguin/internal/ads"
	"github.com/helwan-linux/helwan-penguin/internal/game"
	"github.com/helwan-linux/helwan-penguin/internal/input"
	"github.com/helwan-linux/helwan-penguin/internal/progress"
)

// AdBridge is implemented in Kotlin (MainActivity).
type AdBridge interface {
	ShowInterstitial()
	SetBannerVisible(visible bool)
}

// SetDataDir must be called before the game starts (Context.filesDir).
func SetDataDir(dir string) { progress.SetBaseDir(dir) }

func SetAdBridge(b AdBridge) { ads.SetProvider(b) }

// lazyGame creates the real game on the first frame, after SetDataDir ran.
type lazyGame struct{ g *game.Game }

func (l *lazyGame) ensure() {
	if l.g == nil {
		l.g = game.New()
	}
}

func (l *lazyGame) Update() error {
	l.ensure()
	return l.g.Update()
}

func (l *lazyGame) Draw(screen *ebiten.Image) {
	l.ensure()
	l.g.Draw(screen)
}

func (l *lazyGame) Layout(w, h int) (int, int) {
	l.ensure()
	return l.g.Layout(w, h)
}

func init() {
	input.AlwaysShowTouchControls(true)
	mobile.SetGame(&lazyGame{})
}

// Dummy forces the package to be linked by ebitenmobile.
func Dummy() {}
