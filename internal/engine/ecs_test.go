package engine

import (
	"testing"
)

func testMap(cols, rows int) *GameMap {
	tiles := make([]*Tile, cols*rows)
	for i := range tiles {
		tiles[i] = floor
	}
	return &GameMap{
		cols:       cols,
		rows:       rows,
		tiles:      tiles,
		tileStates: make([]TileState, cols*rows),
	}
}

func TestMovementSystemMovesWalkableEntitiesAndClearsVelocity(t *testing.T) {
	world := NewWorld()
	gm := testMap(3, 2)
	gm.tiles[gm.GetIndex(Point{X: 2, Y: 0})] = wallHoriz

	moving := world.CreateEntity()
	world.Positions.Insert(moving, Position{X: 0, Y: 0})
	world.Velocities.Insert(moving, Velocity{X: 1, Y: 0})
	world.Viewsheds.Insert(moving, Viewshed{Dirty: false})

	blocked := world.CreateEntity()
	world.Positions.Insert(blocked, Position{X: 1, Y: 0})
	world.Velocities.Insert(blocked, Velocity{X: 1, Y: 0})
	world.PlayerControlled.Insert(blocked, PlayerControlled{})

	missingPosition := world.CreateEntity()
	world.Velocities.Insert(missingPosition, Velocity{X: 0, Y: 1})

	if err := world.MovementSystem(gm); err != nil {
		t.Fatalf("MovementSystem() error = %v", err)
	}
	if got := *world.Positions.Get(moving); got != (Position{X: 1, Y: 0}) {
		t.Errorf("moving position = %#v, want (1, 0)", got)
	}
	if !world.Viewsheds.Get(moving).Dirty {
		t.Error("moving should mark its viewshed dirty")
	}
	if got := *world.Positions.Get(blocked); got != (Position{X: 1, Y: 0}) {
		t.Errorf("blocked position = %#v, want (1, 0)", got)
	}
	if len(world.Messages) != 1 || world.Messages[0] != "Ouch! You walked into a wall!" {
		t.Errorf("messages = %#v, want one wall collision message", world.Messages)
	}
	if got := world.Velocities.Len(); got != 0 {
		t.Errorf("velocity count after movement = %d, want 0", got)
	}
}

func TestVisibilitySystemShowsOriginAndOpaqueWall(t *testing.T) {
	world := NewWorld()
	gm := testMap(5, 3)
	wall := Point{X: 2, Y: 1}
	behindWall := Point{X: 3, Y: 1}
	gm.tiles[gm.GetIndex(wall)] = wallHoriz

	entity := world.CreateEntity()
	world.Positions.Insert(entity, Position{X: 1, Y: 1})
	world.PlayerControlled.Insert(entity, PlayerControlled{})
	world.Viewsheds.Insert(entity, NewViewshed(3, TintDaylight))

	world.VisibilitySystem(gm)

	viewshed := world.Viewsheds.Get(entity)
	if viewshed.Dirty {
		t.Fatal("VisibilitySystem() should clear the dirty flag")
	}
	visible := make(map[Point]bool, len(viewshed.VisibleTiles))
	for _, point := range viewshed.VisibleTiles {
		visible[point] = true
	}
	if !visible[Point{X: 1, Y: 1}] || !visible[wall] {
		t.Fatal("viewshed should contain its origin and the visible opaque wall")
	}
	if visible[behindWall] {
		t.Fatal("opaque wall should block the tile directly behind it")
	}
	if !gm.IsVisible(wall) || !gm.IsExplored(wall) {
		t.Fatal("player-visible tiles should update map visibility and exploration")
	}
	if gm.IsVisible(behindWall) {
		t.Fatal("tile hidden behind wall should not be marked visible")
	}
}

func TestDestroyEntityRemovesComponentsAndInvalidatesHandle(t *testing.T) {
	world := NewWorld()
	entity := world.CreateEntity()
	world.Positions.Insert(entity, Position{X: 2, Y: 3})
	world.Names.Insert(entity, "test")

	world.DestroyEntity(entity)
	if world.Positions.Has(entity) || world.Names.Has(entity) {
		t.Fatal("DestroyEntity() should remove all entity components")
	}
	if world.pool.IsAlive(entity) {
		t.Fatal("DestroyEntity() should free the entity handle")
	}

	replacement := world.CreateEntity()
	if replacement.Index() != entity.Index() || replacement.Generation() == entity.Generation() {
		t.Fatalf("replacement handle = %v, want reused index with a new generation", replacement)
	}
}
