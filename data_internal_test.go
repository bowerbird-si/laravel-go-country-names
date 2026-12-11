package countrynames

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// row is a country of a made-up file.
func row(locale, localized string) Country {
	return Country{Locale: locale, Code: "XX", Native: localized, Localized: localized}
}

// localesOf lists the locales of a list, in its order.
func localesOf(list []Country) []string {
	locales := make([]string, len(list))
	for i, c := range list {
		locales[i] = c.Locale
	}
	return locales
}

// Every data file is sorted by locale already, so no list of the bundle shows that Key sorts.
// This file isn't sorted: it does, and Value sorts by name with equal names in the order of the
// file.
func TestKeySortSortsAFileThatIsNotSorted(t *testing.T) {
	f := newFile([]Country{
		row("zu", "Iningizimu Afrika"), row("af", "Suid-Afrika"), row("mni_Mtei", "India"),
		row("de_CH", "Schweiz"), row("am", "ኢትዮጵያ"), row("nl", "Suid-Afrika"),
	})
	for sort, want := range map[SortBy][]string{
		SortByNone:  {"zu", "af", "mni_Mtei", "de_CH", "am", "nl"},
		SortByKey:   {"af", "am", "de_CH", "mni_Mtei", "nl", "zu"},
		SortByValue: {"mni_Mtei", "zu", "de_CH", "af", "nl", "am"},
		SortBy(7):   {"zu", "af", "mni_Mtei", "de_CH", "am", "nl"},
	} {
		if got := localesOf(f.list(sort)); !slices.Equal(got, want) {
			t.Errorf("list(%v) gives %v, want %v", sort, got, want)
		}
	}

	// A list is the caller's: changing it changes neither the file nor the next list.
	first := f.list(SortByNone)
	first[0] = Country{}
	if next := f.list(SortByNone); next[0].Locale != "zu" || f.rows[0].Locale != "zu" {
		t.Errorf("a changed list reached the file: %v", next[0])
	}
}

// Locales gives a list of its own: changing one changes neither the tables nor the next list.
func TestLocalesGivesAFreshList(t *testing.T) {
	first := Locales()
	if len(first) != 129 || first[0] != "af" {
		t.Fatalf("Locales gives %d locales starting with %q, want 129 from af", len(first), first[0])
	}
	first[0] = "changed"
	if next := Locales(); next[0] != "af" || next[128] != "zu" {
		t.Errorf("a changed list reached the next one: it starts with %q", next[0])
	}
	if _, ok := CountryOf("af", ""); !ok {
		t.Error("a changed list reached the tables: af has no country")
	}
}

// sortedPositions keeps equal values in their order and orders the rest as cmp does.
func TestSortedPositionsIsStable(t *testing.T) {
	values := []string{"b", "x", "a", "x", "a"}
	got := sortedPositions(len(values), func(i, j int) int { return strings.Compare(values[i], values[j]) })
	if want := []int{2, 4, 0, 1, 3}; !slices.Equal(got, want) {
		t.Errorf("sortedPositions gives %v, want %v", got, want)
	}
}

// The bundle is a constant of the binary. One that isn't what internal/gen wrote panics at first
// use, naming what is wrong.
func TestABundleThatIsntTheGeneratorsPanicsAtFirstUse(t *testing.T) {
	good := func() map[string][][]string {
		return map[string][][]string{
			NativeDisplay: {{"af", "ZA", "Suid-Afrika", "Suid-Afrika"}, {"de", "DE", "Deutschland", "Deutschland"}},
			"fr":          {{"af", "ZA", "Suid-Afrika", "Afrique Du Sud"}, {"de", "DE", "Deutschland", "Allemagne"}},
		}
	}
	tests := []struct {
		name string
		raw  map[string][][]string
		want string
	}{
		{"no native file", func() map[string][][]string {
			raw := good()
			delete(raw, NativeDisplay)
			return raw
		}(), "no _native.json"},
		{"an empty value", func() map[string][][]string {
			raw := good()
			raw[NativeDisplay][1][3] = ""
			return raw
		}(), "isn't a locale, a code and two names"},
		{"a short row", func() map[string][][]string {
			raw := good()
			raw[NativeDisplay][1] = []string{"de", "DE"}
			return raw
		}(), "isn't a locale, a code and two names"},
		{"a locale twice", func() map[string][][]string {
			raw := good()
			raw[NativeDisplay][1][0] = "af"
			return raw
		}(), "names af twice"},
		{"another count", func() map[string][][]string {
			raw := good()
			raw["fr"] = raw["fr"][:1]
			return raw
		}(), "names 1 locales, _native.json names 2"},
		{"another locale in a file", func() map[string][][]string {
			raw := good()
			raw["fr"][1][0] = "en"
			return raw
		}(), "fr.json and _native.json disagree on de"},
		{"another code in a file", func() map[string][][]string {
			raw := good()
			raw["fr"][1][1] = "FR"
			return raw
		}(), "fr.json and _native.json disagree on de"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message := loadPanic(t, bundleOf(t, test.raw))
			if !strings.HasPrefix(message, "countrynames: the embedded country names are corrupt: ") || !strings.Contains(message, test.want) {
				t.Errorf("the panic says %q, want it to name %q", message, test.want)
			}
		})
	}
	for name, data := range map[string][]byte{"not gzip": []byte("not gzip"), "not JSON": []byte("{")} {
		t.Run(name, func(t *testing.T) {
			if message := loadPanic(t, data); !strings.Contains(message, "country names are corrupt") {
				t.Errorf("the panic says %q, want it to say the bundle is corrupt", message)
			}
		})
	}
}

// bundleOf gzips the JSON of raw, as the generator writes the bundle.
func bundleOf(t *testing.T, raw map[string][][]string) []byte {
	t.Helper()
	text, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if _, err := writer.Write(text); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// loadPanic reads data as the bundle and returns the message of the panic it causes.
func loadPanic(t *testing.T, data []byte) (message string) {
	t.Helper()
	before := bundle
	bundle = data
	defer func() { bundle = before }()
	defer func() {
		if recovered := recover(); recovered != nil {
			message, _ = recovered.(string)
		}
	}()
	loadTables()
	t.Fatal("the bundle was read")
	return ""
}
