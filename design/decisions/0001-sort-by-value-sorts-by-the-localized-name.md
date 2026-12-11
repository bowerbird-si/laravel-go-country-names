# 0001: `SortByValue` sorts by the localized name

Date: 2026-12-11.

## Context

`CountryNames::get($locale, SortBy::Value)` sorts with `sortBy('name')`. The rows of every data
file have `code`, `native` and `localized`, and no `name`, so every item compares equal and the
list keeps the order of the file. The fixtures show it: `countries:<display locale>:value` equals
`countries:<display locale>:none` for all 130 files.

The successor package, `laravel-lang/country-names` 20.3.0, sorts by `localized` when a direction is
given. The Rust port of the same package made this decision first; both ports share it.

## Decision

The port sorts by `Localized`, stably, by bytes. The row is `diverged` in `parity.toml`, the README
lists it under "Differences from PHP", and a test shows both orders: PHP's in the fixtures, the
port's in the list.

## Consequences

`SortByValue` does what its name says. Code that relied on PHP's file order passes `SortByNone`.
Bytes are not a locale's collation (`Éthiopie` sorts after `Zimbabwe`), as in PHP's own sorts.
