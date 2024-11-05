package core

import "github.com/hajimehoshi/ebiten/v2"

type WindowManager struct {
	window_width  float64
	window_height float64
	camera_x      float64
	camera_y      float64
	renderDest    *ebiten.Image
	layers        []*ebiten.Image
	layers_amount int
}

func NewWindowManager(layers_amount int) WindowManager {
	return WindowManager{
		layers_amount: layers_amount,
	}
}

func (w *WindowManager) RenderTo(dest *ebiten.Image) {
	w.renderDest = dest
	new_window_width := float64(dest.Bounds().Dx())
	new_window_height := float64(dest.Bounds().Dy())
	w.window_width, w.window_height = new_window_width, new_window_height

	if new_window_width != w.window_width || new_window_height != w.window_height {
		return
	}

	layers := make([]*ebiten.Image, w.layers_amount)
	for i := range layers {
		layers[i] = ebiten.NewImage(int(w.window_width), int(w.window_height))
	}
	w.layers = layers
}

func (w *WindowManager) PositionCamera(x, y float64) {
	w.camera_x = x
	w.camera_y = y
}

func (w *WindowManager) DrawImage(image *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(w.window_width/2, w.window_height/2)
	op.GeoM.Translate(-w.camera_x, -w.camera_y)
	op.GeoM.Translate(x, y)
	w.renderDest.DrawImage(image, op)
}

func (w *WindowManager) VisibleRegion() Rect {
	return NewRect(
		w.camera_x-w.window_width/2,
		w.camera_y-w.window_height/2,
		w.camera_x+w.window_width/2,
		w.camera_y+w.window_height/2,
	)
}
