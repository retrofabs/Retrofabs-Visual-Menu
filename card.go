package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed menu.bin
var menu []byte

//go:embed stock_hook.bin
var hook []byte

//go:embed classic.bin
var classic []byte

//go:embed cd_mount.bin
var mount []byte

const stock = "a9f75940c41d93e567208ccdea750ed84d371fdcdc5c40336c51ca16f1ec583a"
const legacy = "9d1e00db032afafc3bd329a19590514c2d37a11de16cff6598c28bbbe5a5b15a"
const current = "6ccc12c671d27b81b55b2a75554fdcade77bcc87c929833f4d5caa7169fa92ee"
const boot = "MEGA/megaos.dat"
const backup = "MEGA/krikzz-os.dat"
const rollback = "VMENU/Before-Retrofabs.bak"

var names = []string{"VMENU/VMOS6.DAT", "VMENU/VMCLASS.DAT", "VMENU/VMCD10.DAT"}
var hashes = []string{"e12008f591f956adb3e3c6d289618594c51560e581b47f3b6b084d33139aa35f", "6340a98ec21a0eb841f6fc184a665488f917b13e354a3ba6d33b20d60ce10e2c", "f3bcaca219c1aaafea98442c7022d0d9eb5dd902bfa9d6b5507cb05e91ebe5d8"}

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func helpers(s []byte) [][]byte {
	a, b := bytes.Clone(s), bytes.Clone(s)
	copy(a[0xca02:], []byte{78, 249, 0, 0, 202, 22})
	copy(a[0xca32:], []byte{78, 249, 0, 2, 159, 192})
	copy(a[0x29fc0:], hook)
	copy(b[0x13e60:], []byte{78, 185, 0, 2, 159, 192})
	copy(b[0x29fc0:], classic)
	c := bytes.Clone(a)
	copy(c[0xc758:], []byte{78, 249, 0, 2, 176, 0, 78, 113, 78, 113})
	copy(c[0x2b000:], mount)
	c = bytes.Replace(c, []byte("VMNEXT6.BIN"), []byte("VMCN10X.BIN"), 1)
	c = bytes.Replace(c, []byte("VMRES6.BIN"), []byte("VMCR10.BIN"), 1)
	return [][]byte{a, b, c}
}

type card string

func (c card) path(rel string) (string, error) {
	p := string(c)
	for _, part := range strings.Split(rel, "/") {
		if part == ".." || part == "" || part == "." || strings.ContainsAny(part, "\\:") {
			return "", errors.New("invalid path")
		}
		p = filepath.Join(p, part)
		st, e := os.Lstat(p)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return "", e
		}
		if st.Mode()&os.ModeSymlink != 0 || (!st.IsDir() && !st.Mode().IsRegular()) {
			return "", fmt.Errorf("unsafe path %s", p)
		}
	}
	return p, nil
}
func (c card) read(rel string) ([]byte, error) {
	p, e := c.path(rel)
	if e != nil {
		return nil, e
	}
	f, e := os.Open(p)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 8<<20))
	if len(b) >= 8<<20 {
		return nil, fmt.Errorf("oversized file %s", rel)
	}
	return b, e
}
func (c card) write(rel string, b []byte, old string) error {
	p, e := c.path(rel)
	if e != nil {
		return e
	}
	d := filepath.Dir(p)
	if e = os.MkdirAll(d, 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(d, "RF-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	staged, e := os.ReadFile(f.Name())
	if e != nil || !bytes.Equal(staged, b) {
		return errors.New("staged file failed verification")
	}
	prev, e := c.read(rel)
	if e != nil {
		return e
	}
	if bytes.Equal(prev, b) {
		return nil
	}
	if (old == "" && prev != nil) || (old != "" && hash(prev) != old) {
		return fmt.Errorf("refusing to overwrite %s", rel)
	}
	if e = os.Rename(f.Name(), p); e != nil {
		return e
	}
	got, e := c.read(rel)
	if e != nil || !bytes.Equal(got, b) {
		return fmt.Errorf("read-back failed for %s", rel)
	}
	return nil
}
func (c card) run(action string) (string, error) {
	st, e := os.Lstat(string(c))
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 || !filepath.IsAbs(string(c)) {
		return "", errors.New("select a mounted card root")
	}
	cur, e := c.read(boot)
	if e != nil {
		return "", e
	}
	h := hash(cur)
	version := map[string]string{stock: "stock", legacy: "RC12", current: "Retrofabs RC2"}[h]
	if version == "" {
		return "", errors.New("unsupported or missing MEGA/megaos.dat")
	}
	for _, name := range []string{"PENDING.SAV", "VMNEXT6.BIN", "VMCN10X.BIN"} {
		if v, e := c.read("VMENU/" + name); e != nil || v != nil {
			return "", errors.New("pending game data or inaccessible VMENU. Finish the game return first")
		}
	}
	s, e := c.read(backup)
	if e != nil {
		return "", e
	}
	if s == nil {
		s = cur
	}
	if hash(s) != stock {
		return "", errors.New("missing or incompatible stock backup")
	}
	if action == "restore" {
		return "Stock menu verified. Other files retained.", c.write(boot, s, h)
	}
	a := helpers(s)
	missing := 0
	for i, n := range names {
		v, e := c.read(n)
		if e != nil {
			return "", e
		}
		if v == nil {
			missing++
		}
		if hash(a[i]) != hashes[i] || (v != nil && hash(v) != hashes[i]) {
			return "", fmt.Errorf("incompatible helper %s", n)
		}
	}
	if hash(menu) != current {
		return "", errors.New("menu integrity check failed")
	}
	if h == legacy {
		if v, e := c.read(rollback); e != nil || (v != nil && hash(v) != legacy) {
			return "", errors.New("conflicting RC12 backup")
		}
	}
	if action == "check" {
		return fmt.Sprintf("Verified %s. %d of 3 helpers present.", version, 3-missing), nil
	}
	if action != "install" {
		return "", errors.New("unknown action")
	}
	if e = c.write(backup, s, ""); e != nil {
		return "", e
	}
	if h == legacy {
		if e = c.write(rollback, cur, ""); e != nil {
			return "", e
		}
	}
	for i, n := range names {
		if e = c.write(n, a[i], ""); e != nil {
			return "", e
		}
	}
	for i, n := range append([]string{backup}, names...) {
		v, e := c.read(n)
		if e != nil || hash(v) != append([]string{stock}, hashes...)[i] {
			return "", errors.New("backup or helper verification failed")
		}
	}
	if e = c.write(boot, menu, h); e != nil {
		return "", e
	}
	return "Menu and helpers verified.", nil
}
func discover() []string {
	var roots []string
	if runtime.GOOS == "windows" {
		for d := 'D'; d <= 'Z'; d++ {
			roots = append(roots, fmt.Sprintf("%c:\\", d))
		}
	} else {
		for _, g := range []string{"/Volumes/*", "/media/*", "/media/*/*", "/run/media/*", "/run/media/*/*", "/mnt/*"} {
			m, _ := filepath.Glob(g)
			roots = append(roots, m...)
		}
	}
	out := []string{}
	for _, r := range roots {
		if st, e := os.Stat(filepath.Join(r, boot)); e == nil && st.Mode().IsRegular() {
			out = append(out, r)
		}
	}
	return out
}
