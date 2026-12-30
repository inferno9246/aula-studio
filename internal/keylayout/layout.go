package keylayout

import (
	"embed"
	"encoding/json"
)

//go:embed key_coordinates.json
var Files embed.FS

type Key struct {
	ID         string
	Label      string
	LightIndex uint8 `json:"light_index"`
	Rect       struct{ X, Y, W, H float32 }
}

func Keys() ([]Key, error) {
	data, err := Files.ReadFile("key_coordinates.json")
	if err != nil {
		return nil, err
	}
	var layout struct{ Keys []Key }
	err = json.Unmarshal(data, &layout)
	return layout.Keys, err
}
