//go:build android

package main

/*
#cgo LDFLAGS: -llog

#include <jni.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

static void clear_exception(JNIEnv* env) {
    if ((*env)->ExceptionCheck(env)) {
        (*env)->ExceptionClear(env);
    }
}

static int call_bool_noarg(uintptr_t envp, uintptr_t ctxp, const char* name) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "()Z");
    int ret = -1;
    if (mid != NULL) {
        jboolean v = (*env)->CallBooleanMethod(env, obj, mid);
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else {
            ret = v ? 1 : 0;
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static int call_void_noarg(uintptr_t envp, uintptr_t ctxp, const char* name) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "()V");
    int ret = -1;
    if (mid != NULL) {
        (*env)->CallVoidMethod(env, obj, mid);
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else {
            ret = 0;
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static int call_void_int(uintptr_t envp, uintptr_t ctxp, const char* name, int arg) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "(I)V");
    int ret = -1;
    if (mid != NULL) {
        (*env)->CallVoidMethod(env, obj, mid, (jint)arg);
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else {
            ret = 0;
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static char* call_string_noarg(uintptr_t envp, uintptr_t ctxp, const char* name) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return NULL;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "()Ljava/lang/String;");
    char* result = NULL;
    if (mid != NULL) {
        jstring s = (jstring)(*env)->CallObjectMethod(env, obj, mid);
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else if (s != NULL) {
            const char* utf = (*env)->GetStringUTFChars(env, s, NULL);
            if (utf != NULL) {
                result = strdup(utf);
                (*env)->ReleaseStringUTFChars(env, s, utf);
            }
            (*env)->DeleteLocalRef(env, s);
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return result;
}

static int call_bool_int_int_bool(uintptr_t envp, uintptr_t ctxp, const char* name, int a, int b, int c) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "(IIZ)Z");
    int ret = -1;
    if (mid != NULL) {
        jboolean v = (*env)->CallBooleanMethod(env, obj, mid, (jint)a, (jint)b, (jboolean)(c != 0));
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else {
            ret = v ? 1 : 0;
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static int call_void_string(uintptr_t envp, uintptr_t ctxp, const char* name, const char* arg) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "(Ljava/lang/String;)V");
    int ret = -1;
    if (mid != NULL) {
        jstring s = (*env)->NewStringUTF(env, arg);
        if (s != NULL) {
            (*env)->CallVoidMethod(env, obj, mid, s);
            if ((*env)->ExceptionCheck(env)) {
                clear_exception(env);
            } else {
                ret = 0;
            }
            (*env)->DeleteLocalRef(env, s);
        } else {
            clear_exception(env);
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static int call_int_bytearray(uintptr_t envp, uintptr_t ctxp, const char* name, jbyteArray arr) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject obj = (jobject)ctxp;
    jclass cls = (*env)->GetObjectClass(env, obj);
    if (cls == NULL) {
        clear_exception(env);
        return -1;
    }
    jmethodID mid = (*env)->GetMethodID(env, cls, name, "([B)I");
    int ret = -1;
    if (mid != NULL) {
        jint v = (*env)->CallIntMethod(env, obj, mid, arr);
        if ((*env)->ExceptionCheck(env)) {
            clear_exception(env);
        } else {
            ret = (int)v;
        }
    } else {
        clear_exception(env);
    }
    (*env)->DeleteLocalRef(env, cls);
    return ret;
}

static int bridge_has_permission(uintptr_t envp, uintptr_t ctxp) {
    return call_bool_noarg(envp, ctxp, "hasRecordPermission");
}

static int bridge_request_permissions(uintptr_t envp, uintptr_t ctxp) {
    return call_void_noarg(envp, ctxp, "requestRecorderPermissions");
}

static int bridge_request_notification(uintptr_t envp, uintptr_t ctxp) {
    return call_void_noarg(envp, ctxp, "requestNotificationPermission");
}

static int bridge_open_app_settings(uintptr_t envp, uintptr_t ctxp) {
    return call_void_noarg(envp, ctxp, "openAppSettings");
}

static int bridge_open_directory(uintptr_t envp, uintptr_t ctxp, const char* path) {
    return call_void_string(envp, ctxp, "openDirectory", path);
}

static char* bridge_music_dir(uintptr_t envp, uintptr_t ctxp) {
    return call_string_noarg(envp, ctxp, "getMusicDirPath");
}

static int bridge_start_service(uintptr_t envp, uintptr_t ctxp, int minutes) {
    return call_void_int(envp, ctxp, "startRecorderService", minutes);
}

static int bridge_stop_service(uintptr_t envp, uintptr_t ctxp) {
    return call_void_noarg(envp, ctxp, "stopRecorderService");
}

static int bridge_audio_open(uintptr_t envp, uintptr_t ctxp, int sampleRate, int channels, int enhance) {
    return call_bool_int_int_bool(envp, ctxp, "audioOpen", sampleRate, channels, enhance);
}

static int bridge_audio_read(uintptr_t envp, uintptr_t ctxp, uintptr_t arrp) {
    return call_int_bytearray(envp, ctxp, "audioRead", (jbyteArray)arrp);
}

static int bridge_audio_close(uintptr_t envp, uintptr_t ctxp) {
    return call_void_noarg(envp, ctxp, "audioClose");
}

static uintptr_t bridge_new_byte_array(uintptr_t envp, int len) {
    JNIEnv* env = (JNIEnv*)envp;
    jbyteArray arr = (*env)->NewByteArray(env, (jsize)len);
    if (arr == NULL) {
        clear_exception(env);
        return 0;
    }
    return (uintptr_t)arr;
}

static void bridge_copy_bytes(uintptr_t envp, uintptr_t arrp, void* dst, int len) {
    JNIEnv* env = (JNIEnv*)envp;
    (*env)->GetByteArrayRegion(env, (jbyteArray)arrp, 0, (jsize)len, (jbyte*)dst);
    clear_exception(env);
}

static void bridge_delete_byte_array(uintptr_t envp, uintptr_t arrp) {
    JNIEnv* env = (JNIEnv*)envp;
    if (arrp != 0) {
        (*env)->DeleteLocalRef(env, (jbyteArray)arrp);
    }
}

static uintptr_t bridge_new_global_ref(uintptr_t envp, uintptr_t objp) {
    JNIEnv* env = (JNIEnv*)envp;
    jobject ref = (*env)->NewGlobalRef(env, (jobject)objp);
    if (ref == NULL) {
        clear_exception(env);
        return 0;
    }
    return (uintptr_t)ref;
}

static void bridge_delete_global_ref(uintptr_t envp, uintptr_t refp) {
    JNIEnv* env = (JNIEnv*)envp;
    if (refp != 0) {
        (*env)->DeleteGlobalRef(env, (jobject)refp);
    }
}
*/
import "C"

import (
	"errors"
	"fmt"
	"time"
	"unsafe"
)

func jniHasPermission(env, ctx uintptr) bool {
	return C.bridge_has_permission(C.uintptr_t(env), C.uintptr_t(ctx)) == 1
}

func jniRequestPermissions(env, ctx uintptr) {
	C.bridge_request_permissions(C.uintptr_t(env), C.uintptr_t(ctx))
}

func jniRequestNotificationPermission(env, ctx uintptr) {
	C.bridge_request_notification(C.uintptr_t(env), C.uintptr_t(ctx))
}

func jniOpenAppSettings(env, ctx uintptr) {
	C.bridge_open_app_settings(C.uintptr_t(env), C.uintptr_t(ctx))
}

func jniOpenDirectory(env, ctx uintptr, path string) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	C.bridge_open_directory(C.uintptr_t(env), C.uintptr_t(ctx), cpath)
}

func jniMusicDir(env, ctx uintptr) (string, error) {
	cstr := C.bridge_music_dir(C.uintptr_t(env), C.uintptr_t(ctx))
	if cstr == nil {
		return "", errors.New("获取录音目录失败")
	}
	defer C.free(unsafe.Pointer(cstr))
	return C.GoString(cstr), nil
}

func jniStartService(env, ctx uintptr, minutes int) error {
	if C.bridge_start_service(C.uintptr_t(env), C.uintptr_t(ctx), C.int(minutes)) != 0 {
		return errors.New("启动后台录音服务失败")
	}
	return nil
}

func jniStopService(env, ctx uintptr) {
	C.bridge_stop_service(C.uintptr_t(env), C.uintptr_t(ctx))
}

// jniRecordLoop runs the whole capture/encode loop while the current goroutine
// is attached to the JVM, so JNIEnv stays valid for the session.
func jniRecordLoop(env, ctx uintptr, rec *segmentRecorder, onProgress func(time.Duration, string)) error {
	// Fyne replaces and deletes its Android context global ref on every
	// Activity.onResume. The recording loop is long-lived, so pin the Activity
	// with a private global ref; otherwise returning from background makes the
	// next AudioRecord JNI call use an invalid global reference and abort.
	pinnedCtx := C.bridge_new_global_ref(C.uintptr_t(env), C.uintptr_t(ctx))
	if pinnedCtx == 0 {
		return errors.New("无法保持 Android Activity 引用")
	}
	defer C.bridge_delete_global_ref(C.uintptr_t(env), pinnedCtx)

	cEnhance := 0
	if rec.voiceEnhance {
		cEnhance = 1
	}
	if C.bridge_audio_open(C.uintptr_t(env), C.uintptr_t(pinnedCtx), C.int(rec.sampleRate), C.int(captureChannels), C.int(cEnhance)) != 1 {
		return errors.New("无法打开麦克风（请确认录音权限，且麦克风未被占用）")
	}
	defer C.bridge_audio_close(C.uintptr_t(env), C.uintptr_t(pinnedCtx))

	readSize := audioReadSizeFor(rec.sampleRate)
	jbuf := C.bridge_new_byte_array(C.uintptr_t(env), C.int(readSize))
	if jbuf == 0 {
		return errors.New("创建音频缓冲区失败")
	}
	defer C.bridge_delete_byte_array(C.uintptr_t(env), jbuf)

	buf := make([]byte, readSize)
	start := time.Now()
	last := start
	for {
		if stopRequested.Load() {
			break
		}
		n := int(C.bridge_audio_read(C.uintptr_t(env), C.uintptr_t(pinnedCtx), jbuf))
		if n < 0 {
			return fmt.Errorf("读取麦克风失败（错误码 %d）", n)
		}
		if n == 0 {
			continue
		}
		if n > readSize {
			n = readSize
		}
		C.bridge_copy_bytes(C.uintptr_t(env), jbuf, unsafe.Pointer(&buf[0]), C.int(n))
		if err := rec.Write(buf[:n]); err != nil {
			return err
		}
		if now := time.Now(); now.Sub(last) >= time.Second {
			last = now
			if onProgress != nil {
				onProgress(now.Sub(start), rec.currentPath())
			}
		}
	}
	return nil
}
