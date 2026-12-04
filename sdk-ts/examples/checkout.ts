/**
 * Checkout in about five minutes:
 *
 *   1. signup        — create the protocol account (first run only)
 *   2. pay           — MsgTransfer with a memo and an order id
 *   3. receipt       — the indexed transaction from the chain
 *   4. retry         — the same order id is rejected, no double charge
 *   5. balance       — the merchant's new balance
 *
 * Run against a local devnet:
 *   make dev            # terminal 1
 *   make checkout-demo  # terminal 2
 */
import {
  DENOM,
  addressFromMnemonic,
  connectMabed,
  createAccount,
  transfer,
  waitForTx,
} from "../src/index.ts";

const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
// Public, valueless devnet keys. Never use them for anything else.
const CUSTOMER_MNEMONIC =
  process.env.MABED_MNEMONIC ??
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";
const MERCHANT_MNEMONIC =
  process.env.MABED_MERCHANT_MNEMONIC ??
  "test test test test test test test test test test test junk";
const PRICE = process.env.MABED_PRICE ?? "2500";

const customer = await connectMabed({ rpc: RPC, mnemonic: CUSTOMER_MNEMONIC });
const merchant = await addressFromMnemonic(MERCHANT_MNEMONIC);

console.log(`rpc        ${RPC}`);
console.log(`customer   ${customer.address}`);
console.log(`merchant   ${merchant}`);
console.log();

// 1. Signup. The first run creates the account; later runs get 1101
//    ("account already exists") and continue.
const signup = await createAccount(customer);
if (signup.code === 0) {
  console.log(`signup     created in ${signup.transactionHash}`);
} else if (signup.code === 1101) {
  console.log("signup     account already exists");
} else {
  throw new Error(`signup failed: ${signup.code} ${signup.rawLog}`);
}

// 2. Pay.
const orderId = `order-${Date.now()}`;
const payment = await transfer(customer, {
  to: merchant,
  amount: PRICE,
  memo: "flat white",
  orderId,
});
if (payment.code !== 0) {
  throw new Error(`payment failed: ${payment.code} ${payment.rawLog}`);
}
console.log(`payment    ${PRICE} ${DENOM} at height ${payment.height}`);
console.log(`order      ${orderId}`);
console.log(`tx         ${payment.transactionHash}`);

// 3. Receipt from the chain.
const receipt = await waitForTx(customer.client, payment.transactionHash);
console.log(`receipt    code=${receipt.code} height=${receipt.height}`);
console.log();

// 4. Retry the same order id. This is the whole point: a flaky network or a
//    double-click cannot charge the customer twice.
const retry = await transfer(customer, {
  to: merchant,
  amount: PRICE,
  memo: "flat white",
  orderId,
});
if (retry.code !== 1200) {
  throw new Error(`expected 1200 on retry, got ${retry.code}: ${retry.rawLog}`);
}
console.log("retry      rejected with code 1200 (no double charge)");

// 5. Merchant balance.
const balance = await customer.client.getBalance(merchant, DENOM);
console.log(`balance    ${balance.amount} ${balance.denom}`);
console.log();
console.log("checkout   OK");
