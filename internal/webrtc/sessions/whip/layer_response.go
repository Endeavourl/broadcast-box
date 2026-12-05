package whip

type (
	simulcastLayerResponse struct {
		EncodingID string `json:"encodingId"`

		// Coded picture size of a video layer, once a keyframe has been seen
		Width  uint32 `json:"width,omitempty"`
		Height uint32 `json:"height,omitempty"`
	}
)
