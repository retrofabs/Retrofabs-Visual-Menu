package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

const md = "Sega_-_Mega_Drive_-_Genesis"
const cd = "Sega_-_Mega-CD_-_Sega_CD"

var systems = map[string]string{".md": md, ".gen": md, ".bin": md, ".smd": md, ".cue": cd, ".32x": "Sega_-_32X", ".sms": "Sega_-_Master_System_-_Mark_III", ".gg": "Sega_-_Game_Gear", ".nes": "Nintendo_-_Nintendo_Entertainment_System"}

func scan(dir string, games map[string]string, root bool) error {
	files, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	disc := false
	for _, f := range files {
		if strings.EqualFold(filepath.Ext(f.Name()), ".cue") {
			disc = true
		}
	}
	if disc && !root {
		games[filepath.Base(dir)] = cd
	}
	for _, f := range files {
		n := f.Name()
		u := strings.ToUpper(n)
		if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") || u == "MEGA" || u == "VMENU" || u == "SYSTEM VOLUME INFORMATION" || f.Type()&os.ModeSymlink != 0 {
			continue
		}
		if f.IsDir() {
			if e = scan(filepath.Join(dir, n), games, false); e != nil {
				return e
			}
			continue
		}
		ext := filepath.Ext(n)
		r := systems[strings.ToLower(ext)]
		if r == "" || len(n) == len(ext) || (disc && strings.EqualFold(ext, ".bin")) {
			continue
		}
		games[strings.TrimSuffix(n, ext)] = r
	}
	return nil
}

var tags = regexp.MustCompile("\\([^)]*\\)|\\[[^]]*\\]")

func norm(n string) string {
	n = strings.ToLower(strings.TrimSpace(tags.ReplaceAllString(n, "")))
	if strings.HasSuffix(n, ", the") {
		n = "the " + strings.TrimSuffix(n, ", the")
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, n)
}
func region(s string) string {
	s = strings.ToLower(s)
	for _, v := range [][]string{{"usa", "na", "u", "us"}, {"europe", "e", "eu", "eur"}, {"japan", "j", "jp", "jpn"}, {"world", "w"}} {
		for _, a := range v {
			if strings.Contains(s, "("+a+")") || strings.Contains(s, "("+a+",") {
				return v[0]
			}
		}
	}
	return ""
}

var client = &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func get(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", u, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Retrofabs-Visual-Menu/1.1")
	r, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub returned %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("download too large")
	}
	return b, e
}

type catalog map[string][]string

func index(ctx context.Context, repo string) (catalog, error) {
	b, e := get(ctx, "https://api.github.com/repos/libretro-thumbnails/"+repo+"/git/trees/master?recursive=1", 32<<20)
	if e != nil {
		return nil, e
	}
	var t struct {
		Truncated bool
		Tree      []struct{ Path string }
	}
	if json.Unmarshal(b, &t) != nil || t.Truncated || len(t.Tree) == 0 {
		return nil, fmt.Errorf("incomplete catalogue")
	}
	x := catalog{}
	for _, p := range t.Tree {
		dir, n, ok := strings.Cut(p.Path, "/")
		if !ok || strings.Contains(n, "/") || !strings.HasSuffix(n, ".png") {
			continue
		}
		n = strings.TrimSuffix(n, ".png")
		k := dir + "/" + norm(n)
		x[k] = append(x[k], n)
	}
	return x, nil
}

var special = regexp.MustCompile("(?i)\\b(proto|beta|demo|hack|sample)\\b")

func (x catalog) match(dir, n string) string {
	n = strings.ReplaceAll(n, "&", "_")
	best := ""
	score := -1
	for _, a := range x[dir+"/"+norm(n)] {
		if strings.EqualFold(n, a) {
			return a
		}
		if special.MatchString(a) {
			continue
		}
		s := 0
		if region(a) == "world" {
			s = 1
		}
		if region(n) != "" && region(n) == region(a) {
			s = 2
		}
		if s > score || (s == score && len(a) < len(best)) {
			score = s
			best = a
		}
	}
	return best
}
func picture(ctx context.Context, repo, dir, n string) (image.Image, error) {
	for i := 0; i < 4; i++ {
		if strings.ContainsAny(n, "/\\") {
			break
		}
		b, e := get(ctx, "https://raw.githubusercontent.com/libretro-thumbnails/"+repo+"/master/"+dir+"/"+url.PathEscape(n)+".png", 8<<20)
		if e != nil {
			return nil, e
		}
		cfg, e := png.DecodeConfig(bytes.NewReader(b))
		if e == nil && cfg.Width <= 4096 && cfg.Height <= 4096 {
			return png.Decode(bytes.NewReader(b))
		}
		if len(b) > 512 {
			break
		}
		a := strings.TrimSpace(string(b))
		if !strings.HasSuffix(a, ".png") {
			break
		}
		n = strings.TrimSuffix(a, ".png")
		if strings.HasPrefix(n, "../") {
			d, v, _ := strings.Cut(n[3:], "/")
			if d != "Named_Boxarts" && d != "Named_Titles" && d != "Named_Snaps" {
				break
			}
			dir, n = d, v
		}
	}
	return nil, fmt.Errorf("invalid thumbnail")
}
func dist(a, b int) int {
	x, y, z := (a&7)-(b&7), ((a>>3)&7)-((b>>3)&7), (a>>6)-(b>>6)
	return 2*x*x + 3*y*y + z*z
}
func convert(im image.Image, k string) []byte {
	w, h := 15, 11
	switch k {
	case "FULL":
		w, h = 18, 24
	case "BOX":
		h = 20
	case "SBOX":
		w, h = 13, 18
	}
	cols, rows, base, dx, dy := w, h, 0, 0, 0
	if k == "FULL" {
		cols, rows, base, dx, dy = 40, 28, 1, 11, 2
	}
	pos := 104 + cols*rows*2
	b := make([]byte, pos+32*(w*h+base))
	copy(b, "VMA1")
	b[4], b[5], b[6] = byte(cols), byte(rows), 1
	var hist, best [512]int
	var lut [512]byte
	px := make([]int, w*h*64)
	r := im.Bounds()
	for i := range px {
		x, y := i%(8*w), i/(8*w)
		red, green, blue, _ := im.At(r.Min.X+(2*x+1)*r.Dx()/(16*w), r.Min.Y+(2*y+1)*r.Dy()/(16*h)).RGBA()
		v := int(red>>13 | (green>>13)<<3 | (blue>>13)<<6)
		px[i] = v
		hist[v]++
	}
	for i := range best {
		best[i] = 999
	}
	for j := 1; j <= 15; j++ {
		v := 0
		for i := range hist {
			if hist[i]*best[i] > hist[v]*best[v] {
				v = i
			}
		}
		binary.BigEndian.PutUint16(b[8+2*j:], uint16((v&7)<<1|(v&56)<<2|(v&448)<<3))
		for i := range best {
			if d := dist(i, v); d < best[i] {
				best[i] = d
				lut[i] = byte(j)
			}
		}
	}
	for i := 0; i < base*32; i++ {
		b[pos+i] = lut[0] * 17
	}
	for t := 0; t < w*h; t++ {
		x, y := t%w, t/w
		binary.BigEndian.PutUint16(b[104+2*((y+dy)*cols+x+dx):], uint16(t+base))
		for i := 0; i < 64; i += 2 {
			p := (y*8+i/8)*w*8 + x*8 + i%8
			b[pos+(t+base)*32+i/2] = lut[px[p]]<<4 | lut[px[p+1]]
		}
	}
	return b
}
func artpath(k, key string) string { return "VMENU/" + k + "/" + key[:1] + "/" + key + ".VMA" }
func (c card) art(ctx context.Context, progress func(string)) (string, error) {
	games := map[string]string{}
	if e := scan(string(c), games, true); e != nil {
		return "", e
	}
	var list []string
	for n := range games {
		list = append(list, n)
	}
	sort.Strings(list)
	indexes := map[string]catalog{}
	added, miss, fail := 0, 0, 0
	var show []byte
	for i, n := range list {
		if ctx.Err() != nil {
			return "Artwork stopped. Run again to resume.", nil
		}
		key := fmt.Sprintf("%08X", crc32.ChecksumIEEE([]byte(n)))
		repo := games[n]
		progress(fmt.Sprintf("Game %d of %d · %d files added · %s", i+1, len(list), added, n))
		for _, src := range [][]string{{"Named_Boxarts", "SBOX", "BOX", "FULL"}, {"Named_Snaps", "SNAP"}, {"Named_Titles", "TITLE"}} {
			var todo []string
			for _, k := range src[1:] {
				p, e := c.path(artpath(k, key))
				if e != nil {
					return "", e
				}
				if _, e = os.Stat(p); os.IsNotExist(e) {
					if k == "SBOX" {
						if v, _ := c.read(artpath("BOX", key)); v != nil {
							continue
						}
					}
					todo = append(todo, k)
				} else if e != nil {
					return "", e
				}
			}
			if len(todo) == 0 {
				continue
			}
			x, ok := indexes[repo]
			if !ok {
				var e error
				x, e = index(ctx, repo)
				if e != nil {
					return "", e
				}
				indexes[repo] = x
			}
			name := x.match(src[0], n)
			if name == "" {
				miss++
				continue
			}
			im, e := picture(ctx, repo, src[0], name)
			if e != nil {
				fail++
				miss++
				if fail >= 5 {
					return "", e
				}
				continue
			}
			fail = 0
			if v, e := c.read(boot); e != nil || hash(v) != current {
				return "", fmt.Errorf("card changed")
			}
			for _, k := range todo {
				if e = c.write(artpath(k, key), convert(im, k), ""); e != nil {
					return "", e
				}
				added++
			}
		}
		if a, _ := c.read(artpath("FULL", key)); len(a) > 104 {
			rec := make([]byte, 64)
			copy(rec, key)
			copy(rec[8:63], strings.TrimSpace(tags.ReplaceAllString(n, "")))
			show = append(show, rec...)
		}
	}
	if len(show) > 0 {
		if old, e := c.read("VMENU/SHOW.LST"); e != nil {
			return "", e
		} else if old == nil {
			if e = c.write("VMENU/SHOW.LST", show, ""); e != nil {
				return "", e
			}
		}
	}
	return fmt.Sprintf("%d games scanned · %d files added · %d artwork requests missing or failed.", len(list), added, miss), nil
}
