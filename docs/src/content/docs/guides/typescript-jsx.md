---
title: TypeScript and JSX
description: Transform TypeScript and JSX syntax and optionally check types with tsc.
---

esbuild selects a loader from each file extension. jspackr can bundle JavaScript, JSX, TypeScript, and TSX. Transformation strips TypeScript syntax; it does not check types by itself.

```ts title="src/index.ts"
type User = { name: string };
const user: User = { name: 'Ada' };
console.log(`Hello, ${user.name}`);
```

```sh
jspackr -i src/index.ts -o dist/app.js
```

## Enable type checking

Type checking is optional. Install TypeScript in the project for predictable local resolution:

```sh
npm install --save-dev typescript
```

Enable it with the CLI:

```sh
jspackr -i src/index.ts -o dist/app.js --type-check
```

Or add `typeCheck` to `jspackr.config.json`:

```json title="jspackr.config.json"
{
  "input": "src/index.ts",
  "output": "dist/app.js",
  "typeCheck": true
}
```

jspackr runs `tsc --noEmit --project .` before bundling. It searches the project and parent workspace `node_modules/.bin` directories first, then falls back to `tsc` on `PATH`. It does not install TypeScript. If neither compiler is found, jspackr prints an install instruction. Successful compiler output is suppressed; on failure, the original TypeScript diagnostics are printed and no bundle is produced.

The `--type-check` flag can turn checking on, but omitting it does not turn off `"typeCheck": true` from config. In watch mode, type checking runs before each change-triggered rebuild.

## TypeScript project configuration

The compiler reads the current project's `tsconfig.json` as-is, including file selection, `compilerOptions`, JSX settings, and `include` / `exclude`. jspackr does not rewrite or generate `tsconfig.json`. Without a project configuration, `tsc --project .` fails with TypeScript's project-configuration diagnostic.

JavaScript files are checked only if TypeScript configuration enables it, usually with both `allowJs` and `checkJs`. esbuild still performs the transformation and bundling after checking succeeds. JSX/TSX type checking also follows the project's TypeScript settings; jspackr does not expose JSX runtime, factory, or import-source options.

A valid TypeScript assignment passes:

```ts
const age: number = 15;
export {};
```

This assignment fails type checking and prevents bundling:

```ts
const age: number = 'hello';
export {};
```

See the [configuration reference](/reference/configuration/) and [CLI reference](/cli/reference/) for the exact option names.