package engine

import "testing"

func newBedrockMap(cols, rows int) *GameMap {
	tiles := make([]*Tile, cols*rows)
	for i := range tiles {
		tiles[i] = bedrock
	}
	return &GameMap{
		cols:       cols,
		rows:       rows,
		tiles:      tiles,
		tileStates: make([]TileState, cols*rows),
		rooms:      make([]RectangularRoom, 0),
	}
}

func TestRectangularRoomGeometryAndOverlap(t *testing.T) {
	room := RectangularRoom{
		topLeft:     Point{X: 2, Y: 3},
		bottomRight: Point{X: 8, Y: 9},
	}
	if got, want := room.Center(), (Point{X: 5, Y: 6}); got != want {
		t.Errorf("Center() = %#v, want %#v", got, want)
	}
	innerTopLeft, innerBottomRight := room.InnerArea()
	if innerTopLeft != (Point{X: 3, Y: 4}) || innerBottomRight != (Point{X: 8, Y: 9}) {
		t.Errorf("InnerArea() = (%#v, %#v), want ((3, 4), (8, 9))", innerTopLeft, innerBottomRight)
	}

	overlapping := RectangularRoom{
		topLeft:     Point{X: 7, Y: 5},
		bottomRight: Point{X: 10, Y: 8},
	}
	separate := RectangularRoom{
		topLeft:     Point{X: 9, Y: 3},
		bottomRight: Point{X: 12, Y: 7},
	}
	if !room.Overlap(overlapping) {
		t.Error("Overlap() should identify intersecting rooms")
	}
	if room.Overlap(separate) {
		t.Error("Overlap() should reject separated rooms")
	}
}

func TestNewRectangularRoomCarvesInteriorOnly(t *testing.T) {
	gm := newBedrockMap(10, 10)
	gm.NewRectangularRoom(Point{X: 2, Y: 3}, Point{X: 7, Y: 8})

	if len(gm.rooms) != 1 {
		t.Fatalf("room count = %d, want 1", len(gm.rooms))
	}
	if gm.tiles[gm.GetIndex(Point{X: 2, Y: 3})] != bedrock {
		t.Error("room boundary should remain bedrock before wall generation")
	}
	if gm.tiles[gm.GetIndex(Point{X: 3, Y: 4})] != floor ||
		gm.tiles[gm.GetIndex(Point{X: 6, Y: 7})] != floor {
		t.Error("room interior should be carved to floor")
	}
	if gm.tiles[gm.GetIndex(Point{X: 7, Y: 7})] != bedrock {
		t.Error("room interior should exclude the bottom-right boundary")
	}
}

func TestGenerateDungeonCreatesConfiguredRoomAndWalls(t *testing.T) {
	config := RoomConfiguration{
		RoomsMax:       1,
		RoomsMin:       1,
		RoomsWidthMin:  5,
		RoomsWidthMax:  5,
		RoomsHeightMin: 5,
		RoomsHeightMax: 5,
	}
	gm := NewGameMap(20, 20, config)
	if len(gm.rooms) != 1 {
		t.Fatalf("generated room count = %d, want 1", len(gm.rooms))
	}
	room := gm.rooms[0]
	if room.bottomRight.X-room.topLeft.X != 5 ||
		room.bottomRight.Y-room.topLeft.Y != 5 {
		t.Fatalf("generated room dimensions = (%d, %d), want (5, 5)",
			room.bottomRight.X-room.topLeft.X,
			room.bottomRight.Y-room.topLeft.Y)
	}
	if !gm.IsWalkable(room.Center()) {
		t.Error("generated room center should be walkable")
	}
	if !gm.IsWall(room.topLeft) {
		t.Error("generated room perimeter should be walled")
	}
}

func TestMakeHallsConnectsRooms(t *testing.T) {
	gm := newBedrockMap(20, 12)
	gm.NewRectangularRoom(Point{X: 1, Y: 1}, Point{X: 5, Y: 5})
	gm.NewRectangularRoom(Point{X: 12, Y: 6}, Point{X: 16, Y: 10})

	start, end := gm.rooms[0].Center(), gm.rooms[1].Center()
	gm.MakeHalls()

	visited := map[Point]bool{start: true}
	queue := []Point{start}
	directions := []Vector{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, direction := range directions {
			next := current.Add(direction)
			if gm.InBounds(next) && gm.IsWalkable(next) && !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	if !visited[end] {
		t.Fatalf("hall did not connect room centers %v and %v", start, end)
	}
}

func TestMakeWallsSurroundsFloor(t *testing.T) {
	gm := newBedrockMap(5, 5)
	center := Point{X: 2, Y: 2}
	gm.tiles[gm.GetIndex(center)] = floor

	gm.MakeWalls()

	if !gm.IsWalkable(center) {
		t.Fatal("MakeWalls() should preserve floor tiles")
	}
	for y := center.Y - 1; y <= center.Y+1; y++ {
		for x := center.X - 1; x <= center.X+1; x++ {
			point := Point{X: x, Y: y}
			if point != center && !gm.IsWall(point) {
				t.Errorf("tile %v adjacent to floor should be a wall", point)
			}
		}
	}
	if gm.tiles[gm.GetIndex(Point{X: 0, Y: 0})] != bedrock {
		t.Error("tiles not touching floor should remain bedrock")
	}
}

func TestGetWallTileForMask(t *testing.T) {
	tests := []struct {
		mask int
		tile *Tile
	}{
		{0, wall4Way},
		{1, wallCapDown},
		{2, wallCapLeft},
		{3, wallBL},
		{4, wallCapUp},
		{5, wallVert},
		{6, wallTL},
		{7, wallTRight},
		{8, wallCapRight},
		{9, wallBR},
		{10, wallHoriz},
		{11, wallTUp},
		{12, wallTR},
		{13, wallTLeft},
		{14, wallTDown},
		{15, wall4Way},
	}
	gm := newBedrockMap(1, 1)
	for _, tt := range tests {
		if got := gm.getWallTileForMask(tt.mask); got != tt.tile {
			t.Errorf("getWallTileForMask(%d) = %q, want %q", tt.mask, got.SpriteName, tt.tile.SpriteName)
		}
	}
}
