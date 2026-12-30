package com.example.recorder;

import android.content.Intent;
import android.content.pm.PackageManager;
import android.media.AudioFormat;
import android.media.AudioRecord;
import android.media.MediaRecorder;
import android.os.Build;
import android.os.Environment;
import java.io.File;
import org.golang.app.GoNativeActivity;

public class RecorderActivity extends GoNativeActivity {
    private static final int REQUEST_PERMISSIONS = 1001;
    private static final int REQUEST_NOTIFICATIONS = 1002;

    private AudioRecord audioRecord;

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

    public boolean audioOpen(int sampleRate, int channels) {
        int channelConfig = channels == 1
                ? AudioFormat.CHANNEL_IN_MONO
                : AudioFormat.CHANNEL_IN_STEREO;
        int minBuf = AudioRecord.getMinBufferSize(
                sampleRate, channelConfig, AudioFormat.ENCODING_PCM_16BIT);
        if (minBuf <= 0) {
            return false;
        }
        int bufSize = Math.max(minBuf, sampleRate * channels * 2 / 2);
        audioRecord = new AudioRecord(
                MediaRecorder.AudioSource.MIC,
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
        return true;
    }

    public int audioRead(byte[] buffer) {
        if (audioRecord == null) {
            return -1;
        }
        return audioRecord.read(buffer, 0, buffer.length);
    }

    public void audioClose() {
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
