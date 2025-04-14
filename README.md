# Certain Game

A top-down 2D "game", written in Go using Ebitengine, it is just a hobby project of mine.

## Building

### For Desktop

TODO

### For Android:

- Setup the Android SDK and NDK so you can build android projects, can't really point to a good resource other than using Android Studio. (i can't use it)
- Install ebitenmobile: `go install github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@latest`
- `ebitenmobile bind -target android -javapkg com.felixsu7.certaingame -o ./mobile/android/certaingame/certaingame.aar .` (in the project root directory)
- `cd mobile/android`
- `./gradlew assemble` (or any build command)

- [Ebitengine's Document on Mobile](https://ebitengine.org/en/documents/mobile.html)
- [go-inovation](https://github.com/hajimehoshi/go-inovation) has been used as the reference.

### For Web:

- [Ebitengine's Document on Webassembly](https://ebitengine.org/en/documents/webassembly.html)
- You can also use [Air](https://github.com/air-verse/air) to easily serve the web version to localhost with auto-build-on-change, there is an .air.toml in the root directory of the project; [darkhttpd](https://github.com/emikulic/darkhttpd) is a dependancy when doing it this way, but it could be removed in the future.

## Project Structure

- main\_\*.go: The main entrypoints of the game, this is where core code and platform-specific code meets.
- core/: Core logics, considered as the "engine" of the game.
- core/web/: Resources for the webassembly build.
- core/fastnoise/: For generating noise used by the worldgen. [FastNoiseLite](https://github.com/Auburn/FastNoiseLite/tree/master/Go)
- game/: The actual game code.
- game/assets/: The assets and resources for the actual game itself.
- mobile/: For mobile builds.
