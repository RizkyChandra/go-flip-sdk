# Changelog

All notable changes follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.0.1] - 2026-08-13

### Fixed

- Corrected the settlement report status endpoint to match Flip's generated API reference.
- Return validation errors for malformed multipart uploads instead of panicking on nil readers.

## [1.0.0] - 2026-08-13

### Added

- Dependency-free clients for every endpoint in the supplied Flip API specification.
- Context-aware transport, Basic authentication, typed API errors, configurable origins, multipart uploads, callbacks, and precision-safe identifiers.
- CI, GoReleaser v2 source releases, documentation, and MIT license.

[Unreleased]: https://github.com/RizkyChandra/go-flip-sdk/compare/v1.0.1...HEAD
[1.0.1]: https://github.com/RizkyChandra/go-flip-sdk/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/RizkyChandra/go-flip-sdk/releases/tag/v1.0.0
