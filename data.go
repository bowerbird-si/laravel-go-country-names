package countrynames

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

// The bundle that internal/gen builds from the data files of laravel-lang/native-country-names,
// and its record of where they came from.
//
//go:embed data/country-names.json.gz
var bundle []byte

//go:embed data/PROVENANCE.json
var provenance string

// Provenance returns data/PROVENANCE.json: where the bundled names come from, with the version
// and the commit of the package and the hash of every file.
func Provenance() string {
	return provenance
}

// maxText bounds the decompressed bundle. It holds under 1 MB; a gzip that expands past this
// isn't the one internal/gen wrote.
const maxText = 4 << 20

// errTooLarge is the gunzip error for a bundle that expands past maxText.
var errTooLarge = fmt.Errorf("larger than %d bytes", maxText)

// file is one display locale: the country of every locale in the order of its data file, and two
// sorted orders, each built the first time it is asked for.
type file struct {
	rows []Country
	// byKey and byName give the positions of the rows by locale and by localized name. Equal
	// values keep the order of the data, as PHP's stable sorts leave them.
	byKey  func() []int
	byName func() []int
}

// tables is the decompressed bundle: the position of each locale, which every file shares, and
// one file per display locale.
type tables struct {
	// locales are the canonical codes, in the order of the data.
	locales []string
	// byLocale gives a code its position in locales and in every file's rows.
	byLocale map[string]int
	// files are the display locales by name: _native and each canonical code.
	files map[string]*file
}

// load reads the bundle the first time a name is asked for.
var load = sync.OnceValue(loadTables)

// loadTables decompresses and reads the bundle. It is a constant of the binary that the tests
// compare with the PHP fixtures, so one that fails to decompress or parse, or that doesn't give
// every file the same locales and codes, is a packaging error: it panics at first use instead
// of making every lookup fallible.
func loadTables() *tables {
	text, err := gunzip(bundle)
	if err != nil {
		corrupt(err)
	}
	var raw map[string][][]string
	if err := json.Unmarshal(text, &raw); err != nil {
		corrupt(err)
	}

	t := &tables{byLocale: make(map[string]int), files: make(map[string]*file, len(raw))}
	native, ok := raw[NativeDisplay]
	if !ok {
		corrupt(fmt.Sprintf("no %s.json", NativeDisplay))
	}
	for _, row := range native {
		country, ok := readCountry(row)
		if !ok {
			corrupt(fmt.Sprintf("%s.json has a row that isn't a locale, a code and two names", NativeDisplay))
		}
		locale := country.Locale
		if _, seen := t.byLocale[locale]; seen {
			corrupt(fmt.Sprintf("%s.json names %s twice", NativeDisplay, locale))
		}
		t.byLocale[locale] = len(t.locales)
		t.locales = append(t.locales, locale)
	}

	for display, rows := range raw {
		if len(rows) != len(t.locales) {
			corrupt(fmt.Sprintf("%s.json names %d locales, %s.json names %d", display, len(rows), NativeDisplay, len(t.locales)))
		}
		f := newFile(make([]Country, len(t.locales)))
		for i, row := range rows {
			country, ok := readCountry(row)
			if !ok || country.Locale != t.locales[i] || country.Code != native[i][1] {
				corrupt(fmt.Sprintf("%s.json and %s.json disagree on %s", display, NativeDisplay, t.locales[i]))
			}
			f.rows[i] = country
		}
		t.files[display] = f
	}
	return t
}

// newFile is a display locale's file: its rows in the order of the data, and its two sorted
// orders, each built the first time it is asked for.
func newFile(rows []Country) *file {
	f := &file{rows: rows}
	f.byKey = sync.OnceValue(func() []int {
		return sortedPositions(len(f.rows), func(i, j int) int { return strings.Compare(f.rows[i].Locale, f.rows[j].Locale) })
	})
	f.byName = sync.OnceValue(func() []int {
		return sortedPositions(len(f.rows), func(i, j int) int { return strings.Compare(f.rows[i].Localized, f.rows[j].Localized) })
	})
	return f
}

// readCountry gives a bundle row as a Country, and false for a row that isn't four unempty
// strings.
func readCountry(row []string) (Country, bool) {
	if len(row) != 4 || row[0] == "" || row[1] == "" || row[2] == "" || row[3] == "" {
		return Country{}, false
	}
	return Country{Locale: row[0], Code: row[1], Native: row[2], Localized: row[3]}, true
}

// sortedPositions returns the positions 0 to n-1 in the order cmp gives them. Equal values keep
// their order.
func sortedPositions(n int, cmp func(i, j int) int) []int {
	positions := make([]int, n)
	for i := range positions {
		positions[i] = i
	}
	slices.SortStableFunc(positions, cmp)
	return positions
}

// fileOf gives the file a call reads: the display locale's, or the default's when the locale is
// empty, "0" or has no file. PHP: CountryNames::locale() and CountryNames::path(). False for a
// display locale and a default that both have no file.
func (t *tables) fileOf(defaultDisplay, display string) (*file, bool) {
	if f, ok := t.files[display]; ok && display != "" && display != "0" {
		return f, true
	}
	f, ok := t.files[defaultDisplay]
	return f, ok
}

// list returns the rows in the order a sort asks for: a fresh list that the caller may change.
// Any other sort value is the order of the data.
func (f *file) list(sort SortBy) []Country {
	var positions []int
	switch sort {
	case SortByKey:
		positions = f.byKey()
	case SortByValue:
		positions = f.byName()
	default:
		return slices.Clone(f.rows)
	}
	list := make([]Country, len(positions))
	for i, at := range positions {
		list[i] = f.rows[at]
	}
	return list
}

// gunzip decompresses the bundle, and refuses one that expands past maxText.
func gunzip(compressed []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	text, err := io.ReadAll(io.LimitReader(reader, maxText+1))
	if err != nil {
		return nil, err
	}
	if len(text) > maxText {
		return nil, errTooLarge
	}
	return text, reader.Close()
}

// corrupt stops because the bundle isn't what internal/gen wrote. Unreachable otherwise; see
// loadTables.
func corrupt(reason any) {
	panic(fmt.Sprintf("countrynames: the embedded country names are corrupt: %v", reason))
}
