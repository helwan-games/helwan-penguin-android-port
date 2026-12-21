package com.helwan.penguin

import android.content.Context
import android.graphics.Color
import android.os.Bundle
import android.util.Log
import android.widget.TextView
import android.view.Gravity
import android.view.View
import android.widget.FrameLayout
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.google.android.gms.ads.AdRequest
import com.google.android.gms.ads.AdSize
import com.google.android.gms.ads.AdView
import com.google.android.gms.ads.FullScreenContentCallback
import com.google.android.gms.ads.LoadAdError
import com.google.android.gms.ads.MobileAds
import com.google.android.gms.ads.AdError
import com.google.android.gms.ads.interstitial.InterstitialAd
import com.google.android.gms.ads.interstitial.InterstitialAdLoadCallback
import com.helwan.penguin.engine.bridge.AdBridge
import com.helwan.penguin.engine.bridge.Bridge
import com.helwan.penguin.engine.bridge.EbitenView

class MainActivity : AppCompatActivity(), AdBridge {

    // Google's official TEST ad units. Replace with your own after AdMob approval.
    private val bannerId = "ca-app-pub-3940256099942544/6300978111"
    private val interstitialId = "ca-app-pub-3940256099942544/1033173712"

    private lateinit var ebitenView: EbitenView
    private lateinit var errorView: TextView

    // Ebitengine swallows game errors silently (black screen). Show them instead.
    private inner class SafeEbitenView(ctx: Context) : EbitenView(ctx) {
        override fun onErrorOnGameUpdate(e: Exception) {
            Log.e("HelwanPenguin", "Game error", e)
            runOnUiThread {
                errorView.text = "GAME ERROR:\n" + Log.getStackTraceString(e)
                errorView.visibility = View.VISIBLE
            }
        }
    }
    private lateinit var bannerView: AdView
    private var interstitial: InterstitialAd? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        // Immersive fullscreen
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, window.decorView).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior =
                WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }

        // Must happen BEFORE the game starts rendering.
        Bridge.setDataDir(filesDir.absolutePath)
        Bridge.setAdBridge(this)

        val root = FrameLayout(this)

        errorView = TextView(this).apply {
            setTextColor(Color.WHITE)
            setBackgroundColor(Color.argb(220, 120, 0, 0))
            textSize = 11f
            setPadding(16, 16, 16, 16)
            visibility = View.GONE
        }

        bannerView = AdView(this).apply {
            setAdSize(AdSize.BANNER)
            adUnitId = bannerId
            visibility = View.GONE
        }

        // Attach the root to the Activity before creating EbitenView.
        // Ebiten's mobile loop can otherwise observe a 0x0 view during startup.
        setContentView(root)

        ebitenView = SafeEbitenView(this)
        root.addView(
            ebitenView,
            FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT
            )
        )
        root.addView(
            errorView,
            FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT
            )
        )
        root.addView(
            bannerView,
            FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT,
                FrameLayout.LayoutParams.WRAP_CONTENT,
                Gravity.BOTTOM or Gravity.CENTER_HORIZONTAL
            )
        )

        // TODO before release in EU/UK: show the consent form with Google's
        // UMP SDK (UserMessagingPlatform) BEFORE calling initialize().
        MobileAds.initialize(this) {
            bannerView.loadAd(AdRequest.Builder().build())
            loadInterstitial()
        }
    }

    private fun loadInterstitial() {
        InterstitialAd.load(
            this, interstitialId, AdRequest.Builder().build(),
            object : InterstitialAdLoadCallback() {
                override fun onAdLoaded(ad: InterstitialAd) { interstitial = ad }
                override fun onAdFailedToLoad(error: LoadAdError) { interstitial = null }
            })
    }

    // ---- called from Go (game thread) -> hop to the UI thread ----

    override fun showInterstitial() {
        runOnUiThread {
            val ad = interstitial
            if (ad == null) { loadInterstitial(); return@runOnUiThread }
            ad.fullScreenContentCallback = object : FullScreenContentCallback() {
                override fun onAdDismissedFullScreenContent() {
                    interstitial = null; loadInterstitial()
                }
                override fun onAdFailedToShowFullScreenContent(e: AdError) {
                    interstitial = null; loadInterstitial()
                }
            }
            ad.show(this)
        }
    }

    override fun setBannerVisible(visible: Boolean) {
        runOnUiThread {
            bannerView.visibility = if (visible) View.VISIBLE else View.GONE
        }
    }

    override fun onPause() { super.onPause(); ebitenView.suspendGame(); bannerView.pause() }
    override fun onResume() { super.onResume(); ebitenView.resumeGame(); bannerView.resume() }
    override fun onDestroy() { bannerView.destroy(); super.onDestroy() }
}
