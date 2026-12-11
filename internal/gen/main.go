// Command gen builds the bundled data of this module.
//
// It reads the PHP package this module ports, from a Git checkout at the release pinned below,
// and writes:
//
//   - data/country-names.json.gz: the JSON files of laravel-lang/native-country-names, each as
//     the rows of the file in its own order, keyed by its display locale;
//   - data/PROVENANCE.json: where those files came from, and the hashes of them and of the bundle.
//
// Run it from the module root, with a checkout of the package at its pinned commit:
//
//	COUNTRY_NAMES_SOURCE=/path/to/native-country-names go run ./internal/gen
//	go run ./internal/gen -check   # fails when the committed files are not what gen would write
//
// The gzip output depends on Go's compress/flate; regenerate every file with one Go release.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// upstream is the release this module follows. gen reads the package from a checkout at that
// commit, and from nowhere else.
var upstream = pin{
	pkg:     "laravel-lang/native-country-names",
	version: "1.8.0",
	commit:  "1d293138e34eb9e914bc4568cdebac2cb0a2eb0e",
	url:     "https://github.com/Laravel-Lang/native-country-names",
	licence: "LICENSE",
}

// pin is a release of a Composer package.
type pin struct {
	pkg     string // the Composer package
	version string // the release
	commit  string // the full SHA of the release's commit
	url     string // the repository
	licence string // the file that states the licence
}

const (
	// nativeDisplay is the display locale whose file names each country in its own language.
	nativeDisplay = "_native"

	bundlePath     = "data/country-names.json.gz"
	provenancePath = "data/PROVENANCE.json"
)

// mitLicence is what the package's licence file says of its licence.
var mitLicence = []byte("MIT License")

func main() {
	dir := flag.String("source", os.Getenv("COUNTRY_NAMES_SOURCE"), "Git checkout of "+upstream.pkg+" "+upstream.version+" at its pinned commit (default: $COUNTRY_NAMES_SOURCE)")
	check := flag.Bool("check", false, "compare the committed files with what gen would write, and write nothing")
	flag.Parse()
	if *dir == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dir, *check); err != nil {
		fmt.Fprintln(os.Stderr, "gen: "+err.Error())
		os.Exit(1)
	}
}

func run(dir string, check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	outputs, err := generate(dir)
	if err != nil {
		return err
	}
	if check {
		if err := checkOutputs(root, outputs); err != nil {
			return err
		}
		fmt.Println("the generated files are what gen writes")
		return nil
	}
	if err := writeOutputs(root, outputs); err != nil {
		return err
	}
	for _, out := range outputs {
		fmt.Printf("wrote %s (%d bytes)\n", out.path, len(out.data))
	}
	return nil
}

// moduleRoot is the nearest directory above the working directory that holds go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory; run gen from the module root")
		}
		dir = parent
	}
}

type output struct {
	path string
	data []byte
}

// dataFile is one data file of the package: the country of every locale as one display locale
// names them, in the file's own order.
type dataFile struct {
	display string
	// rows are [locale, code, native, localized], in the order of the file.
	rows   [][4]string
	sha256 string
}

// generate reads the package at its pinned commit and builds every generated file.
func generate(dir string) ([]output, error) {
	src, err := verify(dir)
	if err != nil {
		return nil, err
	}
	if err := checkLicence(src); err != nil {
		return nil, err
	}
	files, err := dataFiles(src)
	if err != nil {
		return nil, err
	}
	text, err := bundleText(files)
	if err != nil {
		return nil, err
	}
	bundle, err := gzipBytes(text)
	if err != nil {
		return nil, err
	}
	provenance, err := provenanceDoc(files, text, bundle)
	if err != nil {
		return nil, err
	}
	return []output{
		{path: bundlePath, data: bundle},
		{path: provenancePath, data: provenance},
	}, nil
}

// source reads the package's files from a commit that was verified, in a checkout the maintainer
// trusts: its Git metadata and the git executable are the maintainer's input, and nothing else
// takes part. Git's replacement objects are disabled for every read, so an object cannot stand in
// for another, and Git runs with gitEnv, so that no variable of the environment and no
// configuration outside the checkout selects what is read.
type source struct {
	dir    string
	commit string
}

// verify checks that dir is a Git checkout of the pinned release, at its commit, and returns it
// as a source to read from. Only then does gen read the release's files as Git objects, which no
// change to the working tree and no symlink can alter.
func verify(dir string) (source, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return source{}, fmt.Errorf("%s is not a Git checkout: gen reads %s's files from the pinned commit's objects", dir, upstream.pkg)
	}
	src := source{dir: dir}
	head, err := src.git("rev-parse", "HEAD")
	if err != nil {
		return source{}, fmt.Errorf("git rev-parse HEAD in %s: %w", dir, err)
	}
	if head := strings.TrimSpace(string(head)); head != upstream.commit {
		return source{}, fmt.Errorf("%s is at commit %s, but the pinned %s %s is %s", dir, head, upstream.pkg, upstream.version, upstream.commit)
	}
	src.commit = upstream.commit
	return src, nil
}

// checkLicence stops before any source is read unless the package at the pinned commit says it
// is MIT licensed, which is what lets its code and data be translated (STANDARDS.md section 2).
func checkLicence(src source) error {
	licence, err := src.readFile(upstream.licence)
	if err != nil {
		return fmt.Errorf("%s of %s: %w", upstream.licence, upstream.pkg, err)
	}
	if !bytes.Contains(licence, mitLicence) {
		return fmt.Errorf("%s of %s at %s doesn't say it is MIT licensed: read STANDARDS.md section 2 before reading the package's source",
			upstream.licence, upstream.pkg, src.commit[:12])
	}
	return nil
}

// git runs Git in the checkout with replacement objects disabled and with gitEnv.
func (s source) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", s.dir}, args...)...)
	cmd.Env = gitEnv()
	return cmd.Output()
}

// gitEnv is the environment the generator runs Git in: the process's own without any of Git's
// variables, GIT_DIR and GIT_WORK_TREE included, which would name another repository than the one
// given, and without Git's system and global configuration.
func gitEnv() []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			env = append(env, v)
		}
	}
	return append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1")
}

// readFile returns the bytes of the file at path in the verified commit.
func (s source) readFile(path string) ([]byte, error) {
	out, err := s.git("show", s.commit+":"+path)
	if err != nil {
		return nil, fmt.Errorf("git show %s:%s: %w", s.commit[:12], path, err)
	}
	return out, nil
}

// list returns the names in dir of the verified commit, in Git's order.
func (s source) list(dir string) ([]string, error) {
	out, err := s.git("ls-tree", "--name-only", s.commit+":"+dir)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s:%s: %w", s.commit[:12], dir, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

// dataFiles reads every data file of the package at its pinned commit, by display locale in name
// order. It stops when the files aren't what the package's get() assumes, and what the port's
// bundle can hold: an object by locale in each, whose rows hold a code, a native name and a
// localized name, all strings; and the same locales in the same order in all, each with the code
// the native file gives it.
func dataFiles(src source) ([]dataFile, error) {
	names, err := src.list("data")
	if err != nil {
		return nil, err
	}
	files := make([]dataFile, 0, len(names))
	for _, name := range names {
		if name == "" || !strings.HasSuffix(name, ".json") {
			return nil, fmt.Errorf("data/%s is not a JSON file", name)
		}
		raw, err := src.readFile("data/" + name)
		if err != nil {
			return nil, err
		}
		rows, err := dataRows(raw)
		if err != nil {
			return nil, fmt.Errorf("data/%s: %w", name, err)
		}
		files = append(files, dataFile{
			display: strings.TrimSuffix(name, ".json"),
			rows:    rows,
			sha256:  sha256Hex(raw),
		})
	}
	slices.SortFunc(files, func(a, b dataFile) int { return strings.Compare(a.display, b.display) })
	native := slices.IndexFunc(files, func(f dataFile) bool { return f.display == nativeDisplay })
	if native < 0 {
		return nil, fmt.Errorf("the package has no data/%s.json", nativeDisplay)
	}
	for _, row := range files[native].rows {
		if row[2] != row[3] {
			return nil, fmt.Errorf("data/%s.json doesn't name %s in its own language", nativeDisplay, row[0])
		}
	}
	codes := make(map[string]string, len(files[native].rows))
	for _, row := range files[native].rows {
		codes[row[0]] = row[1]
	}
	for _, file := range files {
		if len(file.rows) != len(files[native].rows) {
			return nil, fmt.Errorf("data/%s.json doesn't list the same locales in the same order as data/%s.json", file.display, nativeDisplay)
		}
		for i, row := range file.rows {
			if row[0] != files[native].rows[i][0] {
				return nil, fmt.Errorf("data/%s.json doesn't list the same locales in the same order as data/%s.json", file.display, nativeDisplay)
			}
			if row[1] != codes[row[0]] {
				return nil, fmt.Errorf("data/%s.json gives %s another country code than data/%s.json", file.display, row[0], nativeDisplay)
			}
		}
	}
	return files, nil
}

// dataRows reads a data file as its rows in their own order: an object of locale by country,
// each country an object of exactly a code, a native name and a localized name, strings all.
func dataRows(raw []byte) ([][4]string, error) {
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("is not UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("is not a JSON object of countries by locale")
	}
	var rows [][4]string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		locale, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("has a key that isn't a string")
		}
		var fields map[string]json.RawMessage
		if err := decoder.Decode(&fields); err != nil {
			return nil, fmt.Errorf("has a country of %s that isn't an object: %w", locale, err)
		}
		var row [4]string
		row[0] = locale
		for i, name := range []string{"code", "native", "localized"} {
			if err := json.Unmarshal(fields[name], &row[i+1]); err != nil || row[i+1] == "" {
				return nil, fmt.Errorf("has a %s of %s that isn't an unempty string", name, locale)
			}
			delete(fields, name)
		}
		if len(fields) > 0 {
			return nil, fmt.Errorf("has a field other than code, native and localized on %s", locale)
		}
		rows = append(rows, row)
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, fmt.Errorf("holds more than one value")
	}
	return rows, nil
}

// bundleText is the bundle's JSON text: a map from display locale to the rows of its file in
// their own order. Go writes a map's keys in sorted order.
func bundleText(files []dataFile) ([]byte, error) {
	bundle := make(map[string][][]string, len(files))
	for _, file := range files {
		rows := make([][]string, len(file.rows))
		for i, row := range file.rows {
			rows[i] = row[:]
		}
		bundle[file.display] = rows
	}
	return marshal(bundle, "")
}

// marshal writes v as JSON with indent, escaping nothing that JSON allows unescaped, without a
// final newline.
func marshal(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// gzipBytes compresses text with the settings data/PROVENANCE.json records.
func gzipBytes(text []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(text); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// provenance is data/PROVENANCE.json: where the bundle comes from, with the hash of every file
// that took part.
type provenance struct {
	Generator string `json:"generator"`
	Format    string `json:"format"`
	Source    struct {
		Package string            `json:"package"`
		Version string            `json:"version"`
		Commit  string            `json:"commit"`
		License string            `json:"license"`
		URL     string            `json:"url"`
		Path    string            `json:"path"`
		Files   map[string]string `json:"files"`
	} `json:"source"`
	Bundle struct {
		Path           string `json:"path"`
		SHA256         string `json:"sha256"`
		TextSHA256     string `json:"text_sha256"`
		Bytes          int    `json:"bytes"`
		DisplayLocales int    `json:"display_locales"`
		Rows           int    `json:"rows"`
	} `json:"bundle"`
	Gzip struct {
		Level int `json:"level"`
		MTime int `json:"mtime"`
	} `json:"gzip"`
}

// provenanceDoc writes data/PROVENANCE.json: four spaces of indentation and a final newline.
func provenanceDoc(files []dataFile, text, bundle []byte) ([]byte, error) {
	var doc provenance
	doc.Generator = "internal/gen"
	doc.Format = "one gzip-compressed JSON object: display locale -> [[locale, code, native, localized], ...], " +
		"the files in name order and each file in its own order"
	doc.Source.Package, doc.Source.Version, doc.Source.Commit = upstream.pkg, upstream.version, upstream.commit
	doc.Source.License, doc.Source.URL, doc.Source.Path = "MIT", upstream.url, "data/*.json"
	doc.Source.Files = make(map[string]string, len(files))
	rows := 0
	for _, file := range files {
		doc.Source.Files[file.display+".json"] = file.sha256
		rows += len(file.rows)
	}
	doc.Bundle.Path, doc.Bundle.SHA256, doc.Bundle.TextSHA256 = bundlePath, sha256Hex(bundle), sha256Hex(text)
	doc.Bundle.Bytes, doc.Bundle.DisplayLocales, doc.Bundle.Rows = len(text), len(files), rows
	doc.Gzip.Level, doc.Gzip.MTime = gzip.BestCompression, 0
	data, err := marshal(doc, "    ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// writeOutputs writes every generated file, readable by everyone as a checkout would hold it,
// whatever the umask of the maintainer who runs gen.
func writeOutputs(root string, outputs []output) error {
	for _, out := range outputs {
		path := filepath.Join(root, out.path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, out.data, 0o644); err != nil {
			return err
		}
		if err := os.Chmod(path, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// checkOutputs fails when a committed file differs from what gen would write.
func checkOutputs(root string, outputs []output) error {
	var problems []string
	for _, out := range outputs {
		committed, err := os.ReadFile(filepath.Join(root, out.path))
		switch {
		case err != nil:
			problems = append(problems, out.path+": "+err.Error())
		case !bytes.Equal(committed, out.data):
			problems = append(problems, out.path+" differs from what gen would write")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
