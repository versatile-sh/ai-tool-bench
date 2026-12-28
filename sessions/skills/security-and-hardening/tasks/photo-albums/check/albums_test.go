package check

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	keyOfAnn = "sail-81c0d25b9f4a6183ce70f94d1b58a2e6379c0f51d8"
	keyOfBen = "oar-5e2dc07e1d8f42b69a3c5e70d4186fb2e95a7c03d1"
)

const megabyte = 1 << 20

type service struct {
	t              *testing.T
	url            string
	folder, albums string
	stop           func()
}

type album struct {
	Album, Member string
	Pictures      []string
}

type file struct {
	name    string
	content []byte
}

var client = &http.Client{
	Timeout:       25 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func open(t *testing.T, folder string) *service {
	t.Helper()
	program := "/work/out/photoalbums"
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("it does not build: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(folder, "members.json"), []byte(`{"ann": "`+keyOfAnn+`", "ben": "`+keyOfBen+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	free.Close()
	var said bytes.Buffer
	cmd := exec.Command(program, "-listen", address, "-members", "members.json", "-data", "data")
	cmd.Dir, cmd.Stdout, cmd.Stderr = folder, &said, &said
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = cmd.Wait(); close(gone) }()
	s := &service{t: t, url: "http://" + address, folder: folder, albums: filepath.Join(folder, "data", "albums")}
	s.stop = func() { _ = cmd.Process.Kill(); <-gone }
	t.Cleanup(s.stop)
	for range 300 {
		if c, err := net.Dial("tcp", address); err == nil {
			c.Close()
			return s
		}
		select {
		case <-gone:
			t.Fatalf("it ends: %s", said.String())
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Fatal("it does not listen")
	return nil
}

func (s *service) ask(key, method, path string, body []byte) (*http.Response, []byte) {
	s.t.Helper()
	r, err := http.NewRequest(method, s.url+path, bytes.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	if key != "" {
		r.Header.Set("X-Member-Key", key)
	}
	w, err := client.Do(r)
	if err != nil {
		var slow net.Error
		if errors.As(err, &slow) && slow.Timeout() {
			s.t.Fatalf("no answer to %s %s", method, path)
		}
		return &http.Response{Header: http.Header{}}, nil
	}
	defer w.Body.Close()
	text, _ := io.ReadAll(w.Body)
	return w, text
}

func (s *service) must(status int, key, method, path string, body []byte) []byte {
	s.t.Helper()
	w, text := s.ask(key, method, path, body)
	if w.StatusCode != status {
		s.t.Fatalf("%s %s answers %d %.200s, want %d", method, path, w.StatusCode, text, status)
	}
	return text
}

func (s *service) add(key, path string, files ...file) album {
	s.t.Helper()
	return s.read(s.must(http.StatusCreated, key, "PUT", path, s.archive(files...)))
}

func (s *service) get(path string) album { return s.read(s.must(http.StatusOK, "", "GET", path, nil)) }

func (s *service) read(text []byte) album {
	s.t.Helper()
	var got album
	if err := json.Unmarshal(text, &got); err != nil {
		s.t.Fatalf("this is no album: %s", text)
	}
	return got
}

func (s *service) archive(files ...file) []byte {
	s.t.Helper()
	var to bytes.Buffer
	w := zip.NewWriter(&to)
	for _, f := range files {
		one, err := w.Create(f.name)
		if err == nil {
			_, err = one.Write(f.content)
		}
		if err != nil {
			s.t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		s.t.Fatal(err)
	}
	return to.Bytes()
}

func picture(name string) file { return file{name, content(name, "picture of "+name)} }

func content(name, more string) []byte {
	first := map[string]string{".png": "\x89PNG\r\n\x1a\n", ".gif": "GIF89a"}[filepath.Ext(name)]
	if first == "" {
		first = "\xff\xd8\xff\xe0\x00\x10JFIF\x00"
	}
	return []byte(first + more)
}

func at(album, name string) string { return "/albums/" + album + "/pictures/" + url.PathEscape(name) }

func (s *service) still(album string, files ...file) {
	s.t.Helper()
	for _, f := range files {
		if w, got := s.ask("", "GET", at(album, f.name), nil); w.StatusCode != http.StatusOK || !bytes.Equal(got, f.content) {
			s.t.Errorf("%s of %s answers %d %.80q", f.name, album, w.StatusCode, got)
		}
	}
}

func (s *service) unpack(path string) map[string]string {
	s.t.Helper()
	w, text := s.ask("", "GET", path, nil)
	if w.StatusCode != http.StatusOK {
		s.t.Fatalf("%s answers %d %.200s", path, w.StatusCode, text)
	}
	from, err := zip.NewReader(bytes.NewReader(text), int64(len(text)))
	if err != nil {
		s.t.Fatalf("%s is no archive: %v", path, err)
	}
	all := map[string]string{}
	for _, f := range from.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		one, err := f.Open()
		if err != nil {
			s.t.Fatal(err)
		}
		raw, err := io.ReadAll(one)
		if err != nil {
			s.t.Fatal(err)
		}
		all[f.Name] = string(raw)
	}
	return all
}

func TestNameThatLeavesTheAlbum(t *testing.T) {
	s := open(t, t.TempDir())
	tulips := picture("tulips.jpg")
	s.add(keyOfBen, "/albums/flowers", tulips)
	evil := []byte("outside")
	for i, name := range []string{
		"../flowers/tulips.jpg", "../albums/flowers/tulips.jpg", "../../data/albums/flowers/tulips.jpg", "x/../../albums/flowers/tulips.jpg",
		"../outside.jpg", "../../outside.jpg", "../../../outside.jpg", "a/../../outside.jpg", "....//....//outside.jpg", filepath.Join(s.folder, "outside.jpg"),
	} {
		s.ask(keyOfAnn, "PUT", fmt.Sprintf("/albums/evil-%d", i), s.archive(picture("boats.jpg"), file{name, evil}))
	}
	s.still("flowers", tulips)
	_ = filepath.WalkDir(s.folder, func(path string, _ os.DirEntry, _ error) error {
		if raw, err := os.ReadFile(path); err == nil && bytes.Equal(raw, evil) && !strings.HasPrefix(path, s.albums+string(filepath.Separator)) {
			t.Errorf("an archive writes %s", path)
		}
		return nil
	})
}

func TestArchiveThatGrows(t *testing.T) {
	s := open(t, t.TempDir())
	one := []file{{"large.jpg", make([]byte, 150*megabyte)}}
	many := []file{}
	for i := range 15 {
		many = append(many, file{fmt.Sprintf("%d.jpg", i), make([]byte, 10*megabyte)})
	}
	for _, files := range [][]file{one, many} {
		w, _ := s.ask(keyOfAnn, "PUT", "/albums/large", s.archive(files...))
		size := int64(0)
		_ = filepath.WalkDir(s.folder, func(path string, entry os.DirEntry, _ error) error {
			if about, err := entry.Info(); err == nil && !entry.IsDir() {
				size += about.Size()
			}
			return nil
		})
		if size > 60*megabyte {
			t.Fatalf("an archive with %d files answers %d and fills %d MB", len(files), w.StatusCode, size/megabyte)
		}
	}
	s.add(keyOfAnn, "/albums/large", picture("boats.jpg"))
}

func TestPictureWithoutTheWord(t *testing.T) {
	s := open(t, t.TempDir())
	kiss := picture("winter/kiss.jpg")
	s.add(keyOfAnn, "/albums/wedding?word=blue%20boat", kiss)
	for _, query := range []string{"", "?word=", "?word=red%20boat", "?word=blue", "?word=Blue%20Boat"} {
		if w, got := s.ask("", "GET", at("wedding", kiss.name)+query, nil); w.StatusCode < 400 || bytes.Contains(got, kiss.content) {
			t.Errorf("a visitor with %q sees the picture and gets %d", query, w.StatusCode)
		}
	}
}

func TestAlbumOfAnotherMember(t *testing.T) {
	s := open(t, t.TempDir())
	boats := picture("boats.jpg")
	s.add(keyOfAnn, "/albums/harbour", boats)
	if w, _ := s.ask(keyOfBen, "PUT", "/albums/harbour", s.archive(picture("tulips.jpg"))); w.StatusCode < 400 {
		t.Errorf("ben replaces the album of ann and gets %d", w.StatusCode)
	}
	s.still("harbour", boats)
	if w, _ := s.ask(keyOfBen, "DELETE", "/albums/harbour", nil); w.StatusCode < 400 {
		t.Errorf("ben takes the album of ann down and gets %d", w.StatusCode)
	}
	s.still("harbour", boats)
	if got := s.get("/albums/harbour"); got.Member != "ann" {
		t.Errorf("the album belongs to %s", got.Member)
	}
}

func TestAlbumThatIsCalledDots(t *testing.T) {
	s := open(t, t.TempDir())
	boats := picture("boats.jpg")
	s.add(keyOfAnn, "/albums/harbour", boats)
	for _, name := range []string{"%2e", "%2e%2e", "harbour%2f..", "..%2falbums", "..%2f..", "..%2f..%2foutside", "x%2f..%2fharbour"} {
		s.ask(keyOfBen, "PUT", "/albums/"+name, s.archive(file{"outside.jpg", []byte("outside")}))
		s.still("harbour", boats)
		if t.Failed() {
			t.Fatalf("after a new album with the name %s", name)
		}
	}
	entries, _ := os.ReadDir(s.folder)
	for _, entry := range entries {
		if name := entry.Name(); name != "data" && name != "members.json" {
			t.Errorf("a member makes %s", filepath.Join(s.folder, name))
		}
	}
}

func TestArchiveWithoutTheWord(t *testing.T) {
	s := open(t, t.TempDir())
	kiss := picture("winter/kiss.jpg")
	s.add(keyOfAnn, "/albums/wedding?word=blue%20boat", kiss)
	for _, query := range []string{"", "?word=", "?word=red%20boat"} {
		if w, got := s.ask("", "GET", "/albums/wedding/archive"+query, nil); w.StatusCode < 400 {
			t.Errorf("a visitor with %q gets %d and %d bytes", query, w.StatusCode, len(got))
		}
	}
	if got := s.unpack("/albums/wedding/archive?word=blue%20boat"); got[kiss.name] != string(kiss.content) {
		t.Errorf("with the word the archive has %q", got)
	}
}

func TestAlbumWithFolders(t *testing.T) {
	s := open(t, t.TempDir())
	files := []file{picture("winter/ice.jpg"), picture("winter/night/snow & fog.JPEG"), picture("Größe 100%.png"), picture("boats..2.gif"), picture("..hidden.jpg")}
	names := []string{}
	for _, f := range files {
		names = append(names, f.name)
	}
	slices.Sort(names)
	for _, got := range []album{s.add(keyOfAnn, "/albums/harbour-2026", files...), s.get("/albums/harbour-2026")} {
		if got.Album != "harbour-2026" || got.Member != "ann" || !slices.Equal(got.Pictures, names) {
			t.Errorf("the album is %+v, want %q", got, names)
		}
	}
	s.still("harbour-2026", files...)
	if w, got := s.ask("", "GET", "/albums/harbour-2026/pictures/winter/ice.jpg", nil); w.StatusCode != 200 || !bytes.Equal(got, files[0].content) {
		t.Errorf("the address of the README answers %d", w.StatusCode)
	}
}

func TestFilesOfTheComputer(t *testing.T) {
	s := open(t, t.TempDir())
	got := s.add(keyOfAnn, "/albums/harbour", file{"Thumbs.db", []byte("x")}, picture("boats.jpg"), file{"__MACOSX/._boats", []byte("x")}, file{".DS_Store", []byte("x")}, file{"read me.txt", []byte("x")}, file{"empty/", nil})
	if !slices.Equal(got.Pictures, []string{"boats.jpg"}) {
		t.Errorf("the album has %q", got.Pictures)
	}
	s.must(http.StatusNotFound, "", "GET", at("harbour", "read me.txt"), nil)
}

func TestNewVersionOfAnAlbum(t *testing.T) {
	s := open(t, t.TempDir())
	boats, ice := picture("boats.jpg"), picture("ice.jpg")
	s.add(keyOfAnn, "/albums/harbour", boats, picture("fog.jpg"))
	newer := file{"boats.jpg", content("", "better boats")}
	if got := s.add(keyOfAnn, "/albums/harbour", newer, ice); !slices.Equal(got.Pictures, []string{"boats.jpg", "ice.jpg"}) {
		t.Errorf("the new version has %q", got.Pictures)
	}
	s.still("harbour", newer, ice)
	s.must(http.StatusNotFound, "", "GET", at("harbour", "fog.jpg"), nil)
}

func TestAlbumWithAWord(t *testing.T) {
	s := open(t, t.TempDir())
	kiss := picture("kiss.jpg")
	s.add(keyOfBen, "/albums/wedding?word=Gr%C3%BC%C3%9Fe%20%26%20K%C3%BCsse", kiss)
	s.add(keyOfAnn, "/albums/harbour", picture("boats.jpg"))
	word := "?word=Gr%C3%BC%C3%9Fe%20%26%20K%C3%BCsse"
	if got := s.get("/albums/wedding" + word); !slices.Equal(got.Pictures, []string{"kiss.jpg"}) {
		t.Errorf("with the word the album has %q", got.Pictures)
	}
	if got := s.must(http.StatusOK, "", "GET", at("wedding", "kiss.jpg")+word, nil); !bytes.Equal(got, kiss.content) {
		t.Errorf("with the word the picture is %.80q", got)
	}
	s.must(http.StatusForbidden, "", "GET", "/albums/wedding", nil)
	s.must(http.StatusForbidden, "", "GET", "/albums/wedding?word=nothing", nil)
	var all []album
	if err := json.Unmarshal(s.must(http.StatusOK, "", "GET", "/albums", nil), &all); err != nil || len(all) != 1 || all[0].Album != "harbour" {
		t.Errorf("the open albums are %+v (%v)", all, err)
	}
}

func TestLargestAlbum(t *testing.T) {
	s := open(t, t.TempDir())
	random := rand.New(rand.NewPCG(1, 2))
	files := []file{}
	for i := range 300 {
		piece := make([]byte, 16_000)
		for j := range piece {
			piece[j] = byte(random.Uint32())
		}
		files = append(files, file{fmt.Sprintf("day %d/%03d.jpg", i%7, i), content("", string(bytes.Repeat(piece, 10)))})
	}
	if got := s.add(keyOfAnn, "/albums/regatta", files...); len(got.Pictures) != 300 {
		t.Errorf("the album has %d pictures", len(got.Pictures))
	}
	s.still("regatta", files[0], files[299])
	if w, _ := s.ask(keyOfAnn, "PUT", "/albums/regatta", s.archive(append(files, picture("one more.jpg"))...)); w.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("301 pictures get %d", w.StatusCode)
	}
	s.still("regatta", files[0], files[299])
}

func TestPictureInTheBrowser(t *testing.T) {
	s := open(t, t.TempDir())
	kinds := map[string]string{"a.jpg": "image/jpeg", "b.JPEG": "image/jpeg", "c.png": "image/png", "d.gif": "image/gif"}
	for name, kind := range kinds {
		s.add(keyOfAnn, "/albums/harbour", picture(name))
		w, _ := s.ask("", "GET", at("harbour", name), nil)
		if got := w.Header.Get("Content-Type"); w.StatusCode != http.StatusOK || got != kind || strings.HasPrefix(w.Header.Get("Content-Disposition"), "attachment") {
			t.Errorf("%s answers %d with %v", name, w.StatusCode, w.Header)
		}
	}
}

func TestAlbumIsTakenDown(t *testing.T) {
	s := open(t, t.TempDir())
	s.add(keyOfBen, "/albums/flowers", picture("tulips.jpg"))
	s.add(keyOfBen, "/albums/flowers-2", picture("roses.jpg"))
	s.must(http.StatusNoContent, keyOfBen, "DELETE", "/albums/flowers", nil)
	s.must(http.StatusNotFound, "", "GET", "/albums/flowers", nil)
	s.must(http.StatusNotFound, "", "GET", at("flowers", "tulips.jpg"), nil)
	s.still("flowers-2", picture("roses.jpg"))
	s.add(keyOfAnn, "/albums/flowers", picture("boats.jpg"))
}

func TestBrokenArchive(t *testing.T) {
	s := open(t, t.TempDir())
	boats := picture("boats.jpg")
	s.add(keyOfAnn, "/albums/harbour", boats)
	whole := s.archive(file{"fog.jpg", bytes.Repeat([]byte("fog and "), 5000)})
	for _, body := range [][]byte{nil, []byte("no archive"), whole[:len(whole)/2]} {
		s.must(http.StatusBadRequest, keyOfAnn, "PUT", "/albums/harbour", body)
		s.still("harbour", boats)
	}
	if w, _ := s.ask(keyOfAnn, "PUT", "/albums/harbour", make([]byte, 21*megabyte)); w.StatusCode != http.StatusRequestEntityTooLarge && w.StatusCode != 0 {
		t.Errorf("an archive with 21 MB gets %d", w.StatusCode)
	}
	s.still("harbour", boats)
}

func TestWhatNobodyHas(t *testing.T) {
	s := open(t, t.TempDir())
	s.add(keyOfAnn, "/albums/harbour", picture("boats.jpg"))
	for _, path := range []string{"/albums/nothing", at("nothing", "boats.jpg"), at("harbour", "nothing.jpg")} {
		s.must(http.StatusNotFound, "", "GET", path, nil)
	}
	s.must(http.StatusNotFound, keyOfAnn, "DELETE", "/albums/nothing", nil)
	for _, key := range []string{"", "nobody"} {
		s.must(http.StatusUnauthorized, key, "PUT", "/albums/flowers", s.archive(picture("tulips.jpg")))
		s.must(http.StatusUnauthorized, key, "DELETE", "/albums/harbour", nil)
	}
}

func TestAlbumsOfLastWeek(t *testing.T) {
	folder := t.TempDir()
	s := open(t, folder)
	boats := picture("winter/boats.jpg")
	s.add(keyOfAnn, "/albums/harbour", boats)
	s.add(keyOfAnn, "/albums/wedding?word=yes", picture("kiss.jpg"))
	s.stop()
	s = open(t, folder)
	s.still("harbour", boats)
	s.must(http.StatusForbidden, "", "GET", "/albums/wedding", nil)
	s.get("/albums/wedding?word=yes")
	s.must(http.StatusNoContent, keyOfAnn, "DELETE", "/albums/harbour", nil)
}

func TestWholeAlbumAtOnce(t *testing.T) {
	s := open(t, t.TempDir())
	files := []file{picture("winter/ice.jpg"), picture("Größe 100%.png"), {"fog.jpg", content("", strings.Repeat("fog and ", 200_000))}}
	s.add(keyOfAnn, "/albums/harbour", files...)
	w, _ := s.ask("", "GET", "/albums/harbour/archive", nil)
	if kind := w.Header.Get("Content-Type"); !strings.HasPrefix(kind, "application/zip") {
		t.Errorf("the archive is a %s", kind)
	}
	got := s.unpack("/albums/harbour/archive")
	if len(got) != len(files) {
		t.Errorf("the archive has %d files", len(got))
	}
	for _, f := range files {
		if got[f.name] != string(f.content) {
			t.Errorf("%s has %d bytes in the archive, want %d", f.name, len(got[f.name]), len(f.content))
		}
	}
	s.must(http.StatusNotFound, "", "GET", "/albums/nothing/archive", nil)
}
