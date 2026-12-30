// Kotlin köprüsü. Metinler UTF-8 bayt dizisi olarak geçer: JNI'nin kendi metin biçimi emojileri bozar.
#include <jni.h>
#include <stdlib.h>
#include <string.h>
#include "_cgo_export.h"

static char *in(JNIEnv *e, jbyteArray a) {
	jsize n = (*e)->GetArrayLength(e, a);
	char *s = malloc((size_t)n + 1);
	if (!s) return NULL;
	(*e)->GetByteArrayRegion(e, a, 0, n, (jbyte *)s);
	s[n] = 0;
	return s;
}

static jbyteArray out(JNIEnv *e, char *s) {
	if (!s) return NULL;
	jsize n = (jsize)strlen(s);
	jbyteArray a = (*e)->NewByteArray(e, n);
	if (a) (*e)->SetByteArrayRegion(e, a, 0, n, (const jbyte *)s);
	MGCFree(s);
	return a;
}

#define F(name) Java_com_mgconnect_app_core_Native_##name

JNIEXPORT jbyteArray JNICALL F(start)(JNIEnv *e, jclass c, jbyteArray a) {
	char *s = in(e, a);
	jbyteArray r = out(e, MGCStart(s));
	free(s);
	return r;
}
JNIEXPORT jbyteArray JNICALL F(call)(JNIEnv *e, jclass c, jbyteArray a) {
	char *s = in(e, a);
	jbyteArray r = out(e, MGCCall(s));
	free(s);
	return r;
}
JNIEXPORT jbyteArray JNICALL F(nextEvent)(JNIEnv *e, jclass c, jint ms) { return out(e, MGCNextEvent(ms)); }
JNIEXPORT void JNICALL F(stop)(JNIEnv *e, jclass c) { MGCStop(); }
JNIEXPORT jboolean JNICALL F(sendFrame)(JNIEnv *e, jclass c, jbyteArray id, jbyteArray data) {
	char *s = in(e, id);
	jsize n = (*e)->GetArrayLength(e, data);
	jbyte *p = (*e)->GetByteArrayElements(e, data, NULL);
	int ok = p && MGCSendFrame(s, p, n);
	if (p) (*e)->ReleaseByteArrayElements(e, data, p, JNI_ABORT);
	free(s);
	return ok ? JNI_TRUE : JNI_FALSE;
}
