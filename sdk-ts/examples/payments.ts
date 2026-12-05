/**
 * Payment flows in TypeScript:
 *
 *   intent    create -> pay -> refund / settle
 *   escrow    fund -> release / refund
 *   mandate   subscribe -> charge -> limit -> revoke
 *
 * Two devnet keys are used: a merchant and a customer. Both are public test
 * mnemonics and exist only on the throwaway local devnet.
 *
 * Run against a local devnet:
 *   make dev                 # terminal 1
 *   pnpm payment-flow        # terminal 2
 *
 * The customer needs a balance. On a fresh devnet run:
 *   ./scripts/devnet.sh init      # funds the demo customer
 */
import type { DeliverTxResponse } from "@cosmjs/stargate";
import {
  addressFromMnemonic,
  addressToBytes,
  cancelIntent,
  chargeMandate,
  connectMabed,
  connectMabedQueries,
  createAccount,
  createEscrow,
  createIntent,
  createMandate,
  escrowIdFor,
  intentIdFor,
  mandateIdFor,
  payIntent,
  refundEscrow,
  refundIntent,
  releaseEscrow,
  revokeMandate,
  settleIntent,
} from "../src/index.ts";

const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
const MERCHANT_MNEMONIC =
  process.env.MABED_MERCHANT_MNEMONIC ??
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";
const CUSTOMER_MNEMONIC =
  process.env.MABED_CUSTOMER_MNEMONIC ??
  "test test test test test test test test test test test junk";
const DENOM = "umbd";

const merchant = await connectMabed({ rpc: RPC, mnemonic: MERCHANT_MNEMONIC });
const customer = await connectMabed({ rpc: RPC, mnemonic: CUSTOMER_MNEMONIC });
const queries = await connectMabedQueries(RPC);
const merchantAddr = merchant.address;
const customerAddr = customer.address;

console.log(`rpc        ${RPC}`);
console.log(`merchant   ${merchantAddr}`);
console.log(`customer   ${customerAddr}`);
console.log();

function assertCode(response: DeliverTxResponse, expected: number, label: string) {
  if (response.code !== expected) {
    throw new Error(
      `${label}: code ${response.code}, expected ${expected}: ${response.rawLog ?? ""}`,
    );
  }
  console.log(`ok   ${label}${response.code === 0 ? ` (${response.transactionHash.slice(0, 10)}…)` : ` (rejected ${response.code})`}`);
}

async function ensureAccount(ctx: typeof customer, label: string) {
  const response = await createAccount(ctx);
  if (response.code === 1101) {
    console.log(`ok   ${label} account exists`);
    return;
  }
  assertCode(response, 0, `${label} account created`);
}

async function balance(address: string): Promise<string> {
  const coins = await queries.bank.allBalances(address);
  const coin = coins.find((item) => item.denom === DENOM);
  return coin?.amount ?? "0";
}

await ensureAccount(merchant, "merchant");
await ensureAccount(customer, "customer");

const customerBalance = await balance(customerAddr);
console.log(`balance customer ${customerBalance} ${DENOM}`);
if (customerBalance === "0") {
  throw new Error(
    "customer has no funds; fund it on the devnet or rerun ./scripts/devnet.sh init",
  );
}
console.log();

// ---------------------------------------------------------------------------
// Intent: create -> pay -> refund
// ---------------------------------------------------------------------------

const orderRefund = `intent-refund-${Date.now()}`;
const intent1 = await createIntent(merchant, {
  amount: "2500",
  orderId: orderRefund,
  memo: "flat white",
  ttlSeconds: 3600,
});
assertCode(intent1.response, 0, "create intent (to refund)");
const intent1Id = intent1.intentId;
if (intent1Id !== intentIdFor(merchantAddr, orderRefund)) {
  throw new Error("intent id is not deterministic");
}

assertCode(
  await payIntent(customer, { intentId: intent1Id, amount: "2500" }),
  0,
  "pay intent",
);
assertCode(
  await refundIntent(merchant, intent1Id, "customer changed their mind"),
  0,
  "refund intent",
);

// ---------------------------------------------------------------------------
// Intent: create -> pay -> settle
// ---------------------------------------------------------------------------

const orderSettle = `intent-settle-${Date.now()}`;
const intent2 = await createIntent(merchant, {
  amount: "4200",
  orderId: orderSettle,
  memo: "two flat whites",
  metadata: JSON.stringify({ table: 7 }),
  ttlSeconds: 3600,
});
assertCode(intent2.response, 0, "create intent (to settle)");
assertCode(
  await payIntent(customer, { intentId: intent2.intentId, amount: "4200" }),
  0,
  "pay second intent",
);
assertCode(
  await settleIntent(merchant, intent2.intentId),
  0,
  "settle intent",
);

const settled = await queries.payments.Intent({
  intentId: intent2.intentId,
});
if (!settled.intent || settled.intent.status !== 3) {
  throw new Error(`intent status is ${settled.intent?.status}, expected SETTLED`);
}
console.log("ok   intent is settled on chain");

// Cancel an unpaid intent.
const orderCancel = `intent-cancel-${Date.now()}`;
const intent3 = await createIntent(merchant, {
  amount: "1000",
  orderId: orderCancel,
  memo: "cancelled order",
  ttlSeconds: 3600,
});
assertCode(intent3.response, 0, "create intent (to cancel)");
assertCode(await cancelIntent(merchant, intent3.intentId), 0, "cancel intent");
console.log();

// ---------------------------------------------------------------------------
// Escrow: fund -> release
// ---------------------------------------------------------------------------

const orderRelease = `escrow-release-${Date.now()}`;
const escrow1 = await createEscrow(customer, {
  payee: merchantAddr,
  amount: "3000",
  orderId: orderRelease,
  memo: "delivery deposit",
  ttlSeconds: 3600,
});
assertCode(escrow1.response, 0, "fund escrow");
if (escrow1.escrowId !== escrowIdFor(customerAddr, orderRelease)) {
  throw new Error("escrow id is not deterministic");
}
assertCode(await releaseEscrow(customer, escrow1.escrowId), 0, "release escrow");

// Escrow: fund -> payee refunds.
const orderEscrowRefund = `escrow-refund-${Date.now()}`;
const escrow2 = await createEscrow(customer, {
  payee: merchantAddr,
  amount: "1800",
  orderId: orderEscrowRefund,
  memo: "held order",
  ttlSeconds: 3600,
});
assertCode(escrow2.response, 0, "fund second escrow");
assertCode(
  await refundEscrow(merchant, escrow2.escrowId, "out of stock"),
  0,
  "payee refunds escrow",
);
console.log();

// ---------------------------------------------------------------------------
// Mandate: subscribe -> charge -> limit -> revoke
// ---------------------------------------------------------------------------

const orderMandate = `mandate-${Date.now()}`;
const mandate = await createMandate(customer, {
  payee: merchantAddr,
  denom: DENOM,
  limitPerPeriod: "2000",
  periodSeconds: 24 * 60 * 60,
  maxCharges: 3,
  memo: "coffee subscription",
  orderId: orderMandate,
});
assertCode(mandate.response, 0, "create mandate");
if (mandate.mandateId !== mandateIdFor(customerAddr, orderMandate)) {
  throw new Error("mandate id is not deterministic");
}

assertCode(
  await chargeMandate(merchant, {
    mandateId: mandate.mandateId,
    amount: "1500",
    orderId: `${orderMandate}-1`,
  }),
  0,
  "charge mandate",
);
assertCode(
  await chargeMandate(merchant, {
    mandateId: mandate.mandateId,
    amount: "1000",
    orderId: `${orderMandate}-2`,
  }),
  1215,
  "charge above the period limit is rejected",
);
assertCode(
  await chargeMandate(merchant, {
    mandateId: mandate.mandateId,
    amount: "500",
    orderId: `${orderMandate}-1`,
  }),
  1216,
  "duplicate charge id is rejected",
);
assertCode(await revokeMandate(customer, mandate.mandateId), 0, "revoke mandate");
assertCode(
  await chargeMandate(merchant, {
    mandateId: mandate.mandateId,
    amount: "100",
    orderId: `${orderMandate}-3`,
  }),
  1214,
  "charge after revoke is rejected",
);

const charges = await queries.payments.MandateCharges({
  mandateId: mandate.mandateId,
});
console.log(`ok   mandate has ${charges.charges.length} recorded charge(s)`);

// A paid intent cannot be paid twice: show the code, not just the message.
const duplicate = await payIntent(customer, {
  intentId: intent1Id,
  amount: "2500",
});
assertCode(duplicate, 1207, "paying a refunded intent is rejected");
console.log();

// Print what the dashboard can also see.
for (const address of [customerAddr, merchantAddr]) {
  const intents = await queries.payments.IntentsByPayee({
    payee: addressToBytes(address),
    status: 0,
  });
  console.log(
    `intents for ${address}: ${intents.intents.length}`,
  );
}

queries.disconnect();
merchant.client.disconnect();
customer.client.disconnect();
console.log("\nOK");
