package codecs

import (
	"errors"

	pionCodecs "github.com/pion/rtp/codecs"
	"github.com/pion/rtp/codecs/vp9"
)

var errBitReaderEOF = errors.New("bit reader: unexpected end of data")

// ProbeVideoResolution inspects a single RTP payload and returns the coded
// picture size when the payload carries enough information to determine it
// (an H.264/H.265 SPS, a VP8/VP9 keyframe header, or an AV1 sequence header).
// It is cheap to call on every packet: payloads that cannot contain this
// information are rejected after looking at the first byte or two.
func ProbeVideoResolution(codec TrackCodeType, payload []byte) (width, height uint32, ok bool) {
	switch codec {
	case VideoTrackCodecH264:
		return probeH264(payload)
	case VideoTrackCodecH265:
		return probeH265(payload)
	case VideoTrackCodecVP8:
		return probeVP8(payload)
	case VideoTrackCodecVP9:
		return probeVP9(payload)
	case VideoTrackCodecAV1:
		return probeAV1(payload)
	}

	return 0, 0, false
}

// H.264 (RFC 6184)

const (
	h264NALUTypeSPS   = 7
	h264NALUTypeSTAPA = 24
)

func probeH264(payload []byte) (uint32, uint32, bool) {
	if len(payload) < 2 {
		return 0, 0, false
	}

	switch payload[0] & 0x1f {
	case h264NALUTypeSPS:
		return parseH264SPS(payload)
	case h264NALUTypeSTAPA:
		for nalu := range aggregatedNALUs(payload[1:]) {
			if len(nalu) > 0 && nalu[0]&0x1f == h264NALUTypeSPS {
				return parseH264SPS(nalu)
			}
		}
	}

	return 0, 0, false
}

func parseH264SPS(nalu []byte) (uint32, uint32, bool) {
	r := newBitReader(removeEmulationPrevention(nalu[1:]))

	profileIDC := r.bits(8)
	r.skip(16) // constraint flags, reserved bits, level_idc
	r.ue()     // seq_parameter_set_id

	chromaFormatIDC := uint32(1)
	separateColourPlane := false
	switch profileIDC {
	case 100, 110, 122, 244, 44, 83, 86, 118, 128, 138, 139, 134, 135:
		chromaFormatIDC = r.ue()
		if chromaFormatIDC == 3 {
			separateColourPlane = r.flag()
		}
		r.ue()        // bit_depth_luma_minus8
		r.ue()        // bit_depth_chroma_minus8
		r.skip(1)     // qpprime_y_zero_transform_bypass_flag
		if r.flag() { // seq_scaling_matrix_present_flag
			lists := 8
			if chromaFormatIDC == 3 {
				lists = 12
			}
			for i := range lists {
				if r.flag() { // seq_scaling_list_present_flag
					size := 16
					if i >= 6 {
						size = 64
					}
					skipH264ScalingList(r, size)
				}
			}
		}
	}

	r.ue()          // log2_max_frame_num_minus4
	switch r.ue() { // pic_order_cnt_type
	case 0:
		r.ue() // log2_max_pic_order_cnt_lsb_minus4
	case 1:
		r.skip(1)          // delta_pic_order_always_zero_flag
		r.se()             // offset_for_non_ref_pic
		r.se()             // offset_for_top_to_bottom_field
		for range r.ue() { // num_ref_frames_in_pic_order_cnt_cycle
			r.se()
			if r.err != nil {
				return 0, 0, false
			}
		}
	}

	r.ue()    // max_num_ref_frames
	r.skip(1) // gaps_in_frame_num_value_allowed_flag
	widthInMbs := r.ue() + 1
	heightInMapUnits := r.ue() + 1
	frameMbsOnly := r.flag()
	if !frameMbsOnly {
		r.skip(1) // mb_adaptive_frame_field_flag
	}
	r.skip(1) // direct_8x8_inference_flag

	frameHeightFactor := uint32(2)
	if frameMbsOnly {
		frameHeightFactor = 1
	}

	width := widthInMbs * 16
	height := heightInMapUnits * 16 * frameHeightFactor

	if r.flag() { // frame_cropping_flag
		left, right, top, bottom := r.ue(), r.ue(), r.ue(), r.ue()

		cropUnitX, cropUnitY := uint32(1), frameHeightFactor
		if chromaFormatIDC != 0 && !separateColourPlane {
			subWidthC, subHeightC := chromaSubsampling(chromaFormatIDC)
			cropUnitX = subWidthC
			cropUnitY = subHeightC * frameHeightFactor
		}

		width -= cropUnitX * (left + right)
		height -= cropUnitY * (top + bottom)
	}

	return validResolution(width, height, r.err)
}

func skipH264ScalingList(r *bitReader, size int) {
	lastScale, nextScale := int32(8), int32(8)
	for range size {
		if nextScale != 0 {
			nextScale = (lastScale + r.se() + 256) % 256
		}
		if nextScale != 0 {
			lastScale = nextScale
		}
		if r.err != nil {
			return
		}
	}
}

// H.265 (RFC 7798)

const (
	h265NALUTypeSPS = 33
	h265NALUTypeAP  = 48
)

func probeH265(payload []byte) (uint32, uint32, bool) {
	if len(payload) < 3 {
		return 0, 0, false
	}

	switch (payload[0] >> 1) & 0x3f {
	case h265NALUTypeSPS:
		return parseH265SPS(payload)
	case h265NALUTypeAP:
		// DONL fields are only present when sprop-max-don-diff > 0, which
		// WebRTC senders don't use.
		for nalu := range aggregatedNALUs(payload[2:]) {
			if len(nalu) > 1 && (nalu[0]>>1)&0x3f == h265NALUTypeSPS {
				return parseH265SPS(nalu)
			}
		}
	}

	return 0, 0, false
}

func parseH265SPS(nalu []byte) (uint32, uint32, bool) {
	r := newBitReader(removeEmulationPrevention(nalu[2:]))

	r.skip(4) // sps_video_parameter_set_id
	maxSubLayersMinus1 := int(r.bits(3))
	r.skip(1) // sps_temporal_id_nesting_flag

	// profile_tier_level(1, sps_max_sub_layers_minus1)
	r.skip(88) // general profile
	r.skip(8)  // general_level_idc
	subLayerProfilePresent := make([]bool, maxSubLayersMinus1)
	subLayerLevelPresent := make([]bool, maxSubLayersMinus1)
	for i := range maxSubLayersMinus1 {
		subLayerProfilePresent[i] = r.flag()
		subLayerLevelPresent[i] = r.flag()
	}
	if maxSubLayersMinus1 > 0 {
		r.skip(2 * (8 - maxSubLayersMinus1)) // reserved_zero_2bits
	}
	for i := range maxSubLayersMinus1 {
		if subLayerProfilePresent[i] {
			r.skip(88)
		}
		if subLayerLevelPresent[i] {
			r.skip(8)
		}
	}

	r.ue() // sps_seq_parameter_set_id
	chromaFormatIDC := r.ue()
	separateColourPlane := false
	if chromaFormatIDC == 3 {
		separateColourPlane = r.flag()
	}

	width := r.ue()  // pic_width_in_luma_samples
	height := r.ue() // pic_height_in_luma_samples

	if r.flag() { // conformance_window_flag
		left, right, top, bottom := r.ue(), r.ue(), r.ue(), r.ue()

		subWidthC, subHeightC := uint32(1), uint32(1)
		if !separateColourPlane {
			subWidthC, subHeightC = chromaSubsampling(chromaFormatIDC)
		}

		width -= subWidthC * (left + right)
		height -= subHeightC * (top + bottom)
	}

	return validResolution(width, height, r.err)
}

// VP8 (RFC 7741)

func probeVP8(payload []byte) (uint32, uint32, bool) {
	var packet pionCodecs.VP8Packet
	frame, err := packet.Unmarshal(payload)
	if err != nil || packet.S != 1 || packet.PID != 0 {
		return 0, 0, false
	}

	// Keyframe: 3 byte frame tag (P bit clear), start code, then 14 bit
	// width and height with 2 bit scaling factors.
	if len(frame) < 10 || frame[0]&0x01 != 0 || frame[3] != 0x9d || frame[4] != 0x01 || frame[5] != 0x2a {
		return 0, 0, false
	}

	width := uint32(frame[6]) | uint32(frame[7]&0x3f)<<8
	height := uint32(frame[8]) | uint32(frame[9]&0x3f)<<8

	return validResolution(width, height, nil)
}

// VP9 (RFC 9628)

func probeVP9(payload []byte) (uint32, uint32, bool) {
	var packet pionCodecs.VP9Packet
	frame, err := packet.Unmarshal(payload)
	if err != nil || !packet.B || packet.P {
		return 0, 0, false
	}

	// Prefer the scalability structure, which lists every spatial layer.
	if packet.V && len(packet.Width) > 0 {
		var width, height uint32
		for i := range packet.Width {
			width = max(width, uint32(packet.Width[i]))
			height = max(height, uint32(packet.Height[i]))
		}

		if width, height, ok := validResolution(width, height, nil); ok {
			return width, height, true
		}
	}

	var header vp9.Header
	if err := header.Unmarshal(frame); err != nil || header.NonKeyFrame {
		return 0, 0, false
	}

	return validResolution(uint32(header.Width()), uint32(header.Height()), nil)
}

// AV1 (AV1 RTP payload format, section 4)

const av1OBUTypeSequenceHeader = 1

func probeAV1(payload []byte) (uint32, uint32, bool) {
	if len(payload) < 2 {
		return 0, 0, false
	}

	aggregationHeader := payload[0]
	continuesFragment := aggregationHeader&0x80 != 0 // Z
	elementCount := int(aggregationHeader>>4) & 0x03 // W

	data := payload[1:]
	for index := 0; len(data) > 0; index++ {
		var element []byte
		if elementCount != 0 && index == elementCount-1 {
			element, data = data, nil
		} else {
			size, n := readLEB128(data)
			if n == 0 || uint64(len(data)-n) < size {
				return 0, 0, false
			}
			element, data = data[n:n+int(size)], data[n+int(size):]
		}

		// The first element may be the tail of an OBU from the previous packet.
		if index == 0 && continuesFragment {
			continue
		}

		if width, height, ok := parseAV1OBU(element); ok {
			return width, height, true
		}
	}

	return 0, 0, false
}

func parseAV1OBU(obu []byte) (uint32, uint32, bool) {
	if len(obu) < 2 {
		return 0, 0, false
	}

	header := obu[0]
	if (header>>3)&0x0f != av1OBUTypeSequenceHeader {
		return 0, 0, false
	}

	offset := 1
	if header&0x04 != 0 { // obu_extension_flag
		offset++
	}
	if header&0x02 != 0 { // obu_has_size_field
		if offset >= len(obu) {
			return 0, 0, false
		}
		_, n := readLEB128(obu[offset:])
		if n == 0 {
			return 0, 0, false
		}
		offset += n
	}
	if offset >= len(obu) {
		return 0, 0, false
	}

	return parseAV1SequenceHeader(obu[offset:])
}

func parseAV1SequenceHeader(data []byte) (uint32, uint32, bool) {
	r := newBitReader(data)

	r.skip(3)     // seq_profile
	r.skip(1)     // still_picture
	if r.flag() { // reduced_still_picture_header
		r.skip(5) // seq_level_idx[0]
	} else {
		decoderModelInfoPresent := false
		bufferDelayLength := 0

		if r.flag() { // timing_info_present_flag
			r.skip(32)    // num_units_in_display_tick
			r.skip(32)    // time_scale
			if r.flag() { // equal_picture_interval
				r.uvlc() // num_ticks_per_picture_minus_1
			}

			decoderModelInfoPresent = r.flag()
			if decoderModelInfoPresent {
				bufferDelayLength = int(r.bits(5)) + 1
				r.skip(32) // num_units_in_decoding_tick
				r.skip(5)  // buffer_removal_time_length_minus_1
				r.skip(5)  // frame_presentation_time_length_minus_1
			}
		}

		initialDisplayDelayPresent := r.flag()
		operatingPoints := int(r.bits(5)) + 1
		for range operatingPoints {
			r.skip(12)         // operating_point_idc
			if r.bits(5) > 7 { // seq_level_idx
				r.skip(1) // seq_tier
			}
			if decoderModelInfoPresent && r.flag() { // decoder_model_present_for_this_op
				r.skip(bufferDelayLength) // decoder_buffer_delay
				r.skip(bufferDelayLength) // encoder_buffer_delay
				r.skip(1)                 // low_delay_mode_flag
			}
			if initialDisplayDelayPresent && r.flag() { // initial_display_delay_present_for_this_op
				r.skip(4) // initial_display_delay_minus_1
			}
		}
	}

	widthBits := int(r.bits(4)) + 1
	heightBits := int(r.bits(4)) + 1
	width := r.bits(widthBits) + 1
	height := r.bits(heightBits) + 1

	return validResolution(width, height, r.err)
}

// Helpers

// aggregatedNALUs iterates NAL units in an H.264 STAP-A or H.265 AP body,
// where each unit is prefixed with a 16 bit size.
func aggregatedNALUs(data []byte) func(yield func([]byte) bool) {
	return func(yield func([]byte) bool) {
		for len(data) >= 2 {
			size := int(data[0])<<8 | int(data[1])
			data = data[2:]
			if size > len(data) {
				return
			}
			if !yield(data[:size]) {
				return
			}
			data = data[size:]
		}
	}
}

func chromaSubsampling(chromaFormatIDC uint32) (subWidthC, subHeightC uint32) {
	switch chromaFormatIDC {
	case 1:
		return 2, 2
	case 2:
		return 2, 1
	default:
		return 1, 1
	}
}

func validResolution(width, height uint32, err error) (uint32, uint32, bool) {
	const maxDimension = 16384
	if err != nil || width == 0 || height == 0 || width > maxDimension || height > maxDimension {
		return 0, 0, false
	}

	return width, height, true
}

func readLEB128(data []byte) (value uint64, bytesRead int) {
	for i := 0; i < len(data) && i < 8; i++ {
		value |= uint64(data[i]&0x7f) << (7 * i)
		if data[i]&0x80 == 0 {
			return value, i + 1
		}
	}

	return 0, 0
}

// removeEmulationPrevention strips the 0x03 byte from every 0x000003
// sequence of an H.264/H.265 NAL unit.
func removeEmulationPrevention(data []byte) []byte {
	out := make([]byte, 0, len(data))
	zeros := 0
	for _, b := range data {
		if zeros >= 2 && b == 0x03 {
			zeros = 0
			continue
		}
		if b == 0 {
			zeros++
		} else {
			zeros = 0
		}
		out = append(out, b)
	}

	return out
}

// bitReader reads big-endian bit fields. Once it runs out of data it records
// an error and returns zeros, so callers can check the error once at the end.
type bitReader struct {
	data []byte
	pos  int
	err  error
}

func newBitReader(data []byte) *bitReader {
	return &bitReader{data: data}
}

func (r *bitReader) bit() uint32 {
	if r.pos >= len(r.data)*8 {
		r.err = errBitReaderEOF
		return 0
	}

	b := (r.data[r.pos/8] >> (7 - r.pos%8)) & 1
	r.pos++
	return uint32(b)
}

func (r *bitReader) bits(n int) uint32 {
	var value uint32
	for range n {
		value = value<<1 | r.bit()
	}
	return value
}

func (r *bitReader) skip(n int) {
	if r.pos+n > len(r.data)*8 {
		r.pos = len(r.data) * 8
		r.err = errBitReaderEOF
		return
	}
	r.pos += n
}

func (r *bitReader) flag() bool {
	return r.bit() == 1
}

// ue reads an unsigned Exp-Golomb code.
func (r *bitReader) ue() uint32 {
	leadingZeros := 0
	for r.bit() == 0 {
		if r.err != nil || leadingZeros >= 31 {
			r.err = errBitReaderEOF
			return 0
		}
		leadingZeros++
	}

	return (1 << leadingZeros) - 1 + r.bits(leadingZeros)
}

// se reads a signed Exp-Golomb code.
func (r *bitReader) se() int32 {
	value := r.ue()
	if value%2 == 1 {
		return int32((value + 1) / 2)
	}
	return -int32(value / 2)
}

// uvlc reads an AV1 variable length unsigned integer.
func (r *bitReader) uvlc() uint32 {
	leadingZeros := 0
	for r.bit() == 0 {
		if r.err != nil {
			return 0
		}
		leadingZeros++
	}

	if leadingZeros >= 32 {
		return 1<<32 - 1
	}

	return (1 << leadingZeros) - 1 + r.bits(leadingZeros)
}
