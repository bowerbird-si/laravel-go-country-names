package countrynames

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// SortBy says how [Names] orders its list. PHP: LaravelLang\NativeCountryNames\Enums\SortBy, an
// int-backed enum: the constants are its cases, with the values PHP gives them.
type SortBy int

const (
	// SortByNone keeps the order of the data file, which is alphabetical by locale. PHP:
	// SortBy::None, the default of CountryNames::get(). It is the zero value.
	SortByNone SortBy = iota
	// SortByKey orders by locale, comparing bytes. PHP: SortBy::Key.
	SortByKey
	// SortByValue orders by the name in the display locale, comparing bytes; equal names keep
	// the order of the data file. PHP: SortBy::Value, which leaves the list in the order of the
	// file; see "Differences from PHP" in the README.
	SortByValue
)

// ErrUnknownSortBy is the error [SortByFrom] gives for a value that backs no case of PHP's
// SortBy, where PHP throws a ValueError.
var ErrUnknownSortBy = errors.New("countrynames: unknown SortBy value")

// String returns the name of the case as PHP declares it (SortBy::name), and SortBy(N) for a
// value that is no case.
func (s SortBy) String() string {
	switch s {
	case SortByNone:
		return "None"
	case SortByKey:
		return "Key"
	case SortByValue:
		return "Value"
	}
	return "SortBy(" + strconv.Itoa(int(s)) + ")"
}

// SortByCases returns the three cases in PHP's order. PHP: SortBy::cases().
func SortByCases() []SortBy {
	return []SortBy{SortByNone, SortByKey, SortByValue}
}

// SortByFrom returns the case that value backs in PHP, and an error that matches
// [ErrUnknownSortBy] for any other value. PHP: SortBy::from().
func SortByFrom(value int) (SortBy, error) {
	if s := SortBy(value); s >= SortByNone && s <= SortByValue {
		return s, nil
	}
	return 0, fmt.Errorf("%w: %d", ErrUnknownSortBy, value)
}

// ParseSortBy returns the case that value backs in PHP, and false for any other value. PHP:
// SortBy::tryFrom(), which gives null.
func ParseSortBy(value int) (SortBy, bool) {
	s := SortBy(value)
	return s, s >= SortByNone && s <= SortByValue
}

// Country is the country of one locale.
//
// PHP: LaravelLang\NativeCountryNames\Data\CountryData, which has the last three fields; the
// first is the key of PHP's collection.
type Country struct {
	// Locale is the locale whose country this is: a canonical code such as de or de_CH. It is the
	// key of PHP's collection.
	Locale string `json:"locale"`
	// Code is the country's ISO 3166-1 alpha-2 code in upper case, or 001 for the world. PHP:
	// CountryData::$code.
	Code string `json:"code"`
	// Native is the country's name in the locale's own language. PHP: CountryData::$native.
	Native string `json:"native"`
	// Localized is the country's name in the display locale. PHP: CountryData::$localized.
	Localized string `json:"localized"`
}

// NativeDisplay is the display locale whose list names each country in its own language. PHP:
// CountryNames::$default.
const NativeDisplay = "_native"

// Names returns the country of every locale, as the display locale names it. PHP:
// CountryNames::get($locale, $sortBy).
//
// An empty display locale, "0" and a display locale without a list give the native names, as
// PHP falls back to its default file. The lookup is case-sensitive: fr has a list, FR doesn't.
// The list is a fresh one that the caller may change. A sort that is no case of SortBy, such as
// SortBy(7), gives the order of the data; ParseSortBy says whether a value is one.
func Names(display string, sort SortBy) []Country {
	return NamesWithDefault(NativeDisplay, display, sort)
}

// NamesWithDefault is [Names] with another default than the native names: what an empty, unknown
// or "0" display locale gives. PHP: CountryNames::get() after CountryNames::$default was changed.
// A default without a list gives an empty list, where PHP throws a TypeError. A sort that is no
// case of SortBy, such as SortBy(7), gives the order of the data.
func NamesWithDefault(defaultDisplay, display string, sort SortBy) []Country {
	t := load()
	f, ok := t.fileOf(defaultDisplay, display)
	if !ok {
		return nil
	}
	return f.list(sort)
}

// CountryOf returns the country of one locale, named in the display locale, and false for a
// locale that isn't one of the 129. PHP: CountryNames::get($display)->get($locale). The display
// locale is found as [Names] finds it.
func CountryOf(locale, display string) (Country, bool) {
	return CountryOfWithDefault(NativeDisplay, locale, display)
}

// CountryOfWithDefault is [CountryOf] with another default than the native names, as
// [NamesWithDefault] is [Names]. PHP: CountryNames::get($display)->get($locale) after
// CountryNames::$default was changed. False for a locale without a country, and when the display
// locale and the default both have no list.
func CountryOfWithDefault(defaultDisplay, locale, display string) (Country, bool) {
	t := load()
	f, ok := t.fileOf(defaultDisplay, display)
	if !ok {
		return Country{}, false
	}
	at, ok := t.byLocale[locale]
	if !ok {
		return Country{}, false
	}
	return f.rows[at], true
}

// Locales returns the locales that have a country, in the order of the data files. PHP: the keys
// of CountryNames::get(). The list is a fresh one that the caller may change.
func Locales() []string {
	return slices.Clone(load().locales)
}
