package core

// TileID First 16 bits is the misc data, middle 8 is the tileset, last 8 is the tile itself, you apply the mask first then shift it

type TileID uint32

const TileZero = 0x0000_00_00

const (
	TileIDTSetMask  TileID = 0x0000_FF_00
	TileIDTileMask  TileID = 0x0000_00_FF
	TileIDTMiscMask TileID = 0xFFFF_00_00

	TileIDSetShift  int = 8
	TileIDTileShift int = 0
	TileIDMiscShift int = 16

	TileIDSetMain TileID = 0x0000_01_00
)

type TileRegion struct {
	topLeftX    int
	topLeftY    int
	bottomLeftX int
	bottomLeftY int
	tiles       []TileID
}
