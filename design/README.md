# Design

Internal notes for maintainers: the decisions. Not published on the docs site.

- `decisions/`: one file per decision (`NNNN-<slug>.md`): context, decision, consequences.

The coverage matrix is in `parity.toml`. The package is not security-sensitive: it reads no file,
handles no secret, and takes no input beyond a display locale and a locale code, which it only
looks up in the tables of its bundle.
