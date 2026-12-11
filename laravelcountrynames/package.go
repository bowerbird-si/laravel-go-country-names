package laravelcountrynames

import (
	"context"
	"slices"

	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-country-names"
	laravel "go.laravel.com"
)

// Config is the package's settings. [New] reads them from the environment; each function given to
// New then changes them in code.
//
// PHP has no configuration for this package: CountryNames::$default is a public static property
// an application sets before its first call. In a Laravel for Go application it is this struct.
type Config struct {
	// DefaultLocale is the display locale whose list an empty or unknown display locale gives
	// (COUNTRY_NAMES_DEFAULT_LOCALE, _native when it isn't set). PHP: CountryNames::$default. The
	// default gives each country its native name; a default without a list gives an empty list.
	DefaultLocale string
}

// read reads the settings that come from the environment.
func (c *Config) read(env *config.Env) {
	c.DefaultLocale = env.String("COUNTRY_NAMES_DEFAULT_LOCALE", countrynames.NativeDisplay)
}

// Package installs the country names of the application. Its zero value installs the setting PHP
// ships: the native names as the default display locale.
//
// The environment configures it: COUNTRY_NAMES_DEFAULT_LOCALE, _native when it isn't set. To set
// the default in code, pass a function to [New].
type Package struct {
	configure []func(cfg *Config, env *config.Env)
}

// New returns the package. Each function runs after the environment is read, so code decides: it
// can change the default display locale.
//
//	laravelcountrynames.New(func(cfg *laravelcountrynames.Config, _ *config.Env) {
//		cfg.DefaultLocale = "fr"
//	})
func New(configure ...func(cfg *Config, env *config.Env)) Package {
	return Package{configure: slices.Clone(configure)}
}

// Register builds the country names of the application and installs them. PHP has no service to
// register: CountryNames is a static class. Laravel may call Register more than once for one
// Package, so it keeps nothing on the package: one Package value serves several applications.
func (p Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{}
	cfg.read(env)
	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg, env)
		}
	}
	app.Services(&CountryNames{defaultLocale: cfg.DefaultLocale})
	return nil
}

// CountryNames is the country names of the application with its default display locale: what
// [From] gives and the helpers read.
//
// PHP's CountryNames::$default is set once for the process; here the default belongs to the
// application's configuration, and [New] builds one CountryNames per application.
type CountryNames struct {
	defaultLocale string
}

// DefaultLocale is the display locale whose list an empty or unknown display locale gives. PHP:
// CountryNames::$default.
func (n *CountryNames) DefaultLocale() string {
	return n.defaultLocale
}

// Get returns the country of every locale, as the display locale names it. PHP:
// CountryNames::get($locale, $sortBy). An empty display locale, "0" and a display locale without
// a list give the list of the default display locale.
func (n *CountryNames) Get(display string, sort countrynames.SortBy) []countrynames.Country {
	return countrynames.NamesWithDefault(n.defaultLocale, display, sort)
}

// CountryOf returns the country of one locale, named in the display locale, and false for a
// locale that isn't one of the 129. PHP: CountryNames::get($display)->get($locale). The display
// locale is found as [Get] finds it.
func (n *CountryNames) CountryOf(locale, display string) (countrynames.Country, bool) {
	return countrynames.CountryOfWithDefault(n.defaultLocale, locale, display)
}

// From returns the application's country names. Like laravel.ServicesOf, it panics when ctx
// doesn't carry the application, and when the application was built without this package: pass
// the request, or the ctx that a handler, job, listener or command received, and install the
// package with New.
func From(ctx context.Context) *CountryNames {
	return laravel.ServicesOf[*CountryNames](ctx)
}

// Each helper is one call of PHP's CountryNames. It reads the service from ctx, so pass the
// request, or the ctx that a handler, job, listener or command received. Like
// laravel.ServicesOf, the helpers panic when ctx doesn't carry the application, and when the
// application was built without this package.

// Get returns the country of every locale, as the display locale names it. PHP:
// CountryNames::get($locale, $sortBy). An empty display locale, "0" and a display locale without
// a list give the list of the default display locale (COUNTRY_NAMES_DEFAULT_LOCALE, _native by
// default).
func Get(ctx context.Context, display string, sort countrynames.SortBy) []countrynames.Country {
	return From(ctx).Get(display, sort)
}

// CountryOf returns the country of one locale, named in the display locale, and false for a
// locale without one. PHP: CountryNames::get($display)->get($locale).
func CountryOf(ctx context.Context, locale, display string) (countrynames.Country, bool) {
	return From(ctx).CountryOf(locale, display)
}
