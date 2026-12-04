/**
 * App namespace in TypeScript:
 *
 *   create app -> link a token and a collection -> update metadata
 *
 * Run against a local devnet:
 *   make dev
 *   cd sdk-ts && pnpm app-demo
 */
import {
  connectMabed,
  createApp,
  createNftCollection,
  createToken,
  updateApp,
} from "../src/index.ts";

const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
const MNEMONIC =
  process.env.MABED_MNEMONIC ??
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";

const ctx = await connectMabed({ rpc: RPC, mnemonic: MNEMONIC });
const slug = `coffee-${Date.now()}`;

console.log(`owner      ${ctx.address}`);
console.log(`slug       ${slug}`);
console.log();

const { appId, response: created } = await createApp(ctx, {
  slug,
  name: "Coffee App",
  description: "Loyalty and payments for a coffee chain",
});
if (created.code !== 0) {
  throw new Error(`create app failed: ${created.code} ${created.rawLog}`);
}
console.log(`app        ${appId}`);

const { denom, response: token } = await createToken(ctx, {
  subdenom: `beans-${Date.now()}`,
  name: "Beans",
  symbol: "BEAN",
  decimals: 6,
  appId,
});
if (token.code !== 0) {
  throw new Error(`create token failed: ${token.code} ${token.rawLog}`);
}
console.log(`token      ${denom}`);

const { classId, response: collection } = await createNftCollection(ctx, {
  subdenom: `passes-${Date.now()}`,
  name: "Coffee Passes",
  symbol: "PASS",
  appId,
});
if (collection.code !== 0) {
  throw new Error(`create collection failed: ${collection.code} ${collection.rawLog}`);
}
console.log(`collection ${classId}`);

const updated = await updateApp(ctx, {
  appId,
  name: "Coffee App v2",
  description: "Now with beans and passes",
});
if (updated.code !== 0) {
  throw new Error(`update app failed: ${updated.code} ${updated.rawLog}`);
}
console.log("updated    app metadata");
console.log();
console.log("app        OK");
