package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	MinCameraZoom = 0.25
	MaxCameraZoom = 4.0
)

type GraphicsManager struct {
	WindowWidth  float64
	WindowHeight float64
	CameraX      float64
	CameraY      float64
	CameraZoom   float64
}

func NewGraphicsManager() GraphicsManager {
	return GraphicsManager{
		WindowWidth:  1,
		WindowHeight: 1,
		CameraZoom:   1.0,
	}
}

/*
func (dm *DrawManager) DrawTo(dest *ebiten.Image) {
	dm.renderDest = dest
	newWindowWidth := float64(dest.Bounds().Dx())
	newWindowHeight := float64(dest.Bounds().Dy())

	dm.windowWidth, dm.windowHeight = newWindowWidth, newWindowHeight
}
*/

func (dm *GraphicsManager) Draw(screen *ebiten.Image, image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(dm.CameraZoom, dm.CameraZoom)                            // size
	op.GeoM.Translate(dm.WindowWidth/2, dm.WindowHeight/2)                 // center
	op.GeoM.Translate(-dm.CameraX*dm.CameraZoom, dm.CameraY*dm.CameraZoom) // camera
	op.GeoM.Translate(x*dm.CameraZoom, -y*dm.CameraZoom)                   // position

	screen.DrawImage(image, op)
}

func (dm *GraphicsManager) DrawUncentered(screen *ebiten.Image, image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(dm.CameraZoom, dm.CameraZoom)                            // size
	op.GeoM.Translate(-dm.CameraX*dm.CameraZoom, dm.CameraY*dm.CameraZoom) // camera
	op.GeoM.Translate(x*dm.CameraZoom, -y*dm.CameraZoom)                   // position

	screen.DrawImage(image, op)
}

func (dm GraphicsManager) VisibleRegion() Matrix2D {
	m := Matrix2D{
		X0: -(dm.WindowWidth/dm.CameraZoom/2 - dm.CameraX),
		X1: (dm.WindowWidth/dm.CameraZoom/2 + dm.CameraX),
		Y0: -(dm.WindowHeight/dm.CameraZoom/2 - dm.CameraY),
		Y1: (dm.WindowHeight/dm.CameraZoom/2 + dm.CameraY),
	}

	return m

}

func (dm *GraphicsManager) PositionCamera(x, y float64) {
	// TODO this is probably kinda ehhhhhhhhhhh (the right side of the expression is for players to be actually centered)
	dm.CameraX = x*TileSize + (TileSize / 2)
	dm.CameraY = y*TileSize - (TileSize / 2)
}

func (dm *GraphicsManager) Zoom(factor float64) {
	dm.CameraZoom = ClampFloat(factor, MinCameraZoom, MaxCameraZoom)
	dm.WindowWidth *= (1 / dm.CameraZoom)
	dm.WindowHeight *= (1 / dm.CameraZoom)

}

func (dm *GraphicsManager) ZoomIn() {
	if MinCameraZoom > dm.CameraZoom {
		return
	}
	if dm.CameraZoom > 1.0 {
		dm.CameraZoom = float64(int(dm.CameraZoom)) - 1.0
		return
	}
	dm.CameraZoom /= 2
}

func (dm *GraphicsManager) ZoomOut() {
	if MaxCameraZoom < dm.CameraZoom {
		return
	}
	if dm.CameraZoom > 0.5 && 1.0 > dm.CameraZoom {
		dm.CameraZoom = 1.0
		return
	}
	dm.CameraZoom += 1.0
}
