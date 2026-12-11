# Cookbook

Recipes for the lists an application builds from the country names: a picker, a sorted list, one country and a default of its own.

The snippets use the `countrynames` package. In a Laravel for Go application, the helpers of
`laravelcountrynames` give the same lists with the default display locale of the configuration.

## A language picker named in the request's locale

Goal: a list of every locale with its country, named as the request's locale writes it and sorted by
locale. The value of each option is the locale.

```go
options := make([][2]string, 0, 129)
for _, country := range countrynames.Names("fr", countrynames.SortByKey) {
	options = append(options, [2]string{country.Locale, country.Localized})
}
fmt.Println(len(options), options[0])
```

The output:

```text
129 [af Afrique Du Sud]
```

`Names` gives a new list each time, so you can sort or cut it without touching the next call.

## A list sorted by name

Goal: countries in the order of their names, for a display where the name comes first.

```go
english := countrynames.Names("en", countrynames.SortByValue)
fmt.Println(english[0].Localized, english[1].Localized)
```

The output:

```text
Afghanistan Albania
```

Names compare by their bytes, as PHP's sorts compare strings: accented names come after `Z`.
Countries with the same name keep the order of the data file, by locale.

## One country, with its native name

Goal: the country of one locale, with its name in its own language and in the locale of the request.

```go
japan, ok := countrynames.CountryOf("ja", "fr")
fmt.Println(ok, japan.Code, japan.Native, japan.Localized)

_, ok = countrynames.CountryOf("ja-JP", "fr")
fmt.Println(ok)
```

The output:

```text
true JP 日本 Japon
false
```

## Native names only

Goal: each country in its own language, whatever the request's locale.

```go
native := countrynames.Names(countrynames.NativeDisplay, countrynames.SortByNone)
same := true
for _, country := range native {
	same = same && country.Native == country.Localized
}
fmt.Println(same, slices.Equal(countrynames.Names("", countrynames.SortByNone), native))
```

The output:

```text
true true
```

## Another default display locale

Goal: an application whose users read French. An empty or unknown display locale gives the French
list instead of the native names, without touching a global.

```go
french := countrynames.NamesWithDefault("fr", "", countrynames.SortByNone)
fmt.Println(french[0].Localized)
fmt.Println(slices.Equal(countrynames.NamesWithDefault("fr", "de", countrynames.SortByNone), countrynames.Names("de", countrynames.SortByNone)))
fmt.Println(len(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)))
```

The output:

```text
Afrique Du Sud
true
0
```

In a Laravel for Go application, set `COUNTRY_NAMES_DEFAULT_LOCALE` to `fr` and call `Get`; see
[Getting started](getting-started.md#configuration).

## Troubleshooting

### The names are in each country's own language, not in mine

Cause: the display locale is empty, `"0"`, or not one of the 129 canonical codes. The lookup is
case-sensitive, so `FR` and `fr_FR` have no list. Fix: pass the canonical code, `fr`. An unknown
code gives the native names, as PHP does.

### `SortByValue` gives another order than PHP

PHP's `SortBy::Value` leaves the list in the order of the file: it sorts by a `name` key that the
rows don't have. The port sorts by the name in the display locale. The "Differences from PHP"
section of the [README](../README.md#differences-from-php) says more.

### A locale has no country

`CountryOf` gives `false` for anything that isn't one of the 129 locales. Compare the code with
`Locales()` to see which ones have one.
