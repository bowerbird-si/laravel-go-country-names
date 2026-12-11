# laravel-go-country-names

Go port of laravel-lang/native-country-names: the country of every Laravel-Lang locale, with its native name and its name in each display locale the package ships, for Laravel for Go and for programs without a framework.

This package follows the bowerbird-si [package standards](https://github.com/bowerbird-si/package-kit/blob/35ab5a4f344e73b6d98b39c2ca04351b675607e7/STANDARDS.md)
at the kit commit pinned in `kit.toml`. The skills in `.agents/skills/` teach the workflows; read the
matching one before you start:

| Task | Skill |
| --- | --- |
| Port an ability, build order, tandem ports | `port-package` |
| Conformance cases, fixtures, `parity.toml` | `php-parity` |
| A new release of laravel-lang/native-country-names | `track-upstream` |
| `docs/` | `package-docs` |
| The README, badges, claims | `readme` |
| Version bumps, changelog, deprecations | `versioning` |
| Releases | `release-package` |
| Review before a release | `review-port` |
| Kit upgrades | `adopt-kit` |
| Outside issues and pull requests | `triage-contributions` |
| Framework gaps | `upstream-contribution` |

## Rules

- `scripts/kit ci` passes before every pull request.
- Every public item has a doc comment naming the PHP equivalent, with an example.
- PHP is the oracle. The fixtures belong to the port named in `parity.toml` `[fixtures] source`: copy them
  with `scripts/kit parity sync`, never edit them, and keep the owner's ability ids.
- Implement from behaviour. laravel-lang/native-country-names is MIT-licensed and may be translated, keeping
  its licence text in `NOTICE`; never port from php-src.
- Vendored skills in `.agents/skills/` are never edited here; `kit upgrade` replaces them.
- No telemetry, no network calls the package's purpose doesn't need.
- Maintainers' commits and pull requests carry no AI attribution: no `Co-Authored-By:` trailer naming an AI
  tool and no "Generated with …" line. `.claude/settings.json` turns Claude Code's off, and `oss-check` fails
  such a commit when its Git author name is `Bowerbird SI`. Outside contributions are welcome however they
  were written. When merging one, a maintainer may remove AI attribution from a message, keeping the original
  author and every human co-author trailer.

## Layout

| Path | What |
| --- | --- |
| `*.go` | The package `countrynames`, without a framework: the API and the embedded bundle
| `laravelcountrynames/` | The Laravel for Go adapter: the setting, the service and the helpers
| `data/`, `internal/gen/` | The bundled country names and the command that builds them from the pinned package
| `docs/` | User documentation, published on oss.bowerbird.si |
| `design/` | The decisions
| `testdata/conformance/` | The shared PHP fixtures, copied from their owner |
| `parity.toml` | The coverage matrix |
| `kit.toml` | The kit pin and settings |
