package com.example.recorder;

import android.content.Intent;
import android.content.pm.PackageManager;
import android.media.AudioFormat;
import android.media.AudioRecord;
import android.media.MediaRecorder;
import android.media.audiofx.AutomaticGainControl;
import android.media.audiofx.NoiseSuppressor;
import android.net.Uri;
import android.os.Build;
import android.os.Environment;
import android.provider.DocumentsContract;
import android.provider.Settings;
import android.widget.Toast;
import java.io.File;
import org.golang.app.GoNativeActivity;

public class RecorderActivity extends GoNativeActivity {
    private static final int REQUEST_PERMISSIONS = 1001;
    private static final int REQUEST_NOTIFICATIONS = 1002;

    private AudioRecord audioRecord;
    private NoiseSuppressor noiseSuppressor;
    private AutomaticGainControl automaticGainControl;
    private boolean permissionRequested = false;

    @Override
    protected void onResume() {
        super.onResume();
        // Ask once natively from the Activity on first launch. This does not
        // depend on the Go/JNI permission bridge and matches the expected
        // first-run permission prompt.
        if (!permissionRequested && !isFinishing() && !hasRecordPermission()) {
            permissionRequested = true;
            requestPermissions(
                    new String[]{android.Manifest.permission.RECORD_AUDIO},
                    REQUEST_PERMISSIONS);
        }
    }

    @Override
    public void onBackPressed() {
        if (RecorderService.isRecording()) {
            moveTaskToBack(true);
        } else {
            super.onBackPressed();
        }
    }

    public boolean hasRecordPermission() {
        return checkSelfPermission(android.Manifest.permission.RECORD_AUDIO)
                == PackageManager.PERMISSION_GRANTED;
    }

    public void requestRecorderPermissions() {
        runOnUiThread(new PermissionRequest(
                this,
                new String[]{android.Manifest.permission.RECORD_AUDIO},
                REQUEST_PERMISSIONS));
    }

    public void openAppSettings() {
        runOnUiThread(new OpenSettingsRunnable(this));
    }

    public void openDirectory(String path) {
        runOnUiThread(new OpenDirectoryRunnable(this, path));
    }

    private static final class OpenDirectoryRunnable implements Runnable {
        private final RecorderActivity activity;
        private final String path;

        OpenDirectoryRunnable(RecorderActivity activity, String path) {
            this.activity = activity;
            this.path = path;
        }

        private boolean tryOpen(Intent intent) {
            if (intent.resolveActivity(activity.getPackageManager()) == null) {
                return false;
            }
            activity.startActivity(intent);
            return true;
        }

        @Override
        public void run() {
            try {
                if (path == null || path.isEmpty()) {
                    Toast.makeText(activity, "目录为空", Toast.LENGTH_LONG).show();
                    return;
                }
                File dir = new File(path);
                if (!dir.exists()) {
                    Toast.makeText(activity, "目录不存在: " + dir.getAbsolutePath(),
                            Toast.LENGTH_LONG).show();
                    return;
                }

                String root = Environment.getExternalStorageDirectory().getAbsolutePath();
                String target = dir.getAbsolutePath();
                if (!target.startsWith(root)) {
                    Toast.makeText(activity, "目录不在外部存储: " + target,
                            Toast.LENGTH_LONG).show();
                    return;
                }
                String relative = target.substring(root.length());
                while (relative.startsWith("/")) {
                    relative = relative.substring(1);
                }

                String authority = "com.android.externalstorage.documents";
                String docId = "primary:" + relative;
                Uri documentUri = DocumentsContract.buildDocumentUri(authority, docId);
                Uri treeUri = DocumentsContract.buildTreeDocumentUri(authority, docId);
                int flags = Intent.FLAG_GRANT_READ_URI_PERMISSION
                        | Intent.FLAG_ACTIVITY_NEW_TASK;

                Intent intent = new Intent(Intent.ACTION_VIEW);
                intent.setDataAndType(documentUri, "vnd.android.document/directory");
                intent.addFlags(flags);
                if (tryOpen(intent)) {
                    return;
                }

                intent = new Intent(Intent.ACTION_VIEW);
                intent.setDataAndType(treeUri, "vnd.android.document/directory");
                intent.addFlags(flags);
                if (tryOpen(intent)) {
                    return;
                }

                intent = new Intent(Intent.ACTION_VIEW);
                intent.setDataAndType(documentUri, "resource/folder");
                intent.addFlags(flags);
                if (tryOpen(intent)) {
                    return;
                }

                Toast.makeText(activity, "没有可用的文件管理器，目录: " + target,
                        Toast.LENGTH_LONG).show();
            } catch (Exception e) {
                Toast.makeText(activity, "打开目录失败: " + e.getMessage(),
                        Toast.LENGTH_LONG).show();
            }
        }
    }

    private static final class OpenSettingsRunnable implements Runnable {
        private final RecorderActivity activity;

        OpenSettingsRunnable(RecorderActivity activity) {
            this.activity = activity;
        }

        @Override
        public void run() {
            Intent intent = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS);
            intent.setData(Uri.parse("package:" + activity.getPackageName()));
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            activity.startActivity(intent);
        }
    }

    public void requestNotificationPermission() {
        if (Build.VERSION.SDK_INT >= 33
                && checkSelfPermission("android.permission.POST_NOTIFICATIONS")
                != PackageManager.PERMISSION_GRANTED) {
            runOnUiThread(new PermissionRequest(
                    this,
                    new String[]{"android.permission.POST_NOTIFICATIONS"},
                    REQUEST_NOTIFICATIONS));
        }
    }

    // Named Runnable instead of an anonymous class: javac emits a
    // MethodParameters attribute with a null name for anonymous-class
    // constructors, which the d8 shipped with build-tools 33 cannot read.
    private static final class PermissionRequest implements Runnable {
        private final RecorderActivity activity;
        private final String[] permissions;
        private final int requestCode;

        PermissionRequest(RecorderActivity activity, String[] permissions, int requestCode) {
            this.activity = activity;
            this.permissions = permissions;
            this.requestCode = requestCode;
        }

        @Override
        public void run() {
            activity.requestPermissions(permissions, requestCode);
        }
    }

    public String getMusicDirPath() {
        File dir = getExternalFilesDir(Environment.DIRECTORY_MUSIC);
        if (dir == null) {
            dir = new File(getFilesDir(), "Music");
        }
        if (!dir.exists()) {
            dir.mkdirs();
        }
        return dir.getAbsolutePath();
    }

    public void startRecorderService(int segmentMinutes) {
        Intent intent = new Intent(this, RecorderService.class);
        intent.putExtra("segment_minutes", segmentMinutes);
        startForegroundService(intent);
    }

    public void stopRecorderService() {
        stopService(new Intent(this, RecorderService.class));
    }

    public boolean audioOpen(int sampleRate, int channels, boolean enhance) {
        int channelConfig = channels == 1
                ? AudioFormat.CHANNEL_IN_MONO
                : AudioFormat.CHANNEL_IN_STEREO;
        int minBuf = AudioRecord.getMinBufferSize(
                sampleRate, channelConfig, AudioFormat.ENCODING_PCM_16BIT);
        if (minBuf <= 0) {
            return false;
        }
        int bufSize = Math.max(minBuf, sampleRate * channels * 2 / 2);
        int source = enhance
                ? MediaRecorder.AudioSource.VOICE_RECOGNITION
                : MediaRecorder.AudioSource.MIC;
        audioRecord = new AudioRecord(
                source,
                sampleRate,
                channelConfig,
                AudioFormat.ENCODING_PCM_16BIT,
                bufSize);
        if (audioRecord.getState() != AudioRecord.STATE_INITIALIZED) {
            audioRecord.release();
            audioRecord = null;
            return false;
        }
        try {
            audioRecord.startRecording();
        } catch (Exception e) {
            audioRecord.release();
            audioRecord = null;
            return false;
        }
        if (audioRecord.getRecordingState() != AudioRecord.RECORDSTATE_RECORDING) {
            audioRecord.release();
            audioRecord = null;
            return false;
        }
        if (enhance) {
            enableVoiceProcessing();
        }
        return true;
    }

    private void enableVoiceProcessing() {
        int sessionId = audioRecord.getAudioSessionId();
        releaseVoiceProcessing();

        try {
            if (NoiseSuppressor.isAvailable()) {
                noiseSuppressor = NoiseSuppressor.create(sessionId);
                if (noiseSuppressor != null) {
                    noiseSuppressor.setEnabled(true);
                }
            }
        } catch (Exception e) {
            if (noiseSuppressor != null) {
                try {
                    noiseSuppressor.release();
                } catch (Exception ignored) {
                }
            }
            noiseSuppressor = null;
        }

        try {
            if (AutomaticGainControl.isAvailable()) {
                automaticGainControl = AutomaticGainControl.create(sessionId);
                if (automaticGainControl != null) {
                    automaticGainControl.setEnabled(true);
                }
            }
        } catch (Exception e) {
            if (automaticGainControl != null) {
                try {
                    automaticGainControl.release();
                } catch (Exception ignored) {
                }
            }
            automaticGainControl = null;
        }
    }

    private void releaseVoiceProcessing() {
        if (automaticGainControl != null) {
            try {
                automaticGainControl.release();
            } catch (Exception ignored) {
            }
            automaticGainControl = null;
        }
        if (noiseSuppressor != null) {
            try {
                noiseSuppressor.release();
            } catch (Exception ignored) {
            }
            noiseSuppressor = null;
        }
    }

    public int audioRead(byte[] buffer) {
        if (audioRecord == null) {
            return -1;
        }
        return audioRecord.read(buffer, 0, buffer.length);
    }

    public void audioClose() {
        releaseVoiceProcessing();
        if (audioRecord != null) {
            try {
                audioRecord.stop();
            } catch (Exception ignored) {
            }
            try {
                audioRecord.release();
            } catch (Exception ignored) {
            }
            audioRecord = null;
        }
    }
}
