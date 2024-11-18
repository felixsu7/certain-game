package core

import (
	"image"
	_ "image/png"
	"io/fs"
	"log"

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

func (am *AssetManager) Image(name string) *ebiten.Image {
	rawFile, err := am.fs.Open("assets/images/" + name + ".png")
	if err != nil {
		log.Println(err)

		return nil
	}

	rawImage, _, err := image.Decode(rawFile)
	if err != nil {
		log.Println(err)

		return nil
	}

	am.cache[name] = ebiten.NewImageFromImage(rawImage)

	return am.cache[name]
}
