package sparseset

// EntityPool is the ID allocator and lifecycle manager. It creates unique
// Entity handles when objects are created, recycles those index slots when
// objects are destroyed, and checks whether a handle still refers to a
// living entity.
type EntityPool struct {
	generations []uint16
	freeIndices []uint16
}

// NewEntityPool initializes and returns a pointer to a new EntityPool
// with the specified initial capacity.
func NewEntityPool(initialCap int) *EntityPool {
	return &EntityPool{
		generations: make([]uint16, 0, initialCap),
		freeIndices: make([]uint16, 0, initialCap),
	}
}

// Spawn generates a new [Entity] from the pool. It will panic if the
// pool of entity handles has been exhausted. This will only occur if there
// are already 65,536 living (or simultaneously active) entities and we try
// to [EntityPool.Spawn] a new entity.
func (p *EntityPool) Spawn() Entity {
	if len(p.freeIndices) > 0 {
		idx := p.freeIndices[0]
		copy(p.freeIndices, p.freeIndices[1:])
		p.freeIndices = p.freeIndices[:len(p.freeIndices)-1]

		return NewEntity(idx, p.generations[idx])
	}

	if len(p.generations) >= MaxEntities {
		panic("entity pool exhausted")
	}

	idx := uint16(len(p.generations))
	gen := uint16(1)
	p.generations = append(p.generations, gen)
	return NewEntity(idx, gen)
}

// Free is called at the end of the [Entity] life cycle so that the
// [EntityPool] can reclaim the handle to be used again.
func (p *EntityPool) Free(e Entity) {
	if !p.IsAlive(e) {
		return
	}
	idx := e.Index()
	p.generations[idx]++
	if p.generations[idx] == 0 {
		p.generations[idx] = 1
	}
	p.freeIndices = append(p.freeIndices, idx)
}

// IsAlive returns true if the given [Entity] is currently alive and
// false otherwise.
func (p *EntityPool) IsAlive(e Entity) bool {
	idx := int(e.Index())
	return e != NullEntity && idx < len(p.generations) && p.generations[idx] == e.Generation()
}
