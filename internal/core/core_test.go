package core

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func TestPassword(t *testing.T) {
	for _, c := range []struct {
		name, dob, want string
		err             error
	}{
		{"Suresh Kumar", "1990", "SURE1990", nil},
		{"Sai Kumar", "01/02/1990", "SAIK1990", nil},
		{"P. Kumar", "1-2-1990", "P.KU1990", nil},
		{"Ria", "1990-02-01", "RIA1990", nil},
		{"  suresh ", " 1990 ", "SURE1990", nil},
		{"सुरेश", "1990", "", ErrName},
		{"", "1990", "", ErrName},
		{"Suresh", "01/02/90", "", ErrYear},
		{"Suresh", "", "", ErrYear},
	} {
		got, err := Password(c.name, c.dob)
		if got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%q %q: got %q, %v", c.name, c.dob, got, err)
		}
	}
}

// Everything below uses made-up certificates and a made-up PDF.

type pki struct {
	root, leaf       *x509.Certificate
	rootKey, leafKey *rsa.PrivateKey
}

func newPKI(t *testing.T, org, crl string) pki {
	t.Helper()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	rk, err := rsa.GenerateKey(rand.Reader, 2048)
	must(err)
	lk, err := rsa.GenerateKey(rand.Reader, 2048)
	must(err)
	from, to := time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour)
	rt := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test Root"}, NotBefore: from, NotAfter: to,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	rb, err := x509.CreateCertificate(rand.Reader, rt, rt, &rk.PublicKey, rk)
	must(err)
	root, err := x509.ParseCertificate(rb)
	must(err)
	lt := &x509.Certificate{SerialNumber: big.NewInt(77), Subject: pkix.Name{CommonName: "DS Test", Organization: []string{org}},
		NotBefore: from, NotAfter: to, KeyUsage: x509.KeyUsageDigitalSignature}
	if crl != "" {
		lt.CRLDistributionPoints = []string{crl}
	}
	lb, err := x509.CreateCertificate(rand.Reader, lt, root, &lk.PublicKey, rk)
	must(err)
	leaf, err := x509.ParseCertificate(lb)
	must(err)
	return pki{root, leaf, rk, lk}
}

func tlv(tag byte, parts ...[]byte) []byte {
	b, _ := asn1.Marshal(asn1.RawValue{Class: int(tag >> 6), Tag: int(tag & 31), IsCompound: tag&32 != 0, Bytes: bytes.Join(parts, nil)})
	return b
}

func enc(v any) []byte { b, _ := asn1.Marshal(v); return b }

func (p pki) sign(content []byte) []byte {
	sum := sha256.Sum256(content)
	alg := tlv(0x30, enc(asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}), enc(asn1.NullRawValue))
	rsaAlg := tlv(0x30, enc(asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}), enc(asn1.NullRawValue))
	attrs := bytes.Join([][]byte{
		tlv(0x30, enc(oidContentType), tlv(0x31, enc(oidData))),
		tlv(0x30, enc(oidMessageDigest), tlv(0x31, enc(sum[:]))),
	}, nil)
	h := sha256.Sum256(tlv(0x31, attrs))
	sig, _ := rsa.SignPKCS1v15(rand.Reader, p.leafKey, crypto.SHA256, h[:])
	info := tlv(0x30, enc(1), tlv(0x30, p.leaf.RawIssuer, enc(p.leaf.SerialNumber)), alg, tlv(0xA0, attrs), rsaAlg, enc(sig))
	sd := tlv(0x30, enc(1), tlv(0x31, alg), tlv(0x30, enc(oidData)), tlv(0xA0, p.leaf.Raw), tlv(0x31, info))
	return tlv(0x30, enc(oidSignedData), tlv(0xA0, sd))
}

func signedPDF(p pki) []byte {
	const hole = 6000
	var b bytes.Buffer
	var off []int
	obj := func(s string) { off = append(off, b.Len()); fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(off), s) }
	b.WriteString("%PDF-1.4\n")
	obj("<</Type/Catalog/Pages 2 0 R/AcroForm<</Fields[5 0 R]/SigFlags 3>>>>")
	obj("<</Type/Pages/Kids[3 0 R]/Count 1>>")
	obj("<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]/Resources<<>>/Contents 4 0 R/Annots[5 0 R]>>")
	obj("<</Length 14>>\nstream\n0 0 10 10 re f\nendstream")
	obj("<</Type/Annot/Subtype/Widget/FT/Sig/T(Signature1)/F 132/Rect[80 339 130 369]/P 3 0 R/V 6 0 R/AP<</N 7 0 R>>>>")
	obj("<</Type/Sig/Filter/Adobe.PPKLite/SubFilter/adbe.pkcs7.detached/M(" + time.Now().UTC().Format("D:20060102150405Z") +
		")/ByteRange[0000000000 0000000000 0000000000 0000000000]/Contents<" + strings.Repeat("0", hole) + ">>>")
	obj("<</Type/XObject/Subtype/Form/BBox[0 0 50 30]/Length 13>>\nstream\n0 0 5 5 re f \nendstream")
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(off)+1)
	for _, o := range off {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(off)+1, x)
	pdf := b.Bytes()
	from := bytes.Index(pdf, []byte("/Contents<0")) + 9
	to := from + hole + 2
	copy(pdf[bytes.Index(pdf, []byte("/ByteRange["))+11:], fmt.Sprintf("%010d %010d %010d %010d", 0, from, to, len(pdf)-to))
	copy(pdf[from+1:], fmt.Sprintf("%x", p.sign(append(append([]byte{}, pdf[:from]...), pdf[to:]...))))
	return pdf
}

func verifier(p pki, online bool) *Verifier {
	pool := x509.NewCertPool()
	pool.AddCert(p.root)
	return &Verifier{Roots: pool, Online: online, Client: &http.Client{Timeout: 3 * time.Second}}
}

func failed(r Report) int {
	for i, c := range r.Checks {
		if c.Status == Fail {
			return i
		}
	}
	return -1
}

func TestVerify(t *testing.T) {
	ctx := context.Background()
	p := newPKI(t, "Unique Identification Authority of India", "")
	good := signedPDF(p)
	when := SigningTime(ctx, good)
	if when.IsZero() {
		t.Fatal("signing time not found")
	}
	if r := verifier(p, false).Verify(ctx, good, when); !r.Valid || r.Checks[4].Status != Note {
		t.Fatalf("good file: %+v", r)
	}

	edited := bytes.Replace(good, []byte("0 0 10 10 re"), []byte("0 0 99 10 re"), 1)
	twice := append(append([]byte{}, good...), "/ByteRange[0 1 2 3]"...)
	// text hidden in the unsigned gap, beside the signature
	gap := append([]byte{}, good...)
	gap[bytes.Index(gap, []byte("/Contents<"))+5000] = '('
	other := newPKI(t, "Some Other Office", "")
	for _, c := range []struct {
		name string
		pdf  []byte
		v    *Verifier
		at   time.Time
		fail int
	}{
		{"edited", edited, verifier(p, false), when, 1},
		{"added to the end", append(append([]byte{}, good...), "extra"...), verifier(p, false), when, 0},
		{"cut short", good[:len(good)-3], verifier(p, false), when, 0},
		{"second signature", twice, verifier(p, false), when, 0},
		{"hidden in the gap", gap, verifier(p, false), when, 0},
		{"no signature", []byte("%PDF-1.4\n"), verifier(p, false), when, 0},
		{"unknown root", good, NewVerifier(false), when, 2},
		{"not UIDAI", signedPDF(other), verifier(other, false), when, 3},
		{"signed after expiry", good, verifier(p, false), time.Now().Add(-48 * time.Hour), 2},
		{"no signing time", good, verifier(p, false), time.Time{}, 2},
	} {
		r := c.v.Verify(ctx, c.pdf, c.at)
		if r.Valid || failed(r) != c.fail {
			t.Errorf("%s: want failure at %d, got %+v", c.name, c.fail, r)
		}
		if _, err := DisplayCopy(ctx, good, r, time.Now()); !errors.Is(err, ErrNotPassed) {
			t.Errorf("%s: a display copy was made", c.name)
		}
	}
}

func TestRevocation(t *testing.T) {
	var list []byte
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if list == nil {
			w.WriteHeader(500)
		}
		w.Write(list)
	}))
	defer s.Close()
	ctx := context.Background()
	p := newPKI(t, uidaiOrg, s.URL)
	pdf := signedPDF(p)
	make := func(signer pki, serials ...int64) []byte {
		tm := &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(time.Hour)}
		for _, n := range serials {
			tm.RevokedCertificateEntries = append(tm.RevokedCertificateEntries, x509.RevocationListEntry{SerialNumber: big.NewInt(n), RevocationTime: time.Now()})
		}
		b, err := x509.CreateRevocationList(rand.Reader, tm, signer.root, signer.rootKey)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, c := range []struct {
		name  string
		list  []byte
		valid bool
		want  Status
	}{
		{"clean", make(p, 5), true, Pass},
		{"revoked", make(p, 5, 77), false, Fail},
		{"forged list", make(newPKI(t, uidaiOrg, "")), true, Note},
		{"server down", nil, true, Note},
	} {
		list = c.list
		r := verifier(p, true).Verify(ctx, pdf, time.Now())
		if r.Valid != c.valid || r.Checks[4].Status != c.want {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
}

func TestCopies(t *testing.T) {
	ctx := context.Background()
	p := newPKI(t, uidaiOrg, "")
	pdf := signedPDF(p)
	before := bytes.Clone(pdf)
	r := verifier(p, false).Verify(ctx, pdf, time.Now())
	d, err := DisplayCopy(ctx, pdf, r, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	u, err := UnlockedCopy(ctx, pdf)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"display": d, "unlocked": u} {
		if err := api.Validate(ctx, bytes.NewReader(b), config(""), nil); err != nil {
			t.Errorf("%s copy is not a valid PDF: %v", name, err)
		}
		if bytes.Contains(b, []byte("/ByteRange")) {
			t.Errorf("%s copy still claims a digital signature", name)
		}
	}
	if !bytes.Equal(pdf, before) {
		t.Error("the original bytes were changed")
	}
}

func TestUnlock(t *testing.T) {
	ctx := context.Background()
	var locked bytes.Buffer
	conf := config("SURE1990")
	conf.OwnerPW = "owner"
	if err := api.Encrypt(ctx, bytes.NewReader(signedPDF(newPKI(t, uidaiOrg, ""))), &locked, conf); err != nil {
		t.Fatal(err)
	}
	if !Locked(locked.Bytes()) {
		t.Fatal("not locked")
	}
	if _, err := Unlock(ctx, locked.Bytes(), "SURE1991"); !errors.Is(err, ErrPassword) {
		t.Errorf("wrong password: %v", err)
	}
	u, err := Unlock(ctx, locked.Bytes(), "SURE1990")
	if err != nil || Locked(u) {
		t.Errorf("right password: %v", err)
	}
	if _, err := Unlock(ctx, []byte("hello"), ""); !errors.Is(err, ErrNotPDF) {
		t.Errorf("not a PDF: %v", err)
	}
}
