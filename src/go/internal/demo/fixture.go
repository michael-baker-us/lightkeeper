package demo

import (
	_ "embed"
	"encoding/json"
	"lightkeeper/internal/model"
)

//go:embed snapshot.json
var data []byte

// Snapshot returns a fresh copy of the same example used by Swift previews and tests.
func Snapshot() model.Snapshot {
	var s model.Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		panic(err)
	}
	return s
}
