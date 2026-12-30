// Package shine wraps the C Shine MP3 encoder library.
package shine

/*
#cgo CFLAGS: -I${SRCDIR} -DSHINE_NO_ENVIRONMENT
#cgo LDFLAGS: -lm
#include "shine.h"
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// Encoder is a mono Shine MP3 encoder.
type Encoder struct {
	ptr            C.shine_t
	samplesPerPass int
}

// New creates a mono encoder for the given sample rate and bitrate.
func New(rate, bitrate int) (*Encoder, error) {
	if C.shine_check_config(C.int(rate), C.int(bitrate)) < 0 {
		return nil, fmt.Errorf("unsupported MP3 config: %d Hz / %d kbps", rate, bitrate)
	}

	var cfg C.shine_config_t
	C.shine_set_config_mpeg_defaults(&cfg.mpeg)
	cfg.wave.channels = 1
	cfg.wave.samplerate = C.int(rate)
	cfg.mpeg.mode = C.SHINE_MONO
	cfg.mpeg.bitrate = C.int(bitrate)
	// Quality 0 disables the psychoacoustic model and bit reservoir, so each
	// input frame yields exactly one output frame.
	cfg.mpeg.quality = 0

	ptr := C.shine_initialise(&cfg)
	if ptr == nil {
		return nil, errors.New("shine_initialise failed")
	}
	return &Encoder{
		ptr:            ptr,
		samplesPerPass: int(C.shine_samples_per_pass(ptr)),
	}, nil
}

// SamplesPerPass returns the number of mono samples expected by Encode.
func (e *Encoder) SamplesPerPass() int {
	return e.samplesPerPass
}

// Encode encodes exactly SamplesPerPass mono PCM16 samples.
func (e *Encoder) Encode(pcm []int16) ([]byte, error) {
	if e.ptr == nil {
		return nil, errors.New("encoder is closed")
	}
	if len(pcm) != e.samplesPerPass {
		return nil, fmt.Errorf("need %d samples, got %d", e.samplesPerPass, len(pcm))
	}
	var written C.int
	data := C.shine_encode_buffer_interleaved(
		e.ptr,
		(*C.int16_t)(unsafe.Pointer(&pcm[0])),
		&written,
	)
	if written < 0 {
		return nil, errors.New("shine encode failed")
	}
	if written == 0 || data == nil {
		return nil, nil
	}
	return C.GoBytes(unsafe.Pointer(data), written), nil
}

// Flush drains the encoder's remaining frames.
func (e *Encoder) Flush() ([]byte, error) {
	if e.ptr == nil {
		return nil, errors.New("encoder is closed")
	}
	var written C.int
	data := C.shine_flush(e.ptr, &written)
	if written < 0 {
		return nil, errors.New("shine flush failed")
	}
	if written == 0 || data == nil {
		return nil, nil
	}
	return C.GoBytes(unsafe.Pointer(data), written), nil
}

// Close frees the encoder.
func (e *Encoder) Close() {
	if e.ptr != nil {
		C.shine_close(e.ptr)
		e.ptr = nil
	}
}
