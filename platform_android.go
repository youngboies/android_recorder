//go:build android

package main

import (
	"time"

	"fyne.io/fyne/v2/driver"
)

func platformSupported() bool { return true }

func platformHasRecordPermission() bool {
	ok := false
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		ok = jniHasPermission(ac.Env, ac.Ctx)
		return nil
	})
	return ok
}

func platformRequestPermissions() {
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		jniRequestPermissions(ac.Env, ac.Ctx)
		return nil
	})
}

func platformRequestNotificationPermission() {
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		jniRequestNotificationPermission(ac.Env, ac.Ctx)
		return nil
	})
}

func platformOpenAppSettings() {
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		jniOpenAppSettings(ac.Env, ac.Ctx)
		return nil
	})
}

func platformOpenDirectory(path string) {
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		jniOpenDirectory(ac.Env, ac.Ctx, path)
		return nil
	})
}

func platformMusicDir() (string, error) {
	var (
		dir string
		err error
	)
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		dir, err = jniMusicDir(ac.Env, ac.Ctx)
		return nil
	})
	return dir, err
}

func platformStartService(minutes int) error {
	var err error
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		err = jniStartService(ac.Env, ac.Ctx, minutes)
		return nil
	})
	return err
}

func platformStopService() {
	_ = driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		jniStopService(ac.Env, ac.Ctx)
		return nil
	})
}

func platformRecordLoop(rec *segmentRecorder, onProgress func(time.Duration, string)) error {
	return driver.RunNative(func(v any) error {
		ac := v.(*driver.AndroidContext)
		return jniRecordLoop(ac.Env, ac.Ctx, rec, onProgress)
	})
}

func platformStopRequest() { stopRequested.Store(true) }
