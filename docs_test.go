package countrynames_test

import (
	"fmt"
	"slices"

	"github.com/bowerbird-si/laravel-go-country-names"
)

// The snippets of docs/getting-started.md and docs/cookbook.md, as the pages show them.

func Example_gettingStarted() {
	french := countrynames.Names("fr", countrynames.SortByKey)
	fmt.Println(french[0].Locale, french[0].Localized)
	germany, ok := countrynames.CountryOf("de", "fr")
	fmt.Println(ok, germany.Code, germany.Native, germany.Localized)
	fmt.Println(len(countrynames.Locales()), countrynames.Locales()[0])
	// Output:
	// af Afrique Du Sud
	// true DE Deutschland Allemagne
	// 129 af
}

func Example_cookbookLanguagePicker() {
	options := make([][2]string, 0, 129)
	for _, country := range countrynames.Names("fr", countrynames.SortByKey) {
		options = append(options, [2]string{country.Locale, country.Localized})
	}
	fmt.Println(len(options), options[0])
	// Output:
	// 129 [af Afrique Du Sud]
}

func Example_cookbookSortedByName() {
	english := countrynames.Names("en", countrynames.SortByValue)
	fmt.Println(english[0].Localized, english[1].Localized)
	// Output:
	// Afghanistan Albania
}

func Example_cookbookOneCountry() {
	japan, ok := countrynames.CountryOf("ja", "fr")
	fmt.Println(ok, japan.Code, japan.Native, japan.Localized)

	_, ok = countrynames.CountryOf("ja-JP", "fr")
	fmt.Println(ok)
	// Output:
	// true JP 日本 Japon
	// false
}

func Example_cookbookNativeNames() {
	native := countrynames.Names(countrynames.NativeDisplay, countrynames.SortByNone)
	same := true
	for _, country := range native {
		same = same && country.Native == country.Localized
	}
	fmt.Println(same, slices.Equal(countrynames.Names("", countrynames.SortByNone), native))
	// Output:
	// true true
}

func Example_cookbookAnotherDefault() {
	french := countrynames.NamesWithDefault("fr", "", countrynames.SortByNone)
	fmt.Println(french[0].Localized)
	fmt.Println(slices.Equal(countrynames.NamesWithDefault("fr", "de", countrynames.SortByNone), countrynames.Names("de", countrynames.SortByNone)))
	fmt.Println(len(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)))
	// Output:
	// Afrique Du Sud
	// true
	// 0
}

func Example_migratingFromPhp() {
	var options []string
	for _, country := range countrynames.NamesWithDefault("fr", "", countrynames.SortByKey) {
		options = append(options, country.Localized)
	}
	fmt.Println(len(options), options[0])
	// Output:
	// 129 Afrique Du Sud
}
