package engine

import "testing"

func resetTileSpriteIDs() {
	for _, t := range allTiles {
		t.SpriteID = 0
	}
}

func TestBindTileSpriteIDs(t *testing.T) {

	validMap := func() map[string]uint {
		m := make(map[string]uint, len(allTiles))
		for i, tile := range allTiles {
			m[tile.SpriteName] = uint(i + 100)
		}
		return m
	}

	missingWallMap := validMap()
	delete(missingWallMap, "wallTL")

	tests := []struct {
		name      string
		nameToID  map[string]uint
		wantErr   bool
		checkTile *Tile
		wantID    uint
	}{
		{
			name:      "binds all valid tile sprite IDs",
			nameToID:  validMap(),
			wantErr:   false,
			checkTile: wallTL,
			wantID:    101, // wallTL is index 1 in allTiles -> 1 + 100
		},
		{
			name:     "returns error when a tile sprite name is missing",
			nameToID: missingWallMap,
			wantErr:  true,
		},
		{
			name:     "returns error on empty map",
			nameToID: map[string]uint{},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetTileSpriteIDs()

			err := bindTileSpriteIDs(tt.nameToID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("BindTileSpriteIDs() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && tt.checkTile.SpriteID != tt.wantID {
				t.Errorf("%s.SpriteID = %d, want %d", tt.checkTile.SpriteName, tt.checkTile.SpriteID, tt.wantID)
			}
		})
	}
}
