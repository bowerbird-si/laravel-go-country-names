// Package countrynames holds the native country names of the Laravel-Lang project, without a
// framework.
//
// It is a Go port of [laravel-lang/native-country-names] 1.8.0 (MIT): for each of the 129 locales
// the project publishes, the country it belongs to, with the country's name in the locale's own
// language and in each display locale of the package.
//
// The names are compiled into the binary: nothing is read from disk at runtime. The tests compare
// every list with fixtures that the PHP package generated.
//
//	// The country of every locale, as French names it, sorted by locale.
//	french := countrynames.Names("fr", countrynames.SortByKey)
//
//	// One locale's country, with its native name and its name in a display locale.
//	japan, _ := countrynames.CountryOf("ja", "en")
//	fmt.Println(japan.Code, japan.Native, japan.Localized)
//
//	// An empty or unknown display locale gives the native names.
//	native := countrynames.Names("", countrynames.SortByNone)
//
// Community package, not affiliated with Laravel.
//
// [laravel-lang/native-country-names]: https://github.com/Laravel-Lang/native-country-names
package countrynames
