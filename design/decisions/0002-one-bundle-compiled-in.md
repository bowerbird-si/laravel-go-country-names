# 0002: One bundle, compiled in, and lists of values

Date: 2026-12-11.

## Context

PHP reads one JSON file per display locale and builds a `Collection` of `CountryData` objects on
every call. Its `Path`, `Arr` and `Filesystem` helpers exist for that: they resolve, sort and store
those files.

## Decision

`internal/gen` packs the 130 files into one gzip bundle (about 100 KB) that the root package embeds
and reads once, at first use, into a table per display locale. `Names` gives a new slice of
`Country` values, each with its locale; the sorted orders of a display locale are built the first
time they are asked for. The helpers have no counterpart and their rows are `diverged`.

`SortBy` is an `int` whose constants carry PHP's numbers, so `cases()`, `from()` and `tryFrom()`
have counterparts, where the Rust twin has none.

The Laravel for Go adapter is thin because the package has no service: it reads the default display
locale from the environment or from code and installs one `CountryNames` value per application.

## Consequences

No file is read at runtime. The first call decompresses the bundle, and the first sorted lookup of
a display locale builds its order and keeps it; after that a list allocates its slice and nothing
else. A default display locale that has no data can't fail: it gives an empty list, where PHP
throws a `TypeError`. The reader checks the bundle's shape at first use and panics on one that
isn't built as `internal/gen` builds it, naming what is wrong: it is a constant of the binary, not
input. That check doesn't compare bytes: a bundle with a changed name is caught before a release,
by the tests that compare every list with the PHP fixtures and the bundle with its record.
