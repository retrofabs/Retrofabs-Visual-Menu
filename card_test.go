package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGraphics(t *testing.T) {
	for _, k := range []string{"SBOX", "BOX", "FULL", "SNAP", "TITLE"} {
		b := convert(image.NewRGBA(image.Rect(0, 0, 64, 64)), k)
		tiles := int(b[4]) * int(b[5])
		n := (len(b) - 104 - 2*tiles) / 32
		if string(b[:4]) != "VMA1" || n > 450 {
			t.Fatal(k)
		}
		for i := 0; i < tiles; i++ {
			if int(binary.BigEndian.Uint16(b[104+2*i:])) >= n {
				t.Fatal("map", k)
			}
		}
	}
	if (catalog{"b/outrun": {"OutRun (Japan)", "OutRun (USA, Europe)"}}).match("b", "OutRun (NA)") != "OutRun (USA, Europe)" {
		t.Fatal("region")
	}
}
func TestGuard(t *testing.T) {
	c := card(t.TempDir())
	if c.write(boot, []byte("bad"), "") != nil {
		t.Fatal("write")
	}
	if _, e := c.run("install"); e == nil {
		t.Fatal("unknown firmware accepted")
	}
	if c.write(boot, menu, "") == nil {
		t.Fatal("overwrote unexpected file")
	}
}
func TestInstall(t *testing.T) {
	if os.Getenv("RF_OS") == "" {
		t.Skip("supply your own RF_OS fixture")
	}
	s, e := os.ReadFile(os.Getenv("RF_OS"))
	if e != nil || hash(s) != stock {
		t.Fatal("wrong fixture")
	}
	c := card(t.TempDir())
	write := func(n string, b []byte, h string) {
		if e := c.write(n, b, h); e != nil {
			t.Fatal(e)
		}
	}
	write(boot, s, "")
	for _, p := range []string{"VMENU/PENDING.SAV", "VMENU/VMCLASS.DAT", "VMENU/VMCN10X.BIN", backup} {
		write(p, []byte("conflict"), "")
		if _, e = c.run("install"); e == nil {
			t.Fatal(p)
		}
		if v, _ := c.read(boot); hash(v) != stock {
			t.Fatal("unexpected change")
		}
		os.Remove(filepath.Join(string(c), p))
	}
	write("MEGA/keep.sav", []byte("save"), "")
	for _, action := range []string{"check", "install", "install", "check", "restore"} {
		m, e := c.run(action)
		if e != nil {
			t.Fatal(e)
		}
		t.Log(m)
	}
	if b, _ := c.read(boot); !bytes.Equal(b, s) {
		t.Fatal("restore")
	}
	if path := os.Getenv("RF_LEGACY"); path != "" {
		b, _ := os.ReadFile(path)
		if hash(b) != legacy {
			t.Fatal("bad legacy")
		}
		write(boot, b, stock)
		if _, e = c.run("install"); e != nil {
			t.Fatal(e)
		}
		if b, _ := c.read(rollback); hash(b) != legacy {
			t.Fatal("rollback")
		}
	}
	if b, _ := c.read("MEGA/keep.sav"); string(b) != "save" {
		t.Fatal("changed saves")
	}
	{
		old := client
		client = &http.Client{Transport: fake{}}
		defer func() { client = old }()
		if _, e = c.run("install"); e != nil {
			t.Fatal(e)
		}
		write("Games/Example (NA).md", []byte("fixture"), "")
		for i := 0; i < 2; i++ {
			m, e := c.art(context.Background(), func(string) {})
			t.Log(m)
			if e != nil {
				t.Fatal(e)
			}
		}
		for _, k := range []string{"BOX", "SBOX", "FULL", "TITLE", "SNAP"} {
			a, _ := filepath.Glob(filepath.Join(string(c), "VMENU", k, "*", "*.VMA"))
			if len(a) != 1 {
				t.Fatal(k)
			}
		}
	}
}

type fake struct{}

func (fake) RoundTrip(req *http.Request) (*http.Response, error) {
	var b bytes.Buffer
	if req.URL.Host == "api.github.com" {
		b.WriteString("{\"tree\":[{\"path\":\"Named_Boxarts/Example (USA).png\"},{\"path\":\"Named_Titles/Example (USA).png\"},{\"path\":\"Named_Snaps/Example (USA).png\"}]}")
	} else if req.URL.Host == "raw.githubusercontent.com" && strings.Contains(req.URL.Path, "Example (USA)") {
		png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 32, 32)))
	} else {
		return nil, os.ErrInvalid
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(&b)}, nil
}
