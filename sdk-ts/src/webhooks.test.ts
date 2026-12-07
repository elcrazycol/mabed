import assert from "node:assert/strict";
import { createHmac } from "node:crypto";
import { test } from "node:test";

import { formatUnits, parseUnits } from "./amounts.ts";
import { buildIntentUri, buildSubscribeUri } from "./links.ts";
import {
  parseWebhookEvent,
  verifyWebhookSignature,
  type WebhookEvent,
} from "./webhooks.ts";

test("formats base units without trailing zeros", () => {
  assert.equal(formatUnits("8900000"), "8.9");
  assert.equal(formatUnits("1000000"), "1");
  assert.equal(formatUnits("0"), "0");
  assert.equal(formatUnits("1"), "0.000001");
  assert.equal(formatUnits("-488000"), "-0.488");
});

test("parses display units exactly", () => {
  assert.equal(parseUnits("8.9"), "8900000");
  assert.equal(parseUnits("0.5"), "500000");
  assert.equal(parseUnits("39"), "39000000");
  assert.equal(parseUnits("-0.000001"), "-1");
  assert.equal(parseUnits(8.9), "8900000");
  assert.throws(() => parseUnits("0.0000001"));
});

test("builds intent and subscription links", () => {
  assert.equal(buildIntentUri("pi_abc"), "mbd:pay?intent=pi_abc");
  const uri = buildSubscribeUri({
    payee: "mbd1merchant",
    limitPerPeriod: "39",
    orderId: "club-anna",
    memo: "BITE Club",
  });
  const parsed = new URL(uri.replace("mbd:", "https://mbd.local/"));
  assert.equal(parsed.searchParams.get("payee"), "mbd1merchant");
  assert.equal(parsed.searchParams.get("limit"), "39");
  assert.equal(parsed.searchParams.get("period"), "2592000");
  assert.equal(parsed.searchParams.get("order"), "club-anna");
  assert.equal(parsed.searchParams.get("memo"), "BITE Club");
});

test("verifies the indexer webhook signature", async () => {
  const secret = "whsec_demo_secret_123456";
  const timestamp = 1_700_000_000;
  const body = JSON.stringify({ id: "evt_1", type: "payment.intent.paid" });
  const signature =
    "sha256=" +
    createHmac("sha256", secret)
      .update(`${timestamp}.`)
      .update(body)
      .digest("hex");

  assert.equal(
    await verifyWebhookSignature({ secret, timestamp, body, signature }),
    true,
  );
  assert.equal(
    await verifyWebhookSignature({
      secret,
      timestamp: timestamp + 1,
      body,
      signature,
    }),
    false,
  );
  assert.equal(
    await verifyWebhookSignature({
      secret: "wrong",
      timestamp,
      body,
      signature,
    }),
    false,
  );
});

test("parses a verified webhook event", () => {
  const event = parseWebhookEvent<{ intent_id: string }>(
    JSON.stringify({
      id: "evt_1",
      type: "payment.intent.paid",
      height: 10,
      tx_hash: "ABC",
      block_time: "2026-12-07T10:00:00Z",
      data: { intent_id: "pi_1" },
    }),
  );
  assert.equal(event.data.intent_id, "pi_1");
  assert.equal(event.type, "payment.intent.paid");
  assert.throws(() => parseWebhookEvent("{}"));
});

test("webhook event type narrows", () => {
  const event = { type: "payment.transfer" } as WebhookEvent;
  assert.equal(event.type, "payment.transfer");
});
