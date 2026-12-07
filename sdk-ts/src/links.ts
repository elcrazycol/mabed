/**
 * Wallet deep links.
 *
 * A product can hand a payment or a subscription to the Mabed wallet without
 * knowing anything about keys. `mbd:` URIs are the canonical form (QR codes,
 * mobile intents, OS handlers); the web variants open the PWA at its hash
 * route and work in a desktop browser today.
 */

/** A payment intent link: opens the wallet with the intent already loaded. */
export function buildIntentUri(intentId: string): string {
  return `mbd:pay?intent=${encodeURIComponent(intentId)}`;
}

/** The PWA variant of an intent link. */
export function buildWalletIntentLink(
  walletOrigin: string,
  intentId: string,
): string {
  return `${trimOrigin(walletOrigin)}/#/pay/${encodeURIComponent(intentId)}`;
}

export interface SubscribeLinkOptions {
  /** The merchant that will pull funds. */
  payee: string;
  /** Per-period limit in display units, e.g. `"39"` for 39 MBD. */
  limitPerPeriod: string;
  /** Billing period in seconds. Defaults to 30 days. */
  periodSeconds?: number;
  /** Owner-side idempotency key; the wallet and merchant should agree on it. */
  orderId: string;
  memo?: string;
  /** Defaults to `umbd` in the wallet. */
  denom?: string;
  /** Unix seconds; omit or pass 0 for no expiry. */
  expiresAt?: number;
  /** Maximum number of charges; omit or pass 0 for unlimited. */
  maxCharges?: number;
}

/** A subscription request link: opens the wallet's mandate form prefilled. */
export function buildSubscribeUri(options: SubscribeLinkOptions): string {
  return `mbd:subscribe?${subscribeParams(options).toString()}`;
}

/** The PWA variant of a subscription request link. */
export function buildWalletSubscribeLink(
  walletOrigin: string,
  options: SubscribeLinkOptions,
): string {
  return `${trimOrigin(walletOrigin)}/#/subscriptions/new?${subscribeParams(
    options,
  ).toString()}`;
}

function subscribeParams(options: SubscribeLinkOptions): URLSearchParams {
  const params = new URLSearchParams({
    payee: options.payee,
    limit: options.limitPerPeriod,
    period: String(options.periodSeconds ?? 30 * 24 * 60 * 60),
    order: options.orderId,
  });
  if (options.memo) params.set("memo", options.memo);
  if (options.denom) params.set("denom", options.denom);
  if (options.expiresAt) params.set("expires", String(options.expiresAt));
  if (options.maxCharges) params.set("max", String(options.maxCharges));
  return params;
}

function trimOrigin(origin: string): string {
  return origin.replace(/\/+$/, "");
}
