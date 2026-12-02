package renderer

import (
	"image/color"
	"testing"

	"github.com/stemstation/go-rogue/internal/engine"
)

func TestRendererLayoutUsesViewportAndTileDimensions(t *testing.T) {
	renderer := &Renderer{
		tileWidth:    10,
		tileHeight:   16,
		viewportCols: 80,
		viewportRows: 25,
	}

	width, height := renderer.Layout(1920, 1080)
	if width != 800 || height != 400 {
		t.Errorf("Layout() = (%d, %d), want (800, 400)", width, height)
	}
}

func TestLoadAssetConfigurationSet(t *testing.T) {
	configurations, err := loadAssetConfigurationSet()
	if err != nil {
		t.Fatalf("loadAssetConfigurationSet() error = %v", err)
	}

	tests := []struct {
		name       string
		file       string
		tileWidth  int
		tileHeight int
		player     spriteConfig
	}{
		{
			name:       "ascii",
			file:       "dejavu10x10_gs_tc_transparent.png",
			tileWidth:  10,
			tileHeight: 10,
			player: spriteConfig{
				ImageLoc: engine.Point{X: 0, Y: 1},
				Color:    color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			},
		},
		{
			name:       "graphic",
			file:       "monochrome-transparent_packed.png",
			tileWidth:  16,
			tileHeight: 16,
			player: spriteConfig{
				ImageLoc: engine.Point{X: 25, Y: 0},
				Color:    color.NRGBA{R: 255, G: 255, B: 255, A: 255},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configuration, ok := configurations[tt.name]
			if !ok {
				t.Fatalf("missing %q configuration", tt.name)
			}
			if configuration.FileName != tt.file {
				t.Errorf("FileName = %q, want %q", configuration.FileName, tt.file)
			}
			if configuration.TileWidth != tt.tileWidth ||
				configuration.TileHeight != tt.tileHeight {
				t.Errorf(
					"tile dimensions = (%d, %d), want (%d, %d)",
					configuration.TileWidth,
					configuration.TileHeight,
					tt.tileWidth,
					tt.tileHeight,
				)
			}
			if got, ok := configuration.AssetTilesMap["player"]; !ok || got != tt.player {
				t.Errorf("player sprite config = (%#v, %v), want (%#v, true)", got, ok, tt.player)
			}
		})
	}
}
