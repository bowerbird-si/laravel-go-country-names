# Migrating from PHP

This page lists each laravel-lang/native-country-names call and its Go equivalent, for code moving from PHP, and every place where the port differs.

## Calls

The third column is for a Laravel for Go application. There the helpers of
`laravelcountrynames` read the service of the application, and the default display locale comes
from its configuration.

| PHP | Go, the `countrynames` package | Go, in a Laravel for Go application |
| --- | --- | --- |
| `CountryNames::get()` | `Names("", SortByNone)` | `laravelcountrynames.Get(ctx, "", SortByNone)` |
| `CountryNames::get('fr')` | `Names("fr", SortByNone)` | `laravelcountrynames.Get(ctx, "fr", SortByNone)` |
| `CountryNames::get('fr', SortBy::Key)` | `Names("fr", SortByKey)` | `laravelcountrynames.Get(ctx, "fr", SortByKey)` |
| `CountryNames::get(Locale::French)` | `Names("fr", SortByNone)` | the same |
| `CountryNames::get('fr')->get('de')` | `CountryOf("de", "fr")` | `laravelcountrynames.CountryOf(ctx, "de", "fr")` |
| `CountryNames::$default = 'fr'` | `NamesWithDefault("fr", display, sort)` | `COUNTRY_NAMES_DEFAULT_LOCALE=fr`, then `Get` |
| `$country->code`, `->native`, `->localized` | `country.Code`, `country.Native`, `country.Localized` | the same |
| `$country->toArray()` | the three fields of `Country` | the same |
| `array_keys(CountryNames::get()->all())` | `Locales()` | `countrynames.Locales()` |
| `SortBy::None`, `SortBy::Key`, `SortBy::Value` | `SortByNone`, `SortByKey`, `SortByValue` | the same |
| `SortBy::cases()` | `SortByCases()` | the same |
| `SortBy::from(1)`, `SortBy::tryFrom(1)` | `SortByFrom(1)`, `ParseSortBy(1)` | the same |

PHP's `null` is the empty string, and a backed enum is passed as its value. PHP's collection is
keyed by locale; in the port each `Country` carries its locale in `Locale`.

## Differences

Six abilities of the PHP package have no counterpart, or another behaviour, in five differences:

- **`SortByValue` sorts.** PHP sorts by a `name` key that the rows don't have and leaves the list
  in the order of the file. The port sorts by the name in the display locale, stably, by bytes.
  Code that relied on the file order can pass `SortByNone`.
- **A default without a list gives an empty list**, where PHP throws a `TypeError`.
- **No files.** `Path::resolve()`, `Path::exists()`, `Filesystem::load()` and `Filesystem::store()`
  work on the package's JSON files, and the names are compiled into the binary. A locale such as
  `'../data/en'` reads the English file in PHP and gives the default list here. A NUL byte in the
  locale makes PHP's `realpath()` throw a `ValueError`; the port gives the default list.
- **No `Arr` helpers.** `Arr::sortBy()`, `Arr::sort()` and `Arr::ksort()` sort any array, by key
  or by the `name` field of its rows; Go slices sort themselves. `SortByKey` gives the order of
  `Arr::ksort()` on the locale keys.
- **No collection, no `toArray()`.** PHP's `get()` returns a collection keyed by locale of
  `Arrayable` `CountryData`; the port returns a slice of `Country` values, each with its `Locale`,
  and an empty list is a nil slice, which marshals as `null`.

The "Differences from PHP" section of the [README](../README.md#differences-from-php) gives the
reasons, and [`parity.toml`](../parity.toml) names the tests.

## Before and after

A list of options for a picker, named in French by default:

```php
use LaravelLang\NativeCountryNames\CountryNames;
use LaravelLang\NativeCountryNames\Enums\SortBy;

$default = CountryNames::$default;
CountryNames::$default = 'fr';
$options = CountryNames::get(null, SortBy::Key)->map(fn ($country) => $country->localized)->all();
CountryNames::$default = $default;
```

```go
var options []string
for _, country := range countrynames.NamesWithDefault("fr", "", countrynames.SortByKey) {
	options = append(options, country.Localized)
}
fmt.Println(len(options), options[0])
```

The output:

```text
129 Afrique Du Sud
```

## Traps

- Locale codes are case-sensitive in both languages: `fr` has a list, `FR` gives the default.
- `''` and `'0'` are empty in PHP and in the port: both give the list of the default display locale.
- A path in the locale, such as `'../data/en'`, is another data file in PHP and an unknown locale
  in the port.
- A NUL byte in the locale throws a `ValueError` in PHP and gives the default list in the port.
- `CountryNames::get('fr', SortBy::Value)` keeps the order of the file in PHP. Don't rely on it.
