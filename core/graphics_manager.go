package core

import (
	"log"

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

func (gm *GraphicsManager) WorldDraw(screen, image *ebiten.Image, tileX, tileY float64) {
	isoTile := WorldToScreen(Vector2D{tileX * gm.CameraZoom, tileY * gm.CameraZoom})
	isoCamera := WorldToScreen(Vector2D{gm.CameraX * gm.CameraZoom, gm.CameraY * gm.CameraZoom})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(gm.CameraZoom, gm.CameraZoom)            // size
	op.GeoM.Translate(gm.WindowWidth/2, gm.WindowHeight/2) // center
	op.GeoM.Translate(-isoCamera.X, -isoCamera.Y)          // camera
	op.GeoM.Translate(isoTile.X, isoTile.Y)                // position

	screen.DrawImage(image, op)
}

func (gm *GraphicsManager) ScreenDraw(screen, image *ebiten.Image, tileX, tileY float64) {
	isoCamera := WorldToScreen(Vector2D{gm.CameraX * gm.CameraZoom, gm.CameraY * gm.CameraZoom})

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(gm.CameraZoom, gm.CameraZoom)                 // size
	op.GeoM.Translate(gm.WindowWidth/2, gm.WindowHeight/2)      // center
	op.GeoM.Translate(-isoCamera.X, -isoCamera.Y)               // camera
	op.GeoM.Translate(tileX*gm.CameraZoom, tileY*gm.CameraZoom) // position

	screen.DrawImage(image, op)
}

//
// func (gm *GraphicsManager) DrawUnanchored(screen, image *ebiten.Image, tileX, tileY float64) {
// 	op := &ebiten.DrawImageOptions{}
// 	op.GeoM.Scale(gm.CameraZoom, gm.CameraZoom)                           // size
// 	op.GeoM.Translate(gm.CameraX*gm.CameraZoom, gm.CameraY*gm.CameraZoom) // camera
// 	op.GeoM.Translate(tileX*gm.CameraZoom, tileY*gm.CameraZoom)           // position
//
// 	screen.DrawImage(image, op)
// }

func (gm *GraphicsManager) VisibleRegion() Matrix2x2 {
	X0 := -(gm.WindowWidth / gm.CameraZoom / 2)
	X1 := (gm.WindowWidth / gm.CameraZoom / 2)
	Y0 := -(gm.WindowHeight / gm.CameraZoom / 2)
	Y1 := (gm.WindowHeight / gm.CameraZoom / 2)

	iso0 := ScreenToWorld(Vector2D{X0, Y0})
	iso1 := ScreenToWorld(Vector2D{X1, Y1})

	m := Matrix2x2{
		iso0.X + gm.CameraX,
		iso1.X + gm.CameraX,
		iso0.Y + gm.CameraY,
		iso1.Y + gm.CameraY,
	}
	log.Println(m)
	return m
}

func (gm *GraphicsManager) PositionCamera(tileX, tileY float64) {
	// TODO this is probably kinda ehhhhhhhhhhh (the right side of the expression is for players to be actually centered)
	gm.CameraX = tileX
	gm.CameraY = tileY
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

func (gm *GraphicsManager) ScreenToWorld(screenX, screenY uint) (float64, float64) {
	fx, fy := float64(screenX), float64(screenY)
	fx, fy = fx-gm.WindowWidth/2, fy-gm.WindowHeight/2
	fx, fy = fx/gm.CameraZoom, fy/gm.CameraZoom

	iso := ScreenToWorld(Vector2D{fx, fy})
	iso.X += gm.CameraX
	iso.Y += gm.CameraY
	return iso.X, iso.Y
}
