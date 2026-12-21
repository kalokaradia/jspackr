const fs = require("node:fs");
const path = require("node:path");

const version = "v0.5.1";
const baseUrl = "https://github.com/kalokaradia/jspackr/releases/download";

const binaries = {
  "linux-x64": "jspackr-linux-x64",
  "linux-arm64": "jspackr-linux-arm64",
  "darwin-x64": "jspackr-darwin-x64",
  "darwin-arm64": "jspackr-darwin-arm64",
  "win32-x64": "jspackr-win32-x64.exe",
  "win32-arm64": "jspackr-win32-arm64.exe",
};

async function install() {
  const platform = process.platform;
  const arch = process.arch;
  const target = `${platform}-${arch}`;
  const filename = binaries[target];

  if (!filename) {
    throw new Error(`Unsupported platform: ${target}`);
  }

  const binDir = path.join(__dirname, "bin");
  const binaryPath = path.join(binDir, filename);
  const url = `${baseUrl}/${version}/${filename}`;

  fs.mkdirSync(binDir, { recursive: true });

  console.log(`Downloading JSPackr for ${target}...`);

  const response = await fetch(url);

  if (!response.ok) {
    throw new Error(`Download failed: HTTP ${response.status}\n${url}`);
  }

  const buffer = Buffer.from(await response.arrayBuffer());

  if (buffer.length === 0) {
    throw new Error("Downloaded binary is empty.");
  }

  fs.writeFileSync(binaryPath, buffer);

  if (platform !== "win32") {
    fs.chmodSync(binaryPath, 0o755);
  }

  console.log("JSPackr binary installed successfully.");
}

install().catch((error) => {
  console.error("JSPackr installation failed:");
  console.error(error.message);
  process.exit(1);
});
