package codecs

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

// Parameter sets / keyframe headers taken from ffmpeg-encoded testsrc2 clips.
const (
	h264HighSPS       = "6764001facd940d83de6f0110000030001000003003c0f183196"                         // libx264 high, 854x480
	h264BaselineSPS   = "6742c028d900780227a9b0110000030001000003003c0f183248"                         // libx264 baseline, 1918x1078 (cropped)
	h264High444SPS    = "67f4001f919b280a00b76022000003000200000300781e30632c"                         // libx264 high444, 1280x720
	h264InterlacedSPS = "67640028acd94078044fde0220000003002000000783e2c5b2c0"                         // libx264 interlaced, 1920x1080
	h264PortraitSPS   = "674d402896528088078f2f808800001f400007530700000300b71b00003d0905de511f1c2996" // h264_nvenc main, 1080x1920
	h265SPS           = "420101016000000300900000030000030096a001402005a165959a4932bc05a020000003002000000303c1"
	h265CroppedSPS    = "420101016000000300900000030000030078a003c08010e75596566924caf0168080000003008000000f04"
	vp8Keyframe       = "50c7009d012a8002680100070885858885848802021be7bffac032dfef014f03fc062ab709f877e1"
	vp9Keyframe       = "82498342004ff02cf60638241c184a1805b07ffdfffdb7d17f99ffccefb0ff23f17ff5dff81f725f"
	av1SequenceHeader = "0a0b00000042abbfc3732be401" // libaom, 1920x1080, with obu_size field
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	require.NoError(t, err)
	return b
}

func sizePrefixed(units ...[]byte) []byte {
	var out []byte
	for _, unit := range units {
		out = append(out, byte(len(unit)>>8), byte(len(unit)))
		out = append(out, unit...)
	}
	return out
}

func TestProbeVideoResolution(t *testing.T) {
	h264PPS := []byte{0x68, 0xeb, 0xe3, 0xcb, 0x22, 0xc0}
	h265VPS := []byte{0x40, 0x01, 0x0c, 0x01}

	tests := []struct {
		name          string
		codec         TrackCodeType
		payload       []byte
		width, height uint32
	}{
		{"H264 high", VideoTrackCodecH264, mustHex(t, h264HighSPS), 854, 480},
		{"H264 baseline cropped", VideoTrackCodecH264, mustHex(t, h264BaselineSPS), 1918, 1078},
		{"H264 high 4:4:4", VideoTrackCodecH264, mustHex(t, h264High444SPS), 1280, 720},
		{"H264 interlaced", VideoTrackCodecH264, mustHex(t, h264InterlacedSPS), 1920, 1080},
		{"H264 portrait", VideoTrackCodecH264, mustHex(t, h264PortraitSPS), 1080, 1920},
		{
			"H264 STAP-A",
			VideoTrackCodecH264,
			append([]byte{0x78}, sizePrefixed(mustHex(t, h264HighSPS), h264PPS)...),
			854, 480,
		},
		{"H265", VideoTrackCodecH265, mustHex(t, h265SPS), 2560, 1440},
		{"H265 cropped", VideoTrackCodecH265, mustHex(t, h265CroppedSPS), 1918, 1078},
		{
			"H265 aggregation packet",
			VideoTrackCodecH265,
			append([]byte{0x60, 0x01}, sizePrefixed(h265VPS, mustHex(t, h265SPS))...),
			2560, 1440,
		},
		{"VP8", VideoTrackCodecVP8, append([]byte{0x10}, mustHex(t, vp8Keyframe)...), 640, 360},
		{"VP9 uncompressed header", VideoTrackCodecVP9, append([]byte{0x08}, mustHex(t, vp9Keyframe)...), 1280, 720},
		{
			"VP9 scalability structure",
			VideoTrackCodecVP9,
			// B=1 V=1, then SS: N_S=0 Y=1 G=0, 1920x1080
			append([]byte{0x0a, 0x10, 0x07, 0x80, 0x04, 0x38}, mustHex(t, vp9Keyframe)...),
			1920, 1080,
		},
		{
			"AV1 single element",
			VideoTrackCodecAV1,
			append([]byte{0x18}, mustHex(t, av1SequenceHeader)...), // W=1 N=1
			1920, 1080,
		},
		{
			"AV1 length prefixed elements",
			VideoTrackCodecAV1,
			// W=0: temporal delimiter OBU, then sequence header OBU
			append([]byte{0x08, 0x01, 0x10, byte(len(mustHex(t, av1SequenceHeader)))}, mustHex(t, av1SequenceHeader)...),
			1920, 1080,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			width, height, ok := ProbeVideoResolution(test.codec, test.payload)
			require.True(t, ok)
			require.Equal(t, test.width, width)
			require.Equal(t, test.height, height)
		})
	}
}

func TestProbeVideoResolutionRejects(t *testing.T) {
	tests := []struct {
		name    string
		codec   TrackCodeType
		payload []byte
	}{
		{"H264 IDR slice", VideoTrackCodecH264, []byte{0x65, 0x88, 0x84, 0x00}},
		{"H264 truncated SPS", VideoTrackCodecH264, mustHex(t, h264HighSPS)[:6]},
		{"H265 truncated SPS", VideoTrackCodecH265, mustHex(t, h265SPS)[:10]},
		{"VP8 interframe", VideoTrackCodecVP8, append([]byte{0x10}, 0x51, 0xc7, 0x00, 0x9d, 0x01, 0x2a, 0x80, 0x02, 0x68, 0x01)},
		{"VP8 continuation", VideoTrackCodecVP8, append([]byte{0x00}, mustHex(t, vp8Keyframe)...)},
		{"VP9 interframe", VideoTrackCodecVP9, append([]byte{0x48}, mustHex(t, vp9Keyframe)...)},
		{"AV1 continuation", VideoTrackCodecAV1, append([]byte{0x90}, mustHex(t, av1SequenceHeader)...)},
		{"Empty", VideoTrackCodecH264, nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, ok := ProbeVideoResolution(test.codec, test.payload)
			require.False(t, ok)
		})
	}
}
