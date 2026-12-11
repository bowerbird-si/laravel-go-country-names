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

// Sorted by the name in the display locale: the order PHP's SortBy::Value promises.
func ExampleNames_sortedByName() {
	english := countrynames.Names("en", countrynames.SortByValue)
	fmt.Println(english[0].Localized, english[0].Locale)
	fmt.Println(english[1].Localized, english[1].Locale)
	// Output:
	// Afghanistan ps
	// Albania sq
}

// A default display locale of its own: what an empty or unknown display locale gives.
func ExampleNamesWithDefault() {
	french := countrynames.NamesWithDefault("fr", "", countrynames.SortByNone)
	fmt.Println(french[0].Localized)
	fmt.Println(countrynames.NamesWithDefault("fr", "de", countrynames.SortByNone)[0].Localized)
	fmt.Println(len(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)))
	// Output:
	// Afrique Du Sud
	// Südafrika
	// 0
}

// A locale that isn't one of the 129 has no country; so has none when the default has no list.
func ExampleCountryOfWithDefault() {
	germany, _ := countrynames.CountryOfWithDefault("fr", "de", "zz")
	fmt.Println(germany.Code, germany.Native, germany.Localized)
	_, ok := countrynames.CountryOfWithDefault("fr", "de-DE", "zz")
	fmt.Println(ok)
	_, ok = countrynames.CountryOfWithDefault("nowhere", "de", "")
	fmt.Println(ok)
	// Output:
	// DE Deutschland Allemagne
	// false
	// false
}

// The cases of PHP's SortBy, with the numbers PHP gives them.
func ExampleSortByFrom() {
	none, _ := countrynames.SortByFrom(0)
	key, _ := countrynames.ParseSortBy(1)
	fmt.Println(none, key, countrynames.SortByValue, len(countrynames.SortByCases()))
	_, err := countrynames.SortByFrom(3)
	fmt.Println(err)
	// Output:
	// None Key Value 3
	// countrynames: unknown SortBy value: 3
}
