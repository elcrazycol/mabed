/**
 * The Phase 4 developer story:
 *
 *   register a webhook -> send a payment -> receive a signed event locally
 *   and the same event over WebSocket.
 *
 * Run against a local devnet and the indexer:
 *   make dev                 # terminal 1
 *   make indexer             # terminal 2
 *   make webhook-demo        # terminal 3
 */
import { createHmac, timingSafeEqual } from "node:crypto";
import { createServer } from "node:http";
import {
  connectIndexer,
  connectMabed,
  transfer,
  type IndexedPayment,
} from "../src/index.ts";

const INDEXER = process.env.MABED_INDEXER_URL ?? "http://127.0.0.1:8088";
const RPC = process.env.MABED_RPC ?? "http://127.0.0.1:26657";
const PORT = Number(process.env.MABED_WEBHOOK_PORT ?? 8787);
const PATH = "/hook";
const SECRET = "whsec_demo_secret_123456";

const merchant = await connectMabed({
  rpc: RPC,
  mnemonic:
    process.env.MABED_MERCHANT_MNEMONIC ??
    "alcohol woman abuse must during monitor noble actual mixed trade anger aisle",
});
const customerAddress =
  process.env.MABED_CUSTOMER_ADDRESS ??
  "mbd15yk64u7zc9g9k2yr2wmzeva5qgwxps6y4sr60x";

const indexer = connectIndexer(INDEXER);

console.log(`indexer    ${INDEXER}`);
console.log(`webhook    http://127.0.0.1:${PORT}${PATH}`);
console.log(`merchant   ${merchant.address}`);
console.log();

// Wait for the indexer to catch up before triggering a payment.
for (let attempt = 0; attempt < 40; attempt += 1) {
  const status = await indexer.status();
  if (status.lag <= 2) break;
  await new Promise((resolve) => setTimeout(resolve, 500));
}

let webhookResolve: (event: {
  signatureOk: boolean;
  event: IndexedPayment;
}) => void;
const webhookReceived = new Promise<{
  signatureOk: boolean;
  event: IndexedPayment;
}>((resolve) => {
  webhookResolve = resolve;
});

const server = createServer((request, response) => {
  if (request.method !== "POST" || request.url !== PATH) {
    response.writeHead(404).end();
    return;
  }
  const chunks: Buffer[] = [];
  request.on("data", (chunk) => chunks.push(chunk as Buffer));
  request.on("end", () => {
    const body = Buffer.concat(chunks);
    const timestamp = request.headers["x-mabed-timestamp"] ?? "";
    const signature = String(request.headers["x-mabed-signature"] ?? "");
    const expected =
      "sha256=" +
      createHmac("sha256", SECRET)
        .update(`${timestamp}.`)
        .update(body)
        .digest("hex");
    const signatureOk =
      expected.length === signature.length &&
      timingSafeEqual(Buffer.from(expected), Buffer.from(signature));
    let event: IndexedPayment;
    try {
      event = JSON.parse(body.toString("utf8")) as IndexedPayment;
    } catch {
      response.writeHead(400).end("invalid json");
      return;
    }
    console.log(
      `webhook    ${signatureOk ? "signature ok" : "SIGNATURE MISMATCH"} · ${event.type} · ${event.id}`,
    );
    response.writeHead(signatureOk ? 200 : 400).end("ok");
    webhookResolve({ signatureOk, event });
  });
});
await new Promise<void>((resolve) => server.listen(PORT, "127.0.0.1", resolve));

// Clean up previous demo endpoints so reruns do not multiply deliveries.
for (const endpoint of await indexer.webhooks()) {
  if (endpoint.url.endsWith(`${PORT}${PATH}`)) {
    await indexer.deleteWebhook(endpoint.id);
  }
}

const { webhook } = await indexer.createWebhook({
  url: `http://127.0.0.1:${PORT}${PATH}`,
  events: ["payment.*"],
  secret: SECRET,
});
console.log(`registered ${webhook.id}`);

let wsResolve: (event: IndexedPayment) => void;
const wsReceived = new Promise<IndexedPayment>((resolve) => {
  wsResolve = resolve;
});
const unsubscribe = indexer.subscribe(
  { types: ["payment.transfer"], address: merchant.address },
  (event) => {
    if (event.type !== "payment.transfer") return;
    console.log(`websocket  ${event.type} · ${event.id} · height ${event.height}`);
    wsResolve(event);
  },
);

const orderId = `webhook-${Date.now()}`;
const payment = await transfer(merchant, {
  to: customerAddress,
  amount: "321",
  memo: "webhook demo",
  orderId,
});
if (payment.code !== 0) {
  throw new Error(`payment failed: ${payment.code} ${payment.rawLog ?? ""}`);
}
console.log(`payment    ${orderId} · ${payment.transactionHash.slice(0, 12)}…`);

const timeout = new Promise<never>((_, reject) =>
  setTimeout(() => reject(new Error("no webhook or websocket event in 25s")), 25_000),
);
const [hook, socketEvent] = await Promise.all([
  Promise.race([webhookReceived, timeout]),
  Promise.race([wsReceived, timeout]),
]);

if (!hook.signatureOk) {
  throw new Error("webhook HMAC did not verify");
}
if (hook.event.id !== socketEvent.id) {
  throw new Error(
    `webhook and websocket disagree: ${hook.event.id} != ${socketEvent.id}`,
  );
}
if (hook.event.data.order_id !== orderId) {
  throw new Error("webhook did not carry the order id");
}

const deliveries = await indexer.deliveries(webhook.id, 5);
console.log(
  `delivery   ${deliveries[0]?.status ?? "missing"} · attempts ${deliveries[0]?.attempts ?? 0}`,
);
console.log("\nOK: signed webhook and live WebSocket event received");

unsubscribe();
server.close();
await indexer.deleteWebhook(webhook.id);
merchant.client.disconnect();
