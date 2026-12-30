package mgc

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
)

// Msg denetim bağlantısındaki tek mesaj biçimidir: 4 baytlık uzunluk ve ardından JSON.
type Msg struct {
	T string          `json:"t"`
	I string          `json:"i,omitempty"`
	D json.RawMessage `json:"d,omitempty"`
}

const (
	maxMsgUnpaired = 16 << 10
	maxMsgPaired   = 8 << 20
)

var errTooBig = errors.New("mesaj sınırı aşıldı")

func newMsg(t, id string, d any) Msg {
	m := Msg{T: t, I: id}
	if d != nil {
		m.D, _ = json.Marshal(d)
	}
	return m
}

func writeFrame(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	buf := make([]byte, 4+len(b))
	binary.BigEndian.PutUint32(buf, uint32(len(b)))
	copy(buf[4:], b)
	_, err = w.Write(buf)
	return err
}

func readFrame(r io.Reader, max uint32, v any) error {
	return readFrameF(r, func() uint32 { return max }, v)
}

func readFrameF(r io.Reader, max func() uint32, v any) error {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n > max() {
		return errTooBig
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// Ham veri parçaları: uzunluk + bayt. 0 bitişi, errChunk gönderenin yarıda bıraktığını bildirir.
const (
	chunkSize = 256 << 10
	errChunk  = 0xffffffff
)

func writeChunk(w io.Writer, buf []byte, n int) error { // buf'ın ilk 4 baytı uzunluğa ayrılmıştır
	binary.BigEndian.PutUint32(buf, uint32(n))
	_, err := w.Write(buf[:4+n])
	return err
}

func readChunk(r io.Reader, buf []byte) (int, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n == errChunk {
		return 0, errSender
	}
	if int64(n) > int64(len(buf)) {
		return 0, errTooBig
	}
	_, err := io.ReadFull(r, buf[:n])
	return int(n), err
}

var errSender = errors.New("gönderen dosyayı okuyamadı")

func readChunkGrow(r io.Reader, buf *[]byte, max int) (int, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return 0, err
	}
	n := binary.BigEndian.Uint32(h[:])
	if int64(n) > int64(max) {
		return 0, errTooBig
	}
	if int(n) > len(*buf) {
		*buf = make([]byte, n)
	}
	_, err := io.ReadFull(r, (*buf)[:n])
	return int(n), err
}
