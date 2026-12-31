package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	appTitle              = "录音机"
	defaultSegmentMinutes = 10
	prefSegmentMinutes    = "segment_minutes"
	prefSampleRate        = "sample_rate"
	prefBitrate           = "bitrate"
	prefTheme             = "theme"
	prefVoiceEnhance      = "voice_enhance"
	maxSegmentMinutes     = 1440
)

var allowedSampleRates = []int{16000, 22050, 32000, 44100, 48000}

type phase int

const (
	phaseIdle phase = iota
	phaseWaitingPermission
	phaseStarting
	phaseRecording
	phaseStopping
)

var (
	mu             sync.Mutex
	currentPhase   = phaseIdle
	currentFile    string
	completedFiles []string
	startedAt      time.Time
	sessionMinutes = defaultSegmentMinutes
	sessionRate    = defaultSampleRate
	sessionBitrate = defaultBitrate
	sessionEnhance bool
	outputDir      string
	lastError      string
)

var appForeground atomic.Bool

var (
	statusLabel  *widget.Label
	elapsedLabel *widget.Label
	fileLabel    *widget.Label
	startButton  *widget.Button
)

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func parseMinutes(s string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v < 1 || v > maxSegmentMinutes {
		return 0, fmt.Errorf("分段时长需为 1-%d 的整数（分钟）", maxSegmentMinutes)
	}
	return v, nil
}

func sampleRateOptions() []string {
	out := make([]string, len(allowedSampleRates))
	for i, r := range allowedSampleRates {
		out[i] = strconv.Itoa(r)
	}
	return out
}

func isAllowedSampleRate(rate int) bool {
	for _, r := range allowedSampleRates {
		if r == rate {
			return true
		}
	}
	return false
}

func parseSampleRate(s string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || !isAllowedSampleRate(v) {
		return 0, fmt.Errorf("不支持的采样率: %q", s)
	}
	return v, nil
}

// runOnUI schedules fn on the Fyne UI goroutine. The recover guards against
// the Fyne runtime having already shut down while a background recording
// goroutine is still winding down.
func runOnUI(fn func()) {
	defer func() { _ = recover() }()
	fyne.Do(fn)
}

// refresh pushes the current state into the Fyne widgets. It is safe to call
// from any goroutine because the actual widget updates happen via fyne.Do.
func refresh() {
	if !appForeground.Load() {
		return
	}

	mu.Lock()
	ph := currentPhase
	cur := currentFile
	completed := len(completedFiles)
	start := startedAt
	mins := sessionMinutes
	rate := sessionRate
	bitrate := sessionBitrate
	enhance := sessionEnhance
	dir := outputDir
	errText := lastError
	mu.Unlock()

	elapsed := time.Duration(0)
	if (ph == phaseRecording || ph == phaseStopping) && !start.IsZero() {
		elapsed = time.Since(start)
	}

	runOnUI(func() {
		switch ph {
		case phaseIdle:
			if errText != "" {
				statusLabel.SetText("空闲（错误: " + errText + "）")
			} else {
				statusLabel.SetText("空闲")
			}
			elapsedLabel.SetText("")
		case phaseWaitingPermission:
			statusLabel.SetText("等待录音权限…（点击取消）")
		case phaseStarting:
			statusLabel.SetText("正在启动…")
		case phaseRecording:
			status := "录音中（" + strconv.Itoa(rate) + " Hz / " +
				strconv.Itoa(bitrate) + " kbps，每 " + strconv.Itoa(mins) + " 分钟分段"
			if enhance {
				status += "，人声增强"
			}
			statusLabel.SetText(status + "）")
			elapsedLabel.SetText("已录制: " + formatDuration(elapsed))
		case phaseStopping:
			statusLabel.SetText("正在停止…")
			elapsedLabel.SetText("已录制: " + formatDuration(elapsed))
		}

		if cur != "" {
			display := cur
			if dir != "" {
				if rel, err := filepath.Rel(dir, cur); err == nil {
					display = filepath.ToSlash(rel)
				}
			}
			fileLabel.SetText("当前文件: " + display)
		} else {
			fileLabel.SetText("当前文件: -")
		}
		if dirLabel != nil {
			if dir != "" {
				dirLabel.SetText("输出目录: " + dir)
			} else {
				dirLabel.SetText("输出目录: -")
			}
		}
		if filesLabel != nil {
			filesLabel.SetText(fmt.Sprintf("已完成分段: %d", completed))
		}

		switch ph {
		case phaseIdle:
			startButton.SetText("开始录音")
			startButton.Enable()
		case phaseRecording:
			startButton.SetText("停止录音")
			startButton.Enable()
		case phaseWaitingPermission:
			startButton.SetText("取消")
			startButton.Enable()
		default:
			startButton.Disable()
		}
		setSettingsEnabled(ph == phaseIdle)
	})
}

func onStartStop() {
	mu.Lock()
	ph := currentPhase
	mu.Unlock()

	switch ph {
	case phaseRecording:
		platformStopRequest()
		mu.Lock()
		if currentPhase == phaseRecording {
			currentPhase = phaseStopping
		}
		mu.Unlock()
		refresh()

	case phaseIdle:
		mins, rate, bitrate, enhance, err := validateSettings()
		if err != nil {
			if settingsError != nil {
				settingsError.SetText(err.Error())
			}
			mu.Lock()
			lastError = err.Error()
			mu.Unlock()
			refresh()
			openSettings()
			return
		}
		if !platformSupported() {
			mu.Lock()
			lastError = "录音功能仅支持 Android"
			mu.Unlock()
			refresh()
			return
		}
		prefs := fyne.CurrentApp().Preferences()
		prefs.SetInt(prefSegmentMinutes, mins)
		prefs.SetInt(prefSampleRate, rate)
		prefs.SetInt(prefBitrate, bitrate)

		if !platformHasRecordPermission() {
			mu.Lock()
			currentPhase = phaseWaitingPermission
			lastError = ""
			mu.Unlock()
			refresh()
			platformRequestPermissions()
			go waitForPermission(mins, rate, bitrate, enhance)
			return
		}
		startSession(mins, rate, bitrate, enhance)

	case phaseWaitingPermission:
		// Cancel waiting for the permission dialog. The poller sees the phase
		// change and exits on its next tick.
		mu.Lock()
		if currentPhase == phaseWaitingPermission {
			currentPhase = phaseIdle
		}
		mu.Unlock()
		refresh()

	default:
		// Ignore taps while starting or stopping.
	}
}

func waitForPermission(mins int, rate int, bitrate int, enhance bool) {
	deadline := time.Now().Add(120 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(300 * time.Millisecond)

		mu.Lock()
		if currentPhase != phaseWaitingPermission {
			mu.Unlock()
			return
		}
		mu.Unlock()

		if platformHasRecordPermission() {
			// Give the system permission dialog a moment to finish closing so
			// the activity is resumed before we start the foreground service.
			time.Sleep(300 * time.Millisecond)
			mu.Lock()
			if currentPhase != phaseWaitingPermission {
				mu.Unlock()
				return
			}
			currentPhase = phaseIdle
			mu.Unlock()
			startSession(mins, rate, bitrate, enhance)
			return
		}
	}

	mu.Lock()
	if currentPhase == phaseWaitingPermission {
		currentPhase = phaseIdle
		lastError = "未获得录音权限"
	}
	mu.Unlock()
	refresh()
}

func startSession(mins int, rate int, bitrate int, enhance bool) {
	mu.Lock()
	if currentPhase != phaseIdle {
		mu.Unlock()
		return
	}
	currentPhase = phaseStarting
	lastError = ""
	sessionMinutes = mins
	sessionRate = rate
	sessionBitrate = bitrate
	sessionEnhance = enhance
	currentFile = ""
	completedFiles = nil
	startedAt = time.Time{}
	stopRequested.Store(false)
	mu.Unlock()
	refresh()

	go func() {
		err := recordSession(mins, rate, bitrate, enhance,
			func(path string) {
				first := false
				mu.Lock()
				currentFile = path
				if currentPhase == phaseStarting {
					currentPhase = phaseRecording
					startedAt = time.Now()
					first = true
				}
				mu.Unlock()
				if first {
					// The foreground service is already running at this point.
					// Ask for notification permission now so we never start the
					// microphone service while a permission dialog has the app
					// paused (Android 12+ forbids that).
					platformRequestNotificationPermission()
				}
				refresh()
			},
			func(path string) {
				mu.Lock()
				completedFiles = append(completedFiles, path)
				currentFile = path
				mu.Unlock()
				refresh()
			},
			func(_ time.Duration, file string) {
				mu.Lock()
				if file != "" {
					currentFile = file
				}
				mu.Unlock()
				refresh()
			},
			func(dir string) {
				mu.Lock()
				outputDir = dir
				mu.Unlock()
				refresh()
			},
		)

		mu.Lock()
		if err != nil {
			lastError = err.Error()
		}
		currentPhase = phaseIdle
		mu.Unlock()
		refresh()
	}()
}

func latestDirPath() string {
	mu.Lock()
	cur := currentFile
	completed := completedFiles
	out := outputDir
	mu.Unlock()

	if cur != "" {
		return filepath.Dir(cur)
	}
	if len(completed) > 0 {
		return filepath.Dir(completed[len(completed)-1])
	}
	if out == "" {
		dir, err := platformMusicDir()
		if err != nil {
			return ""
		}
		out = dir
		mu.Lock()
		outputDir = dir
		mu.Unlock()
	}

	var (
		newestPath string
		newestMod  time.Time
	)
	_ = filepath.Walk(out, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		if !strings.EqualFold(filepath.Ext(path), ".mp3") {
			return nil
		}
		if info.ModTime().After(newestMod) {
			newestMod = info.ModTime()
			newestPath = path
		}
		return nil
	})
	if newestPath != "" {
		return filepath.Dir(newestPath)
	}
	return out
}

func openLatestDir() {
	go func() {
		dir := latestDirPath()
		if dir != "" {
			platformOpenDirectory(dir)
		}
	}()
}

func buildHomeContent() fyne.CanvasObject {
	statusLabel = widget.NewLabel("空闲")
	statusLabel.Wrapping = fyne.TextWrapWord
	elapsedLabel = widget.NewLabel("")
	fileLabel = widget.NewLabel("当前文件: -")
	fileLabel.Wrapping = fyne.TextWrapWord
	startButton = widget.NewButton("开始录音", onStartStop)
	openDirButton := widget.NewButtonWithIcon("打开最近目录", theme.FolderOpenIcon(), openLatestDir)

	settingsButton := widget.NewButtonWithIcon("", theme.SettingsIcon(), openSettings)
	topRow := container.NewHBox(
		widget.NewLabelWithStyle(appTitle, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		layout.NewSpacer(),
		settingsButton,
	)

	return container.NewPadded(container.NewVBox(
		topRow,
		statusLabel,
		elapsedLabel,
		container.NewCenter(startButton),
		fileLabel,
		container.NewCenter(openDirButton),
	))
}

func main() {
	a := app.New()
	applyTheme(savedThemeName(a.Preferences()))
	w := a.NewWindow(appTitle)
	mainWindow = w

	home := buildHomeContent()
	settingsContent := buildSettingsContent()
	drawerOverlay = buildDrawer(settingsContent)

	w.SetContent(container.NewStack(home, drawerOverlay))

	appForeground.Store(true)
	a.Lifecycle().SetOnExitedForeground(func() {
		appForeground.Store(false)
	})
	a.Lifecycle().SetOnEnteredForeground(func() {
		appForeground.Store(true)
		refresh()
		updatePermissionLabel()
	})

	w.Resize(fyne.NewSize(360, 560))
	w.ShowAndRun()
}
