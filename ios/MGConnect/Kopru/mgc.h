// Ortak çekirdeğin C arayüzü (core/capi/main.go). Dönen metinler MGCFree ile bırakılır.
#pragma once
char *MGCStart(char *cfg);
void MGCStop(void);
char *MGCCall(char *req);
char *MGCNextEvent(int ms);
void MGCFree(void *p);
int MGCSendFrame(char *id, void *data, int n);
