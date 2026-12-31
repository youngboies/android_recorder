# fyne-recorder

Fyne 编写的安卓录音 App：前台服务常驻后台，录音直接编码为 MP3，按配置时长自动分段（默认 10 分钟）。

## 功能

- 首次启动时由 `RecorderActivity.onResume` 原生请求 `RECORD_AUDIO`；点击“开始录音”时如果仍未授权会再次请求。Android 13+ 在录音启动后请求通知权限。
- 设置页显示当前录音权限状态，并提供“打开系统权限设置”按钮；如果系统不再弹权限窗口，可直接到应用权限页开启麦克风。
- 录音时启动前台服务（`foregroundServiceType="microphone"`）并持有 partial wake lock，按 Home / 返回键后继续在后台录制。
- 音频采集：`AudioRecord`（单声道、PCM16，采样率可配置）。
- MP3 编码：C Shine 编码器（单声道，无 ID3），支持码率选择。
- 分段：按样本数精确切分，达到设定分钟数后自动关闭当前文件并新建一个 MP3。
- 设置页：右侧滑出抽屉，主页只保留状态、计时、开始/停止按钮和当前文件；设置页包含分段时长、采样率、码率、命名预览、输出目录和每段大小估算。
- 主题：内置浅色/深色两套 Fyne 配色，设置页可切换并持久化；首次启动默认跟随系统深浅色。
- 人声增强：设置页可开关。开启后使用 `VOICE_RECOGNITION` 音源并尝试启用系统 `NoiseSuppressor` / `AutomaticGainControl`；关闭时使用原始 `MIC`。不同设备上平台音效的支持程度不同，可录音对比。
- 打开最近目录：主页“打开最近目录”按钮直接调用文件管理器打开最近一个 MP3 所在目录；没有文件时打开 Music 根目录。
- 分段时长：1–1440 分钟，默认 10 分钟。
- 采样率：`16000`、`22050`、`32000`、`44100`、`48000` Hz，默认 `16000` Hz（语音推荐）。
- 码率：`64`、`96`、`112`、`128`、`160`、`192` kbps，默认 `64` kbps（语音推荐）；`16000`/`22050` Hz 最高 160 kbps，`32000`/`44100`/`48000` Hz 最高 192 kbps；设置页会按采样率过滤可选码率。
- 设置页提供“语音推荐 (16000 Hz / 64 kbps)”按钮，可一键切回语音配置；已有配置不会被自动覆盖。
- 输出目录：应用专属外部存储 `Android/data/com.example.recorder/files/Music/YYYY/MM/DD/`；最终文件名 `YYYYMMDD_HHMMSS_mmm_<秒>s_<采样率>Hz_<码率>kbps.mp3`（重名时加 `_01`、`_02`）。例如 2026-12-30 14:55:34.123 开始、10 分钟、44100 Hz、128 kbps 是 `Music/2026/12/30/20261230_145534_123_600s_44100Hz_128kbps.mp3`。
- 录音过程中文件先以不含时长的名字写入，停止或切段后按实际秒数重命名；时长按实际采集样本四舍五入到秒，最小 1 秒。

## 文件结构

```
main.go                     Fyne UI、状态机、权限等待
settings.go                 设置页 + 右侧滑出抽屉
recorder.go                 分段 MP3 录制器 + 录制会话
recorder_test.go            分段/轮转/MP3 可解码测试
shine/                      vendored C Shine 编码器源码 + CGo 包装（LGPL v2，见 shine/COPYING）
jni_android.go              CGo JNI 桥（调用 RecorderActivity 的实例方法）
platform_android.go         Android 平台适配
platform_other.go           非 Android 桩（方便本机编译/测试）
android/
  AndroidManifest.xml       自定义 manifest（targetSdk 34、权限、Service）
  src/com/example/recorder/
    RecorderActivity.java   继承 Fyne 的 GoNativeActivity，处理权限/AudioRecord/返回键
    RecorderService.java    前台服务 + 通知 + wake lock
  stub/org/golang/app/
    GoNativeActivity.java   仅编译期使用的 stub（不打包进 APK）
  res/mipmap-xxxhdpi/       应用图标
  debug.keystore            调试签名（脚本首次运行自动生成）
android-platform/
  android-34.jar            Android 14 (API 34) 平台 android.jar（构建依赖，非源码）
scripts/
  build_android.sh          本地一键构建 APK
  fetch_android_jar.sh      下载 Android 14 android.jar
  package_android.sh        在 Android 构建镜像内重新打包 APK
Icon.png                    Fyne 打包用图标
```

## 构建依赖

- Go 1.22+
- Docker
- `fyne-cross`
- Docker 镜像 `fyneio/fyne-cross-images:android`
- Android 14 (API 34) 的 `android.jar`

### android-34.jar 从哪里获取、放在哪里

默认路径：

```text
android-platform/android-34.jar
```

获取方式任选其一：

1. 直接运行下载脚本：

   ```bash
   bash scripts/fetch_android_jar.sh
   ```

   脚本会从 `https://dl.google.com/android/repository/platform-34-ext7_r03.zip` 下载并提取其中的 `android-34/android.jar`。

2. 手动下载上面的 zip，解压出 `android-34/android.jar`，保存为 `android-platform/android-34.jar`。

3. 如果已经安装了 Android Studio / Android SDK，可以从：

   ```text
   $ANDROID_HOME/platforms/android-34/android.jar
   ```

   复制到 `android-platform/android-34.jar`。

构建脚本默认使用 `android-platform/android-34.jar`；也可以用环境变量覆盖：

```bash
ANDROID_JAR=/path/to/android.jar bash scripts/build_android.sh
```

## 构建

在仓库根目录执行：

```bash
bash scripts/build_android.sh
```

脚本分两步：

1. `fyne-cross android -arch arm64 -name recorder -app-id com.example.recorder ...` 生成基础 APK（含 Fyne 的 `classes.dex` 和 `lib/arm64-v8a/librecorder.so`）。
2. 在 Android 镜像里用 `javac` + `d8` 编译 `RecorderActivity`/`RecorderService` 成 `classes2.dex`，用 `aapt2` 链接自定义 manifest，最后 `zipalign` + `apksigner` 签名，输出：

```text
build/recorder.apk
```

只构建 Go 部分（不重新打包 Java/manifest）：

```bash
fyne-cross android -arch arm64 -name recorder -app-id com.example.recorder \
  -env GOPROXY=https://goproxy.cn,direct .
```

> 网络可直接访问 `proxy.golang.org` 时，把 `GOPROXY` 换成 `https://proxy.golang.org,direct` 即可。

## 测试

在仓库根目录执行：

```bash
go test -tags ci ./...
```

`recorder_test.go` 会验证：日期目录结构、文件名时间戳/时长、按帧边界轮转、文件数量、MP3 帧同步头、所有采样率/码率组合下的编码/解码。

## 安装与取文件

```bash
adb install -r build/recorder.apk
adb pull /sdcard/Android/data/com.example.recorder/files/Music/ ./recordings/
```

## 权限

- `RECORD_AUDIO`（运行时请求）
- `POST_NOTIFICATIONS`（Android 13+ 运行时请求；拒绝不影响录音，只是通知可能不显示）
- `FOREGROUND_SERVICE`、`FOREGROUND_SERVICE_MICROPHONE`（安装时授予）
- `MODIFY_AUDIO_SETTINGS`（平台降噪/AGC 音效）
- `WAKE_LOCK`

## 省电相关

- 后台录音时不再刷新 Fyne UI；回到前台时统一刷新一次。
- 文件写入使用 32 KiB 缓冲，切段/停止时 flush。
- `AudioRecord` 读取缓冲按采样率自适应，目标约 250 ms（最少 8 KiB）。
- 新装默认使用语音配置 `16000 Hz / 64 kbps`。
- 注意：Fyne 框架自身的 60Hz draw ticker 在后台仍会运行（本次未修改 Fyne），后续可单独处理。

## 第三方代码

`shine/` 目录是 C Shine 编码器的源码，来自 [toots/shine](https://github.com/toots/shine) 的 `src/lib`，commit：

```text
bc6e1899a170a0f6f37a61da19453e86aaa1ff73
```

- C 源码未修改。
- 仅将 `kernels_arm.c` 重命名为 `kernels_neon.c`，避免 Go 把 `_arm` 后缀当作 `GOARCH=arm` 构建约束。
- `shine.go` 是本项目新增的 CGo 包装。
- 许可证：LGPL v2，见 `shine/COPYING`。

## 已知限制

- 当前编码为 MP3，文件扩展名是 `.mp3`；如果需要 `.mp4`（AAC/MP4 封装）需要更换编码/封装方案。
- 当前为调试签名（`android/debug.keystore`），适合侧载测试，不能上架；正式发布请换自己的 keystore 并去掉 `android:debuggable="true"`。
- 只构建 `arm64-v8a`。
- 未在真机/模拟器上运行验证；已完成 Go 单元测试、APK 构建、manifest/签名/类与 .so 的静态校验。
- 文件保存在应用专属外部目录，Android 11+ 的文件管理器可能看不到 `Android/data`，请用 `adb pull` 或后续增加导出功能。
- 文件命名规则只作用于新录音，旧文件不会自动改名。
- 采样率选项依赖设备 `AudioRecord` 支持；如果设备不支持所选采样率，开始录音时会报错，换一个选项即可。
- MP3 编码使用 C Shine（LGPL v2，源码在 `shine/`，许可证见 `shine/COPYING`）；音质/压缩率不如 LAME，对录音足够。
- Fyne 的 60Hz draw ticker 在后台录音时仍会运行；如需进一步省电，需要修改 Fyne 或把录音拆到独立进程。
- 人声增强使用平台 `NoiseSuppressor` / `AutomaticGainControl`，是否生效取决于设备 ROM 和音频 HAL；如果对比后效果不明显，可改用 `VOICE_COMMUNICATION` 音源或加入软件 DSP（如 SpeexDSP）。
- “打开最近目录”依赖设备文件管理器支持目录 URI；不支持时会弹出提示并显示目录路径。
