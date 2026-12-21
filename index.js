#!/usr/bin/env node

const path = require("node:path");
const { spawnSync } = require("node:child_process");

const platform = process.platform;
const arch = process.arch;

const binaries = {
  "linux-x64": "jspackr-linux-x64",
  "linux-arm64": "jspackr-linux-arm64",
  "darwin-x64": "jspackr-darwin-x64",
  "darwin-arm64": "jspackr-darwin-arm64",
  "win32-x64": "jspackr-win32-x64.exe",
  "win32-arm64": "jspackr-win32-arm64.exe",
};

const filename = binaries[`${platform}-${arch}`];

if (!filename) {
  console.error(`Unsupported platform: ${platform}-${arch}`);
  process.exit(1);
}

const binaryPath = path.join(__dirname, "bin", filename);

const result = spawnSync(binaryPath, process.argv.slice(2), {
  stdio: "inherit",
});

if (result.error) {
  console.error(`Failed to execute jspackr: ${result.error.message}`);
  process.exit(1);
}

process.exit(result.status ?? 1);
