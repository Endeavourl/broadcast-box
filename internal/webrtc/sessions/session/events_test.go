package session

import (
	"sync"
	"testing"

	"github.com/glimesh/broadcast-box/internal/webrtc/sessions/events"
	"github.com/glimesh/broadcast-box/internal/webrtc/sessions/whep"
	"github.com/pion/webrtc/v4"
	"github.com/stretchr/testify/require"
)

type recordingListener struct {
	lock    sync.Mutex
	started []string
	ended   []string
	viewers []int
}

func (r *recordingListener) StreamStarted(streamKey string) {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.started = append(r.started, streamKey)
}

func (r *recordingListener) StreamEnded(streamKey string) {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.ended = append(r.ended, streamKey)
}

func (r *recordingListener) ViewersChanged(_ string, viewers int) {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.viewers = append(r.viewers, viewers)
}

func (r *recordingListener) snapshot() (started, ended []string, viewers []int) {
	r.lock.Lock()
	defer r.lock.Unlock()
	return append([]string(nil), r.started...), append([]string(nil), r.ended...), append([]int(nil), r.viewers...)
}

func registerRecorder(t *testing.T) *recordingListener {
	recorder := &recordingListener{}
	events.Register(recorder)
	t.Cleanup(func() { events.Unregister(recorder) })
	return recorder
}

func TestHostLifecycleEmitsEvents(t *testing.T) {
	recorder := registerRecorder(t)

	s := &Session{StreamKey: "stream-events", WHEPSessions: map[string]*whep.WHEPSession{}}

	peerConnection, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	require.NoError(t, err)

	require.NoError(t, s.AddHost(peerConnection))
	started, ended, _ := recorder.snapshot()
	require.Equal(t, []string{"stream-events"}, started)
	require.Empty(t, ended)

	s.RemoveHost()
	// Removing again must not emit a second end event
	s.RemoveHost()

	started, ended, _ = recorder.snapshot()
	require.Equal(t, []string{"stream-events"}, started)
	require.Equal(t, []string{"stream-events"}, ended)
}

func TestWHEPCloseEmitsViewerCount(t *testing.T) {
	recorder := registerRecorder(t)

	s := &Session{
		StreamKey: "stream-viewers",
		WHEPSessions: map[string]*whep.WHEPSession{
			"viewer-1": {SessionID: "viewer-1"},
			"viewer-2": {SessionID: "viewer-2"},
		},
	}

	s.handleWHEPClose("viewer-1")
	s.handleWHEPClose("unknown")
	s.handleWHEPClose("viewer-2")

	_, _, viewers := recorder.snapshot()
	require.Equal(t, []int{1, 0}, viewers)
}
