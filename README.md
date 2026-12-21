# jspackr

`jspackr` is a JavaScript bundler CLI written in Go and powered by esbuild. It bundles one entry point and its imports for browser use.

## Features

- IIFE output by default, with ESM and CommonJS formats available.
- JavaScript, JSX, TypeScript, and TSX transformation through esbuild.
- Optional TypeScript type checking with the project-local compiler preferred and global `tsc` as fallback.
- Minification, linked or inline source maps, build reports, and watch mode.
- JSON configuration with CLI overrides.

Type checking is opt-in. Enable it with `--type-check` or `"typeCheck": true` in `jspackr.config.json`. It runs `tsc --noEmit --project .` and requires a TypeScript project configuration; jspackr does not install TypeScript automatically.

## Requirements and installation

- Building from source requires Go 1.26 or newer (`go.mod`).
- The npm launcher requires Node.js 18 or newer. Binaries are included for Linux, macOS, and Windows on x64 and arm64.

Install from source with Go:

```sh
go install github.com/kalokaradia/jspackr/src/main@latest
```

Or install the npm package:

```sh
npm install --global jspackr
```

## Quick start

```sh
jspackr --input src/index.js --out dist/bundle.js
```

See the [configuration and TypeScript guides](docs/src/content/docs/guides/configuration.md) and [CLI reference](docs/src/content/docs/cli/reference.md) for detailed usage.

## Documentation

You can find the documentation at [jspackr docs](https://jspackr.vercel.app).

## Development

```sh
go test ./...
go vet ./...
go build ./...
```

The project is licensed under MIT; see [LICENSE](LICENSE).
