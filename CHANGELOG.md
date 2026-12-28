# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-country-names v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-country-names@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-country-names v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-country-names v0.2.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-country-names@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-country-names v0.3.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Update the package and framework requirements together.

Before:

```text
require (
    github.com/bowerbird-si/laravel-go-country-names v0.1.0
    go.laravel.com v0.2.0
)
```

After:

```text
require (
    github.com/bowerbird-si/laravel-go-country-names v0.2.0
    go.laravel.com v0.3.0
)
```

To apply the update:

```sh
go get github.com/bowerbird-si/laravel-go-country-names@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

No changes to this package's API or configuration are needed.

## [0.1.0] - 2026-12-11

### Added

- `Names`: the country of every Laravel-Lang locale as a display locale names it, in three sort
  orders, and `CountryOf` for one locale. `Locales` lists the 129 locales. A port of
  `laravel-lang/native-country-names` 1.8.0, with its data compiled into the binary.
- `SortBy`: the three cases of PHP's enum with the numbers PHP gives them, and `SortByCases`,
  `SortByFrom` and `ParseSortBy`.
- The `laravelcountrynames` package for Laravel for Go: `New` and `Register`, which install the
  `CountryNames` of the application with its default display locale, `Config`, `From` and a helper
  for each call.
