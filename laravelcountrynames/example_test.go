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

// The quick start of the Laravel for Go adapter: the README shows this program, and CI runs it.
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

// PHP: CountryNames::$default = 'de', set in code.
func Example_defaultLocaleInCode() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env:    config.NewEnv(nil),
		Packages: []laravel.Package{
			laravelcountrynames.New(func(cfg *laravelcountrynames.Config, _ *config.Env) {
				cfg.DefaultLocale = "de"
			}),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	ctx := app.Context(context.Background())

	fmt.Println(laravelcountrynames.From(ctx).DefaultLocale(), laravelcountrynames.Get(ctx, "zz", countrynames.SortByNone)[0].Localized)
	// Output:
	// de Südafrika
}

// A language picker: every locale with its country, as the request's locale names it.
func Example_languagePicker() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env:    config.NewEnv(nil),
		Packages: []laravel.Package{
			laravelcountrynames.New(),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	ctx := app.Context(context.Background())

	for _, country := range laravelcountrynames.Get(ctx, "nl", countrynames.SortByValue)[:3] {
		fmt.Println(country.Locale, country.Localized)
	}
	// Output:
	// ps Afghanistan
	// sq Albanië
	// hy Armenië
}
