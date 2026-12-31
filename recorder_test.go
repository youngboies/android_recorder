package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	gomp3 "github.com/hajimehoshi/go-mp3"
)

var mp3PathPattern = regexp.MustCompile(`^\d{4}/\d{2}/\d{2}/(\d{8})_(\d{6})_(\d{3})_(\d+)s_(\d+)Hz_(\d+)kbps(_\d{2})?\.mp3$`)

type mp3NameInfo struct {
	duration int
	rate     int
	bitrate  int
}

func sinePCMSamples(samples int, rate int) []byte {
	pcm := make([]byte, 0, samples*2)
	for i := 0; i < samples; i++ {
		v := int16(12000 * math.Sin(2*math.Pi*440*float64(i)/float64(rate)))
		pcm = append(pcm, byte(v), byte(v>>8))
	}
	return pcm
}

func sinePCM(frames int) []byte {
	return sinePCMSamples(frames*samplesPerFrame(defaultSampleRate), defaultSampleRate)
}

func collectMP3Files(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !info.IsDir() && strings.HasSuffix(path, ".mp3") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func checkMP3Path(t *testing.T, dir, file string) mp3NameInfo {
	t.Helper()
	rel, err := filepath.Rel(dir, file)
	if err != nil {
		t.Fatal(err)
	}
	rel = filepath.ToSlash(rel)
	m := mp3PathPattern.FindStringSubmatch(rel)
	if m == nil {
		t.Fatalf("unexpected recording path: %s", rel)
	}
	parts := strings.Split(rel, "/")
	if len(parts) != 4 {
		t.Fatalf("unexpected path depth: %s", rel)
	}
	dateDir := parts[0] + parts[1] + parts[2]
	if dateDir != m[1] {
		t.Fatalf("date directory %s does not match filename date %s", dateDir, m[1])
	}
	duration, err := strconv.Atoi(m[4])
	if err != nil {
		t.Fatal(err)
	}
	rate, err := strconv.Atoi(m[5])
	if err != nil {
		t.Fatal(err)
	}
	bitrate, err := strconv.Atoi(m[6])
	if err != nil {
		t.Fatal(err)
	}
	return mp3NameInfo{duration: duration, rate: rate, bitrate: bitrate}
}

func decodeMP3(t *testing.T, file string) int {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 4 || data[0] != 0xFF || data[1]&0xE0 != 0xE0 {
		t.Fatalf("%s does not start with an MP3 frame sync: % x", file, data[:min(4, len(data))])
	}
	dec, err := gomp3.NewDecoder(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode %s: %v", file, err)
	}
	n, err := io.Copy(io.Discard, dec)
	if err != nil {
		t.Fatalf("read decoded %s: %v", file, err)
	}
	if n == 0 {
		t.Fatalf("%s decoded to zero bytes", file)
	}
	return int(n)
}

func TestSegmentRecorderRotation(t *testing.T) {
	dir := t.TempDir()

	var opened, completed []string
	// 5 MP3 frames per segment.
	frameSize := samplesPerFrame(defaultSampleRate)
	r, err := newSegmentRecorderSamples(dir, int64(frameSize*5), defaultSampleRate, defaultBitrate,
		func(p string) { opened = append(opened, p) },
		func(p string) { completed = append(completed, p) },
	)
	if err != nil {
		t.Fatalf("newSegmentRecorderSamples: %v", err)
	}

	const totalFrames = 12
	pcm := sinePCM(totalFrames)

	// Feed in odd-sized chunks to exercise the pending-frame buffer.
	for off := 0; off < len(pcm); {
		n := 1000
		if off+n > len(pcm) {
			n = len(pcm) - off
		}
		if err := r.Write(pcm[off : off+n]); err != nil {
			t.Fatalf("Write: %v", err)
		}
		off += n
	}
	if err := r.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	files := collectMP3Files(t, dir)
	if len(files) != 3 {
		t.Fatalf("want 3 segment files, got %d", len(files))
	}
	if len(opened) != 3 {
		t.Fatalf("want 3 onSegment calls, got %d", len(opened))
	}
	if len(completed) != 3 {
		t.Fatalf("want 3 onCompleted calls, got %d", len(completed))
	}

	totalDecoded := 0
	for _, f := range files {
		info := checkMP3Path(t, dir, f)
		if info.duration != 1 || info.rate != defaultSampleRate || info.bitrate != defaultBitrate {
			t.Fatalf("unexpected name info for %s: %+v", f, info)
		}
		totalDecoded += decodeMP3(t, f)
	}

	// Decoded PCM is 16-bit; allow for channel duplication in the decoder.
	wantSamples := totalFrames * frameSize
	if totalDecoded < wantSamples*2 {
		t.Fatalf("decoded %d bytes, want at least %d", totalDecoded, wantSamples*2)
	}
}

func TestSegmentRecorderSampleRatesAndBitrates(t *testing.T) {
	for _, rate := range allowedSampleRates {
		for _, bitrate := range allowedBitratesForSampleRate(rate) {
			t.Run(fmt.Sprintf("%d-%dk", rate, bitrate), func(t *testing.T) {
				dir := t.TempDir()
				// 2 seconds per segment, 3 seconds of audio -> 2 files.
				r, err := newSegmentRecorderSamples(dir, int64(rate*2), rate, bitrate, nil, nil)
				if err != nil {
					t.Fatalf("newSegmentRecorderSamples: %v", err)
				}
				if err := r.Write(sinePCMSamples(rate*3, rate)); err != nil {
					t.Fatalf("Write: %v", err)
				}
				if err := r.Close(); err != nil {
					t.Fatalf("Close: %v", err)
				}
				files := collectMP3Files(t, dir)
				if len(files) != 2 {
					t.Fatalf("want 2 segment files, got %d", len(files))
				}
				var durations []int
				for _, f := range files {
					info := checkMP3Path(t, dir, f)
					if info.rate != rate || info.bitrate != bitrate {
						t.Fatalf("name info for %s = %+v, want rate %d bitrate %d", f, info, rate, bitrate)
					}
					durations = append(durations, info.duration)
					decodeMP3(t, f)
				}
				if !reflect.DeepEqual(durations, []int{2, 1}) {
					t.Fatalf("durations = %v, want [2 1]", durations)
				}
			})
		}
	}
}

func TestAllowedBitrates(t *testing.T) {
	want := map[int][]int{
		16000: {64, 96, 112, 128, 160},
		22050: {64, 96, 112, 128, 160},
		32000: {64, 96, 112, 128, 160, 192},
		44100: {64, 96, 112, 128, 160, 192},
		48000: {64, 96, 112, 128, 160, 192},
	}
	for rate, expected := range want {
		got := allowedBitratesForSampleRate(rate)
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("allowedBitratesForSampleRate(%d) = %v, want %v", rate, got, expected)
		}
	}
	if got := clampBitrate(16000, 128); got != 128 {
		t.Fatalf("clampBitrate(16000, 128) = %d, want 128", got)
	}
	if got := clampBitrate(16000, 192); got != 160 {
		t.Fatalf("clampBitrate(16000, 192) = %d, want 160", got)
	}
	if got := clampBitrate(22050, 192); got != 160 {
		t.Fatalf("clampBitrate(22050, 192) = %d, want 160", got)
	}
}

func TestSegmentSamplesForSampleRate(t *testing.T) {
	r, err := newSegmentRecorder(t.TempDir(), 10, 16000, 112, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if want := int64(10 * 60 * 16000); r.segmentSamples != want {
		t.Fatalf("segmentSamples = %d, want %d", r.segmentSamples, want)
	}
	if r.frameSamples != 576 {
		t.Fatalf("frameSamples = %d, want 576", r.frameSamples)
	}
	if r.bitrate != 112 {
		t.Fatalf("bitrate = %d, want 112", r.bitrate)
	}
}

func BenchmarkEncodeFrame(b *testing.B) {
	enc, err := newMP3Encoder(defaultSampleRate, defaultBitrate)
	if err != nil {
		b.Fatal(err)
	}
	defer enc.Close()
	frame := make([]int16, samplesPerFrame(defaultSampleRate))
	for i := range frame {
		frame[i] = int16(12000 * math.Sin(2*math.Pi*440*float64(i)/float64(defaultSampleRate)))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := enc.Encode(frame); err != nil {
			b.Fatal(err)
		}
	}
}
