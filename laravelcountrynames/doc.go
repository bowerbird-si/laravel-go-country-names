// Package laravelcountrynames installs the country names in a Laravel for Go application: the
// default display locale, the service and the helpers of PHP's
// [laravel-lang/native-country-names].
//
// A Go port of [laravel-lang/native-country-names] 1.8.0, MIT. The data and the lookups are in
// the root package [countrynames], which also runs without the framework; this package adds the
// application's default display locale and a helper for each call.
//
// Install the package in bootstrap/app.go, then read the service from any context that carries
// the application, or call the helpers of this package:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravelcountrynames.New(func(cfg *laravelcountrynames.Config, _ *config.Env) {
//				cfg.DefaultLocale = "fr"
//			}),
//		},
//	}
//
//	// PHP: CountryNames::get(null, SortBy::Key)
//	french := laravelcountrynames.Get(r, "", countrynames.SortByKey)
//
// Community package, not affiliated with Laravel.
//
// [laravel-lang/native-country-names]: https://github.com/Laravel-Lang/native-country-names
package laravelcountrynames
