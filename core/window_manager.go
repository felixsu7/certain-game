package core

import (
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	DEFAULT_WINDOW_WIDTH  = 1
	DEFAULT_WINDOW_HEIGHT = 1

	MIN_CAMERA_ZOOM = 0.1
	MAX_CAMERA_ZOOM = 10.0

	DEFAULT_LAYER_AMOUNT = 2

	WINDOW_HEIGHT = 240.0
)

type WindowManager struct {
	window_width  float64
	window_height float64
	camera_x      float64
	camera_y      float64
	camera_zoom   float64
	renderDest    *ebiten.Image
	sprites       *SpriteManager
}

func NewWindowManager(sm *SpriteManager) WindowManager {
	return WindowManager{
		window_width:  DEFAULT_WINDOW_WIDTH,
		window_height: DEFAULT_WINDOW_HEIGHT,
		camera_zoom:   1.0,
		sprites:       sm,
	}
}

func (w *WindowManager) RenderTo(dest *ebiten.Image) {
	w.renderDest = dest
	new_window_width := float64(dest.Bounds().Dx())
	new_window_height := float64(dest.Bounds().Dy())

	w.window_width, w.window_height = new_window_width, new_window_height

}

func (w *WindowManager) PositionCamera(x, y float64) {
	w.camera_x = x
	w.camera_y = y
}

func (w *WindowManager) Zoom(factor float64) {
	w.camera_zoom = ClampFloat(factor, MIN_CAMERA_ZOOM, MAX_CAMERA_ZOOM)
	w.window_width = w.window_width * (1 / w.camera_zoom)   //, w.raw_window_width, 2048)
	w.window_height = w.window_height * (1 / w.camera_zoom) //, w.raw_window_height, 2048)

}

func (w *WindowManager) DrawImage(image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w.camera_zoom, w.camera_zoom)
	op.GeoM.Translate(w.window_width/2, w.window_height/2)
	op.GeoM.Translate(-w.camera_x*w.camera_zoom, -w.camera_y*w.camera_zoom)
	op.GeoM.Translate(x*w.camera_zoom, y*w.camera_zoom)

	w.renderDest.DrawImage(image, op)
}

/*
func (w *WindowManager) Draw(dest *ebiten.Image) {
	//	w.RenderTo(dest)
	texture := ebiten.NewImage(int(w.window_width), int(w.window_height))
	op := &ebiten.DrawImageOptions{}
	// TODO make zooming better
	x := w.raw_window_width / w.window_width
	y := w.raw_window_height / w.window_height

	//op.GeoM.Scale(x, y)

	//	op.GeoM.Translate(-(w.raw_window_width-w.window_width)/2, -(w.raw_window_height-w.window_height)/2)

	for _, layer := range w.layers {
		texture.DrawImage(layer, op)
		layer.Clear()
	}

	texture_op := &ebiten.DrawImageOptions{}
	//	op.GeoM.Scale(w.window_width/w.raw_window_width, w.window_height/w.raw_window_height)
	//op.GeoM.Skew(w.camera_zoom, w.camera_zoom)
	texture_op.GeoM.Scale(float64(dest.Bounds().Dx())/w.raw_window_width, float64(dest.Bounds().Dy())/w.raw_window_height)

	texture_op.GeoM.Scale(x, y)

	dest.DrawImage(texture, texture_op)

	w.first_draw = false
}
*/

func (w WindowManager) VisibleRegion() Matrix2D {
	m := Matrix2D{
		x0: -(w.window_width/w.camera_zoom/2 - w.camera_x),
		x1: (w.window_width/w.camera_zoom/2 + w.camera_x),
		y0: -(w.window_height/w.camera_zoom/2 - w.camera_y),
		y1: (w.window_height/w.camera_zoom/2 + w.camera_y),
	}

	return m

}
