package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	MinCameraZoom = 0.125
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

func (gm *GraphicsManager) Draw(screen, image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(gm.CameraZoom, gm.CameraZoom)                            // size
	op.GeoM.Translate(gm.WindowWidth/2, gm.WindowHeight/2)                 // center
	op.GeoM.Translate(-gm.CameraX*gm.CameraZoom, gm.CameraY*gm.CameraZoom) // camera
	op.GeoM.Translate(x*gm.CameraZoom, -y*gm.CameraZoom)                   // position

	screen.DrawImage(image, op)
}

func (gm *GraphicsManager) DrawUncentered(screen, image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(gm.CameraZoom, gm.CameraZoom)                            // size
	op.GeoM.Translate(-gm.CameraX*gm.CameraZoom, gm.CameraY*gm.CameraZoom) // camera
	op.GeoM.Translate(x*gm.CameraZoom, -y*gm.CameraZoom)                   // position

	screen.DrawImage(image, op)
}

func (gm GraphicsManager) VisibleRegion() Matrix2D {
	m := Matrix2D{
		X0: -(gm.WindowWidth/gm.CameraZoom/2 - gm.CameraX),
		X1: (gm.WindowWidth/gm.CameraZoom/2 + gm.CameraX),
		Y0: -(gm.WindowHeight/gm.CameraZoom/2 - gm.CameraY),
		Y1: (gm.WindowHeight/gm.CameraZoom/2 + gm.CameraY),
	}

	return m
}

func (gm *GraphicsManager) PositionCamera(x, y float64) {
	// TODO this is probably kinda ehhhhhhhhhhh (the right side of the expression is for players to be actually centered)
	gm.CameraX = x*TileSize + (TileSize / 2)
	gm.CameraY = y*TileSize - (TileSize / 2)
}

func (gm *GraphicsManager) Zoom(factor float64) {
	gm.CameraZoom = ClampFloat(factor, MinCameraZoom, MaxCameraZoom)
	gm.WindowWidth *= (1 / gm.CameraZoom)
	gm.WindowHeight *= (1 / gm.CameraZoom)
}

func (gm *GraphicsManager) ZoomIn() {
	if MinCameraZoom > gm.CameraZoom {
		return
	}
	if gm.CameraZoom > 1.0 {
		gm.CameraZoom = float64(int(gm.CameraZoom)) - 1.0
		return
	}
	gm.CameraZoom /= 2
}

func (gm *GraphicsManager) ZoomOut() {
	if MaxCameraZoom < gm.CameraZoom {
		return
	}
	if gm.CameraZoom > 0.5 && 1.0 > gm.CameraZoom {
		gm.CameraZoom = 1.0
		return
	}
	gm.CameraZoom += 1.0
}

func (gm *GraphicsManager) ScreenToWorld(x, y int) (float64, float64) {
	return (((float64(x) - gm.WindowWidth/2) / gm.CameraZoom) + gm.CameraX) / 16, (-((float64(y) - gm.WindowHeight/2) / gm.CameraZoom) + gm.CameraY) / 16
}
