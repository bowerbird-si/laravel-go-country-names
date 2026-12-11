package countrynames_test

import (
	"encoding/json"
	"testing"

	"github.com/bowerbird-si/laravel-go-country-names"
)

// The JSON form of a Country is its four fields and nothing else: the three values of PHP's
// CountryData, beside the locale that is the key of PHP's collection.
func TestCountryMarshalsItsFourFields(t *testing.T) {
	for _, test := range []struct {
		country countrynames.Country
		want    string
	}{
		{countrynames.Country{Locale: "fr", Code: "FR", Native: "France", Localized: "Frankreich"}, `{"locale":"fr","code":"FR","native":"France","localized":"Frankreich"}`},
	} {
		encoded, err := json.Marshal(test.country)
		if err != nil {
			t.Fatal(err)
		}
		if string(encoded) != test.want {
			t.Errorf("a Country marshals to %s, want %s", encoded, test.want)
		}
	}
	germany, _ := countrynames.CountryOf("de", "fr")
	if encoded, err := json.Marshal(germany); err != nil {
		t.Fatal(err)
	} else if want := `{"locale":"de","code":"DE","native":"Deutschland","localized":"Allemagne"}`; string(encoded) != want {
		t.Errorf("the country of de in French marshals to %s, want %s", encoded, want)
	}
	// An empty list is a nil slice, which marshals as null, as PHP's empty array doesn't.
	if encoded, err := json.Marshal(countrynames.NamesWithDefault("nowhere", "", countrynames.SortByNone)); err != nil {
		t.Fatal(err)
	} else if string(encoded) != "null" {
		t.Errorf("a default without a list marshals to %s, want null", encoded)
	}
}
