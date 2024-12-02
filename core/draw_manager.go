package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	MinCameraZoom = 0.25
	MaxCameraZoom = 4.0
)

type DrawManager struct {
	windowWidth  float64
	windowHeight float64
	cameraX      float64
	cameraY      float64
	cameraZoom   float64
	coordScale   float64
	renderDest   *ebiten.Image
}

func NewDrawManager() DrawManager {
	return DrawManager{
		windowWidth:  1,
		windowHeight: 1,
		cameraZoom:   1.0,
	}
}

func (dm *DrawManager) DrawTo(dest *ebiten.Image) {
	dm.renderDest = dest
	newWindowWidth := float64(dest.Bounds().Dx())
	newWindowHeight := float64(dest.Bounds().Dy())

	dm.windowWidth, dm.windowHeight = newWindowWidth, newWindowHeight
}

func (dm *DrawManager) DirectlyDraw(img *ebiten.Image, op *ebiten.DrawImageOptions) {
	dm.renderDest.DrawImage(img, op)
}

func (dm *DrawManager) Draw(image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(dm.cameraZoom, dm.cameraZoom)                            // size
	op.GeoM.Translate(dm.windowWidth/2, dm.windowHeight/2)                 // center
	op.GeoM.Translate(-dm.cameraX*dm.cameraZoom, dm.cameraY*dm.cameraZoom) // camera
	op.GeoM.Translate(x*dm.cameraZoom, -y*dm.cameraZoom)                   // position

	dm.renderDest.DrawImage(image, op)
}

func (dm *DrawManager) DrawUncentered(image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(dm.cameraZoom, dm.cameraZoom)                            // size
	op.GeoM.Translate(-dm.cameraX*dm.cameraZoom, dm.cameraY*dm.cameraZoom) // camera
	op.GeoM.Translate(x*dm.cameraZoom, -y*dm.cameraZoom)                   // position

	dm.renderDest.DrawImage(image, op)
}

func (dm DrawManager) VisibleRegion() Matrix2D {
	m := Matrix2D{
		x0: -(dm.windowWidth/dm.cameraZoom/2 - dm.cameraX),
		x1: (dm.windowWidth/dm.cameraZoom/2 + dm.cameraX),
		y0: -(dm.windowHeight/dm.cameraZoom/2 - dm.cameraY),
		y1: (dm.windowHeight/dm.cameraZoom/2 + dm.cameraY),
	}

	return m

}

func (dm *DrawManager) PositionCamera(x, y float64) {
	// TODO this is probably kinda ehhhhhhhhhhh (the right side of the expression is for players to be actually centered)
	dm.cameraX = x*dm.coordScale + (dm.coordScale / 2)
	// FIXME weird???
	dm.cameraY = y*dm.coordScale - (dm.coordScale / 2)
}

func (dm *DrawManager) Zoom(factor float64) {
	dm.cameraZoom = ClampFloat(factor, MinCameraZoom, MaxCameraZoom)
	dm.windowWidth *= (1 / dm.cameraZoom)
	dm.windowHeight *= (1 / dm.cameraZoom)

}

func (dm *DrawManager) ZoomIn() {
	if MinCameraZoom > dm.cameraZoom {
		return
	}
	if dm.cameraZoom > 1.0 {
		dm.cameraZoom = float64(int(dm.cameraZoom)) - 1.0
		return
	}
	dm.cameraZoom /= 2
}

func (dm *DrawManager) ZoomOut() {
	if MaxCameraZoom < dm.cameraZoom {
		return
	}
	if dm.cameraZoom > 0.5 && 1.0 > dm.cameraZoom {
		dm.cameraZoom = 1.0
		return
	}
	dm.cameraZoom += 1.0
}
