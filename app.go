package main

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/TechyNilesh/PramaanTick/internal/core"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const maxSize = 50 << 20

// App is what the window can call. It holds the open file in memory only, and
// never keeps the password.
type App struct {
	ctx      context.Context
	mu       sync.Mutex
	path     string
	raw      []byte
	unlocked []byte
	report   core.Report
}

type FileInfo struct {
	Name          string `json:"name"`
	NeedsPassword bool   `json:"needsPassword"`
}

type Request struct {
	Name     string `json:"name"`
	DOB      string `json:"dob"`
	Password string `json:"password"`
	Online   bool   `json:"online"`
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	runtime.OnFileDrop(ctx, func(_, _ int, paths []string) {
		if len(paths) == 0 {
			return
		}
		f, err := a.Open(paths[0])
		if err != nil {
			runtime.EventsEmit(ctx, "drop-error", err.Error())
			return
		}
		runtime.EventsEmit(ctx, "file", f)
	})
}

func (a *App) Choose(title string) (*FileInfo, error) {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   title,
		Filters: []runtime.FileFilter{{DisplayName: "PDF files (*.pdf)", Pattern: "*.pdf"}},
	})
	if err != nil || p == "" {
		return nil, err
	}
	return a.Open(p)
}

func readPDF(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("This file could not be opened.")
	}
	if st.Size() > maxSize {
		return nil, errors.New("This file is too big to be an e-Aadhaar.")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("This file could not be opened.")
	}
	if !strings.HasPrefix(string(b[:min(5, len(b))]), "%PDF-") {
		return nil, errors.New("This is not a PDF file.")
	}
	return b, nil
}

func (a *App) Open(path string) (*FileInfo, error) {
	b, err := readPDF(path)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.path, a.raw, a.unlocked, a.report = path, b, nil, core.Report{}
	return &FileInfo{Name: filepath.Base(path), NeedsPassword: core.Locked(b)}, nil
}

func (a *App) Check(q Request) (*core.Report, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.raw == nil {
		return nil, errors.New("Choose a file first.")
	}
	u, r, err := run(a.ctx, a.raw, q)
	if err != nil {
		return nil, err
	}
	a.unlocked, a.report = u, r
	return &r, nil
}

func run(ctx context.Context, raw []byte, q Request) ([]byte, core.Report, error) {
	pw := q.Password
	if pw == "" && core.Locked(raw) {
		var err error
		if pw, err = core.Password(q.Name, q.DOB); err != nil {
			return nil, core.Report{}, err
		}
	}
	u, err := core.Unlock(ctx, raw, pw)
	if err != nil {
		return nil, core.Report{}, err
	}
	return u, core.NewVerifier(q.Online).Verify(ctx, raw, core.SigningTime(ctx, u)), nil
}

// Preview returns the copy that would be saved, as base64. Nothing is written to disk.
func (a *App) Preview() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.unlocked == nil {
		return "", errors.New("Unlock the file first.")
	}
	kind := "unlocked"
	if a.report.Valid {
		kind = "verified display copy"
	}
	b, err := a.make(kind)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func (a *App) SaveUnlocked(title string) (string, error) { return a.save("unlocked", title) }
func (a *App) SaveDisplay(title string) (string, error) {
	return a.save("verified display copy", title)
}

func (a *App) save(kind, title string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.unlocked == nil {
		return "", errors.New("Unlock the file first.")
	}
	b, err := a.make(kind)
	if err != nil {
		return "", err
	}
	out, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:            title,
		DefaultDirectory: filepath.Dir(a.path),
		DefaultFilename:  copyName(a.path, kind),
		Filters:          []runtime.FileFilter{{DisplayName: "PDF files (*.pdf)", Pattern: "*.pdf"}},
	})
	if err != nil || out == "" {
		return "", err
	}
	return out, write(a.path, out, b)
}

func (a *App) make(kind string) ([]byte, error) {
	if kind == "unlocked" {
		return core.UnlockedCopy(a.ctx, a.unlocked)
	}
	return core.DisplayCopy(a.ctx, a.unlocked, a.report, time.Now())
}

func copyName(path, kind string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base)) + " (" + kind + ").pdf"
}

// write refuses to replace the original signed file.
func write(orig, out string, b []byte) error {
	if s1, err := os.Stat(orig); err == nil {
		if s2, err := os.Stat(out); err == nil && os.SameFile(s1, s2) {
			return errors.New("Choose another name. The original signed file must not be replaced.")
		}
	}
	return os.WriteFile(out, b, 0o600)
}
