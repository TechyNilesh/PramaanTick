package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	ErrPassword  = errors.New("that password does not open this file")
	ErrNotPDF    = errors.New("this file is not a PDF that can be read")
	ErrNotPassed = errors.New("a display copy is only made when every check passes")
)

var ist = time.FixedZone("IST", 5*3600+1800)

func config(pw string) *model.Configuration {
	c := model.NewStatelessConfiguration() // writes nothing to the user's config folder
	c.Offline = true
	c.ValidationMode = model.ValidationRelaxed
	c.UserPW, c.OwnerPW = pw, pw
	return c
}

// Unlock returns the PDF without its password.
func Unlock(ctx context.Context, pdf []byte, pw string) ([]byte, error) {
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, ErrNotPDF
	}
	if !Locked(pdf) {
		return pdf, nil
	}
	conf := config(pw)
	conf.OwnerPW = ""
	var out bytes.Buffer
	if err := api.Decrypt(ctx, bytes.NewReader(pdf), &out, conf); err != nil {
		if errors.Is(err, pdfcpu.ErrWrongPassword) || errors.Is(err, pdfcpu.ErrOwnerPasswordRequired) {
			return nil, ErrPassword
		}
		return nil, fmt.Errorf("%w: %v", ErrNotPDF, err)
	}
	return out.Bytes(), nil
}

// SigningTime reads the date in the signature field of an unlocked PDF.
// It returns the zero time when there is none.
func SigningTime(ctx context.Context, unlocked []byte) time.Time {
	pc, err := api.ReadContext(ctx, bytes.NewReader(unlocked), config(""))
	if err != nil {
		return time.Time{}
	}
	x := pc.XRefTable
	cat, err := x.Catalog()
	if err != nil {
		return time.Time{}
	}
	form, err := x.DereferenceDict(cat["AcroForm"])
	if err != nil {
		return time.Time{}
	}
	fields, err := x.DereferenceArray(form["Fields"])
	if err != nil {
		return time.Time{}
	}
	for _, f := range fields {
		field, err := x.DereferenceDict(f)
		if err != nil {
			continue
		}
		sig, err := x.DereferenceDict(field["V"])
		if err != nil || sig["ByteRange"] == nil {
			continue
		}
		o, err := x.Dereference(sig["M"])
		if err != nil {
			continue
		}
		var s string
		switch v := o.(type) {
		case types.StringLiteral:
			s, _ = types.StringLiteralToString(v)
		case types.HexLiteral:
			s, _ = types.HexLiteralToString(v)
		}
		if t, ok := types.DateTime(s, true); ok {
			return t
		}
	}
	return time.Time{}
}

// UnlockedCopy removes the password. Unlocking breaks the digital signature, so
// the signature field is replaced by a picture of how it looked.
func UnlockedCopy(ctx context.Context, unlocked []byte) ([]byte, error) {
	return flatten(ctx, unlocked, nil, time.Time{})
}

// DisplayCopy draws the green tick. It refuses unless the report passed.
func DisplayCopy(ctx context.Context, unlocked []byte, r Report, now time.Time) ([]byte, error) {
	if !r.Valid {
		return nil, ErrNotPassed
	}
	return flatten(ctx, unlocked, &r, now)
}

func flatten(ctx context.Context, pdf []byte, r *Report, now time.Time) ([]byte, error) {
	pc, err := api.ReadContext(ctx, bytes.NewReader(pdf), config(""))
	if err != nil {
		return nil, err
	}
	if err := api.ValidateContext(ctx, pc); err != nil {
		return nil, err
	}
	x := pc.XRefTable
	drawn := false
	for nr := 1; nr <= pc.PageCount; nr++ {
		page, _, inh, err := x.PageDict(ctx, nr, false)
		if err != nil {
			return nil, err
		}
		annots, err := x.DereferenceArray(page["Annots"])
		if err != nil {
			return nil, err
		}
		var keep types.Array
		for _, o := range annots {
			a, err := x.DereferenceDict(o)
			if err != nil {
				return nil, err
			}
			ft, _ := x.Dereference(a["FT"])
			if n, ok := ft.(types.Name); !ok || n != "Sig" {
				keep = append(keep, o)
				continue
			}
			ra, err := x.DereferenceArray(a["Rect"])
			if err != nil {
				return nil, err
			}
			rect, err := x.RectForArray(ra)
			if err != nil {
				return nil, err
			}
			if r != nil {
				err = drawTick(x, page, inh, rect, *r)
			} else {
				err = drawOriginal(x, page, inh, rect, a)
			}
			if err != nil {
				return nil, err
			}
			drawn = true
		}
		if len(keep) == 0 {
			delete(page, "Annots")
		} else {
			page["Annots"] = keep
		}
		if r != nil {
			if err := drawNote(x, page, inh, *r, now); err != nil {
				return nil, err
			}
		}
	}
	if r != nil && !drawn {
		return nil, errors.New("the signature mark was not found on the page")
	}
	cat, err := x.Catalog()
	if err != nil {
		return nil, err
	}
	delete(cat, "AcroForm")
	delete(cat, "Perms")

	var out bytes.Buffer
	if err := api.WriteContext(ctx, pc, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// resource adds an entry to a page's resources without touching other pages.
func resource(x *model.XRefTable, page types.Dict, inh *model.InheritedPageAttrs, kind, name string, v types.Object) error {
	res := types.Dict{}
	if o, ok := page["Resources"]; ok {
		d, err := x.DereferenceDict(o)
		if err != nil {
			return err
		}
		for k, v := range d {
			res[k] = v
		}
	} else if inh != nil {
		for k, v := range inh.Resources {
			res[k] = v
		}
	}
	sub := types.Dict{}
	if o, ok := res[kind]; ok {
		d, err := x.DereferenceDict(o)
		if err != nil {
			return err
		}
		for k, v := range d {
			sub[k] = v
		}
	}
	sub[name] = v
	res[kind] = sub
	page["Resources"] = res
	return nil
}

func font() types.Dict {
	return types.Dict{"Type": types.Name("Font"), "Subtype": types.Name("Type1"),
		"BaseFont": types.Name("Helvetica"), "Encoding": types.Name("WinAnsiEncoding")}
}

// draw puts ops on top of the page, isolated from the page's own drawing state.
func draw(x *model.XRefTable, page types.Dict, ops string) error {
	open, err := stream(x, "q\n")
	if err != nil {
		return err
	}
	over, err := stream(x, "\nQ\nq\n"+ops+"\nQ\n")
	if err != nil {
		return err
	}
	list := types.Array{*open}
	if o, ok := page["Contents"]; ok {
		d, err := x.Dereference(o)
		if err != nil {
			return err
		}
		if arr, ok := d.(types.Array); ok {
			list = append(list, arr...)
		} else {
			list = append(list, o)
		}
	}
	page["Contents"] = append(list, *over)
	return nil
}

func stream(x *model.XRefTable, s string) (*types.IndirectRef, error) {
	sd, err := x.NewStreamDictForBuf([]byte(s))
	if err != nil {
		return nil, err
	}
	if err := sd.Encode(); err != nil {
		return nil, err
	}
	return x.IndRefForNewObject(*sd)
}

func text(b *strings.Builder, x, y, size float64, s string) {
	s = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(s)
	fmt.Fprintf(b, "BT /PTickF %.2f Tf 0 g %.2f %.2f Td (%s) Tj ET\n", size, x, y, s)
}

func drawTick(x *model.XRefTable, page types.Dict, inh *model.InheritedPageAttrs, rc *types.Rectangle, r Report) error {
	if err := resource(x, page, inh, "Font", "PTickF", font()); err != nil {
		return err
	}
	w, h := rc.Width(), rc.Height()
	if w <= 0 || h <= 0 {
		return errors.New("the signature mark has no size")
	}
	var b strings.Builder
	// tick, 28 x 27 units, centred in the box
	k := h / 27
	if m := w / 28; m < k {
		k = m
	}
	ox, oy := rc.LL.X+(w-28*k)/2, rc.LL.Y+(h-27*k)/2
	b.WriteString("0.30 0.78 0.33 rg 0.1 G 0.5 w\n")
	for i, p := range [][2]float64{{0, 9}, {5, 13}, {10, 7}, {24, 27}, {28, 24}, {11, 0}} {
		op := "l"
		if i == 0 {
			op = "m"
		}
		fmt.Fprintf(&b, "%.2f %.2f %s\n", ox+p[0]*k, oy+p[1]*k, op)
	}
	b.WriteString("b\n")
	lines := append(wrap("Digitally signed by "+r.Signer, 32), "Date: "+r.SignedAt.In(ist).Format("2006.01.02 15:04:05")+" IST")
	unit := h / (2.4 + 1.2*float64(len(lines)))
	small := min(unit, w/16)
	text(&b, rc.LL.X+1, rc.UR.Y-1.6*small, min(1.6*small, w/7.5), "Signature valid")
	for i, l := range lines {
		text(&b, rc.LL.X+1, rc.UR.Y-1.6*small-1.4*small-float64(i)*1.2*small, small, l)
	}
	return draw(x, page, b.String())
}

func drawNote(x *model.XRefTable, page types.Dict, inh *model.InheritedPageAttrs, r Report, now time.Time) error {
	if err := resource(x, page, inh, "Font", "PTickF", font()); err != nil {
		return err
	}
	left, bottom := 0.0, 0.0
	if inh != nil && inh.MediaBox != nil {
		left, bottom = inh.MediaBox.LL.X, inh.MediaBox.LL.Y
	}
	extra := ""
	if n := len(r.Checks); n > 0 && r.Checks[n-1].Status != Pass {
		extra = " Revocation was not checked."
	}
	var b strings.Builder
	text(&b, left+49, bottom+38, 6.5, "Display copy made with PramaanTick. UIDAI digital signature verified on "+now.In(ist).Format("02/01/2006")+
		", certificate chain to "+r.Chain[len(r.Chain)-1]+"."+extra)
	text(&b, left+49, bottom+29, 6.5, "This copy carries no digital signature of its own. To check the signature, use the original signed file.")
	return draw(x, page, b.String())
}

// drawOriginal paints the field's own appearance onto the page.
func drawOriginal(x *model.XRefTable, page types.Dict, inh *model.InheritedPageAttrs, rc *types.Rectangle, a types.Dict) error {
	ap, err := x.DereferenceDict(a["AP"])
	if err != nil || ap == nil {
		return err
	}
	sd, _, err := x.DereferenceStreamDict(ap["N"])
	if err != nil || sd == nil {
		return err
	}
	ba, err := x.DereferenceArray(sd.Dict["BBox"])
	if err != nil {
		return err
	}
	bb, err := x.RectForArray(ba)
	if err != nil {
		return err
	}
	if bb.Width() <= 0 || bb.Height() <= 0 {
		return nil
	}
	if err := resource(x, page, inh, "XObject", "PTickS", ap["N"]); err != nil {
		return err
	}
	sx, sy := rc.Width()/bb.Width(), rc.Height()/bb.Height()
	return draw(x, page, fmt.Sprintf("%.5f 0 0 %.5f %.3f %.3f cm /PTickS Do", sx, sy, rc.LL.X-bb.LL.X*sx, rc.LL.Y-bb.LL.Y*sy))
}

func wrap(s string, n int) []string {
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		if line != "" && len(line)+1+len(w) > n {
			out, line = append(out, line), ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	return append(out, line)
}

// Locked reports whether the PDF is encrypted.
func Locked(pdf []byte) bool { return bytes.Contains(pdf, []byte("/Encrypt")) }
