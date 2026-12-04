/**
 * Phase 0 vertical slice: connect to a local Mabed devnet and send a transfer
 * with the TypeScript stack a real developer would use.
 *
 * The mnemonic below is the standard Cosmos test mnemonic. It is a public,
 * valueless devnet key; never use it for anything else.
 *
 *   make dev            # terminal 1
 *   pnpm --dir sdk-ts transfer
 */
import { DirectSecp256k1HdWallet } from "@cosmjs/proto-signing";
import { SigningStargateClient, coin } from "@cosmjs/stargate";

const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
const DENOM = process.env.MABED_DENOM ?? "umbd";
const MNEMONIC =
  process.env.MABED_MNEMONIC ??
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";
const TO = process.env.MABED_TO;
const AMOUNT = process.env.MABED_AMOUNT ?? "1000";

if (!TO) {
  console.error("Set MABED_TO to a mbd1... address");
  process.exit(1);
}

const wallet = await DirectSecp256k1HdWallet.fromMnemonic(MNEMONIC, {
  prefix: "mbd",
});
const [sender] = await wallet.getAccounts();

const client = await SigningStargateClient.connectWithSigner(RPC, wallet);

console.log(`rpc      ${RPC}`);
console.log(`from     ${sender.address}`);
console.log(`to       ${TO}`);
console.log(`amount   ${AMOUNT}${DENOM}`);

const result = await client.sendTokens(
  sender.address,
  TO,
  [coin(AMOUNT, DENOM)],
  { amount: [coin("1000", DENOM)], gas: "200000" },
  `mabed-sdk-${Date.now()}`,
);

console.log(`height   ${result.height}`);
console.log(`tx       ${result.transactionHash}`);
console.log(`code     ${result.code}`);
