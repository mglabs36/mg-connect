// Çekirdeğin C arayüzü. iOS ve Linux statik kitaplık, Android .so olarak bağlar.
// Dönen bütün metinler MGCFree ile bırakılmalıdır.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"sync"
	"time"
	"unsafe"

	"github.com/mglabs36/mg-connect/core/mgc"
)

var (
	mu   sync.RWMutex
	core *mgc.Core
)

func get() *mgc.Core {
	mu.RLock()
	defer mu.RUnlock()
	return core
}

func fail(e string) string {
	b, _ := json.Marshal(map[string]any{"ok": false, "e": e})
	return string(b)
}

func start(cfg string) string {
	mu.Lock()
	defer mu.Unlock()
	if core != nil {
		return `{"ok":true}`
	}
	var c mgc.Config
	if err := json.Unmarshal([]byte(cfg), &c); err != nil {
		return fail("geçersiz ayar")
	}
	k, err := mgc.Start(c)
	if err != nil {
		return fail(err.Error())
	}
	core = k
	return `{"ok":true}`
}

func call(req string) string {
	if c := get(); c != nil {
		return c.Call(req)
	}
	return fail("çekirdek çalışmıyor")
}

func next(ms int) string {
	if c := get(); c != nil {
		return c.NextEvent(time.Duration(ms) * time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	return ""
}

func stop() {
	mu.Lock()
	c := core
	core = nil
	mu.Unlock()
	if c != nil {
		c.Stop()
	}
}

//export MGCStart
func MGCStart(cfg *C.char) *C.char { return C.CString(start(C.GoString(cfg))) }

//export MGCStop
func MGCStop() { stop() }

//export MGCCall
func MGCCall(req *C.char) *C.char { return C.CString(call(C.GoString(req))) }

//export MGCNextEvent
func MGCNextEvent(ms C.int) *C.char { return C.CString(next(int(ms))) }

//export MGCFree
func MGCFree(p unsafe.Pointer) { C.free(p) }

//export MGCSendFrame
func MGCSendFrame(id *C.char, data unsafe.Pointer, n C.int) C.int {
	if c := get(); c != nil && n > 0 && c.SendFrame(C.GoString(id), C.GoBytes(data, n)) {
		return 1
	}
	return 0
}

//export MGCTakeFrame
func MGCTakeFrame(id *C.char, n *C.int) unsafe.Pointer {
	*n = 0
	if c := get(); c != nil {
		if b := c.TakeFrame(C.GoString(id)); len(b) > 0 {
			*n = C.int(len(b))
			return C.CBytes(b)
		}
	}
	return nil
}

func main() {}
