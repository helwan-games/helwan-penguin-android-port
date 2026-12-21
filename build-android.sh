#!/usr/bin/env bash
# Requirements: Go 1.23+, Android SDK + NDK (ANDROID_HOME / ANDROID_NDK_HOME set), JDK 17.
set -euo pipefail
go install github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@v2.8.8
go mod tidy
ebitenmobile bind -target android -androidapi 23 \
  -javapkg com.helwan.penguin.engine \
  -o android/app/libs/helwan.aar ./bridge
echo "Done. Open the android/ folder in Android Studio and press Run."
