//go:build !android

package main

import (
	"errors"
	"time"
)

func platformSupported() bool { return false }

func platformHasRecordPermission() bool { return false }

func platformRequestPermissions() {}

func platformRequestNotificationPermission() {}

func platformOpenAppSettings() {}

func platformOpenDirectory(path string) {}

func platformMusicDir() (string, error) { return "", errors.New("录音功能仅支持 Android") }

func platformStartService(minutes int) error { return errors.New("录音功能仅支持 Android") }

func platformStopService() {}

func platformRecordLoop(rec *segmentRecorder, onProgress func(time.Duration, string)) error {
	return errors.New("录音功能仅支持 Android")
}

func platformStopRequest() { stopRequested.Store(true) }
