package whip

type (
	simulcastLayerResponse struct {
		EncodingID string `json:"encodingId"`
		// Measured incoming bitrate in bytes per second (same unit as /api/status).
		Bitrate uint64 `json:"bitrate,omitempty"`

		priority int
	}
)
