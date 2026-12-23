# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-12-23

### Fixed

- release files can be downloaded again, signed with the new key `8D255C780BE4C4C7`; the files of 0.1.0 and 0.2.0 were built again from the same code

## [0.2.0] - 2026-12-23

### Changed

- **Breaking:** `kutt_link` argument `custom_url` is now `custom_endpoint`; rename it in your configuration, existing links stay as they are

## [0.1.0] - 2026-11-30

### Added

- `kutt_link` and `kutt_domain` resources
- `kutt_user` and `kutt_link_stats` data sources
- signed GoReleaser release for the Terraform and OpenTofu registries
