package core

/*
	EntityKind First 48 bits are misc data (split into 3 fields of 2 bytes), middle 8 bits is the major kind, and last 8 bits is the minor kind.

You apply the mask first then shift it
*/
type EntityKind uint64

const (
	EntityKindMiscMaskFirst  EntityKind = 0xFFFF_0000_0000_00_00
	EntityKindMiscMaskSecond EntityKind = 0x0000_FFFF_0000_00_00
	EntityKindMiscMaskThird  EntityKind = 0x0000_0000_FFFF_00_00
	EntityKindMinorMask      EntityKind = 0x0000_0000_0000_00_FF
	EntityKindMajorMask      EntityKind = 0x0000_0000_0000_FF_00

	EntityKindMiscShiftFirst  int = 48
	EntityKindMiscShiftSecond int = 32
	EntityKindMiscShiftThird  int = 16
	EntityKindMinorShift      int = 0
	EntityKindMajorShift      int = 8

	EntityKindUnknown EntityKind = 0x0000_0000_0000_00_00

	EntityKindPlayer     EntityKind = 0x01_00
	EntityKindPlayerRed  EntityKind = EntityKindPlayer + 1
	EntityKindPlayerPink EntityKind = EntityKindPlayer + 2
	EntityKindPlayerBlue EntityKind = EntityKindPlayer + 3
	EntityKindPlayerCyan EntityKind = EntityKindPlayer + 4

	EntityKindNPC     EntityKind = 0x02_00
	EntityKindNPCRed  EntityKind = EntityKindNPC + 1
	EntityKindNPCPink EntityKind = EntityKindNPC + 2
	EntityKindNPCBlue EntityKind = EntityKindNPC + 3
	EntityKindNPCCyan EntityKind = EntityKindNPC + 4
)
