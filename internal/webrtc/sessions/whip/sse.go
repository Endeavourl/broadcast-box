package whip

import (
	"cmp"
	"encoding/json"
	"log/slog"
	"slices"
)

// Returns all available Video and Audio layers of the provided stream key
func (w *WHIPSession) GetAvailableLayersEvent() string {
	videoLayers := []simulcastLayerResponse{}
	audioLayers := []simulcastLayerResponse{}

	w.TracksLock.RLock()

	// Add available video layers
	for _, track := range w.VideoTracks {
		videoLayers = append(videoLayers, simulcastLayerResponse{
			EncodingID: track.Rid,
			Bitrate:    track.Bitrate.Load(),
			priority:   track.Priority,
		})
	}

	// Add available audio layers
	for _, track := range w.AudioTracks {
		audioLayers = append(audioLayers, simulcastLayerResponse{
			EncodingID: track.Rid,
		})
	}

	w.TracksLock.RUnlock()

	// Tracks are kept in maps, so list the layers in simulcast order (best quality first)
	slices.SortFunc(videoLayers, func(a, b simulcastLayerResponse) int {
		return cmp.Or(cmp.Compare(a.priority, b.priority), cmp.Compare(a.EncodingID, b.EncodingID))
	})

	resp := map[string]map[string][]simulcastLayerResponse{
		"1": {
			"layers": videoLayers,
		},
		"2": {
			"layers": audioLayers,
		},
	}

	jsonResult, err := json.Marshal(resp)
	if err != nil {
		slog.Error("Error converting response to Json", "resp", resp, "err", err)
	}

	return "event: layers\ndata: " + string(jsonResult) + "\n\n"
}
