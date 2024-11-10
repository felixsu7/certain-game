package core

import (
	"image"
	_ "image/png"
	"io/fs"

	"github.com/hajimehoshi/ebiten/v2"
)

type AssetManager struct {
	fs    fs.FS
	store map[string]*ebiten.Image
}

func NewAssetManager(fs fs.FS) AssetManager {
	return AssetManager{
		fs:    fs,
		store: make(map[string]*ebiten.Image),
	}
}

func (am *AssetManager) Image(path string) *ebiten.Image {
	raw_file, err := am.fs.Open(path)
	if err != nil {
		panic(err)
	}

	raw_image, _, err := image.Decode(raw_file)
	if err != nil {
		panic(err)
	}

	am.store[path] = ebiten.NewImageFromImage(raw_image)
	return am.store[path]
}
