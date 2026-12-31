package main

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var (
	minutesEntry     *widget.Entry
	sampleRateSelect *widget.Select
	bitrateSelect    *widget.Select
	themeSelect      *widget.Select
	enhanceCheck     *widget.Check
	settingsError    *widget.Label
	estimateLabel    *widget.Label
	namePreview      *widget.Label
	dirLabel         *widget.Label
	filesLabel       *widget.Label
	permissionLabel  *widget.Label

	drawerOverlay    *fyne.Container
	drawerBackground *tappableRect
	drawerProgress   float32
	drawerOpen       bool
	drawerAnim       *fyne.Animation
	mainWindow       fyne.Window
	settingsEnabled  = true
)

func containsInt(values []int, target int) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func bitrateOptions(rate int) []string {
	allowed := allowedBitratesForSampleRate(rate)
	out := make([]string, len(allowed))
	for i, b := range allowed {
		out[i] = strconv.Itoa(b)
	}
	return out
}

func parseBitrate(s string, rate int) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("码率需为整数: %q", s)
	}
	for _, b := range allowedBitratesForSampleRate(rate) {
		if b == v {
			return v, nil
		}
	}
	return 0, fmt.Errorf("采样率 %d Hz 不支持 %d kbps 码率", rate, v)
}

func validateSettings() (minutes, rate, bitrate int, enhance bool, err error) {
	minutes, err = parseMinutes(minutesEntry.Text)
	if err != nil {
		return 0, 0, 0, false, err
	}
	rate, err = parseSampleRate(sampleRateSelect.Selected)
	if err != nil {
		return 0, 0, 0, false, err
	}
	bitrate, err = parseBitrate(bitrateSelect.Selected, rate)
	if err != nil {
		return 0, 0, 0, false, err
	}
	if enhanceCheck != nil {
		enhance = enhanceCheck.Checked
	}
	return minutes, rate, bitrate, enhance, nil
}

func updatePermissionLabel() {
	if permissionLabel == nil {
		return
	}
	if platformHasRecordPermission() {
		permissionLabel.SetText("录音权限: 已允许")
	} else {
		permissionLabel.SetText("录音权限: 未允许（如无弹窗，请点下方按钮到系统设置开启）")
	}
}

func estimateSegmentMB(bitrate, minutes int) float64 {
	bits := float64(bitrate) * 1000 * float64(minutes) * 60
	return bits / 8 / 1000000
}

func saveSettings() bool {
	minutes, rate, bitrate, enhance, err := validateSettings()
	if err != nil {
		settingsError.SetText(err.Error())
		return false
	}
	settingsError.SetText("")
	prefs := fyne.CurrentApp().Preferences()
	prefs.SetInt(prefSegmentMinutes, minutes)
	prefs.SetInt(prefSampleRate, rate)
	prefs.SetInt(prefBitrate, bitrate)
	prefs.SetBool(prefVoiceEnhance, enhance)
	return true
}

func onSettingsChanged() {
	minutes, rate, bitrate, enhance, err := validateSettings()
	if err != nil {
		settingsError.SetText(err.Error())
		return
	}
	settingsError.SetText("")
	estimateLabel.SetText(fmt.Sprintf("每段约 %.2f MB", estimateSegmentMB(bitrate, minutes)))
	namePreview.SetText(fmt.Sprintf("示例: %s_%ds_%dHz_%dkbps.mp3",
		timestampName(time.Now()), minutes*60, rate, bitrate))
	prefs := fyne.CurrentApp().Preferences()
	prefs.SetInt(prefSegmentMinutes, minutes)
	prefs.SetInt(prefSampleRate, rate)
	prefs.SetInt(prefBitrate, bitrate)
	prefs.SetBool(prefVoiceEnhance, enhance)
}

func onSampleRateChanged() {
	rate, err := parseSampleRate(sampleRateSelect.Selected)
	if err != nil {
		settingsError.SetText(err.Error())
		return
	}
	allowed := allowedBitratesForSampleRate(rate)
	current, _ := strconv.Atoi(bitrateSelect.Selected)
	if !containsInt(allowed, current) {
		current = allowed[len(allowed)-1]
	}
	bitrateSelect.Options = bitrateOptions(rate)
	bitrateSelect.SetSelected(strconv.Itoa(current))
	bitrateSelect.Refresh()
	onSettingsChanged()
}

func applyVoicePreset() {
	sampleRateSelect.SetSelected(strconv.Itoa(defaultSampleRate))
	bitrateSelect.SetSelected(strconv.Itoa(defaultBitrate))
	bitrateSelect.Refresh()
	onSettingsChanged()
}

func onThemeChanged() {
	if themeSelect == nil {
		return
	}
	name := themeNameFromLabel(themeSelect.Selected)
	prefs := fyne.CurrentApp().Preferences()
	prefs.SetString(prefTheme, name)
	applyTheme(name)
}

func buildSettingsContent() fyne.CanvasObject {
	prefs := fyne.CurrentApp().Preferences()
	mins := prefs.IntWithFallback(prefSegmentMinutes, defaultSegmentMinutes)
	if mins < 1 || mins > maxSegmentMinutes {
		mins = defaultSegmentMinutes
	}
	rate := prefs.IntWithFallback(prefSampleRate, defaultSampleRate)
	if !isAllowedSampleRate(rate) {
		rate = defaultSampleRate
	}
	bitrate := prefs.IntWithFallback(prefBitrate, defaultBitrate)
	if !containsInt(allowedBitratesForSampleRate(rate), bitrate) {
		allowed := allowedBitratesForSampleRate(rate)
		bitrate = allowed[len(allowed)-1]
	}

	minutesEntry = widget.NewEntry()
	minutesEntry.SetText(strconv.Itoa(mins))
	minutesEntry.SetPlaceHolder(strconv.Itoa(defaultSegmentMinutes))

	sampleRateSelect = widget.NewSelect(sampleRateOptions(), nil)
	sampleRateSelect.SetSelected(strconv.Itoa(rate))

	bitrateSelect = widget.NewSelect(bitrateOptions(rate), nil)
	bitrateSelect.SetSelected(strconv.Itoa(bitrate))

	themeSelect = widget.NewSelect([]string{themeLabelLight, themeLabelDark}, nil)
	themeSelect.SetSelected(themeLabelFromName(savedThemeName(prefs)))

	enhanceCheck = widget.NewCheck("人声增强（平台降噪 + AGC）", nil)
	enhanceCheck.SetChecked(prefs.BoolWithFallback(prefVoiceEnhance, false))

	settingsError = widget.NewLabel("")
	settingsError.Wrapping = fyne.TextWrapWord
	estimateLabel = widget.NewLabel("")
	namePreview = widget.NewLabel("")
	namePreview.Wrapping = fyne.TextWrapWord
	dirLabel = widget.NewLabel("输出目录: -")
	dirLabel.Wrapping = fyne.TextWrapWord
	filesLabel = widget.NewLabel("已完成分段: 0")
	permissionLabel = widget.NewLabel("录音权限: -")
	permissionLabel.Wrapping = fyne.TextWrapWord

	minutesEntry.OnChanged = func(string) { onSettingsChanged() }
	sampleRateSelect.OnChanged = func(string) { onSampleRateChanged() }
	bitrateSelect.OnChanged = func(string) { onSettingsChanged() }
	themeSelect.OnChanged = func(string) { onThemeChanged() }
	enhanceCheck.OnChanged = func(bool) { onSettingsChanged() }

	hint := widget.NewLabel("文件按 YYYY/MM/DD/ 存储；最终命名为 YYYYMMDD_HHMMSS_mmm_<秒>s_<采样率>Hz_<码率>kbps.mp3。录音中先写入不含时长的名字，停止或切段后重命名。")
	hint.Wrapping = fyne.TextWrapWord
	enhanceHint := widget.NewLabel("开启后使用 VOICE_RECOGNITION 音源并尝试启用系统降噪/AGC；关闭为原始 MIC。")
	enhanceHint.Wrapping = fyne.TextWrapWord

	form := container.NewVBox(
		widget.NewLabelWithStyle("设置", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel("主题"),
		themeSelect,
		widget.NewLabel("分段时长(分钟)"),
		minutesEntry,
		widget.NewLabel("采样率(Hz)"),
		sampleRateSelect,
		widget.NewLabel("码率(kbps)"),
		bitrateSelect,
		widget.NewButton(fmt.Sprintf("语音推荐 (%d Hz / %d kbps)", defaultSampleRate, defaultBitrate), applyVoicePreset),
		enhanceCheck,
		enhanceHint,
		estimateLabel,
		namePreview,
		settingsError,
		widget.NewSeparator(),
		permissionLabel,
		widget.NewButton("打开系统权限设置", platformOpenAppSettings),
		widget.NewSeparator(),
		dirLabel,
		filesLabel,
		hint,
		widget.NewButton("完成", closeSettings),
	)
	onSettingsChanged()
	return container.NewVScroll(container.NewPadded(form))
}

type tappableRect struct {
	widget.BaseWidget
	fill  color.Color
	rect  *canvas.Rectangle
	onTap func()
}

func newTappableRect(fill color.Color, onTap func()) *tappableRect {
	t := &tappableRect{fill: fill, onTap: onTap}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tappableRect) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *tappableRect) setFill(fill color.Color) {
	t.fill = fill
	if t.rect != nil {
		t.rect.FillColor = fill
		t.rect.Refresh()
	}
}

func (t *tappableRect) CreateRenderer() fyne.WidgetRenderer {
	t.rect = canvas.NewRectangle(t.fill)
	return widget.NewSimpleRenderer(t.rect)
}

type sideDrawerLayout struct {
	progress *float32
}

func (l *sideDrawerLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	objects[0].Resize(size)
	panel := objects[1]
	panelWidth := size.Width * 0.85
	if panelWidth > 360 {
		panelWidth = 360
	}
	if panelWidth > size.Width {
		panelWidth = size.Width
	}
	panel.Resize(fyne.NewSize(panelWidth, size.Height))
	x := size.Width - panelWidth*(*l.progress)
	panel.Move(fyne.NewPos(x, 0))
}

func (l *sideDrawerLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, 0)
}

func buildDrawer(settingsContent fyne.CanvasObject) *fyne.Container {
	scrim := newTappableRect(color.NRGBA{R: 0, G: 0, B: 0, A: 120}, func() { closeSettings() })
	background := newTappableRect(theme.Color(theme.ColorNameBackground), nil)
	drawerBackground = background
	panel := container.NewStack(background, settingsContent)
	overlay := container.New(&sideDrawerLayout{progress: &drawerProgress}, scrim, panel)
	overlay.Hide()
	return overlay
}

func updateDrawerTheme() {
	if drawerBackground != nil {
		drawerBackground.setFill(theme.Color(theme.ColorNameBackground))
	}
}

func openSettings() {
	if drawerOpen || drawerOverlay == nil {
		return
	}
	drawerOpen = true
	drawerProgress = 0
	if mainWindow != nil {
		drawerOverlay.Resize(mainWindow.Canvas().Size())
	}
	drawerOverlay.Show()
	drawerOverlay.Layout.Layout(drawerOverlay.Objects, drawerOverlay.Size())
	drawerOverlay.Refresh()
	updatePermissionLabel()
	animateDrawer(1)
}

func closeSettings() {
	if !drawerOpen {
		return
	}
	if !saveSettings() {
		return
	}
	animateDrawer(0)
}

func animateDrawer(target float32) {
	if drawerAnim != nil {
		drawerAnim.Stop()
	}
	start := drawerProgress
	anim := fyne.NewAnimation(180*time.Millisecond, func(p float32) {
		drawerProgress = start + (target-start)*p
		if drawerOverlay == nil {
			return
		}
		drawerOverlay.Layout.Layout(drawerOverlay.Objects, drawerOverlay.Size())
		drawerOverlay.Refresh()
		if target == 0 && p >= 1 {
			drawerOpen = false
			drawerOverlay.Hide()
		}
	})
	drawerAnim = anim
	anim.Start()
}

func setSettingsEnabled(enabled bool) {
	if minutesEntry == nil || enabled == settingsEnabled {
		return
	}
	settingsEnabled = enabled
	if enabled {
		minutesEntry.Enable()
		sampleRateSelect.Enable()
		bitrateSelect.Enable()
		themeSelect.Enable()
		enhanceCheck.Enable()
	} else {
		minutesEntry.Disable()
		sampleRateSelect.Disable()
		bitrateSelect.Disable()
		themeSelect.Disable()
		enhanceCheck.Disable()
	}
}
