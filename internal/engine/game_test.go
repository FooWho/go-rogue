package engine

import (
	"errors"
	"testing"
)

type scriptedInput struct {
	move     Vector
	moving   bool
	quitting bool
}

func (i *scriptedInput) WantsToMove() (Vector, bool) {
	return i.move, i.moving
}

func (i *scriptedInput) WantsToQuit() bool {
	return i.quitting
}

func newTestGame(t *testing.T, input Input) *Game {
	t.Helper()
	rooms := RoomConfiguration{
		RoomsMax:       1,
		RoomsMin:       1,
		RoomsWidthMin:  5,
		RoomsWidthMax:  5,
		RoomsHeightMin: 5,
		RoomsHeightMax: 5,
	}
	game, err := NewGame(NewWorld(), 20, 20, input, rooms, map[string]uint{"player": 12})
	if err != nil {
		t.Fatalf("NewGame() error = %v", err)
	}
	return game
}

func TestNewGameInitializesPlayerAndMap(t *testing.T) {
	game := newTestGame(t, &scriptedInput{})

	position := game.world.Positions.Get(game.player)
	if position == nil {
		t.Fatal("NewGame() should assign the player a position")
	}
	if got, want := Point(*position), game.gameMap.rooms[0].Center(); got != want {
		t.Errorf("player position = %#v, want first room center %#v", got, want)
	}
	if !game.world.PlayerControlled.Has(game.player) || !game.world.Viewsheds.Has(game.player) {
		t.Fatal("NewGame() should initialize the player's control and viewshed components")
	}
	if got := game.world.Visuals.Get(game.player); got == nil || *got != 12 {
		t.Errorf("player sprite ID = %v, want 12", got)
	}
	if !game.Map().IsVisible(Point(*position)) {
		t.Error("player's initial position should be visible")
	}
	if got, ok := game.PlayerVisionTint(); !ok || got != TintTorchlight {
		t.Errorf("PlayerVisionTint() = (%v, %v), want (%v, true)", got, ok, TintTorchlight)
	}
}

func TestGameUpdateMovesPlayerAndHandlesQuit(t *testing.T) {
	input := &scriptedInput{}
	game := newTestGame(t, input)
	start := Point(*game.world.Positions.Get(game.player))

	input.move = Vector{X: 1}
	input.moving = true
	if err := game.Update(); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got, want := Point(*game.world.Positions.Get(game.player)), start.Add(input.move); got != want {
		t.Errorf("player position after move = %#v, want %#v", got, want)
	}
	if game.world.Velocities.Len() != 0 {
		t.Error("Update() should clear the player's velocity after movement")
	}
	if game.world.Viewsheds.Get(game.player).Dirty {
		t.Error("Update() should refresh the player's dirty viewshed")
	}

	input.quitting = true
	if err := game.Update(); !errors.Is(err, ErrQuit) {
		t.Errorf("Update() on quit = %v, want ErrQuit", err)
	}
}

func TestAppendRenderablesFiltersInvisibleAndUnpositionedEntities(t *testing.T) {
	game := newTestGame(t, &scriptedInput{})
	game.gameMap.ClearVisible()

	playerPosition := Point(*game.world.Positions.Get(game.player))
	game.gameMap.SetVisible(playerPosition, true)

	visible := game.world.CreateEntity()
	visiblePosition := playerPosition.Add(Vector{X: 1})
	game.world.Positions.Insert(visible, Position(visiblePosition))
	game.world.Visuals.Insert(visible, 23)
	game.gameMap.SetVisible(visiblePosition, true)

	hidden := game.world.CreateEntity()
	game.world.Positions.Insert(hidden, Position(playerPosition.Add(Vector{Y: 1})))
	game.world.Visuals.Insert(hidden, 24)

	unpositioned := game.world.CreateEntity()
	game.world.Visuals.Insert(unpositioned, 25)

	outOfBounds := game.world.CreateEntity()
	game.world.Positions.Insert(outOfBounds, Position{X: -1, Y: -1})
	game.world.Visuals.Insert(outOfBounds, 26)

	prefix := Renderable{Position: Position{X: 9, Y: 8}, SpriteID: 99}
	got := game.AppendRenderables([]Renderable{prefix})
	if len(got) != 3 {
		t.Fatalf("AppendRenderables() returned %d entries, want prefix plus two visible entities", len(got))
	}
	if got[0] != prefix {
		t.Errorf("existing destination entry = %#v, want %#v", got[0], prefix)
	}
	if got[1] != (Renderable{Position: Position(playerPosition), SpriteID: 12}) {
		t.Errorf("player renderable = %#v", got[1])
	}
	if got[2] != (Renderable{Position: Position(visiblePosition), SpriteID: 23}) {
		t.Errorf("visible entity renderable = %#v", got[2])
	}
}
