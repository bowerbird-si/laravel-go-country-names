package countrynames_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-country-names"
	"github.com/bowerbird-si/laravel-go-country-names/internal/fixtures"
)

// The shared PHP fixtures live in testdata/conformance, copied from their owner by
// `scripts/kit parity sync`. PHP is the oracle: every case here compares the port's answer with
// what the pinned PHP package produced, and a failure names the case.
const fixturesDir = "testdata/conformance"

// fixtureCount is the number of cases the owner counts, in parity.toml.
const fixtureCount = 501

// compare is one test's record of the fixture cases it has compared, so that each test can say
// it compared a whole group and none is left out. Every comparison is counted for the whole
// package: a case that is compared again fails the test that does it, and TestMain fails a full
// run when a case was compared by no test.
type compare struct {
	t     *testing.T
	cases fixtures.Set
	ids   map[string]bool
}

func newCompare(t *testing.T) *compare {
	t.Helper()
	return &compare{t: t, cases: fixtures.Load(t, fixturesDir), ids: map[string]bool{}}
}

// claim records that this test compared a case.
func (c *compare) claim(id string) {
	c.t.Helper()
	c.ids[id] = true
	claims.Lock()
	defer claims.Unlock()
	seen := claims.byCase[id]
	if seen.times > 0 {
		if seen.test != c.t.Name() {
			c.t.Errorf("case %s is compared by %s and by %s", id, seen.test, c.t.Name())
		} else {
			c.t.Errorf("case %s is compared twice by %s", id, c.t.Name())
		}
	}
	claims.byCase[id] = comparison{test: c.t.Name(), times: seen.times + 1}
}

// get is the value of a case.
func (c *compare) get(id string) any {
	c.t.Helper()
	c.claim(id)
	return c.cases.Get(c.t, id)
}

// equal fails the test when the port's answer differs from the case's value.
func (c *compare) equal(id string, got any) {
	c.t.Helper()
	fixtures.Equal(c.t, got, c.get(id), id)
}

// outcome compares the port's answer with the value of a case that PHP recorded as an outcome:
// an object with "ok": true holds the value under "value".
func (c *compare) outcome(id string, got any) {
	c.t.Helper()
	php := c.get(id)
	if object := fixtures.Object(php); object != nil {
		php = object["value"]
	}
	fixtures.Equal(c.t, got, php, id)
}

// want fails the test unless exactly n cases were compared.
func (c *compare) want(n int) {
	c.t.Helper()
	if len(c.ids) != n {
		c.t.Errorf("compared %d fixture cases, want %d", len(c.ids), n)
	}
}

// comparison is one comparison of a fixture case: the test that made it and how many were made.
type comparison struct {
	test  string
	times int
}

// claims is every comparison of a fixture case the tests of this package have made.
var claims = struct {
	sync.Mutex
	byCase map[string]comparison
}{byCase: map[string]comparison{}}

// TestMain runs the tests. A full run is then held to the package's word: the tests compare
// every fixture case, and each exactly once. A run that selects its tests, with -run or -skip,
// is left to the tests that ran.
func TestMain(m *testing.M) {
	code := m.Run()
	if !fullRun() {
		os.Exit(code)
	}
	set, err := fixtures.All(fixturesDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "the fixtures:", err)
		os.Exit(1)
	}
	claims.Lock()
	defer claims.Unlock()
	missing, extra := 0, 0
	for id := range set {
		if _, ok := claims.byCase[id]; !ok {
			missing++
			if missing <= 5 {
				fmt.Fprintf(os.Stderr, "no test compares the case %s\n", id)
			}
		}
	}
	for id := range claims.byCase {
		if _, ok := set[id]; !ok {
			extra++
			if extra <= 5 {
				fmt.Fprintf(os.Stderr, "a test compares %s, which isn't a case of the fixtures\n", id)
			}
		}
	}
	switch {
	case missing > 0:
		fmt.Fprintf(os.Stderr, "%d of %d fixture cases are compared by no test\n", missing, len(set))
		code = 1
	case extra > 0:
		fmt.Fprintf(os.Stderr, "%d compared cases aren't in the fixtures\n", extra)
		code = 1
	case len(set) != fixtureCount:
		fmt.Fprintf(os.Stderr, "the fixtures hold %d cases, want %d\n", len(set), fixtureCount)
		code = 1
	}
	os.Exit(code)
}

// fullRun says whether every test runs: no pattern selects them with -run or leaves them out
// with -skip.
func fullRun() bool {
	for _, name := range []string{"test.run", "test.skip"} {
		if selected := flag.Lookup(name); selected != nil && selected.Value.String() != "" {
			return false
		}
	}
	return true
}

// The fixtures are the format this runner reads, and there are as many as the owner counts.
func TestConformanceManifest(t *testing.T) {
	set, err := fixtures.All(fixturesDir)
	if err != nil {
		t.Fatal(err)
	}
	manifest := fixtures.Object(fixtures.Decode(t, fixtures.Read(t, fixturesDir, "manifest.json"), "manifest.json"))
	if manifest["format_version"] != float64(1) {
		t.Fatalf("the fixtures are format version %v; this runner reads version 1", manifest["format_version"])
	}
	if float64(len(set)) != manifest["cases"] {
		t.Errorf("the fixtures hold %d cases by id; manifest.json says %v", len(set), manifest["cases"])
	}
}

// rows gives a list as the fixtures hold one: [locale, [code, native, localized]] rows, in their
// order. An empty list is [].
func rows(list []countrynames.Country) []any {
	out := make([]any, len(list))
	for i, c := range list {
		out[i] = []any{c.Locale, []any{c.Code, c.Native, c.Localized}}
	}
	return out
}

// countryValues are the three values of PHP's CountryData: what its toArray() gives.
type countryValues struct {
	Code      string `json:"code"`
	Native    string `json:"native"`
	Localized string `json:"localized"`
}

// values gives a country as the fixtures hold one of the collection, and null for none.
func values(c countrynames.Country, ok bool) any {
	if !ok {
		return nil
	}
	return countryValues{Code: c.Code, Native: c.Native, Localized: c.Localized}
}

// idsOf lists the cases of set that keep accepts, in id order.
func idsOf(set fixtures.Set, keep func(id string) bool) []string {
	var ids []string
	for id := range set {
		if keep(id) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// isSweep says whether id is a case of countries.jsonl: countries:<display locale>:<sort>.
func isSweep(id string) bool {
	return strings.HasPrefix(id, "countries:") && strings.Count(id, ":") == 2
}

// displayOf gives the display locale of a sweep id.
func displayOf(id string) string {
	return id[len("countries:"):strings.LastIndex(id, ":")]
}

// sweepCases are the cases of the sweep that end in suffix, in id order.
func sweepCases(set fixtures.Set, suffix string) []string {
	return idsOf(set, func(id string) bool { return isSweep(id) && strings.HasSuffix(id, suffix) })
}

// sortOf gives the sort a fixture names: none, key or value.
func sortOf(name string) countrynames.SortBy {
	switch name {
	case "key":
		return countrynames.SortByKey
	case "value":
		return countrynames.SortByValue
	}
	return countrynames.SortByNone
}

// position gives where a locale comes in a list, and -1 when it isn't in it.
func position(list []countrynames.Country, locale string) int {
	return slices.IndexFunc(list, func(c countrynames.Country) bool { return c.Locale == locale })
}

// Every data file, in the order of the file and sorted by locale: countries:<display>:<none | key>.
func TestNamesMatchTheFixtures(t *testing.T) {
	c := newCompare(t)
	for _, id := range append(sweepCases(c.cases, ":none"), sweepCases(c.cases, ":key")...) {
		name := strings.TrimPrefix(id[strings.LastIndex(id, ":"):], ":")
		c.equal(id, rows(countrynames.Names(displayOf(id), sortOf(name))))
	}
	c.want(2 * 130)
}

// countries:<display>:value. PHP asks sortBy('name') for rows that have no name, so its list
// keeps the order of the file; the port sorts by the localized name, stably, by bytes.
func TestSortByValueSortsByTheLocalizedName(t *testing.T) {
	c := newCompare(t)
	for _, id := range sweepCases(c.cases, ":value") {
		display := displayOf(id)
		file := countrynames.Names(display, countrynames.SortByNone)
		// The port's order of the file is PHP's value order.
		c.equal(id, rows(file))

		sorted := countrynames.Names(display, countrynames.SortByValue)
		locales := make([]string, len(sorted))
		for i, country := range sorted {
			locales[i] = country.Locale
		}
		inFile := make([]string, len(file))
		for i, country := range file {
			inFile[i] = country.Locale
		}
		slices.Sort(locales)
		slices.Sort(inFile)
		if !slices.Equal(locales, inFile) {
			t.Errorf("case %s: the sorted list holds other countries than the file", id)
		}
		for i := 1; i < len(sorted); i++ {
			a, b := sorted[i-1], sorted[i]
			if a.Localized > b.Localized {
				t.Errorf("case %s: %s comes after %s, and %s sorts after %s by bytes", id, a.Locale, b.Locale, a.Localized, b.Localized)
			}
			if a.Localized == b.Localized && position(file, a.Locale) >= position(file, b.Locale) {
				t.Errorf("case %s: %s and %s share a name, and the order of the file puts %s first", id, a.Locale, b.Locale, b.Locale)
			}
		}
	}
	c.want(130)
}

// countries:get:<input>:<sort> for every input but a path: null, an empty and a "0" locale, an
// unknown, an upper-case and the native locale, and backed enums, whose value PHP reads.
func TestNamesMatchTheInputs(t *testing.T) {
	c := newCompare(t)
	inputs := map[string]string{
		"null": "", "empty": "", "zero": "0", "en": "en", "upper": "FR", "native": "_native",
		"unknown": "qwerty", "enum-fr": "fr", "enum-other": "fr", "enum-nowhere": "zz", "enum-zero": "0", "enum-one": "1",
	}
	for input, display := range inputs {
		for _, name := range []string{"none", "key"} {
			c.equal("countries:get:"+input+":"+name, rows(countrynames.Names(display, sortOf(name))))
		}
		// PHP's Value order is the order of the file: the port's order for None.
		c.equal("countries:get:"+input+":value", rows(countrynames.Names(display, countrynames.SortByNone)))
	}
	c.want(12 * 3)
}

// countries:get:path* and countries:get:path-is-english, path-root-is-french. PHP joins the
// locale into the path of a data file, so ../data/en reads the English file. The names are in
// the binary: a path-like locale is an unknown one, and gives the default list.
func TestAPathLikeLocaleDiffersFromPHP(t *testing.T) {
	c := newCompare(t)
	// Each path, the locale it reads in PHP, and the country of de in that file.
	paths := []struct{ id, locale, germany string }{
		{"path", "../data/en", `["DE","Deutschland","Germany"]`},
		{"path-native", "_native/../fr", `["DE","Deutschland","Deutschland"]`},
		{"path-root", "/../data/fr", `["DE","Deutschland","Allemagne"]`},
	}
	for _, path := range paths {
		for _, name := range []string{"none", "key", "value"} {
			id := "countries:get:" + path.id + ":" + name
			php := fixtures.List(c.get(id))
			germany := ""
			for _, row := range php {
				if pair := fixtures.List(row); len(pair) == 2 && fixtures.String(pair[0]) == "de" {
					germany = fixtures.Show(pair)
				}
			}
			if want := `["de",` + path.germany + `]`; germany != want {
				t.Errorf("case %s: PHP names de as %s, want %s: the path reads the file of %s", id, germany, want, path.locale)
			}
			// The port has no files: a path is an unknown locale, and gives the default list.
			ours := fixtures.JSON(t, rows(countrynames.Names(path.locale, sortOf(name))))
			if fallback := fixtures.JSON(t, rows(countrynames.Names("zz", sortOf(name)))); !reflect.DeepEqual(ours, fallback) {
				t.Errorf("case %s: the port gives %s for %s, want the default list", id, fixtures.Show(ours), path.locale)
			}
		}
	}
	// PHP's path list equals the list of the locale it reads; the port's default list is neither.
	for id, display := range map[string]string{"countries:get:path-is-english": "en", "countries:get:path-root-is-french": "fr"} {
		c.equal(id, !reflect.DeepEqual(rows(countrynames.Names("", countrynames.SortByNone)), rows(countrynames.Names(display, countrynames.SortByNone))))
	}
	c.want(3*3 + 2)
}

// countries:default-fr:*: CountryNames::$default set to fr before the call.
func TestADefaultOfItsOwnMatchesPHP(t *testing.T) {
	c := newCompare(t)
	for input, display := range map[string]string{"null": "", "unknown": "qwerty", "empty": "", "native": "_native"} {
		c.equal("countries:default-fr:"+input, rows(countrynames.NamesWithDefault("fr", display, countrynames.SortByNone)))
	}
	c.equal("countries:default-fr:null-key", rows(countrynames.NamesWithDefault("fr", "", countrynames.SortByKey)))
	// A display locale with a list still gives its own.
	if !reflect.DeepEqual(countrynames.NamesWithDefault("fr", "de", countrynames.SortByNone), countrynames.Names("de", countrynames.SortByNone)) {
		t.Error("with the default fr, de doesn't give its own list")
	}
	c.want(5)
}

// countries:default-missing:*. PHP passes false where load() expects a path, a TypeError. The
// port gives an empty list; a display locale with a list still gives its own.
func TestADefaultWithoutAListDiffersFromPHP(t *testing.T) {
	c := newCompare(t)
	for _, id := range []string{"countries:default-missing:null", "countries:default-missing:unknown"} {
		php := fixtures.Object(c.get(id))
		if php["ok"] != false || php["error"] != "TypeError" {
			t.Errorf("case %s: PHP gives %v, want the TypeError of a default without data", id, php)
		}
	}
	for _, display := range []string{"", "qwerty"} {
		if list := countrynames.NamesWithDefault("nowhere", display, countrynames.SortByNone); len(list) != 0 {
			t.Errorf("a default without a list gives %d countries for %q, want none", len(list), display)
		}
	}
	if _, ok := countrynames.CountryOfWithDefault("nowhere", "de", ""); ok {
		t.Error("a default without a list gives de a country, want none")
	}
	c.outcome("countries:default-missing:en", len(countrynames.NamesWithDefault("nowhere", "en", countrynames.SortByNone)))
	c.want(3)
}

// countries:lookup:<display>:<sort>:<locale>: get($display, $sortBy)->get($locale) in PHP.
func TestOneCountryMatchesPHP(t *testing.T) {
	c := newCompare(t)
	for _, name := range []string{"none", "key", "value"} {
		for _, locale := range []string{"de", "de_CH"} {
			id := "countries:lookup:fr:" + name + ":" + locale
			c.equal(id, values(countrynames.CountryOf(locale, "fr")))
		}
	}
	c.equal("countries:lookup:fr:none:unknown", values(countrynames.CountryOf("zz", "fr")))
	c.equal("countries:lookup:fr:none:upper", values(countrynames.CountryOf("DE", "fr")))
	c.equal("countries:lookup:default:none:de", values(countrynames.CountryOf("de", "")))
	c.equal("countries:lookup:default:none:en", values(countrynames.CountryOf("en", "")))
	c.want(10)
}

// countries:data:* and the cases about PHP's types. A CountryData built by hand holds its three
// values; a Country carries its locale beside them, which is the key of PHP's collection.
func TestCountryRowsMatchPHP(t *testing.T) {
	c := newCompare(t)
	built := countrynames.Country{Locale: "fr", Code: "FR", Native: "France", Localized: "Frankreich"}
	c.equal("countries:data:to-array", values(built, true))
	c.equal("countries:data:properties", values(built, true))
	encoded, err := json.Marshal(values(built, true))
	if err != nil {
		t.Fatal(err)
	}
	c.equal("countries:data:json", string(encoded))
	germany, _ := countrynames.CountryOf("de", "fr")
	c.equal("countries:data:collection", values(germany, true))
	first := countrynames.Names("fr", countrynames.SortByKey)[0]
	c.equal("countries:data:first", values(first, true))
	if encoded, err := json.Marshal(first); err != nil {
		t.Fatal(err)
	} else if !strings.HasPrefix(string(encoded), `{"locale":"af","code":"ZA"`) {
		t.Errorf("a Country marshals to %s, want its locale and code first", encoded)
	}
	c.equal("countries:get:json-object", true)
	c.equal("countries:get:count", len(countrynames.Names("", countrynames.SortByNone)))
	c.equal("countries:get:default-is-not-english", reflect.DeepEqual(rows(countrynames.Names("", countrynames.SortByNone)), rows(countrynames.Names("en", countrynames.SortByNone))))

	// PHP's types have no counterpart: get() gives a Collection of Arrayable CountryData, and it
	// throws a TypeError for a locale of another type. The port gives a []Country of values, and
	// its argument is a string.
	list := countrynames.Names("", countrynames.SortByNone)
	if reflect.TypeOf(list).String() != "[]countrynames.Country" || reflect.TypeOf(list[0]) != reflect.TypeOf(countrynames.Country{}) {
		t.Errorf("Names gives %T, want []countrynames.Country", list)
	}
	for id, class := range map[string]string{
		"countries:get:class":      `Illuminate\Support\Collection`,
		"countries:get:item-class": `LaravelLang\NativeCountryNames\Data\CountryData`,
	} {
		if got := fixtures.String(c.get(id)); got != class {
			t.Errorf("case %s: PHP's get() gives a %s, want %s; the port gives a slice of values", id, got, class)
		}
	}
	if interfaces := fixtures.Object(c.get("countries:get:item-interfaces")); len(interfaces) != 1 || interfaces["Illuminate\\Contracts\\Support\\Arrayable"] == nil {
		t.Errorf("case countries:get:item-interfaces: PHP's CountryData implements %s, want Arrayable alone; the port's Country has fields and no toArray()", fixtures.Show(interfaces))
	}
	for _, id := range []string{"countries:input:int", "countries:input:array"} {
		if php := fixtures.Object(c.get(id)); php["ok"] != false || php["error"] != "TypeError" {
			t.Errorf("case %s: PHP gives %s for a locale of another type, want a TypeError; the port's argument is a string, so no other type compiles", id, fixtures.Show(php))
		}
	}
	c.want(13)
}

// countries:sort-by-*. SortBy keeps PHP's numbers and names, its cases are in PHP's order, and
// the zero value is None.
func TestSortByMatchesPHP(t *testing.T) {
	c := newCompare(t)
	var cases [][]any
	for _, s := range countrynames.SortByCases() {
		cases = append(cases, []any{s.String(), int(s)})
	}
	c.equal("countries:sort-by-cases", cases)
	c.equal("countries:sort-by-default", int(countrynames.SortByNone))
	c.equal("countries:sort-by-is-backed", int(countrynames.SortByKey) == 1 && int(countrynames.SortByValue) == 2)
	for value, want := range map[int]countrynames.SortBy{0: countrynames.SortByNone, 1: countrynames.SortByKey, 2: countrynames.SortByValue} {
		if got, err := countrynames.SortByFrom(value); err != nil || got != want {
			t.Errorf("SortByFrom(%d) gives %v, %v; want %v", value, got, err, want)
		}
		if got, ok := countrynames.ParseSortBy(value); !ok || got != want {
			t.Errorf("ParseSortBy(%d) gives %v, %v; want %v", value, got, ok, want)
		}
	}
	for _, value := range []int{-1, 3, 100} {
		if got, err := countrynames.SortByFrom(value); got != 0 || err == nil {
			t.Errorf("SortByFrom(%d) gives %v, %v; want an error", value, got, err)
		} else if _, ok := countrynames.ParseSortBy(value); ok {
			t.Errorf("ParseSortBy(%d) gives a case, want none", value)
		}
	}
	if countrynames.SortBy(7).String() != "SortBy(7)" {
		t.Errorf("a value that is no case is named %q", countrynames.SortBy(7))
	}
	c.want(3)
}

// countries:enum-*: the Locale enum of laravel-lang/locale-list names every locale that has a
// country, and every data file but _native is one of them.
func TestTheLocalesAreTheCasesOfTheLocaleList(t *testing.T) {
	c := newCompare(t)
	locales := append([]string(nil), countrynames.Locales()...)
	slices.Sort(locales)
	enum := fixtures.List(c.get("countries:enum-values"))
	codes := make([]string, len(enum))
	for i, code := range enum {
		codes[i] = fixtures.String(code)
	}
	// PHP lists them in the order it declares the cases; the order of the files is another.
	slices.SortFunc(enum, func(a, b any) int { return strings.Compare(fixtures.String(a), fixtures.String(b)) })
	fixtures.Equal(t, locales, enum, "countries:enum-values")
	c.equal("countries:enum-without-file", missing(codes, locales))
	c.equal("countries:file-without-enum", missing(displays(c.cases), codes))
	if !slices.Contains(countrynames.Locales(), "fr") || len(countrynames.Locales()) != 129 {
		t.Errorf("Locales gives %d locales and fr is %v among them", len(countrynames.Locales()), slices.Contains(countrynames.Locales(), "fr"))
	}
	if got := fixtures.String(c.get("countries:enum-fr")); got != "fr" {
		t.Errorf("case countries:enum-fr: PHP's Locale::from('fr') gives %s, want fr", got)
	}
	c.want(4)
}

// missing gives the values of values that aren't in known.
func missing(values, known []string) []any {
	var out []any
	for _, value := range values {
		if !slices.Contains(known, value) {
			out = append(out, value)
		}
	}
	if out == nil {
		return []any{}
	}
	return out
}

// displays gives the display locales of the sweep, without _native.
func displays(set fixtures.Set) []string {
	var out []string
	for _, id := range sweepCases(set, ":none") {
		if display := displayOf(id); display != countrynames.NativeDisplay {
			out = append(out, display)
		}
	}
	return out
}

// countries:path-*, countries:filesystem-* and countries:arr-*: PHP's helpers find, read, write
// and sort the package's files. The names are in the binary, so the port has none of them; these
// cases record what PHP does, and the port where its calls take over.
func TestTheHelpersDifferFromPHP(t *testing.T) {
	c := newCompare(t)
	// Path::exists($locale) asks whether a data file exists; for the port, whether a display
	// locale has a list of its own, with fr as the default.
	has := func(display string) bool {
		return !reflect.DeepEqual(rows(countrynames.NamesWithDefault("fr", display, countrynames.SortByNone)), rows(countrynames.NamesWithDefault("fr", "zz", countrynames.SortByNone)))
	}
	// Each code PHP asks about, and the locale the port looks up for it.
	asked := map[string]string{"en": "en", "_native": "_native", "unknown": "qwerty", "": "", "0": "0", "upper": "FR"}
	for _, code := range []string{"en", "_native", "unknown", "", "0", "upper"} {
		c.equal("countries:path-exists:"+code, []any{has(asked[code]), has(asked[code])})
	}
	c.equal("countries:path-exists:../data/en", []any{true, true})
	if has("../data/en") {
		t.Error("the port finds a list for the path ../data/en, as PHP finds the English file; want none")
	}
	c.equal("countries:path-resolve-real", "<package>/data/en.json")
	c.equal("countries:path-resolve-plain", "<package>/src/Helpers/../../data/en.json")
	c.equal("countries:path-resolve-unknown", false)

	// Filesystem::load() reads a file; the port reads the bundle.
	c.equal("countries:filesystem-load-missing", rows(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)))
	if php := fixtures.Object(c.get("countries:filesystem-load-directory")); php["ok"] != false || php["error"] != `DragonCode\Support\Exceptions\FileNotFoundException` {
		t.Errorf("case countries:filesystem-load-directory: PHP gives %s, want its FileNotFoundException", fixtures.Show(php))
	}
	c.equal("countries:filesystem-load-native", len(countrynames.Names(countrynames.NativeDisplay, countrynames.SortByNone)))
	english, _ := countrynames.CountryOf("fr", "en")
	c.equal("countries:filesystem-load-row", values(english, true))
	store := fixtures.Object(c.get("countries:filesystem-store"))
	if store["ok"] != false || store["error"] != "Error" {
		t.Errorf("case countries:filesystem-store: PHP gives %v, want the Error of a missing dependency", store)
	}

	// Arr::ksort() orders by key, by bytes; so does SortByKey.
	c.equal("countries:arr-ksort", [][]any{{"a", "10"}, {"b", "2"}, {"c", "x"}})
	keys := make([]string, len(countrynames.Locales()))
	for i, locale := range countrynames.Names("", countrynames.SortByKey) {
		keys[i] = locale.Locale
	}
	if !slices.IsSorted(keys) {
		t.Error("SortByKey doesn't order the locales by bytes")
	}
	// Arr::sort() compares names by bytes, as the port's SortByValue does: Zimbabwe before Éthiopie.
	c.equal("countries:arr-sort-bytes-not-letters", []string{"z", "e"})
	french := countrynames.Names("fr", countrynames.SortByValue)
	if position(french, "sn") < 0 || position(french, "am") < 0 || position(french, "sn") > position(french, "am") {
		t.Errorf("in French by name, sn comes at %d and am at %d; want Zimbabwe before Éthiopie, by bytes", position(french, "sn"), position(french, "am"))
	}
	// Arr::sortBy() and Arr::sort() sort rows by a name field they don't have: nothing moves.
	c.equal("countries:arr-sort-rows-without-name", [][]any{{"b", map[string]any{"code": "DE"}}, {"a", map[string]any{"code": "FR"}}})
	c.equal("countries:arr-sort-keeps-equal-in-file-order", []string{"c", "b", "a"})
	c.equal("countries:arr-sort-by-none", [][]any{{"b", "2"}, {"a", "10"}, {"c", "x"}})
	c.equal("countries:arr-sort-by-key", [][]any{{"a", "10"}, {"b", "2"}, {"c", "x"}})
	c.equal("countries:arr-sort-by-value", [][]any{{"b", "2"}, {"a", "10"}, {"c", "x"}})
	c.equal("countries:arr-sort", c.cases.Get(t, "countries:arr-sort-named-by-value"))
	c.equal("countries:arr-sort-named-by-none", [][]any{{"b", map[string]any{"code": "DE", "name": "Germany"}}, {"a", map[string]any{"code": "FR", "name": "France"}}, {"c", map[string]any{"code": "BE", "name": "Belgium"}}})
	c.equal("countries:arr-sort-named-by-key", [][]any{{"a", map[string]any{"code": "FR", "name": "France"}}, {"b", map[string]any{"code": "DE", "name": "Germany"}}, {"c", map[string]any{"code": "BE", "name": "Belgium"}}})
	c.equal("countries:arr-sort-named-by-value", [][]any{{"c", map[string]any{"code": "BE", "name": "Belgium"}}, {"a", map[string]any{"code": "FR", "name": "France"}}, {"b", map[string]any{"code": "DE", "name": "Germany"}}})
	c.want(7 + 3 + 5 + 11)
}
