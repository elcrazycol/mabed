// `protobufjs` predates package exports, so its `minimal` subpath is only
// resolvable from ESM with an explicit `.js` extension. The runtime is bundled
// by tsup; this only fixes the generated declaration file for consumers.
import { readFile, writeFile } from "node:fs/promises";

const file = new URL("../dist/index.d.ts", import.meta.url);
const source = await readFile(file, "utf8");
const fixed = source.replace(
  /(from\s+["'])protobufjs\/minimal(["'])/g,
  "$1protobufjs/minimal.js$2",
);
if (fixed === source) {
  console.warn("protobufjs/minimal import not found in dist/index.d.ts");
}
await writeFile(file, fixed);
