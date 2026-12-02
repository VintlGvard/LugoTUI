package state

type Clocks struct {
	Revision          uint64
	ModelRev          uint64
	StructureRev      uint64
	AnimationRevision uint64
	Generation        uint64
	LastLayoutRev     uint64
	LastScrollDigest  uint64
	LayoutValid       bool
}
