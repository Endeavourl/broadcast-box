// Package discord posts stream start notifications to a Discord channel and
// shows the active public streams with their viewer counts as the bot's presence.
package discord

import (
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/glimesh/broadcast-box/internal/environment"
	"github.com/glimesh/broadcast-box/internal/webrtc/sessions/events"
	"github.com/glimesh/broadcast-box/internal/webrtc/sessions/manager"
)

// Do not notify about restarts when the previous stream ended less than this ago
const restartCooldown = time.Minute

type streamInfo struct {
	active  bool
	viewers int
	lastEnd time.Time
}

type notifier struct {
	session       *discordgo.Session
	channelID     string
	streamHostURL string

	streamsLock sync.Mutex
	streams     map[string]*streamInfo

	statusUpdate chan struct{}
	done         chan struct{}
	stopped      chan struct{}
}

var instance *notifier

// Create connects to Discord when DISCORD_TOKEN, DISCORD_CHANNEL and
// STREAM_HOST_URL are set, and starts listening for stream events.
func Create() {
	token := os.Getenv(environment.DiscordToken)
	channelID := os.Getenv(environment.DiscordChannel)
	streamHostURL := os.Getenv(environment.StreamHostURL)

	if token == "" {
		slog.Info("Discord: No " + environment.DiscordToken + ", Discord support disabled")
		return
	}
	if channelID == "" {
		slog.Info("Discord: No " + environment.DiscordChannel + ", Discord support disabled")
		return
	}
	if streamHostURL == "" {
		slog.Info("Discord: No " + environment.StreamHostURL + ", Discord support disabled")
		return
	}

	if !strings.HasSuffix(streamHostURL, "/") {
		streamHostURL += "/"
	}

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		slog.Error("Discord: Failed to initialize", "err", err)
		return
	}

	if err = session.Open(); err != nil {
		slog.Error("Discord: Failed to open connection", "err", err)
		return
	}

	n := &notifier{
		session:       session,
		channelID:     channelID,
		streamHostURL: streamHostURL,
		streams:       map[string]*streamInfo{},
		statusUpdate:  make(chan struct{}, 1),
		done:          make(chan struct{}),
		stopped:       make(chan struct{}),
	}
	instance = n

	go n.statusWorker()
	n.requestStatusUpdate()

	events.Register(n)
	slog.Info("Discord: Connected")
}

// Close sets the bot offline and disconnects from Discord
func Close() {
	n := instance
	if n == nil {
		return
	}
	instance = nil

	events.Unregister(n)
	close(n.done)
	<-n.stopped

	n.setOfflineStatus()
	if err := n.session.Close(); err != nil {
		slog.Error("Discord: Failed to close connection", "err", err)
	}
}

func (n *notifier) StreamStarted(streamKey string) {
	viewers := 0
	if s, ok := manager.SessionsManager.GetSessionByID(streamKey); ok {
		viewers = s.GetStreamStatus().ViewerCount
	}

	n.streamsLock.Lock()
	si := n.getStreamInfo(streamKey)
	si.active = true
	si.viewers = viewers
	isRestart := !si.lastEnd.IsZero() && time.Since(si.lastEnd) <= restartCooldown
	n.streamsLock.Unlock()

	if !isRestart && isPublicStream(streamKey) {
		go n.sendMessage(n.streamStartedMessage(streamKey))
	}

	n.requestStatusUpdate()
}

func (n *notifier) StreamEnded(streamKey string) {
	n.streamsLock.Lock()
	si := n.getStreamInfo(streamKey)
	si.active = false
	si.lastEnd = time.Now()
	n.streamsLock.Unlock()

	n.requestStatusUpdate()
}

func (n *notifier) ViewersChanged(streamKey string, viewers int) {
	n.streamsLock.Lock()
	n.getStreamInfo(streamKey).viewers = viewers
	n.streamsLock.Unlock()

	n.requestStatusUpdate()
}

// Must be called with streamsLock held
func (n *notifier) getStreamInfo(streamKey string) *streamInfo {
	si, ok := n.streams[streamKey]
	if !ok {
		si = &streamInfo{}
		n.streams[streamKey] = si
	}
	return si
}

func isPublicStream(streamKey string) bool {
	s, ok := manager.SessionsManager.GetSessionByID(streamKey)
	if !ok {
		return false
	}

	s.StatusLock.RLock()
	defer s.StatusLock.RUnlock()
	return s.IsPublic
}

func (n *notifier) streamStartedMessage(streamKey string) string {
	msgStream := "__" + strings.ReplaceAll(streamKey, "__", "\\__") + "__"
	urlStream := url.QueryEscape(streamKey)

	return "Stream " + msgStream + " has started. " + n.streamHostURL + urlStream
}

// Presence updates are coalesced and applied in order by a single worker
func (n *notifier) requestStatusUpdate() {
	select {
	case n.statusUpdate <- struct{}{}:
	default:
	}
}

func (n *notifier) statusWorker() {
	defer close(n.stopped)

	for {
		select {
		case <-n.done:
			return
		case <-n.statusUpdate:
			if status := n.buildStatus(); status != "" {
				n.setStreamStatus(status)
			} else {
				n.setOfflineStatus()
			}
		}
	}
}

func (n *notifier) buildStatus() string {
	n.streamsLock.Lock()
	active := map[string]int{}
	for streamKey, si := range n.streams {
		if si.active {
			active[streamKey] = si.viewers
		}
	}
	n.streamsLock.Unlock()

	parts := []string{}
	for streamKey, viewers := range active {
		if isPublicStream(streamKey) {
			parts = append(parts, streamKey+": "+strconv.Itoa(viewers))
		}
	}

	slices.Sort(parts)
	return strings.Join(parts, ", ")
}

func (n *notifier) sendMessage(msg string) {
	if _, err := n.session.ChannelMessageSend(n.channelID, msg); err != nil {
		slog.Error("Discord: Failed to send message", "err", err)
	}
}

func (n *notifier) setStreamStatus(status string) {
	if err := n.session.UpdateWatchStatus(0, status); err != nil {
		slog.Error("Discord: Failed to set status", "err", err)
	}
}

func (n *notifier) setOfflineStatus() {
	if err := n.session.UpdateStatusComplex(discordgo.UpdateStatusData{
		Status: "invisible",
	}); err != nil {
		slog.Error("Discord: Failed to set status to offline", "err", err)
	}
}
