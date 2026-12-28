package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/TechyNilesh/PramaanTick/internal/core"
)

const usage = `PramaanTick - unlock and verify e-Aadhaar PDFs

  PramaanTick check [options] <file.pdf>

  -name      name exactly as printed on the Aadhaar
  -dob       date of birth (DD/MM/YYYY) or birth year
  -offline   do not download the public revocation lists
  -unlocked  save a copy without the password to this path
  -display   save a verified display copy to this path

To give the password itself, set PRAMAANTICK_PASSWORD instead of -name and -dob.
Exit code: 0 verified, 1 not verified, 2 error.
`

func cli(args []string, out, errw io.Writer) int {
	if args[0] != "check" {
		fmt.Fprint(out, usage)
		return 0
	}
	f := flag.NewFlagSet("check", flag.ContinueOnError)
	f.SetOutput(errw)
	f.Usage = func() { fmt.Fprint(errw, usage) }
	name, dob := f.String("name", "", ""), f.String("dob", "", "")
	offline := f.Bool("offline", false, "")
	unl, disp := f.String("unlocked", "", ""), f.String("display", "", "")
	if f.Parse(args[1:]) != nil {
		return 2
	}
	if f.NArg() != 1 {
		f.Usage()
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(errw, "Error:", err); return 2 }
	ctx, path := context.Background(), f.Arg(0)
	raw, err := readPDF(path)
	if err != nil {
		return fail(err)
	}
	u, r, err := run(ctx, raw, Request{Name: *name, DOB: *dob, Password: os.Getenv("PRAMAANTICK_PASSWORD"), Online: !*offline})
	if err != nil {
		return fail(err)
	}
	for _, c := range r.Checks {
		fmt.Fprintf(out, "[%s] %s", c.Status, c.Title)
		if c.Detail != "" {
			fmt.Fprintf(out, ": %s", c.Detail)
		}
		fmt.Fprintln(out)
	}
	for _, j := range []struct {
		to   string
		make func() ([]byte, error)
	}{
		{*unl, func() ([]byte, error) { return core.UnlockedCopy(ctx, u) }},
		{*disp, func() ([]byte, error) { return core.DisplayCopy(ctx, u, r, time.Now()) }},
	} {
		if j.to == "" {
			continue
		}
		b, err := j.make()
		if err == nil {
			err = write(path, j.to, b)
		}
		if errors.Is(err, core.ErrNotPassed) {
			fmt.Fprintln(errw, "Not saved:", err)
			continue
		}
		if err != nil {
			return fail(err)
		}
		fmt.Fprintln(out, "Saved:", j.to)
	}
	if !r.Valid {
		fmt.Fprintln(out, "NOT VERIFIED")
		return 1
	}
	fmt.Fprintln(out, "VERIFIED")
	return 0
}
