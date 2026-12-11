package countrynames_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/bowerbird-si/laravel-go-country-names"
	"github.com/bowerbird-si/laravel-go-country-names/internal/fixtures"
)

// The bundle in the binary is the one internal/gen recorded: the embedded record is the file on
// disk, the hashes and the counts in it are the bundle's, and the package it names is the one
// the PHP fixtures were generated with.
func TestTheBundleIsWhatItsRecordSays(t *testing.T) {
	record, err := os.ReadFile("data/PROVENANCE.json")
	if err != nil {
		t.Fatal(err)
	}
	if embedded := countrynames.Provenance(); embedded != string(record) {
		t.Error("Provenance() differs from data/PROVENANCE.json: the module was built with another record")
	}
	var doc struct {
		Source struct {
			Package string            `json:"package"`
			Version string            `json:"version"`
			Commit  string            `json:"commit"`
			License string            `json:"license"`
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
	}
	if err := json.Unmarshal(record, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Bundle.Path != "data/country-names.json.gz" {
		t.Fatalf("the record names the bundle %q", doc.Bundle.Path)
	}
	compressed, err := os.ReadFile(doc.Bundle.Path)
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(compressed); hex.EncodeToString(sum[:]) != doc.Bundle.SHA256 {
		t.Error("the bundle on disk isn't the one the record hashed: regenerate both with internal/gen")
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	text := &bytes.Buffer{}
	if _, err := text.ReadFrom(reader); err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(text.Bytes()); hex.EncodeToString(sum[:]) != doc.Bundle.TextSHA256 || text.Len() != doc.Bundle.Bytes {
		t.Error("the bundle's text isn't the one the record hashed")
	}
	var bundle map[string][][]string
	if err := json.Unmarshal(text.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, file := range bundle {
		rows += len(file)
	}
	if len(bundle) != doc.Bundle.DisplayLocales || len(bundle) != len(doc.Source.Files) {
		t.Errorf("the bundle holds %d display locales, the record %d and %d files", len(bundle), doc.Bundle.DisplayLocales, len(doc.Source.Files))
	}
	if rows != doc.Bundle.Rows {
		t.Errorf("the bundle holds %d countries, the record says %d", rows, doc.Bundle.Rows)
	}

	// The package the bundle comes from is the one the fixtures were generated with.
	manifest := fixtures.Object(fixtures.Decode(t, fixtures.Read(t, fixturesDir, "manifest.json"), "manifest.json"))
	packages := fixtures.Object(manifest["packages"])
	if doc.Source.License != "MIT" {
		t.Errorf("the record says %s; the package is MIT", doc.Source.License)
	}
	if packages[doc.Source.Package] != doc.Source.Version || manifest["upstream_commit"] != doc.Source.Commit {
		t.Errorf("the names come from %s %s at %s; the fixtures were generated with %v at %v",
			doc.Source.Package, doc.Source.Version, doc.Source.Commit, packages[doc.Source.Package], manifest["upstream_commit"])
	}
	// Every file of the package is in the bundle, and the bundle holds nothing else.
	for file := range doc.Source.Files {
		if bundle[file[:len(file)-len(".json")]] == nil {
			t.Errorf("the record names %s and the bundle doesn't hold it", file)
		}
	}
	if locales := len(bundle[countrynames.NativeDisplay]); len(countrynames.Locales()) != locales {
		t.Errorf("Locales gives %d locales and the bundle's native file has %d", len(countrynames.Locales()), locales)
	}
}
