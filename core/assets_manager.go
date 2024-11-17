package core

import (
	"image"
	_ "image/png"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
)

type AssetManager struct {
	fs    fs.FS
	cache map[string]*ebiten.Image
}

func NewAssetManager(fs fs.FS) AssetManager {
	return AssetManager{
		fs:    fs,
		cache: make(map[string]*ebiten.Image),
	}
}

func (am *AssetManager) Spritesheet(name string) *ebiten.Image {
	rawFile, err := am.fs.Open("assets/spritesheets/" + name + ".png")
	if err != nil {
		panic(err)
	}

	rawImage, _, err := image.Decode(rawFile)
	if err != nil {
		panic(err)
	}

	am.cache[name] = ebiten.NewImageFromImage(rawImage)
	return am.cache[name]
}
