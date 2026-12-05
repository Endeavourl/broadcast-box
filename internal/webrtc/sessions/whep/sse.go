package whep

import (
	"log/slog"

	"github.com/glimesh/broadcast-box/internal/webrtc/utils"
)

// Returns the layers currently delivered to this WHEP session as an SSE event
func (w *WHEPSession) GetCurrentLayersEvent() string {
	status, err := utils.ToJSONString(w.GetWHEPSessionStatus())
	if err != nil {
		slog.Error("WHEPSession.GetCurrentLayersEvent Error", "err", err)
		return ""
	}

	return "event: currentLayers\ndata: " + status + "\n\n"
}
