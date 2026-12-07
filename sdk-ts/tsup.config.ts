import { defineConfig } from "tsup";

export default defineConfig({
  entry: ["src/index.ts"],
  format: ["esm"],
  target: "es2022",
  platform: "neutral",
  dts: true,
  clean: true,
  splitting: false,
  sourcemap: false,
  treeshake: true,
  // CosmJS is a peer-like runtime dependency: keep it external so consumers
  // share one copy. The generated protobuf code and `long` are bundled, which
  // keeps the published package working in Node ESM, browsers and edge runtimes.
  external: [/^@cosmjs\//],
  noExternal: [/^protobufjs(\/|$)/, /^long$/],
});
