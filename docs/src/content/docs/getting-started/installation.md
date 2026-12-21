---
title: Installation
description: Install jspackr with Go or use the npm package where a binary is published.
---

## Requirements

Building from source requires Go 1.26 or newer, as specified by the repository's `go.mod`. The npm launcher requires Node.js 18 or newer. Type checking also requires a TypeScript compiler and the Node.js runtime version supported by that compiler.

## Install with Go

Install the latest module version and ensure Go's binary directory is on your `PATH`:

```sh
go install github.com/kalokaradia/jspackr/src/main@latest
```

## Install from npm

The npm package includes prebuilt binaries for Linux, macOS, and Windows on x64 and arm64. For other systems, install from source with Go.

```sh
npm install --global jspackr
```

## Verify

```sh
jspackr --version
jspackr --help
```

The CLI currently reports version `0.5.0` by default. Release builds can inject another version; `--version` prints the version embedded in the executable.
