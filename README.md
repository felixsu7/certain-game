# Certain Game

A top-down 2D "game", written in Go using Ebitengine, it is just a hobby project of mine.

## Building

For Desktop and Mobile: TODO, currently not implemented properly.
For Web:

- (https://ebitengine.org/en/documents/webassembly.html)
- You can also use [Air](https://github.com/air-verse/air) to easily serve the web version to localhost, there is an .air.toml in the root directory of the project.

## Project Structure

- main\_\*.go: The main entrypoints of the game, this is where core code and platform-specific code meets.
- core/: Core logics, considered as the "engine" of the game.
- core/web/: Resources for the webassembly build.
- core/fastnoise/: For generating noise used by the worldgen. [FastNoiseLite](https://github.com/Auburn/FastNoiseLite/tree/master/Go)
- game/: The actual game code.
- game/assets/: The assets and resources for the actual game itself.
