package main

import (
	"archive/zip"
	"bufio"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

//go:embed lock.json
var lockData []byte

type Item struct {
	Name, Filename, URL, Page string
	Size                      int64
	Hashes                    map[string]string
}
type Lock struct {
	Name, Version, Minecraft, Forge string
	Java                            int
	BaseClient                      Item `json:"base_client"`
	Additions                       []Item
}
type File struct {
	Path      string
	FileSize  int64
	Hashes    map[string]string
	Env       map[string]string
	Downloads []string
}
type Index struct {
	Game          string
	FormatVersion int
	Dependencies  map[string]string
	Files         []File
}
type Work struct {
	Rel      string
	Item     Item
	Local    string
	Override *zip.File
}

var client = &http.Client{Timeout: 8 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) > 8 || !trusted(r.URL) {
		return errors.New("unapproved download redirect")
	}
	return nil
}}

func trusted(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "cdn.modrinth.com", "www.curseforge.com", "curseforge.com", "mediafilez.forgecdn.net", "media.forgecdn.net", "edge.forgecdn.net", "download.curseforge.com":
		return true
	}
	return false
}
func safe(rel string) error {
	if rel == "" || path.IsAbs(rel) || strings.ContainsAny(rel, "\\:\x00") || path.Clean(rel) != rel {
		return fmt.Errorf("unsafe relative path: %q", rel)
	}
	for _, p := range strings.Split(rel, "/") {
		if p == "" || p == "." || p == ".." || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || strings.ContainsAny(p, "<>\"|?*") {
			return fmt.Errorf("unsafe path component: %q", p)
		}
		for _, c := range p {
			if c < 32 {
				return fmt.Errorf("control character in path")
			}
		}
		base := strings.ToUpper(strings.Split(p, ".")[0])
		switch base {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "COM¹", "COM²", "COM³", "LPT¹", "LPT²", "LPT³":
			return fmt.Errorf("reserved Windows path: %s", p)
		}
	}
	return nil
}
func verify(f string, i Item) error {
	info, e := os.Lstat(f)
	if e != nil {
		return e
	}
	if !info.Mode().IsRegular() || info.Size() != i.Size {
		return fmt.Errorf("wrong file type or size: %s", f)
	}
	if len(i.Hashes["sha1"]) != 40 || len(i.Hashes["sha512"]) != 128 || i.Size <= 0 {
		return errors.New("missing required digests or size")
	}
	rd, e := os.Open(f)
	if e != nil {
		return e
	}
	defer rd.Close()
	a, b, c := sha1.New(), sha256.New(), sha512.New()
	n, e := io.Copy(io.MultiWriter(a, b, c), rd)
	if e != nil {
		return e
	}
	if n != i.Size {
		return errors.New("size changed during read")
	}
	for k, v := range map[string]string{"sha1": hex.EncodeToString(a.Sum(nil)), "sha256": hex.EncodeToString(b.Sum(nil)), "sha512": hex.EncodeToString(c.Sum(nil))} {
		if want := i.Hashes[k]; want != "" && !strings.EqualFold(v, want) {
			return fmt.Errorf("%s mismatch: %s", k, f)
		}
	}
	return nil
}
func copyExclusive(src, dest string, i *Item) error {
	rd, e := os.Open(src)
	if e != nil {
		return e
	}
	defer rd.Close()
	wr, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(wr, rd)
	ce := wr.Close()
	if e == nil {
		e = ce
	}
	if e == nil && i != nil {
		e = verify(dest, *i)
	}
	if e != nil {
		_ = os.Remove(dest)
	}
	return e
}
func acquire(i Item, cache, manual, explicit string) (string, error) {
	if e := safe(i.Filename); e != nil || path.Base(i.Filename) != i.Filename {
		return "", fmt.Errorf("unsafe filename: %s", i.Filename)
	}
	if explicit != "" {
		if e := verify(explicit, i); e != nil {
			return "", e
		}
		return explicit, nil
	}
	for _, candidate := range []string{filepath.Join(manual, i.Filename), filepath.Join(cache, i.Filename)} {
		if _, e := os.Lstat(candidate); e == nil {
			if e = verify(candidate, i); e != nil {
				return "", fmt.Errorf("existing file rejected (move it and retry): %w", e)
			}
			fmt.Println("[verified]", i.Filename)
			return candidate, nil
		} else if !os.IsNotExist(e) {
			return "", e
		}
	}
	target := filepath.Join(cache, i.Filename)
	u, e := url.Parse(i.URL)
	if e != nil || !trusted(u) {
		return "", errors.New("unapproved download URL")
	}
	fmt.Println("[download]", i.Filename)
	err := func() error {
		req, e := http.NewRequest("GET", i.URL, nil)
		if e != nil {
			return e
		}
		req.Header.Set("User-Agent", "Jurassic-Industrialization-Installer/1.0")
		r, e := client.Do(req)
		if e != nil {
			return e
		}
		defer r.Body.Close()
		if r.StatusCode != http.StatusOK {
			return fmt.Errorf("HTTP %d", r.StatusCode)
		}
		if r.ContentLength >= 0 && r.ContentLength != i.Size {
			return fmt.Errorf("wrong HTTP content length")
		}
		tmp, e := os.CreateTemp(cache, ".download-")
		if e != nil {
			return e
		}
		defer os.Remove(tmp.Name())
		n, e := io.Copy(tmp, io.LimitReader(r.Body, i.Size+1))
		ce := tmp.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if n != i.Size {
			return errors.New("download size mismatch")
		}
		if e = verify(tmp.Name(), i); e != nil {
			return e
		}
		return copyExclusive(tmp.Name(), target, &i)
	}()
	if err != nil {
		return "", fmt.Errorf("%s: %v\nOfficial page: %s\nDownload the exact file manually and put it here:\n%s\nThen rerun this installer with the same options. No mirror used.", i.Filename, err, i.Page, filepath.Join(manual, i.Filename))
	}
	fmt.Println("[verified]", i.Filename)
	return target, nil
}
func officialPage(raw string) string {
	u, e := url.Parse(raw)
	if e == nil && u.Hostname() == "cdn.modrinth.com" {
		p := strings.Split(u.Path, "/")
		if len(p) > 4 && p[3] == "versions" {
			return "https://modrinth.com/version/" + url.PathEscape(p[4])
		}
	}
	return raw
}
func plan(z *zip.Reader, l Lock) ([]Work, error) {
	var idx Index
	found := false
	all := map[string]bool{}
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if e := safe(n); e != nil {
			return nil, e
		}
		key := strings.ToLower(n)
		if all[key] {
			return nil, fmt.Errorf("duplicate archive path: %s", n)
		}
		all[key] = true
		if !f.Mode().IsRegular() && !f.FileInfo().IsDir() {
			return nil, fmt.Errorf("non-regular archive entry: %s", n)
		}
		if f.Name == "modrinth.index.json" {
			if f.UncompressedSize64 > 4<<20 {
				return nil, errors.New("index too large")
			}
			r, e := f.Open()
			if e != nil {
				return nil, e
			}
			e = json.NewDecoder(r).Decode(&idx)
			ce := r.Close()
			if e != nil {
				return nil, e
			}
			if ce != nil {
				return nil, ce
			}
			found = true
		}
	}
	if !found || idx.Game != "minecraft" || idx.FormatVersion != 1 || idx.Dependencies["minecraft"] != l.Minecraft || idx.Dependencies["forge"] != "47.4.29" {
		return nil, errors.New("unexpected original client index")
	}
	var works []Work
	names := map[string]string{}
	add := func(w Work) error {
		if e := safe(w.Rel); e != nil {
			return e
		}
		key := strings.ToLower(w.Rel)
		if prior, ok := names[key]; ok {
			return fmt.Errorf("duplicate %s and %s", prior, w.Rel)
		}
		names[key] = w.Rel
		works = append(works, w)
		return nil
	}
	for _, f := range idx.Files {
		if len(f.Downloads) == 0 {
			return nil, fmt.Errorf("no download in index: %s", f.Path)
		}
		if e := add(Work{Rel: f.Path, Item: Item{Name: f.Path, Filename: path.Base(f.Path), Size: f.FileSize, Hashes: f.Hashes, URL: f.Downloads[0], Page: officialPage(f.Downloads[0])}}); e != nil {
			return nil, e
		}
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		prefix := ""
		if strings.HasPrefix(f.Name, "overrides/") {
			prefix = "overrides/"
		} else if strings.HasPrefix(f.Name, "client-overrides/") {
			prefix = "client-overrides/"
		} else {
			continue
		}
		if e := add(Work{Rel: strings.TrimPrefix(f.Name, prefix), Override: f}); e != nil {
			return nil, e
		}
	}
	for _, i := range l.Additions {
		if e := add(Work{Rel: "mods/" + i.Filename, Item: i}); e != nil {
			return nil, e
		}
	}
	for _, w := range works {
		if w.Rel == "modrinth.index.json" || strings.EqualFold(w.Rel, "Jurassic-Industrialization-README.txt") {
			return nil, errors.New("reserved destination file")
		}
		for parent := path.Dir(strings.ToLower(w.Rel)); parent != "."; parent = path.Dir(parent) {
			if _, ok := names[parent]; ok {
				return nil, fmt.Errorf("file/directory path conflict: %s", w.Rel)
			}
		}
	}
	return works, nil
}
func extract(f *zip.File, target string) error {
	r, e := f.Open()
	if e != nil {
		return e
	}
	defer r.Close()
	out, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	n, e := io.Copy(out, io.LimitReader(r, int64(f.UncompressedSize64)+1))
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e == nil && uint64(n) != f.UncompressedSize64 {
		e = errors.New("wrong override size")
	}
	if e != nil {
		_ = os.Remove(target)
	}
	return e
}
func overlap(a, b string) bool {
	a = strings.ToLower(filepath.Clean(a))
	b = strings.ToLower(filepath.Clean(b))
	return a == b || strings.HasPrefix(a, b+string(filepath.Separator)) || strings.HasPrefix(b, a+string(filepath.Separator))
}
func assertNew(p string) error {
	if _, e := os.Lstat(p); e == nil {
		return fmt.Errorf("destination already exists; choose a NEW directory: %s", p)
	} else if !os.IsNotExist(e) {
		return e
	}
	return nil
}
func noSymlink(p string) error {
	for {
		i, e := os.Lstat(p)
		if e == nil && (!i.IsDir() || i.Mode()&os.ModeSymlink != 0) {
			return fmt.Errorf("not a real directory: %s", p)
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
		next := filepath.Dir(p)
		if next == p {
			return nil
		}
		p = next
	}
}
func instructions(launcher, dest string, l Lock) string {
	var steps string
	if launcher == "sk" {
		steps = "SKLauncher: Installations Manager (слева) -> New installation -> имя Jurassic Industrialization -> Version: Forge -> Minecraft 1.20.1 -> Forge Loader 47.4.32 (не просто рекомендуемая версия). В Game directory укажите каталог ниже, затем Save -> выберите новый профиль -> Play. Документация: https://docs.skmedix.pl/modding/mod-loaders/forge"
	} else {
		steps = fmt.Sprintf("Legacy Launcher: скачайте официальный отдельный portable-клиент с https://llaun.ch/ и распакуйте в НОВУЮ папку лаунчера (не в папку старого лаунчера). В этой новой portable-папке создайте tl.args, по одному аргументу на строку:\n--directory\n%s\n--settings\n%s\nПотом откройте только этот portable-клиент, войдите в свой аккаунт, выберите в списке Forge 1.20.1-47.4.32 (при отсутствии установите точно этот Forge через официальный https://files.minecraftforge.net/). В настройках этой отдельной копии убедитесь, что используются общая папка игры, а не подпапки по версиям. Затем запускайте выбранную версию. Документация: https://docs.llaun.ch/en/launcher/portable и https://docs.llaun.ch/en/launcher/arguments", dest, filepath.Join(dest, "legacy-launcher-settings.properties"))
	}
	return fmt.Sprintf("%s %s\nMinecraft %s | Forge %s | Java %d\n\n%s\nGame directory: %s\n\nUse your own licensed Minecraft account and normal launcher authentication. Do not select an existing world or change a global profile. Allocate 6-8 GB RAM if available. The installer does not install Forge itself; the selected launcher installs it.\n", l.Name, l.Version, l.Minecraft, l.Forge, l.Java, steps, dest)
}
func install(l Lock, launcher, dest, cache, manual, base string) error {
	var e error
	if dest, e = filepath.Abs(dest); e != nil {
		return e
	}
	if cache, e = filepath.Abs(cache); e != nil {
		return e
	}
	if manual, e = filepath.Abs(manual); e != nil {
		return e
	}
	if overlap(dest, cache) || overlap(dest, manual) {
		return errors.New("destination must be separate from cache/manual folders")
	}
	if e = assertNew(dest); e != nil {
		return e
	}
	for _, p := range []string{filepath.Dir(dest), cache, manual} {
		if e = noSymlink(p); e != nil {
			return e
		}
	}
	for _, p := range []string{cache, manual} {
		if e = os.MkdirAll(p, 0700); e != nil {
			return e
		}
	}
	base, e = acquire(l.BaseClient, cache, manual, base)
	if e != nil {
		return e
	}
	z, e := zip.OpenReader(base)
	if e != nil {
		return e
	}
	defer z.Close()
	works, e := plan(&z.Reader, l)
	if e != nil {
		return e
	}
	mods := 0
	for n := range works {
		w := &works[n]
		if strings.HasPrefix(w.Rel, "mods/") && strings.HasSuffix(strings.ToLower(w.Rel), ".jar") {
			mods++
		}
		if w.Override == nil {
			w.Local, e = acquire(w.Item, cache, manual, "")
			if e != nil {
				return e
			}
		}
	}
	if mods != 112 {
		return fmt.Errorf("unexpected mod count: %d", mods)
	}
	if e = noSymlink(filepath.Dir(dest)); e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(dest), 0700); e != nil {
		return e
	}
	if e = os.Mkdir(dest, 0700); e != nil {
		return e
	}
	for _, w := range works {
		destFile := filepath.Join(dest, filepath.FromSlash(w.Rel))
		if e = noSymlink(filepath.Dir(destFile)); e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(destFile), 0700); e != nil {
			return e
		}
		if w.Override != nil {
			e = extract(w.Override, destFile)
		} else {
			e = copyExclusive(w.Local, destFile, &w.Item)
		}
		if e != nil {
			return fmt.Errorf("installation incomplete in new folder %s: %w", dest, e)
		}
	}
	readme, e := os.OpenFile(filepath.Join(dest, "Jurassic-Industrialization-README.txt"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.WriteString(readme, instructions(launcher, dest, l))
	ce := readme.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	fmt.Println("\n[OK] 112 mod JARs\n" + instructions(launcher, dest, l))
	return nil
}
func prompt(r *bufio.Reader, label, def string) string {
	fmt.Printf("%s [%s]: ", label, def)
	v, _ := r.ReadString('\n')
	v = strings.Trim(strings.TrimSpace(v), "\"")
	if v == "" {
		return def
	}
	return v
}
func run(r *bufio.Reader) error {
	if elevated() {
		return errors.New("run this installer as a normal user, NOT administrator/root")
	}
	var l Lock
	if e := json.Unmarshal(lockData, &l); e != nil {
		return e
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	launcher := flag.String("launcher", "", "sk or legacy")
	dest := flag.String("dest", "", "new game directory")
	cache := flag.String("cache", filepath.Join(home, ".jurassic-industrialization-downloads"), "download cache")
	manual := flag.String("manual-dir", "", "directory of files manually downloaded from official sources (default cache/manual)")
	base := flag.String("base-client", "", "existing official client .mrpack, verified before use")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	interactive := *launcher == "" || *dest == ""
	fmt.Printf("\n%s %s | Minecraft %s / Forge %s\n\n", l.Name, l.Version, l.Minecraft, l.Forge)
	if *launcher == "" {
		fmt.Println("1. SKLauncher\n2. Legacy Launcher")
		*launcher = prompt(r, "Choose launcher (1/2)", "1")
	}
	switch strings.ToLower(*launcher) {
	case "sk", "1":
		*launcher = "sk"
	case "legacy", "2":
		*launcher = "legacy"
	default:
		return errors.New("launcher must be sk or legacy")
	}
	if *dest == "" {
		*dest = prompt(r, "NEW directory (must not exist)", filepath.Join(home, l.Name))
	}
	if interactive && prompt(r, "Install to this new directory? Type yes to continue", "no") != "yes" {
		return errors.New("cancelled")
	}
	if *manual == "" {
		*manual = filepath.Join(*cache, "manual")
	}
	return install(l, *launcher, *dest, *cache, *manual, *base)
}
func main() {
	r := bufio.NewReader(os.Stdin)
	interactive := len(os.Args) == 1
	e := run(r)
	if e != nil {
		fmt.Fprintln(os.Stderr, "\nERROR:", e)
	}
	if interactive {
		fmt.Print("\nPress Enter to close...")
		_, _ = r.ReadString('\n')
	}
	if e != nil {
		os.Exit(1)
	}
}
