<p align="center">
  <img src="docs/readme/icon.png" alt="GoPress" width="128">
</p>

<h1 align="center">GoPress</h1>

<p align="center"><b>WordPress without PHP, in Go.</b><br>
The Go edition of the <a href="https://oxipress.github.io/">Oxipress</a> project: one binary, the WordPress admin you know, no PHP anywhere.</p>

<p align="center">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white">
  <img alt="Target WordPress 7.1.5" src="https://img.shields.io/badge/target-WordPress%207.1.5-21759B?logo=wordpress&logoColor=white">
  <img alt="License GPL-2.0-or-later" src="https://img.shields.io/badge/license-GPL--2.0--or--later-blue">
</p>

<p align="center">
  <a href="https://oxipress.github.io/">Project page and migration status</a> ·
  <a href="docs/PURSAE-README.md">Full feature guide (from Pursae)</a> ·
  <a href="https://github.com/oxipress/oxipress">Oxipress (Rust edition)</a>
</p>

## What this is

Oxipress is an open project that rewrites WordPress without PHP, in two editions that are measured
against the same WordPress release (7.1.5) so the community can compare them:

| Edition | Language | Repository | Based on |
| --- | --- | --- | --- |
| **Oxipress** | Rust | [oxipress/oxipress](https://github.com/oxipress/oxipress) | [WPRS](https://github.com/cullenwebber/wprs) |
| **GoPress** | Go | this repository | [Pursae](https://github.com/pursae/pursae) |

GoPress starts from **Pursae**, a complete rewrite of WordPress in Go (PostgreSQL or SQLite, built-in
plugins, WebAssembly plugin runtime, MCP server for AI agents). The full history of Pursae is kept in this
repository. On top of it GoPress:

- **does not contact any outside service by default**: the Pursae Manager (hub.pursae.com) link is off
  unless you set `PURSAE_HUB=on`; GoPress has no hub of its own;
- uses the GoPress name and logo in the admin, the login screen and the docs;
- tracks WordPress **7.1.5** and reports how much of it is covered on the
  [project page](https://oxipress.github.io/);
- keeps a small prototype that reads a stock WordPress MySQL/MariaDB database directly, on the
  `prototype/mysql-direct` branch.

The internal identifiers (`wpgo` module, `pursae` binary, `PURSAE_*` variables) are still the upstream ones,
so that upstream fixes merge cleanly. Renaming them is on the roadmap.

## Quick start

```sh
git clone https://github.com/oxipress/gopress.git && cd gopress
go build -o gopress ./cmd/wpgo      # Go 1.27 (GOTOOLCHAIN=auto fetches it)
./gopress serve                     # SQLite in ./data, opens the installer link
```

PostgreSQL, Docker, reverse proxies, backups and migration from WordPress are documented in
[docs/PURSAE-README.md](docs/PURSAE-README.md) and [docs/GUIDE.md](docs/GUIDE.md).

## Thanks

GoPress exists because other people did the hard part first, and shared it.

- **[Pursae](https://github.com/pursae/pursae)**, by **Bora Ata Türkoğlu**, **Aleyna Özyaman** and
  **Davut İlbak**. GoPress is their work with a new name on it. If GoPress is useful to you, star and support
  Pursae.
- **[WordPress](https://wordpress.org/)** and its contributors, whose code, admin, block editor and
  documentation every line here follows.
- **[WPRS](https://github.com/cullenwebber/wprs)**, by **Cullen Webber**, the Rust rewrite the Oxipress
  edition is built on, and the reason we wanted to compare two languages.
- Projects that showed WordPress and Go could meet:
  [0xmattg/go-press](https://github.com/0xmattg/go-press),
  [jasonknight/gopress](https://github.com/jasonknight/gopress) and
  [sogko/go-wordpress](https://github.com/sogko/go-wordpress).

## License

GPL-2.0-or-later, like WordPress and Pursae. See [LICENSE](LICENSE) and [NOTICE](NOTICE) for the
third-party components and their licenses.
