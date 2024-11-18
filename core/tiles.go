package core

// TileID First 8 bits is the tileset, middle 8 is the tile itself, last 16 is the misc data
type TileID uint32

const TileZero = 0x00_00_0000
