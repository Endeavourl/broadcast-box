package whip

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGetAvailableLayersEventSortsByPriority(t *testing.T) {
	w := &WHIPSession{
		VideoTracks: map[string]*VideoTrack{},
		AudioTracks: map[string]*AudioTrack{},
	}
	for _, track := range []*VideoTrack{
		{Rid: "c", Priority: 3},
		{Rid: "a", Priority: 1},
		{Rid: "b", Priority: 2},
	} {
		w.VideoTracks[track.Rid] = track
	}
	w.VideoTracks["a"].Bitrate.Store(500_000)

	event := w.GetAvailableLayersEvent()
	data := strings.TrimSpace(strings.TrimPrefix(event, "event: layers\ndata: "))

	var parsed map[string]map[string][]simulcastLayerResponse
	if err := json.Unmarshal([]byte(data), &parsed); err != nil {
		t.Fatalf("invalid event json: %v (%q)", err, event)
	}

	layers := parsed["1"]["layers"]
	if len(layers) != 3 || layers[0].EncodingID != "a" || layers[1].EncodingID != "b" || layers[2].EncodingID != "c" {
		t.Fatalf("unexpected layer order: %+v", layers)
	}
	if layers[0].Bitrate != 500_000 {
		t.Fatalf("unexpected bitrate: %+v", layers[0])
	}
}
