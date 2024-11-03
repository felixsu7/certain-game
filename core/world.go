package core

type Tile struct {
	tile int
}

type World struct {
	tiles  []Tile
	player Actor
}
