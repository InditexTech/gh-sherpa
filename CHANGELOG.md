# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- [#213](https://github.com/InditexTech/gh-sherpa/issues/213) Stop `create-pr --dry-run` from creating or switching branches, and report the branch it would create
- [#215](https://github.com/InditexTech/gh-sherpa/issues/215) Make `gh sherpa --version` report the release version tracked by GitHub CLI.

## [1.10.0] - 2026-11-24

### Added

- [#209](https://github.com/InditexTech/gh-sherpa/issues/209) Resolve `${env.NAME}` references in YAML configuration values.

### Documentation

- [#98](https://github.com/InditexTech/gh-sherpa/issues/98) Clarify the combined `max_length` calculation, truncation warnings, and the `keep_issue_id` opt-in.

### Fixed

- [#135](https://github.com/InditexTech/gh-sherpa/issues/135) Warn when `max_length` crops the issue identifier of a branch name, add the `keep_issue_id` branch setting to keep it whole, and crop branch names by characters instead of bytes without leaving a trailing `/`, `.` or `.lock`
- [#135](https://github.com/InditexTech/gh-sherpa/issues/135) Reuse branches without a description when creating a pull request with an explicit issue ID, without matching longer issue numbers

## [1.9.0] - 2026-10-21

### Fixed

- [#200](https://github.com/InditexTech/gh-sherpa/pull/200) Read `--pr-body-file` in `create-pr` when `--pr-title` is also set

### Dependencies

- [#201](https://github.com/InditexTech/gh-sherpa/issues/201) Bump Go to 1.27.3 so builds no longer trust the compromised eMudhra intermediate CA certificates
- [#197](https://github.com/InditexTech/gh-sherpa/pull/197) Bump `github.com/cli/go-gh/v2` from 2.13.0 to 2.16.2

## [1.8.0] - 2026-09-09

### Added

- [#185](https://github.com/InditexTech/gh-sherpa/pull/185) Add support for creating Git worktrees

## [1.7.0] - 2026-09-03

### Added

- [#177](https://github.com/InditexTech/gh-sherpa/pull/177) Add `--skip-git-hooks` to `create-pr` for generated commits and pushes

## [1.6.2] - 2026-08-28

### Security

- [#163](https://github.com/InditexTech/gh-sherpa/pull/163) Restrict permissions in the pull request verification workflow
- [#164](https://github.com/InditexTech/gh-sherpa/pull/164) Resolve CodeQL findings and add Dependabot configuration
- [#165](https://github.com/InditexTech/gh-sherpa/pull/165) Restrict permissions in the release workflow

### Dependencies

- [#166](https://github.com/InditexTech/gh-sherpa/pull/166) Bump `fsfe/reuse-action` from 3 to 6
- [#167](https://github.com/InditexTech/gh-sherpa/pull/167) Bump `actions/setup-go` from 6 to 7
- [#168](https://github.com/InditexTech/gh-sherpa/pull/168) Bump `github.com/spf13/cobra` from 1.8.0 to 1.10.2
- [#169](https://github.com/InditexTech/gh-sherpa/pull/169) Bump `actions/checkout` from 6 to 7
- [#170](https://github.com/InditexTech/gh-sherpa/pull/170) Bump `github.com/andygrunwald/go-jira` from 1.16.0 to 1.17.0
- [#171](https://github.com/InditexTech/gh-sherpa/pull/171) Bump `github.com/spf13/viper` from 1.18.2 to 1.21.0
- [#172](https://github.com/InditexTech/gh-sherpa/pull/172) Bump `actions/setup-node` from 5 to 7
- [#173](https://github.com/InditexTech/gh-sherpa/pull/173) Bump `github.com/go-playground/validator/v10` from 10.16.0 to 10.30.3
- [#174](https://github.com/InditexTech/gh-sherpa/pull/174) Bump `github.com/stretchr/testify` from 1.8.4 to 1.12.1

## [1.6.1] - 2026-07-28

### Fixed

- [#160](https://github.com/InditexTech/gh-sherpa/issues/160) The initial empty commit created by Sherpa now includes a `Signed-off-by` trailer (`-s`), so it passes DCO `Check Signed-Off-By` rules

## [1.6.0] - 2026-05-28

### Added

- [#157](https://github.com/InditexTech/gh-sherpa/issues/157) feat: add AI-friendly CLI flags for non-interactive usage
- [#155](https://github.com/InditexTech/gh-sherpa/issues/155) Pending-commits confirmation prompt ignores --yes

## [1.5.1] - 2026-03-03

### Fixed

- [#145](https://github.com/InditexTech/gh-sherpa/issues/145) fix: The new --prefer-hotfix argument does not behave as intended

## [1.5.0] - 2025-11-17

### Added

- [#138](https://github.com/InditexTech/gh-sherpa/issues/138) Allow to prefer hotfix branch when creating from a bug report issue with -y

### Fixed

- [#142](https://github.com/InditexTech/gh-sherpa/issues/142) Integer overflow error when unmarshaling GitHub API responses with large Label IDs

## [1.4.1] - 2025-10-13

### Fixed

- [#132](https://github.com/InditexTech/gh-sherpa/issues/132) Create Pull Request from fork fails when setting labels if you don't have permissions

## [1.4.0] - 2025-07-24

### Added

- [#121](https://github.com/InditexTech/gh-sherpa/issues/121) Fork support for external contributors

## [1.3.1] - 2025-05-29

### Fixed

- [#119](https://github.com/InditexTech/gh-sherpa/issues/119) Prevent branches ending with dash

## [1.3.0] - 2025-04-04

### Added

- [#114](https://github.com/InditexTech/gh-sherpa/issues/114) Add Pull Request template support for create-pr command
- [#113](https://github.com/InditexTech/gh-sherpa/issues/113) Update SECURITY.md

## [1.2.0] - 2024-06-11

### Added

- [#94](https://github.com/InditexTech/gh-sherpa/issues/94) Branch naming not working for types other than feature
- [#93](https://github.com/InditexTech/gh-sherpa/issues/93) Branch Name Length Control Configurable
- [#82](https://github.com/InditexTech/gh-sherpa/issues/82) Add REUSE Compliance workflow

### Refactored

- [#91](https://github.com/InditexTech/gh-sherpa/issues/91) Refactor flow and extract nested functionality
- [#90](https://github.com/InditexTech/gh-sherpa/issues/90) Refactor domain issue and avoid injection
- [#86](https://github.com/InditexTech/gh-sherpa/issues/86) Use fakes instead of mocks for use case tests

### Fixed

- [#95](https://github.com/InditexTech/gh-sherpa/issues/95) Cannot create pull request if remote branch already exists
- [#88](https://github.com/InditexTech/gh-sherpa/issues/88) Pull Request ID as Issue ID
- [#81](https://github.com/InditexTech/gh-sherpa/issues/81) Prevent pushing local branch if remote branch already exists with the same name
- [#79](https://github.com/InditexTech/gh-sherpa/issues/79) Warns about duplicated branches but that's not the case

## [1.1.1] - 2024-02-13

### Documentation

- [#64](https://github.com/InditexTech/gh-sherpa/issues/64) Add `SECURITY.md` file

### Fixed

- [#68](https://github.com/InditexTech/gh-sherpa/issues/68) Version is not shown when gh extension list

## [1.1.0] - 2024-01-16

### Added

- [#58](https://github.com/InditexTech/gh-sherpa/issues/58) Add `kind/internal` label to `internal` issue label in default config
- [#51](https://github.com/InditexTech/gh-sherpa/issues/51) Add GitHub issue type label to the generated pull request

### Documentation

- [#57](https://github.com/InditexTech/gh-sherpa/issues/57) Add CLA signature requirement to contribute in CONTRIBUTING.md file

### Fixed

- [#43](https://github.com/InditexTech/gh-sherpa/issues/43) 404 when accessing configuration link

## [1.0.0] - 2023-12-22

### Added

- [#40](https://github.com/InditexTech/gh-sherpa/issues/40) Add `kind/dependency` label to `dependency` issue label in default config
- [#20](https://github.com/InditexTech/gh-sherpa/issues/20) Validate configuration
- [#18](https://github.com/InditexTech/gh-sherpa/issues/18) Configuration file with comments
- [#9](https://github.com/InditexTech/gh-sherpa/issues/9) Insecure TLS enabled by default

### Dependencies

- [#41](https://github.com/InditexTech/gh-sherpa/issues/41) Bump `github.com/go-playground/validator/v10` to latest version
- [#38](https://github.com/InditexTech/gh-sherpa/issues/38) Bump `github.com/spf13/viper` to latest version (`v1.18.2`)
- [#37](https://github.com/InditexTech/gh-sherpa/issues/37) Bump `github.com/spf13/cobra` to latest version (`v1.8.0`)
- [#30](https://github.com/InditexTech/gh-sherpa/issues/30) New release of go-gh

### Refactored

- [#36](https://github.com/InditexTech/gh-sherpa/issues/36) Update to go1.21.5 and replace `golang.org/x/exp/slices` with the `slices` in the std library
- [#11](https://github.com/InditexTech/gh-sherpa/issues/11) Allow branch prefix with issue type mapping
- [#10](https://github.com/InditexTech/gh-sherpa/issues/10) Extract interactive flag to a global level

### Documentation

- [#15](https://github.com/InditexTech/gh-sherpa/issues/15) Improve and update documentation

[Unreleased]: https://github.com/InditexTech/gh-sherpa/compare/v1.10.0...HEAD

[1.10.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.9.0...v1.10.0

[1.9.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.8.0...v1.9.0

[1.8.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.7.0...v1.8.0

[1.7.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.6.2...v1.7.0

[1.6.2]: https://github.com/InditexTech/gh-sherpa/compare/v1.6.1...v1.6.2

[1.6.1]: https://github.com/InditexTech/gh-sherpa/compare/v1.6.0...v1.6.1

[1.6.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.5.1...v1.6.0

[1.5.1]: https://github.com/InditexTech/gh-sherpa/compare/v1.5.0...v1.5.1

[1.5.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.4.1...v1.5.0

[1.4.1]: https://github.com/InditexTech/gh-sherpa/compare/v1.4.0...v1.4.1

[1.4.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.3.1...v1.4.0

[1.3.1]: https://github.com/InditexTech/gh-sherpa/compare/v1.3.0...v1.3.1

[1.3.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.2.0...v1.3.0

[1.2.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.1.1...v1.2.0

[1.1.1]: https://github.com/InditexTech/gh-sherpa/compare/v1.1.0...v1.1.1

[1.1.0]: https://github.com/InditexTech/gh-sherpa/compare/v1.0.0...v1.1.0

[1.0.0]: https://github.com/InditexTech/gh-sherpa/releases/tag/v1.0.0
