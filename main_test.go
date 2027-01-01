package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pack(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	box := zip.NewWriter(&out)
	for name, text := range files {
		w, err := box.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(text))
	}
	box.Close()
	return out.Bytes()
}

func version(v string) map[string]string {
	return map[string]string{addon + "/" + addon + ".toc": "## Title: x\r\n## Version: " + v + "\r\n", addon + "/media/a.tga": v}
}

// serve offers one zip per version, like GitHub does.
func serve(t *testing.T, digest string, zips map[string][]byte) {
	t.Helper()
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/list" {
			w.Write(zips[strings.TrimPrefix(r.URL.Path, "/")])
			return
		}
		var all []string
		for v, data := range zips {
			sum := digest
			if sum == "" {
				sum = fmt.Sprintf("%x", sha256.Sum256(data))
			}
			all = append(all, fmt.Sprintf(`{"tag_name":"v%s","prerelease":true,"assets":[{"name":"%s-%s.zip","browser_download_url":"%s/%s","digest":"sha256:%s"}]}`, v, addon, v, server.URL, v, sum))
		}
		fmt.Fprintf(w, "[%s]", strings.Join(all, ","))
	}))
	before := releasesURL
	releasesURL = server.URL + "/list"
	t.Cleanup(func() { releasesURL = before; server.Close() })
}

func game(t *testing.T) (root, folder string) {
	t.Helper()
	t.Setenv("UPDATER_SETTINGS", t.TempDir())
	root = filepath.Join(t.TempDir(), "World of Warcraft")
	folder = filepath.Join(root, "_retail_", "Interface", "AddOns", addon)
	if err := os.MkdirAll(filepath.Dir(folder), 0o755); err != nil {
		t.Fatal(err)
	}
	return
}

func typed(text string) *bufio.Reader { return bufio.NewReader(strings.NewReader(text)) }

func TestInstallThenUpdate(t *testing.T) {
	root, folder := game(t)
	serve(t, "", map[string][]byte{"0.9.0": pack(t, version("0.9.0")), "0.10.0": pack(t, version("0.10.0"))})
	if err := run(typed("nothing\n\"" + root + "\"\n")); err != nil {
		t.Fatal(err)
	}
	if v := installedVersion(folder); v != "0.10.0" {
		t.Fatal("installed", v)
	}
	os.WriteFile(filepath.Join(folder, "stale.lua"), nil, 0o644)
	other := filepath.Join(filepath.Dir(folder), "OtherAddon")
	os.Mkdir(other, 0o755)
	serve(t, "", map[string][]byte{"0.10.1": pack(t, version("0.10.1"))})
	if err := run(typed("")); err != nil { // the folder is remembered
		t.Fatal(err)
	}
	if v := installedVersion(folder); v != "0.10.1" {
		t.Fatal("updated", v)
	}
	if _, err := os.Stat(filepath.Join(folder, "stale.lua")); err == nil {
		t.Fatal("old files stayed")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("touched another addon")
	}
	if left, _ := os.ReadDir(filepath.Join(root, "_retail_", "Interface")); len(left) != 1 {
		t.Fatal("left temporary folders", left)
	}
}

func TestNeverGoesBack(t *testing.T) {
	root, folder := game(t)
	if err := install(filepath.Dir(folder), pack(t, version("1.0.0"))); err != nil {
		t.Fatal(err)
	}
	serve(t, "", map[string][]byte{"0.30.0": pack(t, version("0.30.0"))})
	if err := run(typed(root + "\n")); err != nil {
		t.Fatal(err)
	}
	if v := installedVersion(folder); v != "1.0.0" {
		t.Fatal("went back to", v)
	}
}

func TestBadDownloadsChangeNothing(t *testing.T) {
	good := version("2.0.0")
	outside := version("2.0.0")
	outside[addon+"/../../evil.lua"] = "x"
	another := version("2.0.0")
	another["OtherAddon/a.lua"] = "x"
	for name, one := range map[string]struct {
		digest string
		data   []byte
	}{
		"digest":  {strings.Repeat("0", 64), pack(t, good)},
		"outside": {"", pack(t, outside)},
		"another": {"", pack(t, another)},
		"no toc":  {"", pack(t, map[string]string{addon + "/a.lua": "x"})},
		"not zip": {"", []byte("hello")},
	} {
		root, folder := game(t)
		if err := install(filepath.Dir(folder), pack(t, version("1.0.0"))); err != nil {
			t.Fatal(err)
		}
		serve(t, one.digest, map[string][]byte{"2.0.0": one.data})
		if err := run(typed(root + "\n")); !errors.Is(err, errDamaged) {
			t.Error(name, "gave", err)
		}
		if v := installedVersion(folder); v != "1.0.0" {
			t.Error(name, "left", v)
		}
		if left, _ := os.ReadDir(filepath.Join(root, "_retail_", "Interface")); len(left) != 1 {
			t.Error(name, "left temporary folders")
		}
	}
}

func TestLinkedFolderIsLeftAlone(t *testing.T) {
	_, folder := game(t)
	if err := os.Symlink(t.TempDir(), folder); err != nil {
		t.Skip(err)
	}
	if err := install(filepath.Dir(folder), pack(t, version("1.0.0"))); !errors.Is(err, errLinked) {
		t.Fatal(err)
	}
}

func TestRetail(t *testing.T) {
	root, folder := game(t)
	want := filepath.Join(root, "_retail_")
	for _, place := range []string{root, want, folder, ` "` + root + "\"\r\n"} {
		if got := retail(place); got != want {
			t.Errorf("%q gave %q", place, got)
		}
	}
	for _, place := range []string{"", "x", filepath.Dir(root)} {
		if got := retail(place); got != "" {
			t.Errorf("%q gave %q", place, got)
		}
	}
}

// Every view fits in the window, in both languages. With UPDATER_PICTURES=folder it also saves them.
func TestViews(t *testing.T) {
	defer func(before bool) { spanish = before }(spanish)
	p := newPainter(1.5)
	for _, spanish = range []bool{false, true} {
		for name, v := range map[string]view{
			"search": searchingView(), "download": downloadingView("0.29.1", "0.30.0", .6), "updated": doneView(result{"0.29.1", "0.30.0", true}),
			"installed": doneView(result{"", "0.30.0", true}), "latest": doneView(result{"0.30.0", "0.30.0", false}), "folder": folderView(false), "wrong": folderView(true),
			"network": errorView(errNetwork), "release": errorView(errRelease), "linked": errorView(errLinked), "inuse": errorView(errInUse), "damaged": errorView(errDamaged),
		} {
			const wide = windowW - 186 - 28
			height := len(p.wrap(p.bold(28), v.head, wide))*32 + len(p.wrap(p.regular(18), v.detail, wide))*24
			if v.version != "" {
				height += 30
			}
			if 112+height-24 > windowH-62-10 {
				t.Errorf("%s: the text reaches the buttons", name)
			}
			for _, b := range v.buttons {
				if p.width(p.bold(18), b.label) > 140 {
					t.Errorf("%s: %q does not fit", name, b.label)
				}
			}
			img := p.paint(v, -1, .4)
			if folder := os.Getenv("UPDATER_PICTURES"); folder != "" {
				var out bytes.Buffer
				png.Encode(&out, img)
				os.WriteFile(filepath.Join(folder, fmt.Sprintf("%s-%v.png", name, spanish)), out.Bytes(), 0o644)
			}
		}
	}
}

func TestNewer(t *testing.T) {
	for _, one := range []struct {
		a, b string
		want bool
	}{{"0.30.0", "0.29.1", true}, {"0.29.1", "0.29.1", false}, {"0.9.9", "0.10.0", false}, {"1.0", "1.0.0", false}, {"1.0.0", "strange", true}} {
		if newer(one.a, one.b) != one.want {
			t.Error(one)
		}
	}
}
