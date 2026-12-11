package countrynames_test

import (
	"encoding/json"
	"errors"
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
// `scripts/kit parity sync`. PHP is the oracle: every case here is accounted for once, and a
// failure names the case.
//
// A case is one of two things, and each test says how many it took of each:
//
//   - a replay: the port's answer is compared with what PHP answered, through the package's
//     public API;
//   - an observation: what PHP does for an ability the port doesn't have, or where it differs on
//     purpose (the diverged rows of parity.toml). The port's own answer is checked beside it.
const fixturesDir = "testdata/conformance"

// The numbers the owner counts: the cases, and how this runner takes them.
const (
	fixtureCount  = 501
	replayedCount = 463
	observedCount = 38
)

// compare is one test's record of the fixture cases it took. Every case is counted for the whole
// package: a case that is taken again fails the test that does it, and TestMain fails a full run
// when a case was taken by no test.
type compare struct {
	t     *testing.T
	cases fixtures.Set
	// replayed are the cases whose value was compared with the port's answer.
	replayed map[string]bool
	// observed are the cases that record what PHP does where the port has no counterpart, or
	// differs on purpose.
	observed map[string]bool
}

func newCompare(t *testing.T) *compare {
	t.Helper()
	return &compare{t: t, cases: fixtures.Load(t, fixturesDir), replayed: map[string]bool{}, observed: map[string]bool{}}
}

// take records that this test took a case.
func (c *compare) take(taken map[string]bool, id string, observed bool) {
	c.t.Helper()
	taken[id] = true
	claims.Lock()
	defer claims.Unlock()
	seen := claims.byCase[id]
	if seen.times > 0 {
		if seen.test != c.t.Name() {
			c.t.Errorf("case %s is taken by %s and by %s", id, seen.test, c.t.Name())
		} else {
			c.t.Errorf("case %s is taken twice by %s", id, c.t.Name())
		}
	}
	claims.byCase[id] = comparison{test: c.t.Name(), times: seen.times + 1, observed: observed}
}

// replay is the value of a case the port's answer is compared with.
func (c *compare) replay(id string) any {
	c.t.Helper()
	c.take(c.replayed, id, false)
	return c.cases.Get(c.t, id)
}

// observe is the value of a case that records what PHP does where the port has no counterpart.
func (c *compare) observe(id string) any {
	c.t.Helper()
	c.take(c.observed, id, true)
	return c.cases.Get(c.t, id)
}

// equal fails the test when the port's answer differs from the case's value.
func (c *compare) equal(id string, got any) {
	c.t.Helper()
	fixtures.Equal(c.t, got, c.replay(id), id)
}

// outcome compares the port's answer with the value of a case that PHP recorded as an outcome:
// an object with "ok": true holds the value under "value".
func (c *compare) outcome(id string, got any) {
	c.t.Helper()
	php := c.replay(id)
	if object := fixtures.Object(php); object != nil {
		php = object["value"]
	}
	fixtures.Equal(c.t, got, php, id)
}

// values gives a country through its public JSON form, without the locale that is the key of
// PHP's collection, and null for none.
func (c *compare) values(country countrynames.Country, ok bool) any {
	c.t.Helper()
	if !ok {
		return nil
	}
	object := fixtures.Object(fixtures.JSON(c.t, country))
	delete(object, "locale")
	return object
}

// want fails the test unless exactly n cases were replayed and m observed.
func (c *compare) want(n, m int) {
	c.t.Helper()
	if len(c.replayed) != n || len(c.observed) != m {
		c.t.Errorf("replayed %d and observed %d fixture cases, want %d and %d", len(c.replayed), len(c.observed), n, m)
	}
}

// comparison is one taking of a fixture case: the test that made it, how many were made, and
// whether it was an observation.
type comparison struct {
	test     string
	times    int
	observed bool
}

// claims is every taking of a fixture case the tests of this package have made.
var claims = struct {
	sync.Mutex
	byCase map[string]comparison
}{byCase: map[string]comparison{}}

// TestMain runs the tests. A full run is then held to the package's word: the tests take every
// fixture case, each exactly once, as many replays and observations as the package says. A run
// that selects its tests, with -run or -skip, is left to the tests that ran.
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
	missing, extra, replays, observations := 0, 0, 0, 0
	for id := range set {
		if _, ok := claims.byCase[id]; !ok {
			missing++
			if missing <= 5 {
				fmt.Fprintf(os.Stderr, "no test takes the case %s\n", id)
			}
		}
	}
	for id, taken := range claims.byCase {
		if _, ok := set[id]; !ok {
			extra++
			if extra <= 5 {
				fmt.Fprintf(os.Stderr, "a test takes %s, which isn't a case of the fixtures\n", id)
			}
			continue
		}
		if taken.observed {
			observations++
		} else {
			replays++
		}
	}
	switch {
	case missing > 0:
		fmt.Fprintf(os.Stderr, "%d of %d fixture cases are taken by no test\n", missing, len(set))
		code = 1
	case extra > 0:
		fmt.Fprintf(os.Stderr, "%d taken cases aren't in the fixtures\n", extra)
		code = 1
	case len(set) != fixtureCount:
		fmt.Fprintf(os.Stderr, "the fixtures hold %d cases, want %d\n", len(set), fixtureCount)
		code = 1
	case replays != replayedCount || observations != observedCount:
		fmt.Fprintf(os.Stderr, "%d cases were replayed and %d observed, want %d and %d\n", replays, observations, replayedCount, observedCount)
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

// byLocale gives the rows of a list ordered by locale, so that two lists of the same rows
// compare whatever their order.
func byLocale(t *testing.T, list []any) []any {
	t.Helper()
	ordered := slices.Clone(list)
	slices.SortFunc(ordered, func(a, b any) int {
		return strings.Compare(fixtures.String(fixtures.List(a)[0]), fixtures.String(fixtures.List(b)[0]))
	})
	return ordered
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

// Every data file, in the order of the file and sorted by locale: countries:<display>:<none | key>.
func TestNamesMatchTheFixtures(t *testing.T) {
	c := newCompare(t)
	for _, id := range append(sweepCases(c.cases, ":none"), sweepCases(c.cases, ":key")...) {
		name := strings.TrimPrefix(id[strings.LastIndex(id, ":"):], ":")
		c.equal(id, rows(countrynames.Names(displayOf(id), sortOf(name))))
	}
	c.want(2*130, 0)
}

// countries:<display>:value. PHP asks sortBy('name') for rows that have no name, so its list
// keeps the order of the file; the port sorts by the localized name, stably, by bytes. Its sorted
// list holds PHP's complete rows.
func TestSortByValueSortsByTheLocalizedName(t *testing.T) {
	c := newCompare(t)
	for _, id := range sweepCases(c.cases, ":value") {
		display := displayOf(id)
		php := fixtures.List(c.replay(id))
		// The port's order of the file is PHP's value order.
		fixtures.Equal(t, rows(countrynames.Names(display, countrynames.SortByNone)), php, id)

		file := countrynames.Names(display, countrynames.SortByNone)
		sorted := countrynames.Names(display, countrynames.SortByValue)
		// The same countries, codes and names as PHP's, in the order of the names.
		fixtures.Equal(t, byLocale(t, fixtures.List(fixtures.JSON(t, rows(sorted)))), byLocale(t, php), id)
		if !slices.Equal(slices.Sorted(slices.Values(localesOf(sorted))), slices.Sorted(slices.Values(localesOf(file)))) {
			t.Errorf("case %s: the sorted list holds other locales than the file", id)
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
	c.want(130, 0)
}

// localesOf lists the locales of a list, in its order.
func localesOf(list []countrynames.Country) []string {
	locales := make([]string, len(list))
	for i, country := range list {
		locales[i] = country.Locale
	}
	return locales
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
	c.want(12*3, 0)
}

// A NUL byte in the locale. PHP resolves the locale into a file path, and realpath() throws a
// ValueError for a string with a NUL byte. The fixtures hold no such case; the port has no path,
// so a NUL byte makes a locale an unknown one.
func TestANulByteGivesTheDefaultList(t *testing.T) {
	fallback := rows(countrynames.Names("", countrynames.SortByNone))
	for _, locale := range []string{"fr\x00", "../data/en\x00", "\x00", "f\x00r", "de\x00"} {
		if got := rows(countrynames.Names(locale, countrynames.SortByNone)); !reflect.DeepEqual(fixtures.JSON(t, got), fixtures.JSON(t, fallback)) {
			t.Errorf("%q gives another list than the default; PHP throws a ValueError for it", locale)
		}
		if _, ok := countrynames.CountryOf(locale, "fr"); ok {
			t.Errorf("%q has a country in the French list, want none", locale)
		}
	}
}

// countries:get:path*, path-is-english and path-root-is-french. PHP joins the locale into the
// path of a data file, so ../data/en reads the English file. The names are in the binary: a
// path-like locale is an unknown one, and gives the default list. The cases record what PHP
// gives; the port's own answer is checked beside them.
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
			php := fixtures.List(c.observe(id))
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
	// PHP's path list is the list of the locale it reads; the port's default list is neither.
	for id, display := range map[string]string{"countries:get:path-is-english": "en", "countries:get:path-root-is-french": "fr"} {
		if php := fixtures.Bool(c.observe(id)); !php {
			t.Errorf("case %s: PHP gives %v, want true: its path list is the list of %s", id, php, display)
		}
		if reflect.DeepEqual(rows(countrynames.Names("", countrynames.SortByNone)), rows(countrynames.Names(display, countrynames.SortByNone))) {
			t.Errorf("case %s: the port's default list is the list of %s, so the path would go unnoticed", id, display)
		}
	}
	c.want(0, 3*3+2)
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
	c.want(5, 0)
}

// countries:default-missing:*. PHP passes false where load() expects a path, a TypeError. The
// port gives an empty list; a display locale with a list still gives its own.
func TestADefaultWithoutAListDiffersFromPHP(t *testing.T) {
	c := newCompare(t)
	for _, id := range []string{"countries:default-missing:null", "countries:default-missing:unknown"} {
		if php := fixtures.Object(c.observe(id)); php["ok"] != false || php["error"] != "TypeError" {
			t.Errorf("case %s: PHP gives %s, want the TypeError of a default without data", id, fixtures.Show(php))
		}
	}
	for id, display := range map[string]string{"countries:default-missing:null": "", "countries:default-missing:unknown": "qwerty"} {
		if list := countrynames.NamesWithDefault("nowhere", display, countrynames.SortByNone); len(list) != 0 {
			t.Errorf("case %s: a default without a list gives %d countries for %q, want none", id, len(list), display)
		}
	}
	if _, ok := countrynames.CountryOfWithDefault("nowhere", "de", ""); ok {
		t.Error("countries:default-missing:null: a default without a list gives de a country, want none")
	}
	c.outcome("countries:default-missing:en", len(countrynames.NamesWithDefault("nowhere", "en", countrynames.SortByNone)))
	c.want(1, 2)
}

// countries:lookup:<display>:<sort>:<locale>: get($display, $sortBy)->get($locale) in PHP.
func TestOneCountryMatchesPHP(t *testing.T) {
	c := newCompare(t)
	for _, name := range []string{"none", "key", "value"} {
		for _, locale := range []string{"de", "de_CH"} {
			id := "countries:lookup:fr:" + name + ":" + locale
			c.equal(id, c.values(countrynames.CountryOf(locale, "fr")))
		}
	}
	c.equal("countries:lookup:fr:none:unknown", c.values(countrynames.CountryOf("zz", "fr")))
	c.equal("countries:lookup:fr:none:upper", c.values(countrynames.CountryOf("DE", "fr")))
	c.equal("countries:lookup:default:none:de", c.values(countrynames.CountryOf("de", "")))
	c.equal("countries:lookup:default:none:en", c.values(countrynames.CountryOf("en", "")))
	c.want(10, 0)
}

// countries:data:* and the cases about PHP's types. The port's Country carries its three values
// and its locale, the key of PHP's collection; the rest records what PHP's types are.
func TestCountryRowsMatchPHP(t *testing.T) {
	c := newCompare(t)
	germany, _ := countrynames.CountryOf("de", "fr")
	c.equal("countries:data:collection", c.values(germany, true))
	c.equal("countries:data:first", c.values(countrynames.Names("fr", countrynames.SortByKey)[0], true))
	c.equal("countries:get:count", len(countrynames.Names("", countrynames.SortByNone)))
	c.equal("countries:get:default-is-not-english", reflect.DeepEqual(rows(countrynames.Names("", countrynames.SortByNone)), rows(countrynames.Names("en", countrynames.SortByNone))))

	// A CountryData built by hand holds its three values. A Country built by hand holds them
	// in its public JSON form, beside its locale.
	c.equal("countries:data:to-array", c.values(countrynames.Country{Locale: "fr", Code: "FR", Native: "France", Localized: "Frankreich"}, true))
	c.equal("countries:data:properties", c.values(countrynames.Country{Locale: "fr", Code: "FR", Native: "France", Localized: "Frankreich"}, true))

	// PHP's collection of Arrayable CountryData, as JSON, starts with the row of af. The port's
	// first row carries the same three values, beside its locale.
	encoded, err := json.Marshal(countrynames.Names("fr", countrynames.SortByKey)[0])
	if err != nil {
		t.Fatal(err)
	}
	first := fixtures.Object(fixtures.Decode(t, encoded, "the first row as JSON"))
	if want := map[string]any{"locale": "af", "code": "ZA", "native": "Suid-Afrika", "localized": "Afrique Du Sud"}; !reflect.DeepEqual(first, want) {
		t.Errorf("case countries:get:json-object: the port's first row is %s, want %s: PHP's three values for af beside its locale", fixtures.Show(first), fixtures.Show(want))
	}
	if php := fixtures.Bool(c.observe("countries:get:json-object")); !php {
		t.Error("case countries:get:json-object: PHP's JSON no longer starts with the row of af")
	}
	for id, class := range map[string]string{
		"countries:get:class":      `Illuminate\Support\Collection`,
		"countries:get:item-class": `LaravelLang\NativeCountryNames\Data\CountryData`,
	} {
		if got := fixtures.String(c.observe(id)); got != class {
			t.Errorf("case %s: PHP's get() gives a %s, want %s; the port gives a slice of values", id, got, class)
		}
	}
	if interfaces := fixtures.Object(c.observe("countries:get:item-interfaces")); len(interfaces) != 1 || interfaces["Illuminate\\Contracts\\Support\\Arrayable"] == nil {
		t.Errorf("case countries:get:item-interfaces: PHP's CountryData implements %s, want Arrayable alone; the port's Country has fields and no toArray()", fixtures.Show(interfaces))
	}
	if php := fixtures.String(c.observe("countries:data:json")); php != `{"code":"FR","native":"France","localized":"Frankreich"}` {
		t.Errorf("case countries:data:json: PHP's CountryData marshals to %s", php)
	}
	for _, id := range []string{"countries:input:int", "countries:input:array"} {
		if php := fixtures.Object(c.observe(id)); php["ok"] != false || php["error"] != "TypeError" {
			t.Errorf("case %s: PHP gives %s for a locale of another type, want a TypeError; the port's argument is a string, so no other type compiles", id, fixtures.Show(php))
		}
	}
	c.want(6, 7)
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
		_, err := countrynames.SortByFrom(value)
		if !errors.Is(err, countrynames.ErrUnknownSortBy) {
			t.Errorf("SortByFrom(%d) gives %v, want an error that matches ErrUnknownSortBy", value, err)
		}
		if got, ok := countrynames.ParseSortBy(value); ok {
			t.Errorf("ParseSortBy(%d) gives %v, want no case", value, got)
		}
	}
	if countrynames.SortBy(7).String() != "SortBy(7)" {
		t.Errorf("a value that is no case is named %q", countrynames.SortBy(7))
	}
	c.want(3, 0)
}

// countries:enum-*: the Locale enum of laravel-lang/locale-list names the same locales as the
// files, and every data file but _native is one of them. The port ships no Locale enum: that is
// the `locales.Locale` type of laravel-go-locales.
func TestTheLocalesAreTheCasesOfTheLocaleList(t *testing.T) {
	c := newCompare(t)
	locales := append([]string(nil), countrynames.Locales()...)
	slices.Sort(locales)
	enum := fixtures.List(c.replay("countries:enum-values"))
	codes := make([]string, len(enum))
	for i, code := range enum {
		codes[i] = fixtures.String(code)
	}
	slices.Sort(codes)
	// PHP lists them in the order it declares the cases; the order of the files is another.
	fixtures.Equal(t, locales, fixtures.JSON(t, codes), "countries:enum-values")
	c.equal("countries:enum-without-file", missing(codes, locales))
	c.equal("countries:file-without-enum", missing(displays(c.cases), codes))
	if !slices.Contains(countrynames.Locales(), "fr") || len(countrynames.Locales()) != 129 {
		t.Errorf("Locales gives %d locales and fr is %v among them", len(countrynames.Locales()), slices.Contains(countrynames.Locales(), "fr"))
	}
	if got := fixtures.String(c.observe("countries:enum-fr")); got != "fr" {
		t.Errorf("case countries:enum-fr: PHP's Locale::from('fr') gives %s, want fr", got)
	}
	c.want(3, 1)
}

// countries:path-*, countries:filesystem-* and countries:arr-*: PHP's helpers find, read, write
// and sort the package's files. The names are in the binary, so the port has none of them. Where
// the port answers the same question, its answer is replayed; the rest records what PHP does.
func TestTheHelpersDifferFromPHP(t *testing.T) {
	c := newCompare(t)
	// Path::exists($locale) asks whether a locale has a data file. For the port, whether a
	// display locale has a list of its own, with fr as the default.
	has := func(display string) bool {
		return !reflect.DeepEqual(rows(countrynames.NamesWithDefault("fr", display, countrynames.SortByNone)), rows(countrynames.NamesWithDefault("fr", "zz", countrynames.SortByNone)))
	}
	asked := map[string]string{"en": "en", "_native": "_native", "unknown": "qwerty", "": "", "0": "0", "upper": "FR"}
	for _, code := range []string{"en", "_native", "unknown", "", "0", "upper"} {
		c.equal("countries:path-exists:"+code, []any{has(asked[code]), has(asked[code])})
	}
	// A path is a file for PHP, and no locale for the port.
	if php := fixtures.List(c.observe("countries:path-exists:../data/en")); fixtures.Bool(php[0]) != true || has("../data/en") {
		t.Errorf("case countries:path-exists:../data/en: PHP says %s, and the port says the path %s a list", fixtures.Show(php), map[bool]string{true: "has", false: "has no"}[has("../data/en")])
	}
	for id, want := range map[string]any{
		"countries:path-resolve-real":    "<package>/data/en.json",
		"countries:path-resolve-plain":   "<package>/src/Helpers/../../data/en.json",
		"countries:path-resolve-unknown": false,
	} {
		if got := c.observe(id); !reflect.DeepEqual(got, want) {
			t.Errorf("case %s: PHP gives %s, want %v: Path::resolve() has no counterpart in the port", id, fixtures.Show(got), want)
		}
	}

	// Filesystem::load() reads a file: nothing for a missing path, 129 rows for the native file.
	c.equal("countries:filesystem-load-missing", rows(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)))
	c.equal("countries:filesystem-load-native", len(countrynames.Names(countrynames.NativeDisplay, countrynames.SortByNone)))
	english, _ := countrynames.CountryOf("fr", "en")
	c.equal("countries:filesystem-load-row", c.values(english, true))
	for id, want := range map[string]struct{ class string }{
		"countries:filesystem-load-directory": {`DragonCode\Support\Exceptions\FileNotFoundException`},
		"countries:filesystem-store":          {"Error"},
	} {
		if php := fixtures.Object(c.observe(id)); php["ok"] != false || php["error"] != want.class {
			t.Errorf("case %s: PHP gives %s, want its %s: the port reads and writes no file", id, fixtures.Show(php), want.class)
		}
	}

	// Arr's helpers sort any array PHP gives them. That is recorded here, and so is the part
	// the port's own sorts keep: keys by bytes, names by bytes, and rows without a name left in
	// the order of the array, which is why SortBy::Value moves nothing in PHP.
	for _, arr := range []struct{ id, php string }{
		{"countries:arr-ksort", `[["a","10"],["b","2"],["c","x"]]`},
		{"countries:arr-sort-by-none", `[["b","2"],["a","10"],["c","x"]]`},
		{"countries:arr-sort-by-key", `[["a","10"],["b","2"],["c","x"]]`},
		{"countries:arr-sort-by-value", `[["b","2"],["a","10"],["c","x"]]`},
		{"countries:arr-sort-named-by-none", `[["b",{"code":"DE","name":"Germany"}],["a",{"code":"FR","name":"France"}],["c",{"code":"BE","name":"Belgium"}]]`},
		{"countries:arr-sort-named-by-key", `[["a",{"code":"FR","name":"France"}],["b",{"code":"DE","name":"Germany"}],["c",{"code":"BE","name":"Belgium"}]]`},
		{"countries:arr-sort-named-by-value", `[["c",{"code":"BE","name":"Belgium"}],["a",{"code":"FR","name":"France"}],["b",{"code":"DE","name":"Germany"}]]`},
		{"countries:arr-sort", `[["c",{"code":"BE","name":"Belgium"}],["a",{"code":"FR","name":"France"}],["b",{"code":"DE","name":"Germany"}]]`},
		{"countries:arr-sort-rows-without-name", `[["b",{"code":"DE"}],["a",{"code":"FR"}]]`},
		{"countries:arr-sort-keeps-equal-in-file-order", `["c","b","a"]`},
		{"countries:arr-sort-bytes-not-letters", `["z","e"]`},
	} {
		if got := c.observe(arr.id); fixtures.Show(got) != arr.php {
			t.Errorf("case %s: PHP gives %s, want %s: the port has no helper for other arrays", arr.id, fixtures.Show(got), arr.php)
		}
	}
	// SortByKey orders the locales by bytes, as ksort() orders these keys.
	keys := make([]string, len(countrynames.Locales()))
	for i, country := range countrynames.Names("", countrynames.SortByKey) {
		keys[i] = country.Locale
	}
	if !slices.IsSorted(keys) {
		t.Error("countries:arr-ksort: SortByKey doesn't order the locales by bytes")
	}
	// SortByValue compares names by bytes, as Arr::sort() does: Zimbabwe before Éthiopie.
	french := countrynames.Names("fr", countrynames.SortByValue)
	if position(french, "sn") < 0 || position(french, "am") < 0 || position(french, "sn") > position(french, "am") {
		t.Errorf("case countries:arr-sort-bytes-not-letters: in French by name, sn comes at %d and am at %d; want Zimbabwe before Éthiopie, by bytes", position(french, "sn"), position(french, "am"))
	}
	c.want(9, 17)
}
