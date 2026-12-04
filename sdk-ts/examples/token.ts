/**
 * Token factory in TypeScript:
 *
 *   create -> mint -> transfer -> freeze blocks -> unfreeze -> burn
 *
 * Run against a local devnet:
 *   make dev
 *   cd sdk-ts && pnpm token
 */
import {
  DENOM,
  addressFromMnemonic,
  burnToken,
  connectMabed,
  createToken,
  freezeToken,
  mintToken,
  transfer,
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
const subdenom = `demo-${Date.now()}`;

console.log(`issuer     ${ctx.address}`);
console.log(`subdenom   ${subdenom}`);
console.log();

const { denom, response: created } = await createToken(ctx, {
  subdenom,
  name: "Demo Coffee",
  symbol: "DEMO",
  decimals: 6,
  description: "Created from the TypeScript SDK",
});
if (created.code !== 0) {
  throw new Error(`create token failed: ${created.code} ${created.rawLog}`);
}
console.log(`token      ${denom}`);

const minted = await mintToken(ctx, {
  denom,
  amount: "1000000",
  recipient: ctx.address,
});
if (minted.code !== 0) {
  throw new Error(`mint failed: ${minted.code} ${minted.rawLog}`);
}
console.log("minted     1,000,000");

const paid = await transfer(ctx, {
  to: merchant,
  amount: "1500",
  denom,
  memo: "first sale",
  orderId: `${subdenom}-order-1`,
});
if (paid.code !== 0) {
  throw new Error(`transfer failed: ${paid.code} ${paid.rawLog}`);
}
console.log(`paid       1,500 to ${merchant}`);

const frozen = await freezeToken(ctx, {
  denom,
  account: ctx.address,
  frozen: true,
});
if (frozen.code !== 0) {
  throw new Error(`freeze failed: ${frozen.code} ${frozen.rawLog}`);
}
console.log("frozen     issuer account");

const blocked = await transfer(ctx, {
  to: merchant,
  amount: "1",
  denom,
  orderId: `${subdenom}-order-2`,
});
if (blocked.code !== 1406) {
  throw new Error(`expected 1406 while frozen, got ${blocked.code}: ${blocked.rawLog}`);
}
console.log("blocked    transfer rejected with 1406");

const unfrozen = await freezeToken(ctx, {
  denom,
  account: ctx.address,
  frozen: false,
});
if (unfrozen.code !== 0) {
  throw new Error(`unfreeze failed: ${unfrozen.code} ${unfrozen.rawLog}`);
}
console.log("unfrozen   issuer account");

const burned = await burnToken(ctx, {
  denom,
  amount: "500",
  from: ctx.address,
});
if (burned.code !== 0) {
  throw new Error(`burn failed: ${burned.code} ${burned.rawLog}`);
}
console.log("burned     500");

const balance = await ctx.client.getBalance(ctx.address, denom);
console.log(`balance    ${balance.amount} ${denom.split("/").pop()}`);
const feeBalance = await ctx.client.getBalance(ctx.address, DENOM);
console.log(`fees       ${feeBalance.amount} ${feeBalance.denom}`);
console.log();
console.log("token      OK");
