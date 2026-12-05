/**
 * Client for the mabed-indexer sidecar: history, balances, payment objects,
 * webhook management and live payment events over WebSocket.
 */
export const DEFAULT_INDEXER = "http://127.0.0.1:8088";

export interface IndexerStatus {
  chain_id: string;
  indexed_height: number;
  latest_height: number;
  lag: number;
  catching_up: boolean;
  webhooks: number;
  rpc: string;
}

export interface IndexedPayment {
  id: string;
  type: string;
  height: number;
  tx_hash: string;
  object_type: string;
  object_id: string;
  app_id: string;
  addresses: string[];
  block_time: string;
  data: Record<string, unknown>;
}

export interface IndexedTransfer {
  id: string;
  height: number;
  tx_hash: string;
  sender: string;
  recipient: string;
  amount: string;
  memo: string;
  order_id: string;
  app_id: string;
  block_time: string;
}

export interface IndexedBalance {
  denom: string;
  amount: string;
  updated_height: number;
}

export interface IndexedIntent {
  intent_id: string;
  payee: string;
  payer: string;
  amount: string;
  denom: string;
  memo: string;
  metadata: string;
  order_id: string;
  app_id: string;
  status: string;
  created_height: number;
  created_at?: string;
  paid_at?: string;
  settled_at?: string;
  refunded_at?: string;
  cancelled_at?: string;
  expired_at?: string;
  expires_at?: string;
  updated_height: number;
}

export interface IndexedEscrow {
  escrow_id: string;
  payer: string;
  payee: string;
  amount: string;
  denom: string;
  memo: string;
  order_id: string;
  app_id: string;
  status: string;
  created_height: number;
  created_at?: string;
  expires_at?: string;
  closed_at?: string;
  updated_height: number;
}

export interface IndexedMandate {
  mandate_id: string;
  owner: string;
  payee: string;
  denom: string;
  limit_per_period: string;
  period_seconds: number;
  max_charges: number;
  memo: string;
  order_id: string;
  app_id: string;
  status: string;
  created_height: number;
  created_at?: string;
  expires_at?: string;
  revoked_at?: string;
  spent_in_period: string;
  total_spent: string;
  charge_count: number;
  updated_height: number;
}

export interface IndexedCharge {
  id: string;
  mandate_id: string;
  order_id: string;
  amount: string;
  denom: string;
  height: number;
  block_time: string;
}

export interface IndexedEvent {
  id: string;
  height: number;
  tx_hash: string;
  type: string;
  attributes: Record<string, string>;
}

export interface WebhookEndpoint {
  id: string;
  url: string;
  events: string[];
  app_id: string;
  active: boolean;
  created_at: string;
}

export interface WebhookDelivery {
  id: string;
  endpoint_id: string;
  event_id: string;
  event_type: string;
  payload: Record<string, unknown>;
  status: "pending" | "retrying" | "succeeded" | "failed";
  attempts: number;
  next_attempt_at: string;
  last_error: string;
  response_code: number;
  response_body: string;
  created_at: string;
  delivered_at?: string;
}

export interface CreateWebhookOptions {
  url: string;
  /** Event filters: exact names, `payment.*`, or `*`. Defaults to `*`. */
  events?: string[];
  /** Only deliver events carrying this app_id. */
  appId?: string;
  /** At least 16 characters. Generated when omitted. */
  secret?: string;
}

export interface EventFilter {
  types?: string[];
  address?: string;
}

export interface IndexerClient {
  status(): Promise<IndexerStatus>;
  payments(query?: {
    address?: string;
    app_id?: string;
    type?: string;
    object_id?: string;
    limit?: number;
  }): Promise<IndexedPayment[]>;
  transfers(query?: {
    address?: string;
    order_id?: string;
    limit?: number;
  }): Promise<IndexedTransfer[]>;
  events(query?: { type?: string; limit?: number }): Promise<IndexedEvent[]>;
  balances(address: string): Promise<IndexedBalance[]>;
  intents(query?: {
    address?: string;
    app_id?: string;
    status?: string;
    limit?: number;
  }): Promise<IndexedIntent[]>;
  intent(id: string): Promise<IndexedIntent>;
  escrows(query?: {
    address?: string;
    app_id?: string;
    status?: string;
    limit?: number;
  }): Promise<IndexedEscrow[]>;
  escrow(id: string): Promise<IndexedEscrow>;
  mandates(query?: {
    address?: string;
    app_id?: string;
    status?: string;
    limit?: number;
  }): Promise<IndexedMandate[]>;
  mandate(id: string): Promise<IndexedMandate>;
  mandateCharges(id: string, limit?: number): Promise<IndexedCharge[]>;
  webhooks(): Promise<WebhookEndpoint[]>;
  createWebhook(
    options: CreateWebhookOptions,
  ): Promise<{ webhook: WebhookEndpoint; secret: string }>;
  deleteWebhook(id: string): Promise<void>;
  deliveries(id: string, limit?: number): Promise<WebhookDelivery[]>;
  testWebhook(id: string): Promise<WebhookDelivery>;
  /** Live payment events. Returns an unsubscribe function. */
  subscribe(
    filter: EventFilter,
    onEvent: (event: IndexedPayment) => void,
  ): () => void;
}

function queryString(params: Record<string, string | number | undefined>): string {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === "") continue;
    query.set(key, String(value));
  }
  const encoded = query.toString();
  return encoded ? `?${encoded}` : "";
}

export function connectIndexer(url = DEFAULT_INDEXER): IndexerClient {
  const base = url.replace(/\/+$/, "");
  const wsBase = base.replace(/^http/, "ws");

  async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetch(base + path, {
      ...init,
      headers: {
        "Content-Type": "application/json",
        ...(init?.headers ?? {}),
      },
    });
    if (!response.ok) {
      const body = (await response.json().catch(() => undefined)) as
        | { error?: string }
        | undefined;
      throw new Error(body?.error ?? `${response.status} ${response.statusText}`);
    }
    if (response.status === 204) {
      return undefined as T;
    }
    return (await response.json()) as T;
  }

  return {
    status: () => request<IndexerStatus>("/v1/status"),
    payments: async (query = {}) =>
      (
        await request<{ payments: IndexedPayment[] }>(
          `/v1/payments${queryString(query)}`,
        )
      ).payments,
    transfers: async (query = {}) =>
      (
        await request<{ transfers: IndexedTransfer[] }>(
          `/v1/transfers${queryString(query)}`,
        )
      ).transfers,
    events: async (query = {}) =>
      (await request<{ events: IndexedEvent[] }>(`/v1/events${queryString(query)}`))
        .events,
    balances: async (address) =>
      (
        await request<{ balances: IndexedBalance[] }>(
          `/v1/balances/${encodeURIComponent(address)}`,
        )
      ).balances,
    intents: async (query = {}) =>
      (
        await request<{ intents: IndexedIntent[] }>(
          `/v1/intents${queryString(query)}`,
        )
      ).intents,
    intent: async (id) =>
      (
        await request<{ intent: IndexedIntent }>(
          `/v1/intents/${encodeURIComponent(id)}`,
        )
      ).intent,
    escrows: async (query = {}) =>
      (
        await request<{ escrows: IndexedEscrow[] }>(
          `/v1/escrows${queryString(query)}`,
        )
      ).escrows,
    escrow: async (id) =>
      (
        await request<{ escrow: IndexedEscrow }>(
          `/v1/escrows/${encodeURIComponent(id)}`,
        )
      ).escrow,
    mandates: async (query = {}) =>
      (
        await request<{ mandates: IndexedMandate[] }>(
          `/v1/mandates${queryString(query)}`,
        )
      ).mandates,
    mandate: async (id) =>
      (
        await request<{ mandate: IndexedMandate }>(
          `/v1/mandates/${encodeURIComponent(id)}`,
        )
      ).mandate,
    mandateCharges: async (id, limit = 50) =>
      (
        await request<{ charges: IndexedCharge[] }>(
          `/v1/mandates/${encodeURIComponent(id)}/charges?limit=${limit}`,
        )
      ).charges,
    webhooks: async () =>
      (await request<{ webhooks: WebhookEndpoint[] }>("/v1/webhooks")).webhooks,
    createWebhook: (options) =>
      request<{ webhook: WebhookEndpoint; secret: string }>("/v1/webhooks", {
        method: "POST",
        body: JSON.stringify({
          url: options.url,
          events: options.events,
          app_id: options.appId,
          secret: options.secret,
        }),
      }),
    deleteWebhook: (id) =>
      request<void>(`/v1/webhooks/${encodeURIComponent(id)}`, {
        method: "DELETE",
      }),
    deliveries: async (id, limit = 50) =>
      (
        await request<{ deliveries: WebhookDelivery[] }>(
          `/v1/webhooks/${encodeURIComponent(id)}/deliveries?limit=${limit}`,
        )
      ).deliveries,
    testWebhook: async (id) =>
      (
        await request<{ delivery: WebhookDelivery }>(
          `/v1/webhooks/${encodeURIComponent(id)}/test`,
          { method: "POST" },
        )
      ).delivery,
    subscribe: (filter, onEvent) => {
      let closed = false;
      let socket: WebSocket | undefined;
      let timer: ReturnType<typeof setTimeout> | undefined;

      const open = () => {
        if (closed) return;
        socket = new WebSocket(`${wsBase}/v1/ws`);
        socket.addEventListener("open", () => {
          socket?.send(
            JSON.stringify({
              types: filter.types ?? [],
              address: filter.address ?? "",
            }),
          );
        });
        socket.addEventListener("message", (message) => {
          try {
            const data = JSON.parse(String(message.data)) as
              | { type: string }
              | IndexedPayment;
            if (data.type === "subscribed") return;
            onEvent(data as IndexedPayment);
          } catch {
            // Ignore malformed frames.
          }
        });
        socket.addEventListener("close", () => {
          if (!closed) timer = setTimeout(open, 1500);
        });
        socket.addEventListener("error", () => socket?.close());
      };

      open();
      return () => {
        closed = true;
        if (timer) clearTimeout(timer);
        socket?.close();
      };
    },
  };
}
