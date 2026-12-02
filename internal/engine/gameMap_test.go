package engine

import "testing"

func TestGameMapBoundsAndTileLookup(t *testing.T) {
	gm := &GameMap{
		cols:       2,
		rows:       2,
		tiles:      []*Tile{floor, wallHoriz, bedrock, floor},
		tileStates: make([]TileState, 4),
	}

	if !gm.InBounds(Point{X: 1, Y: 1}) || gm.InBounds(Point{X: 2, Y: 1}) ||
		gm.InBounds(Point{X: 0, Y: -1}) {
		t.Fatal("InBounds() returned an incorrect result")
	}
	if got := gm.GetIndex(Point{X: 1, Y: 1}); got != 3 {
		t.Fatalf("GetIndex() = %d, want 3", got)
	}
	if !gm.IsWalkable(Point{X: 0, Y: 0}) || gm.IsWalkable(Point{X: 1, Y: 0}) {
		t.Fatal("IsWalkable() returned an incorrect result")
	}
	if !gm.IsWall(Point{X: 1, Y: 0}) || gm.IsWall(Point{X: 0, Y: 0}) {
		t.Fatal("IsWall() returned an incorrect result")
	}
	if gm.IsWalkable(Point{X: -1, Y: 0}) || gm.IsTransparent(Point{X: -1, Y: 0}) {
		t.Fatal("out-of-bounds tile should be neither walkable nor transparent")
	}

	tile, state, ok := gm.GetTileAt(Point{X: 1, Y: 0})
	if !ok || tile.SpriteName != wallHoriz.SpriteName || state != (TileState{}) {
		t.Fatalf("GetTileAt() = (%#v, %#v, %v), want wall and empty state", tile, state, ok)
	}
	if _, _, ok := gm.GetTileAt(Point{X: 2, Y: 0}); ok {
		t.Fatal("GetTileAt() should reject out-of-bounds points")
	}
}

func TestGameMapVisibilityAndExploration(t *testing.T) {
	gm := &GameMap{cols: 2, rows: 1, tiles: []*Tile{floor, floor}, tileStates: make([]TileState, 2)}
	point := Point{X: 0, Y: 0}

	gm.SetVisible(point, true)
	if !gm.IsVisible(point) || !gm.IsExplored(point) {
		t.Fatal("making a tile visible should also mark it explored")
	}
	gm.SetVisible(point, false)
	if gm.IsVisible(point) || !gm.IsExplored(point) {
		t.Fatal("hiding a tile should preserve its explored state")
	}
	gm.SetVisible(Point{X: -1, Y: 0}, true)
	gm.SetVisible(Point{X: 1, Y: 0}, true)
	gm.ClearVisible()
	if gm.IsVisible(Point{X: 1, Y: 0}) || !gm.IsExplored(Point{X: 1, Y: 0}) {
		t.Fatal("ClearVisible() should clear visibility without clearing exploration")
	}
}
