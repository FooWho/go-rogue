package sparseset

// Entity is a 32 bit unsigned integer used as a handle to an entity. The
// lower 16 bits are the entity index. The upper 16 bits are the generation.
// The first generation is generation 1. There is no generation 0. This
// preserves 0 as the [NullEntity]. An [Entity] is valid as long as the handle
// is not the [NullEntity]. An [Entity] is alive if we still need to be
// tracking its components. An [Entity] is dead if we no longer need to track
// its components and we want to reclaim the handle. An [Entity] is stale
// when some other [Entity] is holding onto a handle that has either been
// returned to the pool or has been returned to the pool and subsequently
// reassigned.
type Entity uint32

const (
	NullEntity  Entity = 0
	MaxEntities        = 1 << indexBits

	indexBits = 16
	indexMask = (1 << indexBits) - 1
)

// NewEntity generates an entity handle with the specified index and
// generation.
func NewEntity(index, gen uint16) Entity {
	return Entity(uint32(gen)<<indexBits | uint32(index))
}

// Index returns the index (the lower 16 bits) of an entity handle.
func (e Entity) Index() uint16 {
	return uint16(e & indexMask)
}

// Generation returns the generation (the upper 16 bits) of an entity handle.
func (e Entity) Generation() uint16 {
	return uint16(e >> indexBits)
}

// IsValid returns true if the entity handle e is potentially valid (it has a
// non-zero generation). This doesn't necessarily mean the handle is currently
// being used, just that the handle is valid.
func (e Entity) IsValid() bool {
	return e.Generation() > 0
}
