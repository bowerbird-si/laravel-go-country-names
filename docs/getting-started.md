# Getting started

This page shows how to add laravel-go-country-names to a project, call it with and without Laravel for Go, and set its one option.

## Install

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-country-names
```

Use Go 1.27 or newer. The `countrynames` package needs no framework. The `laravelcountrynames` adapter requires `go.laravel.com` v0.3.0.

## Use the names

The names are compiled into the binary. Nothing is read from disk, and no application is needed:

```go
french := countrynames.Names("fr", countrynames.SortByKey)
fmt.Println(french[0].Locale, french[0].Localized)
germany, ok := countrynames.CountryOf("de", "fr")
fmt.Println(ok, germany.Code, germany.Native, germany.Localized)
fmt.Println(len(countrynames.Locales()), countrynames.Locales()[0])
```

The output:

```text
af Afrique Du Sud
true DE Deutschland Allemagne
129 af
```

- `Names(display, sort)` gives the country of every locale, as the display locale names it.
- `CountryOf(locale, display)` gives the country of one locale, and `false` for a locale that isn't
  one of the 129.
- An empty display locale, `"0"` or one without a list gives the native names, as PHP falls back to
  its default file. The lookup is case-sensitive: `fr` has a list, `FR` doesn't.
- The data files are sorted by locale already, so `SortByKey` and `SortByNone` give the same order.
  `SortByValue` sorts by the name in the display locale.

## Use it in a Laravel for Go application

Install the package in `bootstrap/app.go`:

```go
laravel.Options{
	Packages: []laravel.Package{
		laravelcountrynames.New(),
	},
}
```

Then call a helper from any context that carries the application, or read the service:

```go
// PHP: CountryNames::get('nl', SortBy::Key)
countries := laravelcountrynames.Get(r, "nl", countrynames.SortByKey)

// PHP: CountryNames::get()->get('de')
germany, _ := laravelcountrynames.CountryOf(r, "de", "")
```

Both give the same lists as the `countrynames` package, with the default display locale of the
application's configuration.

## Configuration

The package has one setting:

| Setting | Variable | Default | What it does |
| --- | --- | --- | --- |
| `Config.DefaultLocale` | `COUNTRY_NAMES_DEFAULT_LOCALE` | `_native` | The display locale whose list an empty or unknown display locale gives. PHP: `CountryNames::$default`. |

The default gives each country its native name. To name them in French whenever the display locale
is empty or unknown, set the variable to `fr`, or set it in code:

```go
laravelcountrynames.New(func(cfg *laravelcountrynames.Config, _ *config.Env) {
	cfg.DefaultLocale = "fr"
})
```

A default that has no list gives an empty list; check it against the 129 locales of
`countrynames.Locales()`.

## Next

- [Cookbook](cookbook.md): the lists an application builds.
- [Migrating from PHP](migrating-from-php.md): every PHP call and its Go equivalent.
