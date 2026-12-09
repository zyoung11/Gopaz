package main

import (
	"fmt"
	"strings"
)

// EncoderSpec describes one video encoder.
type EncoderSpec struct {
	ID   string
	Desc string
	// Family selects the rate control dialect: nvenc, qsv or empty for the rest.
	Family string
	// MaxDim is the largest supported width or height in pixels; zero means unlimited.
	MaxDim int
	// Base holds the base video encoding arguments.
	Base []string
	// Extensions lists the container extensions this encoder accepts.
	Extensions []string
	// CQP maps a quality tier (High/Mid/Low) to a constqp value.
	CQP map[string]int
	// HasCQP reports whether the encoder supports constqp (CQ) mode.
	HasCQP bool
	// RateControl reports whether the encoder supports cbr/vbr rate control.
	RateControl bool
}

// EncoderRegistry returns every encoder indexed by ID.
func EncoderRegistry() map[string]*EncoderSpec {
	return map[string]*EncoderSpec{
		"h264-main-win-nvidia": {
			ID: "h264-main-win-nvidia", Desc: "H.264 High, NVENC, 8bit",
			MaxDim:     4096,
			Base:       strings.Fields("-c:v h264_nvenc -profile:v high -pix_fmt yuv420p -g 30"),
			Extensions: []string{"mov", "mkv", "mp4"},
			CQP:        map[string]int{"High": 18, "Mid": 25, "Low": 28}, HasCQP: true, RateControl: true,
		},
		"h264-main-sw": {
			ID: "h264-main-sw", Desc: "H.264 High, libx264, 8bit",
			Base:       strings.Fields("-c:v libx264 -profile:v high -pix_fmt yuv420p -g 30 -preset veryfast -crf 18"),
			Extensions: []string{"mov", "mkv", "mp4"},
		},
		"h264-main-win-qsv": {
			ID: "h264-main-win-qsv", Desc: "H.264 High, Quick Sync, 8bit",
			Family:     "qsv",
			MaxDim:     4096,
			Base:       strings.Fields("-c:v h264_qsv -profile:v high -pix_fmt yuv420p -g 30 -preset medium"),
			Extensions: []string{"mov", "mkv", "mp4"},
			CQP:        map[string]int{"High": 18, "Mid": 25, "Low": 28}, HasCQP: true, RateControl: true,
		},
		"h265-main-win-qsv": {
			ID: "h265-main-win-qsv", Desc: "H.265 Main, Quick Sync, 8bit",
			Family:     "qsv",
			Base:       strings.Fields("-c:v hevc_qsv -profile:v main -pix_fmt yuv420p -tag:v hvc1 -g 30 -preset medium"),
			Extensions: []string{"mov", "mkv", "mp4"},
			CQP:        map[string]int{"High": 15, "Mid": 25, "Low": 28}, HasCQP: true, RateControl: true,
		},
		"h265-main-win-nvidia": {
			ID: "h265-main-win-nvidia", Desc: "H.265 Main, NVENC, 8bit",
			Base:       strings.Fields("-c:v hevc_nvenc -profile:v main -pix_fmt yuv420p -b_ref_mode disabled -tag:v hvc1 -g 30"),
			Extensions: []string{"mov", "mkv", "mp4"},
			CQP:        map[string]int{"High": 15, "Mid": 25, "Low": 28}, HasCQP: true, RateControl: true,
		},
		"h265-main10-win-nvidia": {
			ID: "h265-main10-win-nvidia", Desc: "H.265 Main10, NVENC, 10bit",
			Base:       strings.Fields("-c:v hevc_nvenc -profile:v main10 -pix_fmt p010le -b_ref_mode disabled -tag:v hvc1 -g 30"),
			Extensions: []string{"mov", "mkv", "mp4"},
			CQP:        map[string]int{"High": 15, "Mid": 25, "Low": 28}, HasCQP: true, RateControl: true,
		},
		"av1-win-nvidia": {
			ID: "av1-win-nvidia", Desc: "AV1, NVENC, 8bit",
			Base:       strings.Fields("-c:v av1_nvenc -preset p6 -tile-columns 2 -tile-rows 2 -pix_fmt yuv420p"),
			Extensions: []string{"mkv", "webm", "mp4"}, HasCQP: false, RateControl: true,
		},
		"av1-10bit-win-nvidia": {
			ID: "av1-10bit-win-nvidia", Desc: "AV1, NVENC, 10bit",
			Base:       strings.Fields("-c:v av1_nvenc -preset p6 -tile-columns 2 -tile-rows 2 -pix_fmt p010le"),
			Extensions: []string{"mkv", "webm", "mp4"}, HasCQP: false, RateControl: true,
		},
		"prores-422-hq-win": {
			ID: "prores-422-hq-win", Desc: "ProRes 422 HQ, 10bit, mov",
			Base:       strings.Fields("-c:v prores_ks -profile:v 3 -vendor apl0 -quant_mat hq -bits_per_mb 1350 -pix_fmt yuv422p10le"),
			Extensions: []string{"mov"},
		},
		"prores-422-std-win": {
			ID: "prores-422-std-win", Desc: "ProRes 422, 10bit, mov",
			Base:       strings.Fields("-c:v prores_ks -profile:v 2 -vendor apl0 -quant_mat hq -bits_per_mb 1350 -pix_fmt yuv422p10le"),
			Extensions: []string{"mov"},
		},
		"prores-422-lt-win": {
			ID: "prores-422-lt-win", Desc: "ProRes 422 LT, 10bit, mov",
			Base:       strings.Fields("-c:v prores_ks -profile:v 1 -vendor apl0 -quant_mat lt -bits_per_mb 525 -pix_fmt yuv422p10le"),
			Extensions: []string{"mov"},
		},
		"ffv1-10bit-444": {
			ID: "ffv1-10bit-444", Desc: "FFV1 lossless, 10bit 4:4:4",
			Base:       strings.Fields("-level 3 -c:v ffv1 -pix_fmt yuv444p10le -slices 16 -slicecrc 1 -g 1"),
			Extensions: []string{"mkv", "mov", "avi"},
		},
		"ffv1-10bit-420": {
			ID: "ffv1-10bit-420", Desc: "FFV1 lossless, 10bit 4:2:0",
			Base:       strings.Fields("-level 3 -c:v ffv1 -pix_fmt yuv420p10le -slices 16 -slicecrc 1 -g 1"),
			Extensions: []string{"mkv", "mov", "avi"},
		},
		"vp9-best": {
			ID: "vp9-best", Desc: "VP9 best, software",
			Base:       strings.Fields("-strict -2 -c:v libvpx-vp9 -pix_fmt yuv420p -row-mt 1 -deadline best"),
			Extensions: []string{"mp4", "mkv", "webm"}, RateControl: true,
		},
	}
}

// encoderHint adds troubleshooting context to encoder failures reported by ffmpeg.
func encoderHint(stderr string) string {
	if strings.Contains(stderr, "No capable devices") {
		return "; the GPU encoder is unavailable, busy or the output exceeds its size limit, use an H.265 or software encoder"
	}
	return ""
}

// ValidateEncoderSize reports whether the encoder supports the output dimensions.
func ValidateEncoderSize(id string, w, h int) error {
	e, err := GetEncoder(id)
	if err != nil {
		return err
	}
	if e.MaxDim > 0 && (w > e.MaxDim || h > e.MaxDim) {
		return fmt.Errorf("%s does not support %dx%d, pick an H.265 or software encoder", e.Desc, w, h)
	}
	return nil
}

// GetEncoder returns the encoder with the given ID.
func GetEncoder(id string) (*EncoderSpec, error) {
	e := EncoderRegistry()[id]
	if e == nil {
		var ids []string
		for _, k := range EncoderIDs() {
			ids = append(ids, k)
		}
		return nil, fmt.Errorf("unknown encoder %q, available: %s", id, strings.Join(ids, ", "))
	}
	return e, nil
}

// EncoderIDs returns the encoder IDs in a stable order.
func EncoderIDs() []string {
	return []string{
		"h264-main-win-nvidia", "h264-main-sw", "h265-main-win-nvidia", "h265-main10-win-nvidia",
		"h264-main-win-qsv", "h265-main-win-qsv",
		"av1-win-nvidia", "av1-10bit-win-nvidia",
		"prores-422-hq-win", "prores-422-std-win", "prores-422-lt-win",
		"ffv1-10bit-444", "ffv1-10bit-420", "vp9-best",
	}
}

// EncodeOptions holds the tunable encoding settings.
type EncodeOptions struct {
	EncoderID string
	// Quality is High/Mid/Low and applies to CQ mode.
	Quality string
	// QP overrides Quality when non-zero.
	QP int
	// RateControl is cq, cbr, or vbr, defaulting to cq.
	RateControl string
	// Bitrate is the target bitrate in Mbps for cbr/vbr.
	Bitrate int
}

// BuildArgs builds the full video encoding argument list.
func BuildArgs(opt EncodeOptions) ([]string, error) {
	e, err := GetEncoder(opt.EncoderID)
	if err != nil {
		return nil, err
	}
	args := append([]string{}, e.Base...)
	rc := opt.RateControl
	if rc == "" {
		rc = "cq"
	}
	switch rc {
	case "cq":
		if e.HasCQP {
			qp := opt.QP
			if qp == 0 {
				q := opt.Quality
				if q == "" {
					q = "High"
				}
				var ok bool
				qp, ok = e.CQP[q]
				if !ok {
					return nil, fmt.Errorf("encoder %s does not support quality %q (use High/Mid/Low)", e.ID, q)
				}
			}
			if e.Family == "qsv" {
				args = append(args, "-global_quality", fmt.Sprintf("%d", qp))
			} else {
				args = append(args, strings.Fields("-preset p7 -tune hq -rc constqp -rc-lookahead 20 -spatial_aq 1 -aq-strength 15 -b:v 0")...)
				args = append(args, "-qp", fmt.Sprintf("%d", qp))
			}
		}
	case "cbr":
		if !e.RateControl {
			return nil, fmt.Errorf("encoder %s does not support cbr", e.ID)
		}
		if opt.Bitrate <= 0 {
			return nil, fmt.Errorf("cbr requires --bitrate (Mbps)")
		}
		if e.Family == "qsv" {
			args = append(args, "-b:v", fmt.Sprintf("%dM", opt.Bitrate), "-maxrate", fmt.Sprintf("%dM", opt.Bitrate))
		} else {
			args = append(args, strings.Fields("-rc cbr -preset p6")...)
			args = append(args, "-b:v", fmt.Sprintf("%dM", opt.Bitrate))
		}
	case "vbr":
		if !e.RateControl {
			return nil, fmt.Errorf("encoder %s does not support vbr", e.ID)
		}
		if opt.Bitrate <= 0 {
			return nil, fmt.Errorf("vbr requires --bitrate (Mbps)")
		}
		if e.Family == "qsv" {
			args = append(args, "-global_quality", "19", "-maxrate", fmt.Sprintf("%dM", opt.Bitrate))
		} else {
			args = append(args, strings.Fields("-preset p7 -tune hq -rc vbr -b:v 0")...)
			args = append(args, "-cq", "19", "-maxrate", fmt.Sprintf("%dM", opt.Bitrate))
		}
	default:
		return nil, fmt.Errorf("unknown rate control %q (use cq/cbr/vbr)", rc)
	}
	if e.HasCQP {
		args = append(args, "-color_primaries", "bt709", "-color_trc", "bt709", "-colorspace", "bt709", "-color_range", "tv")
		switch {
		case strings.HasPrefix(e.ID, "h265"):
			args = append(args, "-bsf:v", "hevc_metadata=colour_primaries=1:transfer_characteristics=1:matrix_coefficients=1")
		case strings.HasPrefix(e.ID, "h264"):
			args = append(args, "-bsf:v", "h264_metadata=colour_primaries=1:transfer_characteristics=1:matrix_coefficients=1")
		}
	}
	if len(e.Extensions) > 0 {
		args = append(args, "-movflags", "+faststart")
	}
	return args, nil
}

// AudioCodec returns the ffmpeg arguments for the given audio mode.
func AudioCodec(mode string, bitrate int) ([]string, error) {
	switch mode {
	case "", "copy":
		return []string{"-c:a", "copy"}, nil
	case "aac":
		if bitrate <= 0 {
			bitrate = 320
		}
		return []string{"-c:a", "aac", "-ac", "2", "-b:a", fmt.Sprintf("%dk", bitrate)}, nil
	case "ac3":
		if bitrate <= 0 {
			bitrate = 448
		}
		return []string{"-c:a", "ac3", "-b:a", fmt.Sprintf("%dk", bitrate)}, nil
	case "pcm":
		return []string{"-c:a", "pcm_s24le"}, nil
	case "vorbis":
		return []string{"-c:a", "vorbis", "-ac", "2"}, nil
	case "none":
		return []string{"-an"}, nil
	default:
		return nil, fmt.Errorf("unknown audio codec %q (use copy/aac/ac3/pcm/vorbis/none)", mode)
	}
}
