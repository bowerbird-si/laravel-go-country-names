package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs Git in dir and returns what it printed; the test fails when Git does.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes files into a new Git repository in a fresh directory and commits it.
func commit(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, files)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "release")
	return dir
}

// write puts content into dir under each name.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fixture is a native-country-names of two data files, whose order is not alphabetical: gen has
// to keep each file's own order and to sort the files by name.
var fixture = map[string]string{
	"LICENSE":           "MIT License\n\nCopyright (c) the fixture\n",
	"data/_native.json": "{\n    \"fr\": {\"code\": \"FR\", \"native\": \"France\", \"localized\": \"France\"},\n    \"de\": {\"code\": \"DE\", \"native\": \"Deutschland\", \"localized\": \"Deutschland\"}\n}\n",
	"data/en.json":      "{\n    \"fr\": {\"code\": \"FR\", \"native\": \"France\", \"localized\": \"France\"},\n    \"de\": {\"code\": \"DE\", \"native\": \"Deutschland\", \"localized\": \"Germany\"}\n}\n",
}

// package commits the fixture, makes gen expect the commit it is at for the rest of the test,
// and returns its directory.
func packageAt(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := commit(t, files)
	before := upstream
	t.Cleanup(func() { upstream = before })
	upstream.commit = gitIn(t, dir, "rev-parse", "HEAD")
	return dir
}

// generateAt runs gen on a checkout, by path.
func generateAt(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	outputs, err := generate(dir)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	got := map[string][]byte{}
	for _, out := range outputs {
		got[out.path] = out.data
	}
	return got
}

// gunzip decompresses what gzipBytes wrote.
func gunzip(t *testing.T, raw []byte) []byte {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// changed is files with each change applied; an empty content removes the file.
func changed(files map[string]string, changes map[string]string) map[string]string {
	copy := map[string]string{}
	for name, content := range files {
		copy[name] = content
	}
	for name, content := range changes {
		if content == "" {
			delete(copy, name)
			continue
		}
		copy[name] = content
	}
	return copy
}

// The bundle keeps each file's own order and sorts the files by name; the record says where
// they came from.
func TestGenerateBuildsTheBundleAndItsRecord(t *testing.T) {
	got := generateAt(t, packageAt(t, fixture))
	if len(got) != 2 {
		t.Fatalf("generate wrote %d files, want the bundle and its record", len(got))
	}
	text := gunzip(t, got[bundlePath])
	want := `{"_native":[["fr","FR","France","France"],["de","DE","Deutschland","Deutschland"]],"en":[["fr","FR","France","France"],["de","DE","Deutschland","Germany"]]}`
	if string(text) != want {
		t.Errorf("the bundle holds %s, want %s", text, want)
	}

	var doc provenance
	if err := json.Unmarshal(got[provenancePath], &doc); err != nil {
		t.Fatalf("PROVENANCE.json: %v", err)
	}
	if doc.Source.Package != upstream.pkg || doc.Source.Version != upstream.version || doc.Source.Commit != upstream.commit || doc.Source.License != "MIT" {
		t.Errorf("the source is %s %s at %s under %s, want the pin, MIT", doc.Source.Package, doc.Source.Version, doc.Source.Commit, doc.Source.License)
	}
	if doc.Bundle.Path != bundlePath || doc.Bundle.Rows != 4 || doc.Bundle.DisplayLocales != 2 ||
		doc.Bundle.Bytes != len(text) || doc.Bundle.TextSHA256 != sha256Hex(text) || doc.Bundle.SHA256 != sha256Hex(got[bundlePath]) {
		t.Errorf("the bundle's record is %+v, want its path, 2 files, 4 rows, and the size and hashes of what was written", doc.Bundle)
	}
	if len(doc.Source.Files) != 2 || doc.Source.Files["_native.json"] != sha256Hex([]byte(fixture["data/_native.json"])) {
		t.Errorf("the source records the files %v, want the hash of each of the two", doc.Source.Files)
	}
}

// gen reads the commit's objects: a working tree changed after the commit takes no part.
func TestGenerateReadsTheCommitNotTheWorkingTree(t *testing.T) {
	dir := packageAt(t, fixture)
	before := generateAt(t, dir)
	write(t, dir, map[string]string{"data/_native.json": `{"fr": "changed"}`, "data/zz.json": `{"fr": "changed"}`})
	if after := generateAt(t, dir); !bytes.Equal(before[bundlePath], after[bundlePath]) {
		t.Error("a change to the working tree changed the bundle")
	}
}

// Anything but the pinned package at its pinned commit, holding what the bundle can carry, stops
// gen before it writes.
func TestGenerateStopsAtWhatItCannotBundle(t *testing.T) {
	tests := []struct {
		name   string
		files  map[string]string
		change map[string]string
		want   string
	}{
		{"a package that isn't under the MIT licence", nil, map[string]string{"LICENSE": "Proprietary. All rights reserved."}, "MIT"},
		{"a package without its licence file", nil, map[string]string{"LICENSE": ""}, "LICENSE"},
		{"a file in data that isn't JSON", nil, map[string]string{"data/notes.txt": "notes"}, "not a JSON file"},
		{"a data file that isn't an object", nil, map[string]string{"data/en.json": `["fr", "de"]`}, "not a JSON object"},
		{"a data file that isn't UTF-8", nil, map[string]string{"data/en.json": "{\"fr\": {\"code\": \"FR\", \"native\": \"\xff\", \"localized\": \"France\"}, \"de\": {\"code\": \"DE\", \"native\": \"Deutschland\", \"localized\": \"Germany\"}}"}, "not UTF-8"},
		{"a name that isn't a string", nil, map[string]string{"data/en.json": `{"fr": {"code": "FR", "native": 1, "localized": "France"}, "de": {"code": "DE", "native": "Deutschland", "localized": "Germany"}}`}, "native of fr"},
		{"a name that is empty", nil, map[string]string{"data/en.json": `{"fr": {"code": "FR", "native": "", "localized": "France"}, "de": {"code": "DE", "native": "Deutschland", "localized": "Germany"}}`}, "native of fr"},
		{"a field the bundle has no place for", nil, map[string]string{"data/en.json": `{"fr": {"code": "FR", "native": "France", "localized": "France", "name": "France"}, "de": {"code": "DE", "native": "Deutschland", "localized": "Germany"}}`}, "other than code, native and localized"},
		{"a data file with other locales", nil, map[string]string{"data/en.json": `{"de": {"code": "DE", "native": "Deutschland", "localized": "Germany"}, "fr": {"code": "FR", "native": "France", "localized": "France"}}`}, "same locales in the same order"},
		{"a data file with a locale twice", nil, map[string]string{"data/en.json": `{"fr": {"code": "FR", "native": "France", "localized": "France"}, "fr": {"code": "FR", "native": "France", "localized": "France"}}`}, "same locales in the same order"},
		{"a data file with another code for a locale", nil, map[string]string{"data/en.json": `{"fr": {"code": "FR", "native": "France", "localized": "France"}, "de": {"code": "GE", "native": "Deutschland", "localized": "Germany"}}`}, "another country code"},
		{"a native file that isn't native", nil, map[string]string{"data/_native.json": `{"fr": {"code": "FR", "native": "France", "localized": "Frankreich"}, "de": {"code": "DE", "native": "Deutschland", "localized": "Deutschland"}}`}, "in its own language"},
		{"no native file", nil, map[string]string{"data/_native.json": ""}, "no data/_native.json"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := packageAt(t, changed(fixture, test.change))
			if _, err := generate(dir); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("generate gave %v, want an error that says %q", err, test.want)
			}
		})
	}
}

// A checkout at another commit, and a directory that isn't a checkout, are refused by name.
func TestGenerateRefusesAnotherCommitAndNoCheckout(t *testing.T) {
	dir := packageAt(t, fixture)
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "later")
	if _, err := generate(dir); err == nil || !strings.Contains(err.Error(), "pinned "+upstream.pkg+" "+upstream.version) {
		t.Errorf("a checkout at another commit gave %v, want the pinned release named", err)
	}
	plain := t.TempDir()
	write(t, plain, fixture)
	if _, err := generate(plain); err == nil || !strings.Contains(err.Error(), "not a Git checkout") {
		t.Errorf("a directory with the release's files and no Git gave %v, want it refused", err)
	}
}

// -check fails for a file that differs and for one that's missing, and passes for what gen wrote.
func TestCheckOutputs(t *testing.T) {
	outputs, err := generate(packageAt(t, fixture))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Errorf("checkOutputs on an empty root gave %v, want every file reported missing", err)
	}
	if err := writeOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err != nil {
		t.Errorf("checkOutputs on what gen wrote gave %v, want nothing", err)
	}
	for _, out := range outputs {
		info, err := os.Stat(filepath.Join(root, out.path))
		if err != nil || info.Mode().Perm() != 0o644 {
			t.Errorf("%s has mode %v, %v; want 0644 whatever the umask", out.path, info, err)
		}
	}
	path := filepath.Join(root, bundlePath)
	if err := os.WriteFile(path, append([]byte("x"), outputs[0].data...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), bundlePath+" differs") {
		t.Errorf("checkOutputs on a changed bundle gave %v, want it named", err)
	}
}
