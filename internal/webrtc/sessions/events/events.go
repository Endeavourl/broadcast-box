// Package events lets other packages observe stream session lifecycle changes
// without the session package having to know about them.
package events

import "sync"

// Listener receives stream lifecycle notifications.
// Methods are called synchronously from session code and must not block.
type Listener interface {
	// A host (WHIP publisher) was attached to the stream
	StreamStarted(streamKey string)
	// The host (WHIP publisher) was removed from the stream
	StreamEnded(streamKey string)
	// The number of WHEP viewers changed, or stream metadata changed
	ViewersChanged(streamKey string, viewers int)
}

var (
	listenersLock sync.RWMutex
	listeners     []Listener
)

// Register a listener for stream lifecycle notifications
func Register(listener Listener) {
	listenersLock.Lock()
	defer listenersLock.Unlock()

	listeners = append(listeners, listener)
}

// Unregister a previously registered listener
func Unregister(listener Listener) {
	listenersLock.Lock()
	defer listenersLock.Unlock()

	for i, l := range listeners {
		if l == listener {
			listeners = append(listeners[:i], listeners[i+1:]...)
			return
		}
	}
}

func snapshot() []Listener {
	listenersLock.RLock()
	defer listenersLock.RUnlock()

	return append([]Listener(nil), listeners...)
}

func EmitStreamStarted(streamKey string) {
	for _, l := range snapshot() {
		l.StreamStarted(streamKey)
	}
}

func EmitStreamEnded(streamKey string) {
	for _, l := range snapshot() {
		l.StreamEnded(streamKey)
	}
}

func EmitViewersChanged(streamKey string, viewers int) {
	for _, l := range snapshot() {
		l.ViewersChanged(streamKey, viewers)
	}
}
