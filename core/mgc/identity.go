package mgc

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base32"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

var b32 = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// Cihaz kimliği açık anahtarın özetidir. Bu yüzden bir cihaz başkasının kimliğini üstlenemez.
func idOf(pub ed25519.PublicKey) string {
	h := sha256.Sum256(append([]byte("mgc-id1"), pub...))
	return b32.EncodeToString(h[:])
}

func validID(s string) bool {
	b, err := b32.DecodeString(s)
	return err == nil && len(b) == sha256.Size
}

type identity struct {
	id   string
	cert tls.Certificate
}

func loadIdentity(dir string) (*identity, error) {
	p := filepath.Join(dir, "identity.pem")
	raw, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		_, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return nil, err
		}
		raw = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
		if err := writeAtomic(p, raw); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	// Bozuk anahtar sessizce yenilenmez: yenilenirse bütün eşleştirmeler kaybolurdu.
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("kimlik dosyası bozuk: " + p)
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("kimlik anahtarı beklenen türde değil")
	}
	pub := key.Public().(ed25519.PublicKey)
	id := idOf(pub)
	serial, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	tmpl := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: id},
		NotBefore: time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		return nil, err
	}
	return &identity{id: id, cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}}, nil
}

const alpn = "mgc/1"

// peerID, TLS el sıkışmasında sahipliği kanıtlanmış anahtardan kimliği çıkarır.
func peerID(cs tls.ConnectionState) (string, error) {
	if cs.Version != tls.VersionTLS13 || cs.NegotiatedProtocol != alpn || len(cs.PeerCertificates) != 1 {
		return "", errors.New("beklenmeyen TLS oturumu")
	}
	pub, ok := cs.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
	if !ok {
		return "", errors.New("beklenmeyen anahtar türü")
	}
	return idOf(pub), nil
}

func (i *identity) tlsConfig(expect string) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{i.cert}, MinVersion: tls.VersionTLS13, NextProtos: []string{alpn},
		ClientAuth: tls.RequireAnyClientCert,
		// Sertifika makamı yok. Güven, VerifyConnection içinde anahtarın özetiyle kurulur.
		InsecureSkipVerify: true, SessionTicketsDisabled: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			id, err := peerID(cs)
			if err != nil {
				return err
			}
			if expect != "" && id != expect {
				return errWrongPeer
			}
			if id == i.id {
				return errSelf
			}
			return nil
		},
	}
}

var (
	errWrongPeer = errors.New("bu adreste başka bir cihaz var")
	errSelf      = errors.New("bu adres cihazın kendisi")
)
