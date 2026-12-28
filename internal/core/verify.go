package core

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "crypto/sha256"
	_ "crypto/sha512"
)

// The CCA India 2022 root, as published on cca.gov.in.
// SHA-256 9A3FD3176798E842DDCB12C262F11CFACCA70A8B84C6EA6FDA30842A95A94CD8
//
//go:embed cca_india_2022.pem
var rootPEM []byte

const uidaiOrg = "UNIQUE IDENTIFICATION AUTHORITY OF INDIA"

type Status string

const (
	Pass Status = "pass"
	Fail Status = "fail"
	Note Status = "note" // not confirmed, but not a failure either
	Skip Status = "skip" // an earlier check failed first
)

type Check struct {
	Title  string `json:"title"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
}

type Report struct {
	Valid    bool      `json:"valid"`
	Checks   []Check   `json:"checks"`
	Signer   string    `json:"signer"`
	SignedAt time.Time `json:"signedAt"`
	Chain    []string  `json:"chain"`
}

type Verifier struct {
	Roots  *x509.CertPool
	Online bool // fetch the public revocation lists
	Client *http.Client
}

func NewVerifier(online bool) *Verifier {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(rootPEM) {
		panic("built-in root certificate is unreadable")
	}
	return &Verifier{Roots: pool, Online: online, Client: &http.Client{Timeout: 12 * time.Second}}
}

// Verify checks the raw bytes of the file as downloaded. pdfTime is the signing
// time written in the PDF (see SigningTime). It lies inside the signed bytes, and
// is used when the signature block does not carry a time of its own.
func (v *Verifier) Verify(ctx context.Context, pdf []byte, pdfTime time.Time) Report {
	const (
		cCover = iota
		cIntact
		cChain
		cSigner
		cRevoked
	)
	r := Report{Checks: []Check{
		{Title: "Signature covers the whole file"},
		{Title: "File unchanged since it was signed"},
		{Title: "Certificate traces back to the Government of India root"},
		{Title: "Signed by UIDAI"},
		{Title: "Certificates not revoked"},
	}}
	for i := range r.Checks {
		r.Checks[i].Status = Skip
	}
	set := func(i int, s Status, d string) { r.Checks[i].Status, r.Checks[i].Detail = s, d }

	der, content, err := signedParts(pdf)
	if err != nil {
		set(cCover, Fail, err.Error())
		return r
	}
	set(cCover, Pass, "")

	sig, err := parseCMS(der)
	if err == nil {
		err = sig.check(content)
	}
	if err != nil {
		set(cIntact, Fail, err.Error())
		return r
	}
	set(cIntact, Pass, "")
	if sig.signedAt.IsZero() {
		sig.signedAt = pdfTime
	}
	if sig.signedAt.IsZero() || sig.signedAt.After(time.Now().Add(24*time.Hour)) {
		set(cChain, Fail, "The signing time is missing or in the future, so the certificate dates cannot be checked. Check this computer's clock.")
		return r
	}
	r.SignedAt = sig.signedAt
	r.Signer = sig.signer.Subject.CommonName

	inter := x509.NewCertPool()
	for _, c := range sig.certs {
		inter.AddCert(c)
	}
	chains, err := sig.signer.Verify(x509.VerifyOptions{
		Roots: v.Roots, Intermediates: inter, CurrentTime: sig.signedAt,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	})
	if err != nil {
		set(cChain, Fail, "The signer could not be traced to the CCA India 2022 root ("+err.Error()+"). If this is an old e-Aadhaar, download a new one from UIDAI and try again.")
		return r
	}
	chain := chains[0]
	for _, c := range chain {
		r.Chain = append(r.Chain, c.Subject.CommonName)
	}
	set(cChain, Pass, r.Chain[len(r.Chain)-1])

	if !isUIDAI(sig.signer) {
		set(cSigner, Fail, "The signature is real, but it belongs to "+r.Signer+", not UIDAI.")
		return r
	}
	set(cSigner, Pass, r.Signer)

	if !v.Online {
		set(cRevoked, Note, "Not checked, because the online check is off.")
	} else if revoked, err := v.revoked(ctx, chain); revoked != "" {
		set(cRevoked, Fail, revoked+" has been revoked.")
		return r
	} else if err != nil {
		set(cRevoked, Note, "Could not be confirmed: "+err.Error())
	} else {
		set(cRevoked, Pass, "")
	}
	r.Valid = true
	return r
}

func isUIDAI(c *x509.Certificate) bool {
	return len(c.Subject.Organization) == 1 &&
		strings.EqualFold(strings.TrimSpace(c.Subject.Organization[0]), uidaiOrg)
}

var byteRangeRe = regexp.MustCompile(`/ByteRange\s*\[\s*(\d{1,10})\s+(\d{1,10})\s+(\d{1,10})\s+(\d{1,10})\s*\]`)

// signedParts returns the signature and the bytes it signs. Everything except
// the hex text of the signature itself must be inside the signed range, so
// nothing can be added to the file and still pass.
func signedParts(pdf []byte) (der, content []byte, err error) {
	ms := byteRangeRe.FindAllSubmatch(pdf, -1)
	if len(ms) == 0 {
		return nil, nil, errors.New("This PDF has no digital signature. Use the file exactly as downloaded from UIDAI, not a printed or re-saved copy.")
	}
	if len(ms) > 1 {
		return nil, nil, errors.New("This PDF has more than one signature, which an e-Aadhaar should not have.")
	}
	var n [4]int
	for i := range n {
		n[i], _ = strconv.Atoi(string(ms[0][i+1]))
	}
	size := len(pdf)
	if n[0] != 0 || n[1] <= 0 || n[2] <= n[1]+2 || n[2] > size || n[3] != size-n[2] {
		return nil, nil, errors.New("Something was added to this file after it was signed, or part of it is missing.")
	}
	gap := pdf[n[1]:n[2]]
	if gap[0] != '<' || gap[len(gap)-1] != '>' {
		return nil, nil, errors.New("The signature area of this file is damaged.")
	}
	der = make([]byte, hex.DecodedLen(len(gap)-2))
	if _, err := hex.Decode(der, gap[1:len(gap)-1]); err != nil {
		return nil, nil, errors.New("The signature area of this file is damaged.")
	}
	content = make([]byte, 0, size)
	content = append(append(content, pdf[:n[1]]...), pdf[n[2]:]...)
	return der, content, nil
}

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidData          = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidContentType   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidSigningTime   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 5}

	hashes = map[string]crypto.Hash{
		"2.16.840.1.101.3.4.2.1": crypto.SHA256,
		"2.16.840.1.101.3.4.2.2": crypto.SHA384,
		"2.16.840.1.101.3.4.2.3": crypto.SHA512,
	}
)

type contentInfo struct {
	Type    asn1.ObjectIdentifier
	Content asn1.RawValue `asn1:"explicit,optional,tag:0"`
}

type signedData struct {
	Version     int
	DigestAlgs  asn1.RawValue
	Content     contentInfo
	Certs       asn1.RawValue `asn1:"optional,tag:0"`
	CRLs        asn1.RawValue `asn1:"optional,tag:1"`
	SignerInfos []signerInfo  `asn1:"set"`
}

type signerInfo struct {
	Version int
	ID      struct {
		Issuer asn1.RawValue
		Serial asn1.RawValue
	}
	DigestAlg     pkix.AlgorithmIdentifier
	SignedAttrs   asn1.RawValue `asn1:"optional,tag:0"`
	SigAlg        pkix.AlgorithmIdentifier
	Signature     []byte
	UnsignedAttrs asn1.RawValue `asn1:"optional,tag:1"`
}

type attribute struct {
	Type   asn1.ObjectIdentifier
	Values asn1.RawValue `asn1:"set"`
}

type cms struct {
	certs    []*x509.Certificate
	signer   *x509.Certificate
	info     signerInfo
	signedAt time.Time
	digest   []byte
	hash     crypto.Hash
}

func parseCMS(der []byte) (*cms, error) {
	bad := func(why string) error { return errors.New("The signature could not be read (" + why + ").") }
	var ci contentInfo
	// The reserved space after the signature is padded with zeros.
	rest, err := asn1.Unmarshal(der, &ci)
	if err != nil || !ci.Type.Equal(oidSignedData) {
		return nil, bad("not a signed-data block")
	}
	if len(bytes.Trim(rest, "\x00")) != 0 {
		return nil, bad("unexpected data after it")
	}
	var sd signedData
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &sd); err != nil {
		return nil, bad("bad structure")
	}
	if len(sd.SignerInfos) != 1 {
		return nil, bad("expected one signer")
	}
	c := &cms{info: sd.SignerInfos[0]}
	if c.certs, err = x509.ParseCertificates(sd.Certs.Bytes); err != nil {
		return nil, bad("bad certificate")
	}
	for _, x := range c.certs {
		var serial asn1.RawValue
		b, _ := asn1.Marshal(x.SerialNumber)
		asn1.Unmarshal(b, &serial)
		if bytes.Equal(x.RawIssuer, c.info.ID.Issuer.FullBytes) && bytes.Equal(serial.Bytes, c.info.ID.Serial.Bytes) {
			c.signer = x
		}
	}
	if c.signer == nil {
		return nil, bad("signer certificate missing")
	}
	var ok bool
	if c.hash, ok = hashes[c.info.DigestAlg.Algorithm.String()]; !ok {
		return nil, bad("unsupported or outdated hash")
	}

	seen := map[string]bool{}
	for left := c.info.SignedAttrs.Bytes; len(left) > 0; {
		var a attribute
		if left, err = asn1.Unmarshal(left, &a); err != nil {
			return nil, bad("bad attribute")
		}
		if seen[a.Type.String()] {
			return nil, bad("repeated attribute")
		}
		seen[a.Type.String()] = true
		switch {
		case a.Type.Equal(oidContentType):
			var t asn1.ObjectIdentifier
			if _, err := asn1.Unmarshal(a.Values.Bytes, &t); err != nil || !t.Equal(oidData) {
				return nil, bad("wrong content type")
			}
		case a.Type.Equal(oidMessageDigest):
			if _, err := asn1.Unmarshal(a.Values.Bytes, &c.digest); err != nil {
				return nil, bad("bad digest")
			}
		case a.Type.Equal(oidSigningTime):
			if _, err := asn1.Unmarshal(a.Values.Bytes, &c.signedAt); err != nil {
				return nil, bad("bad signing time")
			}
		}
	}
	if !seen[oidContentType.String()] || len(c.digest) == 0 {
		return nil, bad("required attributes missing")
	}
	return c, nil
}

func (c *cms) check(content []byte) error {
	h := c.hash.New()
	h.Write(content)
	if !bytes.Equal(h.Sum(nil), c.digest) {
		return errors.New("The file was changed after it was signed.")
	}
	// What is signed is the attribute list, encoded as a SET.
	attrs := append([]byte(nil), c.info.SignedAttrs.FullBytes...)
	attrs[0] = 0x31
	h = c.hash.New()
	h.Write(attrs)
	sum := h.Sum(nil)
	ok := false
	switch k := c.signer.PublicKey.(type) {
	case *rsa.PublicKey:
		ok = k.N.BitLen() >= 2048 && rsa.VerifyPKCS1v15(k, c.hash, sum, c.info.Signature) == nil
	case *ecdsa.PublicKey:
		ok = ecdsa.VerifyASN1(k, sum, c.info.Signature)
	}
	if !ok {
		return errors.New("The signature does not match its certificate.")
	}
	if c.signer.KeyUsage != 0 && c.signer.KeyUsage&(x509.KeyUsageDigitalSignature|x509.KeyUsageContentCommitment) == 0 {
		return errors.New("The certificate is not meant for signing documents.")
	}
	return nil
}

// revoked names the first revoked certificate. An error means at least one
// list could not be used. Only called on a chain that is already trusted.
func (v *Verifier) revoked(ctx context.Context, chain []*x509.Certificate) (string, error) {
	type res struct {
		name string
		err  error
	}
	ch := make(chan res, len(chain))
	for i := 0; i+1 < len(chain); i++ {
		go func(c, issuer *x509.Certificate) {
			hit, err := v.onList(ctx, c, issuer)
			if hit {
				ch <- res{name: c.Subject.CommonName}
				return
			}
			ch <- res{err: err}
		}(chain[i], chain[i+1])
	}
	name, errs := "", error(nil)
	for i := 0; i+1 < len(chain); i++ {
		r := <-ch
		if r.name != "" {
			name = r.name
		}
		if r.err != nil {
			errs = r.err
		}
	}
	return name, errs
}

func (v *Verifier) onList(ctx context.Context, c, issuer *x509.Certificate) (bool, error) {
	err := errors.New("no revocation list is published for " + c.Subject.CommonName)
	var urls []string
	for _, u := range c.CRLDistributionPoints {
		// The lists are signed, so plain http is safe, but cca.gov.in answers
		// far faster over https.
		if rest, ok := strings.CutPrefix(u, "http://"); ok {
			urls = append(urls, "https://"+rest, u)
		} else if strings.HasPrefix(u, "https://") {
			urls = append(urls, u)
		}
	}
	for _, u := range urls {
		var list *x509.RevocationList
		if list, err = v.fetchCRL(ctx, u); err != nil {
			continue
		}
		if err = list.CheckSignatureFrom(issuer); err != nil {
			continue
		}
		if time.Now().After(list.NextUpdate) {
			err = errors.New("the revocation list is out of date")
			continue
		}
		for _, e := range list.RevokedCertificateEntries {
			if e.SerialNumber.Cmp(c.SerialNumber) == 0 {
				return true, nil
			}
		}
		return false, nil
	}
	return false, err
}

func (v *Verifier) fetchCRL(ctx context.Context, u string) (*x509.RevocationList, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := v.Client.Do(req)
	if err != nil {
		return nil, errors.New("a revocation list could not be downloaded")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("a revocation list could not be downloaded (%d)", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 40<<20))
	if err != nil {
		return nil, errors.New("a revocation list could not be downloaded")
	}
	if p, _ := pem.Decode(b); p != nil {
		b = p.Bytes
	}
	return x509.ParseRevocationList(b)
}
