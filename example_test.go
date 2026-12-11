package countrynames_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-country-names"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(countrynames.Version != "")
	// Output: true
}
