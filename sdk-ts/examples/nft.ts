/**
 * NFT factory in TypeScript:
 *
 *   create collection -> mint -> transfer -> non-owner rejected -> burn
 *
 * Run against a local devnet:
 *   make dev
 *   cd sdk-ts && pnpm nft-demo
 */
import {
  addressFromMnemonic,
  burnNft,
  connectMabed,
  createNftCollection,
  mintNft,
  transferNft,
} from "../src/index.ts";

const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
const CUSTOMER_MNEMONIC =
  process.env.MABED_MNEMONIC ??
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";
const MERCHANT_MNEMONIC =
  process.env.MABED_MERCHANT_MNEMONIC ??
  "test test test test test test test test test test test junk";

const ctx = await connectMabed({ rpc: RPC, mnemonic: CUSTOMER_MNEMONIC });
const merchant = await addressFromMnemonic(MERCHANT_MNEMONIC);
const subdenom = `tickets-${Date.now()}`;

console.log(`issuer     ${ctx.address}`);
console.log(`subdenom   ${subdenom}`);
console.log();

const { classId, response: created } = await createNftCollection(ctx, {
  subdenom,
  name: "Event Tickets",
  symbol: "TIX",
  description: "Entry passes, on chain",
  uri: "https://example.com/collection.json",
});
if (created.code !== 0) {
  throw new Error(`create collection failed: ${created.code} ${created.rawLog}`);
}
console.log(`collection ${classId}`);

const minted = await mintNft(ctx, {
  classId,
  nftId: "ticket-1",
  recipient: ctx.address,
  uri: "https://example.com/ticket-1.json",
});
if (minted.code !== 0) {
  throw new Error(`mint failed: ${minted.code} ${minted.rawLog}`);
}
console.log("minted     ticket-1");

const moved = await transferNft(ctx, {
  classId,
  nftId: "ticket-1",
  recipient: merchant,
});
if (moved.code !== 0) {
  throw new Error(`transfer failed: ${moved.code} ${moved.rawLog}`);
}
console.log(`transferred to ${merchant}`);

const denied = await transferNft(ctx, {
  classId,
  nftId: "ticket-1",
  recipient: ctx.address,
});
if (denied.code !== 1504) {
  throw new Error(`expected 1504, got ${denied.code}: ${denied.rawLog}`);
}
console.log("denied     non-owner transfer rejected with 1504");

const burned = await burnNft(ctx, { classId, nftId: "ticket-1" });
if (burned.code !== 0) {
  throw new Error(`burn failed: ${burned.code} ${burned.rawLog}`);
}
console.log("burned     ticket-1 by admin");
console.log();
console.log("nft        OK");
