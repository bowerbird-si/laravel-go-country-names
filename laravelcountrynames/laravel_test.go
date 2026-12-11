package laravelcountrynames_test

import (
	"reflect"
	"testing"

	"github.com/bowerbird-si/laravel-go-country-names"
	"github.com/bowerbird-si/laravel-go-country-names/internal/fixtures"
	"github.com/bowerbird-si/laravel-go-country-names/laravelcountrynames"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

// The adapter against the same fixtures as the root package: through the provider and the
// helpers, in a Laravel for Go application. The fixtures live in the module's testdata.
//
// The root package owns the counted replay of the fixtures: its tests take each of the 501
// cases exactly once, 462 as replays and 39 as observations, and hold each case to one test.
// This package repeats 16 of those cases (20 comparisons) through the provider and the helpers,
// as an integration check of the adapter. They are not counted there, and a failure names the case.
const fixturesDir = "../testdata/conformance"

// application is an application of the project with the package installed in it, the variables
// of env in its environment, and configure applied to the package's settings.
func application(t *testing.T, env map[string]string, configure ...func(cfg *laravelcountrynames.Config, env *config.Env)) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelcountrynames.New(configure...)},
	}, laraveltest.Env(env))
}

// rows gives a list as the fixtures hold one: [locale, [code, native, localized]] rows.
func rows(list []countrynames.Country) []any {
	out := make([]any, len(list))
	for i, c := range list {
		out[i] = []any{c.Locale, []any{c.Code, c.Native, c.Localized}}
	}
	return out
}

// values gives a country through its public JSON form, without the locale that is the key of
// PHP's collection, and null for none.
func values(t *testing.T, c countrynames.Country, ok bool) any {
	t.Helper()
	if !ok {
		return nil
	}
	object := fixtures.Object(fixtures.JSON(t, c))
	delete(object, "locale")
	return object
}

// The provider installs the country names with PHP's default display locale, the native names,
// and the helpers read them.
func TestProviderRegistersTheService(t *testing.T) {
	cases := fixtures.Load(t, fixturesDir)
	ctx := application(t, nil).Context()
	if names := laravelcountrynames.From(ctx); names.DefaultLocale() != countrynames.NativeDisplay {
		t.Errorf("the default display locale is %q, want %s", names.DefaultLocale(), countrynames.NativeDisplay)
	}
	fixtures.Equal(t, rows(laravelcountrynames.Get(ctx, "", countrynames.SortByNone)), cases.Get(t, "countries:get:null:none"), "countries:get:null:none")
	germany, ok := laravelcountrynames.CountryOf(ctx, "de", "")
	fixtures.Equal(t, values(t, germany, ok), cases.Get(t, "countries:lookup:default:none:de"), "countries:lookup:default:none:de")
}

// The default display locale comes from the environment: countries:default-fr:*.
func TestTheDefaultLocaleComesFromTheEnvironment(t *testing.T) {
	cases := fixtures.Load(t, fixturesDir)
	ctx := application(t, map[string]string{"COUNTRY_NAMES_DEFAULT_LOCALE": "fr"}).Context()
	if names := laravelcountrynames.From(ctx); names.DefaultLocale() != "fr" {
		t.Errorf("the default display locale is %q, want fr", names.DefaultLocale())
	}
	lists := []struct {
		id, display string
		sort        countrynames.SortBy
	}{
		{"countries:default-fr:null", "", countrynames.SortByNone},
		{"countries:default-fr:unknown", "qwerty", countrynames.SortByNone},
		{"countries:default-fr:empty", "", countrynames.SortByNone},
		{"countries:default-fr:native", "_native", countrynames.SortByNone},
		{"countries:default-fr:null-key", "", countrynames.SortByKey},
	}
	for _, list := range lists {
		fixtures.Equal(t, rows(laravelcountrynames.Get(ctx, list.display, list.sort)), cases.Get(t, list.id), list.id)
	}
	lookups := []struct {
		id, locale, display string
	}{
		{"countries:lookup:fr:none:de", "de", ""},
		{"countries:lookup:fr:none:de_CH", "de_CH", ""},
		{"countries:lookup:fr:none:unknown", "zz", ""},
	}
	for _, lookup := range lookups {
		country, ok := laravelcountrynames.CountryOf(ctx, lookup.locale, lookup.display)
		fixtures.Equal(t, values(t, country, ok), cases.Get(t, lookup.id), lookup.id)
	}
}

// Code decides after the environment: a default set in code replaces the variable's.
func TestTheDefaultLocaleCanBeSetInCode(t *testing.T) {
	ctx := application(t, map[string]string{"COUNTRY_NAMES_DEFAULT_LOCALE": "fr"}, func(cfg *laravelcountrynames.Config, _ *config.Env) {
		cfg.DefaultLocale = "de"
	}).Context()
	if names := laravelcountrynames.From(ctx); names.DefaultLocale() != "de" {
		t.Errorf("the default display locale is %q, want de from code", names.DefaultLocale())
	}
	if got, want := rows(laravelcountrynames.Get(ctx, "", countrynames.SortByNone)), rows(countrynames.Names("de", countrynames.SortByNone)); !reflect.DeepEqual(got, want) {
		t.Errorf("an empty display locale gives %d countries, want the %d of the German list", len(got), len(want))
	}
	if france, _ := laravelcountrynames.CountryOf(ctx, "fr", ""); france.Localized != "Frankreich" {
		t.Errorf("France is %s in the default list, want Frankreich", france.Localized)
	}
}

// The helpers give the lists of the root package, with the default display locale of the
// application.
func TestTheHelpersMatchTheFixtures(t *testing.T) {
	cases := fixtures.Load(t, fixturesDir)
	ctx := application(t, nil).Context()
	lists := []struct {
		id, display string
		sort        countrynames.SortBy
	}{
		{"countries:get:null:none", "", countrynames.SortByNone},
		{"countries:get:null:key", "", countrynames.SortByKey},
		{"countries:get:unknown:none", "qwerty", countrynames.SortByNone},
		{"countries:get:unknown:key", "qwerty", countrynames.SortByKey},
		{"countries:fr:none", "fr", countrynames.SortByNone},
		{"countries:fr:key", "fr", countrynames.SortByKey},
	}
	for _, list := range lists {
		fixtures.Equal(t, rows(laravelcountrynames.Get(ctx, list.display, list.sort)), cases.Get(t, list.id), list.id)
	}
	lookups := []struct {
		id, locale, display string
	}{
		{"countries:lookup:fr:none:de", "de", "fr"},
		{"countries:lookup:fr:none:de_CH", "de_CH", "fr"},
		{"countries:lookup:default:none:de", "de", ""},
		{"countries:lookup:default:none:en", "en", ""},
	}
	for _, lookup := range lookups {
		country, ok := laravelcountrynames.CountryOf(ctx, lookup.locale, lookup.display)
		fixtures.Equal(t, values(t, country, ok), cases.Get(t, lookup.id), lookup.id)
	}
	if _, ok := laravelcountrynames.CountryOf(ctx, "DE", "fr"); ok {
		t.Error("DE has a country in the French list, want none: countries:lookup:fr:none:upper")
	}
}
