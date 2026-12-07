/**
 * Indexer webhook helpers.
 *
 * The indexer signs every delivery with HMAC-SHA256 over
 * `<unix timestamp>.<raw body>` and sends the result in `X-Mabed-Signature`.
 * These helpers work in Node, Bun, Deno, Cloudflare Workers and browsers via
 * the standard WebCrypto API, so a merchant can verify a hook anywhere.
 */

export interface WebhookEventData {
  /** Coin amount in the chain's canonical format, e.g. `"8900000umbd"`. */
  amount?: string;
  denom?: string;
  intent_id?: string;
  escrow_id?: string;
  mandate_id?: string;
  order_id?: string;
  app_id?: string;
  payer?: string;
  payee?: string;
  owner?: string;
  sender?: string;
  recipient?: string;
  status?: string;
  reason?: string;
  height?: number;
  tx_hash?: string;
  block_time?: string;
  [key: string]: unknown;
}

export interface WebhookEvent<T = WebhookEventData> {
  id: string;
  type: WebhookEventType;
  height: number;
  tx_hash: string;
  block_time: string;
  data: T;
}

/** Event names emitted by the indexer today. */
export const WEBHOOK_EVENT_TYPES = [
  "payment.intent.created",
  "payment.intent.paid",
  "payment.intent.settled",
  "payment.intent.refunded",
  "payment.intent.cancelled",
  "payment.intent.expired",
  "payment.escrow.funded",
  "payment.escrow.released",
  "payment.escrow.refunded",
  "payment.escrow.expired",
  "payment.mandate.created",
  "payment.mandate.charged",
  "payment.mandate.revoked",
  "payment.mandate.expired",
  "payment.transfer",
] as const;

/** Known event names plus forward-compatible custom strings. */
export type WebhookEventType =
  | (typeof WEBHOOK_EVENT_TYPES)[number]
  | (string & {});

export interface VerifyWebhookOptions {
  /** The endpoint secret returned by `POST /v1/webhooks`. */
  secret: string;
  /** `X-Mabed-Timestamp` header, as seconds or a string. */
  timestamp: number | string;
  /** Raw request body, before JSON parsing. */
  body: string | Uint8Array;
  /** `X-Mabed-Signature` header, including the `sha256=` prefix. */
  signature: string;
}

/**
 * Verifies the signature of an indexer webhook delivery.
 *
 * Always pass the raw body: re-serialising JSON changes the bytes and breaks
 * the signature.
 */
export async function verifyWebhookSignature(
  options: VerifyWebhookOptions,
): Promise<boolean> {
  const { secret, timestamp, signature } = options;
  if (!secret || !signature) return false;

  const encoder = new TextEncoder();
  const prefix = encoder.encode(`${timestamp}.`);
  const body =
    typeof options.body === "string" ? encoder.encode(options.body) : options.body;
  const payload = new Uint8Array(prefix.length + body.length);
  payload.set(prefix, 0);
  payload.set(body, prefix.length);

  const key = await crypto.subtle.importKey(
    "raw",
    encoder.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const mac = new Uint8Array(await crypto.subtle.sign("HMAC", key, payload));
  let hex = "";
  for (const byte of mac) hex += byte.toString(16).padStart(2, "0");
  return timingSafeEqual(`sha256=${hex}`, signature);
}

/** Parses a webhook body after the signature has been verified. */
export function parseWebhookEvent<T = WebhookEventData>(
  body: string | Uint8Array,
): WebhookEvent<T> {
  const text =
    typeof body === "string" ? body : new TextDecoder().decode(body);
  let event: unknown;
  try {
    event = JSON.parse(text);
  } catch {
    throw new Error("webhook body is not valid JSON");
  }
  if (
    !event ||
    typeof event !== "object" ||
    typeof (event as WebhookEvent).id !== "string" ||
    typeof (event as WebhookEvent).type !== "string"
  ) {
    throw new Error("webhook body is missing id or type");
  }
  return event as WebhookEvent<T>;
}

/** Constant-time comparison for equal-length ASCII strings. */
function timingSafeEqual(left: string, right: string): boolean {
  if (left.length !== right.length) return false;
  let diff = 0;
  for (let index = 0; index < left.length; index += 1) {
    diff |= left.charCodeAt(index) ^ right.charCodeAt(index);
  }
  return diff === 0;
}
