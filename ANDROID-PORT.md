# Android port - what was added

New:   internal/input (touch buttons), internal/ads (when to show ads),
       bridge/ (ebitenmobile entry), android/ (Android Studio project), build-android.sh
Edited: internal/game/game.go, internal/game/helpers.go,
        internal/player/player.go, internal/progress/save.go

Steps: copy these files over the project root, run ./build-android.sh,
open android/ in Android Studio, run on a phone.
Desktop still works: go run ./cmd/helwan-penguin
