// Package ads decides WHEN to show ads. The ads themselves are shown by the
// Android side (AdMob) through the Provider interface.
package ads

import "time"

type Provider interface {
	ShowInterstitial()
	SetBannerVisible(visible bool)
}

const (
	minGap         = 90 * time.Second // never closer than this
	levelsPerAd    = 2                // after every 2nd completed level
	gameOversPerAd = 2                // after every 2nd game over
)

var (
	provider    Provider
	lastShown   = time.Now()
	levels      int
	gameOvers   int
	bannerShown bool
	bannerKnown bool
)

func SetProvider(p Provider) { provider = p }

func ready() bool { return provider != nil && time.Since(lastShown) >= minGap }

func show() {
	provider.ShowInterstitial()
	lastShown = time.Now()
}

// OnLevelComplete: natural pause, best spot for an interstitial.
func OnLevelComplete() {
	levels++
	if levels >= levelsPerAd && ready() {
		levels = 0
		show()
	}
}

// OnGameOver: second best spot.
func OnGameOver() {
	gameOvers++
	if gameOvers >= gameOversPerAd && ready() {
		gameOvers = 0
		show()
	}
}

// SetBanner shows the banner only outside gameplay, so it never covers the
// touch buttons and never causes accidental clicks.
func SetBanner(visible bool) {
	if provider == nil || (bannerKnown && bannerShown == visible) {
		return
	}
	bannerKnown, bannerShown = true, visible
	provider.SetBannerVisible(visible)
}
