package state

type Clocks struct {
	Revision          uint64
	AnimationRevision uint64
	LastLayoutRev     uint64
	LastScrollDigest  uint64
	LayoutValid       bool
}
