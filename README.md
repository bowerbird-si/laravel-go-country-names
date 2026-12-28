# laravel-go-country-names

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-country-names/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-country-names/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-country-names) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-country-names/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20501%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`laravel-lang/native-country-names`](https://github.com/Laravel-Lang/native-country-names): the country of every Laravel-Lang locale, with its native name and its name in each display locale the package ships, for Laravel for Go and for programs without a framework.

It gives each of the 129 locales of the Laravel-Lang project its country: the country's code, its name in the locale's own language, and its name in a display locale of your choice. The `countrynames` package holds the data and the lookups without a framework, the `laravelcountrynames` package installs them in an application. The names are compiled into the binary, and the tests compare every list with fixtures that the PHP package generates.

The package ships a list for each of its 130 display locales, and the port ships the same lists. Five display locales hold the English names, as in the package: `mni_Mtei`, `sr_Latn`, `sr_Latn_ME`, `tl` and `uz_Cyrl`. `ht` holds the French ones.

**Status:** alpha. The API may still change before 1.0.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-country-names
```

```go
package countrynames_test

import (
	"fmt"
	"slices"

	"github.com/bowerbird-si/laravel-go-country-names"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	// The country of every locale, as French names it, sorted by locale.
	french := countrynames.Names("fr", countrynames.SortByKey)
	i := slices.IndexFunc(french, func(c countrynames.Country) bool { return c.Locale == "de" })
	fmt.Println(french[i].Localized, len(french))

	// One locale's country: its name in its own language and in a display locale.
	japan, _ := countrynames.CountryOf("ja", "en")
	fmt.Println(japan.Code, japan.Native, japan.Localized)

	// An empty or unknown display locale gives the native names.
	native := countrynames.Names("", countrynames.SortByNone)
	fmt.Println(native[0].Localized, slices.Equal(countrynames.Names("qwerty", countrynames.SortByNone), native))

	// The locales that have a country.
	fmt.Println(len(countrynames.Locales()), countrynames.Locales()[0], countrynames.Locales()[128])
	// Output:
	// Allemagne 129
	// JP 日本 Japan
	// Suid-Afrika true
	// 129 af zu
}
```

The same code is in [`example_test.go`](example_test.go); CI runs it.

In a Laravel for Go application, install the package and call its helpers:

```go
package laravelcountrynames_test

import (
	"context"
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-country-names"
	"github.com/bowerbird-si/laravel-go-country-names/laravelcountrynames"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

// The application names countries in French whenever the display locale is empty or unknown.
func Example() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env:    config.NewEnv(map[string]string{"COUNTRY_NAMES_DEFAULT_LOCALE": "fr"}),
		Packages: []laravel.Package{
			laravelcountrynames.New(),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	ctx := app.Context(context.Background())

	// PHP: CountryNames::get(null, SortBy::Key)
	names := laravelcountrynames.From(ctx)
	fmt.Println(names.DefaultLocale(), len(laravelcountrynames.Get(ctx, "", countrynames.SortByKey)))

	// PHP: CountryNames::get('fr')->get('de')
	germany, _ := laravelcountrynames.CountryOf(ctx, "de", "")
	fmt.Println(germany.Code, germany.Native, germany.Localized)

	// A display locale with a list gives its own.
	fmt.Println(laravelcountrynames.Get(ctx, "en", countrynames.SortByNone)[0].Localized)
	// Output:
	// fr 129
	// DE Deutschland Allemagne
	// South Africa
}
```

It prints the same lines; the code is in [`laravelcountrynames/example_test.go`](laravelcountrynames/example_test.go). The [guide](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/docs/index.md) covers the calls, the setting and the lists.

## PHP parity

<!-- kit:parity -->
Follows [laravel-lang/native-country-names](https://github.com/Laravel-Lang/native-country-names) 1.8.0 (commit `1d293138e34e`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 14 | 8 | 6 | 0 | 501 | 2026-12-11 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Every deliberate difference is listed here and in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/parity.toml).

Six rows differ on purpose, in five differences:

- **`SortByValue` sorts.** PHP's `CountryNames::get($locale, SortBy::Value)` asks `sortBy('name')`
  for rows that have no `name` key, so nothing moves and the list keeps the order of the file. The
  port sorts by the name in the display locale, stably, comparing bytes: `Éthiopie` comes after
  `Zimbabwe`, as PHP's own sorts compare strings.
- **A default without a list gives an empty list.** With `CountryNames::$default` set to a locale
  that has no data file, PHP throws a `TypeError`. The port gives an empty list.
- **No files to resolve, read or write.** PHP's `Path::resolve()`, `Path::exists()`,
  `Filesystem::load()` and `Filesystem::store()` find, read and write the package's JSON files,
  compact or pretty as `PRETTY_JSON` says. The names are compiled into the binary. An empty or
  unknown locale gives the default list in both. A path in the locale, such as
  `CountryNames::get('../data/en')`, reaches another file in PHP and gives the default list here.
  A NUL byte in the locale is the one input PHP doesn't answer: `realpath()` throws a
  `ValueError`. The port gives the default list.
- **No sort helpers for other arrays.** `Arr::sortBy()`, `Arr::sort()` and `Arr::ksort()` sort any
  array: by key, or by the `name` field of its rows, which rows without that field keep their
  place. Go slices sort themselves. `SortByKey` gives the order of `Arr::ksort()` on the locale
  keys, comparing bytes; for `SortByValue` it gives the sorted order of the first difference,
  where PHP's helper leaves the order of the file.
- **No collection, no `toArray()`.** PHP's `get()` returns a `Collection` of `CountryData`
  objects, keyed by locale, and each is `Arrayable`. The port returns a slice of `Country` values,
  each with its `Locale`. There is no `ToArray()`: the JSON form of a `Country` carries the same
  three values beside the locale, and an empty list is a nil slice, which marshals as `null`.

Three things are shaped by Go without being a row of their own:

- **`null` and backed enums are strings.** PHP's `null` is the empty string, and a backed enum is
  passed as its value. The argument is a `string`, where PHP throws a `TypeError` for other types.
- **`SortBy` keeps PHP's numbers.** It is an `int` whose constants are PHP's cases (`SortByNone` is
  0, `SortByKey` 1, `SortByValue` 2), with `SortByCases`, `SortByFrom` and `ParseSortBy` for
  `cases()`, `from()` and `tryFrom()`.
- **The default display locale is a setting.** PHP's static property `CountryNames::$default` is
  the first argument of `NamesWithDefault` and `CountryOfWithDefault`, and
  `COUNTRY_NAMES_DEFAULT_LOCALE` in the Laravel for Go adapter.

[Migrating from PHP](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/docs/migrating-from-php.md) maps every call.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-country-names
```

The `countrynames` package needs no framework and no application.

In a Laravel for Go application, add the `laravelcountrynames` package to `bootstrap/app.go`. It
reads one variable, `COUNTRY_NAMES_DEFAULT_LOCALE`: the display locale whose list an empty or
unknown display locale gives, `_native` by default, as PHP's `CountryNames::$default`. Set it in
code as well:

```go
laravelcountrynames.New(func(cfg *laravelcountrynames.Config, _ *config.Env) {
	cfg.DefaultLocale = "fr"
})
```

[Getting started](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/docs/getting-started.md)
shows the package and the setting; the
[cookbook](https://github.com/bowerbird-si/laravel-go-country-names/blob/main/docs/cookbook.md)
has the lists an application builds.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-country-names` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
44 tests · 501 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-country-names`](https://github.com/bowerbird-si/laravel-rust-country-names): the Rust version of this package.
- [`laravel-go-locales`](https://github.com/bowerbird-si/laravel-go-locales): the Locale enum and the names of the Laravel-Lang locales.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [`laravel-lang/native-country-names`](https://github.com/Laravel-Lang/native-country-names) 1.8.0,
MIT, which supplies the API and all of the data. Its licence notice is in [NOTICE](NOTICE).

Packagist marks that package as abandoned in favour of
[`laravel-lang/country-names`](https://github.com/Laravel-Lang/country-names), which has other data
and another API. This port follows 1.8.0, its last release.

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
