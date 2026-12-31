package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"recorder/shine"
)

const (
	defaultSampleRate = 16000
	defaultBitrate    = 64
	captureChannels   = 1    // AudioRecord captures mono
	encodeChannels    = 1    // MP3 is encoded as mono
	minAudioReadSize  = 8192 // minimum bytes per AudioRecord read
)

var allowedBitrates = []int{64, 96, 112, 128, 160, 192}

func allowedBitratesForSampleRate(rate int) []int {
	// C Shine accepts up to 160 kbps for MPEG-2 rates (16/22.05 kHz) and up
	// to 192 kbps for MPEG-1 rates (32/44.1/48 kHz).
	maxBitrate := 160
	if rate >= 32000 {
		maxBitrate = 192
	}
	var out []int
	for _, b := range allowedBitrates {
		if b <= maxBitrate {
			out = append(out, b)
		}
	}
	return out
}

func clampBitrate(rate, bitrate int) int {
	allowed := allowedBitratesForSampleRate(rate)
	if len(allowed) == 0 {
		return defaultBitrate
	}
	for _, b := range allowed {
		if b == bitrate {
			return bitrate
		}
	}
	return allowed[len(allowed)-1]
}

// samplesPerFrame returns the number of samples per channel in one MP3 frame
// for the given sample rate. MPEG-1 rates use 2 granules (1152 samples);
// MPEG-2 and MPEG-2.5 rates use 1 granule (576 samples).
func samplesPerFrame(rate int) int {
	if rate >= 32000 {
		return 1152
	}
	return 576
}

// audioReadSizeFor targets about 250 ms of mono PCM16 audio per read, with a
// floor of 8 KiB. Larger reads mean fewer JNI calls and fewer wakeups while
// keeping stop latency bounded.
func audioReadSizeFor(rate int) int {
	size := rate * captureChannels * 2 / 4
	if size < minAudioReadSize {
		size = minAudioReadSize
	}
	return size
}

// timestampName formats the segment start time as YYYYMMDD_HHMMSS_mmm.
func timestampName(t time.Time) string {
	return t.Format("20060102_150405") + fmt.Sprintf("_%03d", t.Nanosecond()/1e6)
}

// durationSeconds converts captured samples to whole seconds, rounded to the
// nearest second with a minimum of one second for non-empty audio.
func durationSeconds(samples int64, rate int) int {
	if samples <= 0 || rate <= 0 {
		return 0
	}
	secs := int(math.Round(float64(samples) / float64(rate)))
	if secs < 1 {
		secs = 1
	}
	return secs
}

// stopRequested is set by the UI when the user taps Stop. The recording loop
// polls it between audio buffers so it can exit promptly.
var stopRequested atomic.Bool

// segmentRecorder writes PCM16 audio into MP3 files, rotating to a new file
// whenever the configured segment length is reached.
type segmentRecorder struct {
	dir            string
	segmentSamples int64
	sampleRate     int
	bitrate        int
	frameSamples   int
	voiceEnhance   bool
	onSegment      func(string)
	onCompleted    func(string)

	enc          *shine.Encoder
	file         *os.File
	writer       *bufio.Writer
	path         string
	startTime    time.Time
	pending      []int16
	fileSamples  int64
	fileCaptured int64
	totalSamples int64
	closed       bool
}

func newSegmentRecorder(dir string, minutes int, sampleRate int, bitrate int, onSegment, onCompleted func(string)) (*segmentRecorder, error) {
	if minutes <= 0 {
		minutes = defaultSegmentMinutes
	}
	if sampleRate <= 0 {
		sampleRate = defaultSampleRate
	}
	bitrate = clampBitrate(sampleRate, bitrate)
	return newSegmentRecorderSamples(dir, int64(minutes)*60*int64(sampleRate), sampleRate, bitrate, onSegment, onCompleted)
}

func newSegmentRecorderSamples(dir string, segmentSamples int64, sampleRate int, bitrate int, onSegment, onCompleted func(string)) (*segmentRecorder, error) {
	if segmentSamples <= 0 {
		return nil, fmt.Errorf("invalid segment length: %d", segmentSamples)
	}
	if sampleRate <= 0 {
		sampleRate = defaultSampleRate
	}
	bitrate = clampBitrate(sampleRate, bitrate)
	r := &segmentRecorder{
		dir:            dir,
		segmentSamples: segmentSamples,
		sampleRate:     sampleRate,
		bitrate:        bitrate,
		frameSamples:   samplesPerFrame(sampleRate),
		onSegment:      onSegment,
		onCompleted:    onCompleted,
	}
	if err := r.openNext(); err != nil {
		return nil, err
	}
	return r, nil
}

// newMP3Encoder creates the C Shine mono encoder. C Shine is used instead of
// the Go port because the Go port has mono/bitrate bugs that corrupt long
// streams (and its MPEG-1 mono side-information length was wrong in v0.2.0).
func newMP3Encoder(rate, bitrate int) (*shine.Encoder, error) {
	bitrate = clampBitrate(rate, bitrate)
	enc, err := shine.New(rate, bitrate)
	if err != nil {
		return nil, err
	}
	if enc.SamplesPerPass() != samplesPerFrame(rate) {
		enc.Close()
		return nil, fmt.Errorf("unexpected samples per pass: %d (want %d)", enc.SamplesPerPass(), samplesPerFrame(rate))
	}
	return enc, nil
}

func (r *segmentRecorder) openNext() error {
	now := time.Now()
	// Store as Music/YYYY/MM/DD/. While recording, the file name has no
	// duration yet; finalizeCurrentFile renames it once the segment ends.
	subDir := filepath.Join(r.dir, now.Format("2006"), now.Format("01"), now.Format("02"))
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		return err
	}
	base := fmt.Sprintf("%s_%dHz_%dkbps", timestampName(now), r.sampleRate, r.bitrate)
	var (
		path string
		f    *os.File
		err  error
	)
	for i := 0; ; i++ {
		name := base + ".mp3"
		if i > 0 {
			name = fmt.Sprintf("%s_%02d.mp3", base, i)
		}
		path = filepath.Join(subDir, name)
		f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			break
		}
		if !os.IsExist(err) {
			return err
		}
	}
	enc, err := newMP3Encoder(r.sampleRate, r.bitrate)
	if err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	r.file = f
	r.writer = bufio.NewWriterSize(f, 32*1024)
	r.path = path
	r.startTime = now
	r.enc = enc
	r.fileSamples = 0
	r.fileCaptured = 0
	if r.onSegment != nil {
		r.onSegment(path)
	}
	return nil
}

// Write consumes little-endian PCM16 bytes and encodes them into MP3 frames.
func (r *segmentRecorder) Write(pcm []byte) error {
	if r.closed {
		return fmt.Errorf("recorder already closed")
	}
	if len(pcm)%2 != 0 {
		pcm = pcm[:len(pcm)-1]
	}
	if len(pcm) == 0 {
		return nil
	}

	need := len(pcm) / 2
	start := len(r.pending)
	r.pending = append(r.pending, make([]int16, need*encodeChannels)...)
	for i := 0; i < need; i++ {
		v := int16(binary.LittleEndian.Uint16(pcm[2*i:]))
		for c := 0; c < encodeChannels; c++ {
			r.pending[start+i*encodeChannels+c] = v
		}
	}

	frameSize := r.frameSamples * encodeChannels
	for len(r.pending) >= frameSize {
		if err := r.encodeFrame(r.pending[:frameSize]); err != nil {
			return err
		}
		r.pending = r.pending[frameSize:]
	}
	return nil
}

func (r *segmentRecorder) write(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if r.writer != nil {
		_, err := r.writer.Write(data)
		return err
	}
	if r.file != nil {
		_, err := r.file.Write(data)
		return err
	}
	return nil
}

func (r *segmentRecorder) encodeFrame(frame []int16) error {
	data, err := r.enc.Encode(frame)
	if err != nil {
		return err
	}
	if err := r.write(data); err != nil {
		return err
	}
	r.fileSamples += int64(r.frameSamples)
	r.fileCaptured += int64(r.frameSamples)
	r.totalSamples += int64(r.frameSamples)
	if r.fileSamples >= r.segmentSamples {
		return r.rotate()
	}
	return nil
}

func (r *segmentRecorder) rotate() error {
	if r.enc != nil && r.file != nil {
		data, err := r.enc.Flush()
		if err != nil {
			return err
		}
		if err := r.write(data); err != nil {
			return err
		}
	}
	if r.enc != nil {
		r.enc.Close()
		r.enc = nil
	}
	if r.writer != nil {
		if err := r.writer.Flush(); err != nil {
			return err
		}
		r.writer = nil
	}
	if r.file != nil {
		if err := r.file.Close(); err != nil {
			return err
		}
		r.file = nil
	}
	if err := r.finalizeCurrentFile(); err != nil {
		return err
	}
	old := r.path
	if r.onCompleted != nil && old != "" {
		r.onCompleted(old)
	}
	return r.openNext()
}

// finalizeCurrentFile renames the current pending file to include its actual
// duration in seconds. The file must already be closed.
func (r *segmentRecorder) finalizeCurrentFile() error {
	if r.fileCaptured <= 0 || r.path == "" {
		return nil
	}
	dir := filepath.Dir(r.path)
	secs := durationSeconds(r.fileCaptured, r.sampleRate)
	base := fmt.Sprintf("%s_%ds_%dHz_%dkbps",
		timestampName(r.startTime), secs, r.sampleRate, r.bitrate)
	var candidate string
	for i := 0; ; i++ {
		name := base + ".mp3"
		if i > 0 {
			name = fmt.Sprintf("%s_%02d.mp3", base, i)
		}
		candidate = filepath.Join(dir, name)
		if candidate == r.path {
			break
		}
		if _, err := os.Stat(candidate); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		break
	}
	if candidate == r.path {
		return nil
	}
	if err := os.Rename(r.path, candidate); err != nil {
		return err
	}
	r.path = candidate
	return nil
}

// Close flushes the last partial frame and closes the current file.
func (r *segmentRecorder) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	var firstErr error

	if r.enc != nil && r.file != nil {
		frameSize := r.frameSamples * encodeChannels
		if len(r.pending) > 0 {
			leftover := len(r.pending) / encodeChannels
			for len(r.pending) < frameSize {
				r.pending = append(r.pending, 0)
			}
			data, err := r.enc.Encode(r.pending[:frameSize])
			if err != nil {
				firstErr = err
			} else if err := r.write(data); err != nil && firstErr == nil {
				firstErr = err
			}
			r.fileSamples += int64(r.frameSamples)
			r.fileCaptured += int64(leftover)
			r.totalSamples += int64(r.frameSamples)
			r.pending = nil
		}
		if r.totalSamples > 0 {
			data, err := r.enc.Flush()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
			} else if err := r.write(data); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	if r.enc != nil {
		r.enc.Close()
		r.enc = nil
	}
	if r.writer != nil {
		if err := r.writer.Flush(); err != nil && firstErr == nil {
			firstErr = err
		}
		r.writer = nil
	}
	if r.file != nil {
		if err := r.file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		r.file = nil
		if r.totalSamples == 0 {
			_ = os.Remove(r.path)
		} else {
			if err := r.finalizeCurrentFile(); err != nil && firstErr == nil {
				firstErr = err
			}
			if r.onCompleted != nil {
				r.onCompleted(r.path)
			}
		}
	}
	return firstErr
}

func (r *segmentRecorder) currentPath() string {
	return r.path
}

// recordSession starts the foreground service, records until stopRequested is
// set, then flushes the current segment and stops the service.
func recordSession(minutes int, sampleRate int, bitrate int, voiceEnhance bool, onSegment, onCompleted func(string), onProgress func(time.Duration, string), onDir func(string)) error {
	if err := platformStartService(minutes); err != nil {
		return err
	}
	defer platformStopService()

	dir, err := platformMusicDir()
	if err != nil {
		return err
	}
	if onDir != nil {
		onDir(dir)
	}
	rec, err := newSegmentRecorder(dir, minutes, sampleRate, bitrate, onSegment, onCompleted)
	if err != nil {
		return err
	}
	rec.voiceEnhance = voiceEnhance

	recErr := platformRecordLoop(rec, onProgress)
	closeErr := rec.Close()
	if recErr != nil {
		return recErr
	}
	return closeErr
}
