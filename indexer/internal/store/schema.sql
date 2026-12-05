CREATE TABLE IF NOT EXISTS blocks (
  height BIGINT PRIMARY KEY,
  hash TEXT NOT NULL,
  parent_hash TEXT NOT NULL DEFAULT '',
  chain_id TEXT NOT NULL,
  block_time TIMESTAMPTZ NOT NULL,
  tx_count INT NOT NULL DEFAULT 0,
  indexed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS transactions (
  hash TEXT PRIMARY KEY,
  height BIGINT NOT NULL REFERENCES blocks(height) ON DELETE CASCADE,
  tx_index INT NOT NULL,
  code INT NOT NULL,
  gas_wanted BIGINT NOT NULL DEFAULT 0,
  gas_used BIGINT NOT NULL DEFAULT 0,
  indexed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS transactions_height ON transactions(height);

CREATE TABLE IF NOT EXISTS events (
  id TEXT PRIMARY KEY,
  height BIGINT NOT NULL,
  tx_hash TEXT NOT NULL DEFAULT '',
  tx_index INT NOT NULL DEFAULT -1,
  event_index INT NOT NULL,
  type TEXT NOT NULL,
  attributes JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS events_height ON events(height);
CREATE INDEX IF NOT EXISTS events_type ON events(type);

CREATE TABLE IF NOT EXISTS transfers (
  id TEXT PRIMARY KEY,
  height BIGINT NOT NULL,
  tx_hash TEXT NOT NULL DEFAULT '',
  tx_index INT NOT NULL DEFAULT -1,
  event_index INT NOT NULL,
  sender TEXT NOT NULL DEFAULT '',
  recipient TEXT NOT NULL DEFAULT '',
  amount TEXT NOT NULL,
  memo TEXT NOT NULL DEFAULT '',
  order_id TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  block_time TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS transfers_sender ON transfers(sender, height DESC);
CREATE INDEX IF NOT EXISTS transfers_recipient ON transfers(recipient, height DESC);
CREATE INDEX IF NOT EXISTS transfers_order ON transfers(order_id);

CREATE TABLE IF NOT EXISTS payment_events (
  id TEXT PRIMARY KEY,
  height BIGINT NOT NULL,
  tx_hash TEXT NOT NULL DEFAULT '',
  tx_index INT NOT NULL DEFAULT -1,
  event_index INT NOT NULL,
  type TEXT NOT NULL,
  object_type TEXT NOT NULL DEFAULT '',
  object_id TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  addresses TEXT[] NOT NULL DEFAULT '{}',
  data JSONB NOT NULL,
  block_time TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS payment_events_height ON payment_events(height DESC);
CREATE INDEX IF NOT EXISTS payment_events_type ON payment_events(type);
CREATE INDEX IF NOT EXISTS payment_events_object ON payment_events(object_type, object_id);
CREATE INDEX IF NOT EXISTS payment_events_app ON payment_events(app_id);
CREATE INDEX IF NOT EXISTS payment_events_addresses ON payment_events USING GIN (addresses);

CREATE TABLE IF NOT EXISTS intents (
  intent_id TEXT PRIMARY KEY,
  payee TEXT NOT NULL DEFAULT '',
  payer TEXT NOT NULL DEFAULT '',
  amount TEXT NOT NULL DEFAULT '',
  denom TEXT NOT NULL DEFAULT '',
  memo TEXT NOT NULL DEFAULT '',
  metadata TEXT NOT NULL DEFAULT '',
  order_id TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  created_height BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ,
  paid_at TIMESTAMPTZ,
  settled_at TIMESTAMPTZ,
  refunded_at TIMESTAMPTZ,
  cancelled_at TIMESTAMPTZ,
  expired_at TIMESTAMPTZ,
  expires_at TIMESTAMPTZ,
  updated_height BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS intents_payee ON intents(payee, created_height DESC);
CREATE INDEX IF NOT EXISTS intents_payer ON intents(payer, created_height DESC);
CREATE INDEX IF NOT EXISTS intents_app ON intents(app_id);
CREATE INDEX IF NOT EXISTS intents_status ON intents(status);

CREATE TABLE IF NOT EXISTS escrows (
  escrow_id TEXT PRIMARY KEY,
  payer TEXT NOT NULL DEFAULT '',
  payee TEXT NOT NULL DEFAULT '',
  amount TEXT NOT NULL DEFAULT '',
  denom TEXT NOT NULL DEFAULT '',
  memo TEXT NOT NULL DEFAULT '',
  order_id TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  created_height BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ,
  expires_at TIMESTAMPTZ,
  closed_at TIMESTAMPTZ,
  updated_height BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS escrows_payer ON escrows(payer, created_height DESC);
CREATE INDEX IF NOT EXISTS escrows_payee ON escrows(payee, created_height DESC);
CREATE INDEX IF NOT EXISTS escrows_app ON escrows(app_id);
CREATE INDEX IF NOT EXISTS escrows_status ON escrows(status);

CREATE TABLE IF NOT EXISTS mandates (
  mandate_id TEXT PRIMARY KEY,
  owner TEXT NOT NULL DEFAULT '',
  payee TEXT NOT NULL DEFAULT '',
  denom TEXT NOT NULL DEFAULT '',
  limit_per_period TEXT NOT NULL DEFAULT '0',
  period_seconds BIGINT NOT NULL DEFAULT 0,
  max_charges INT NOT NULL DEFAULT 0,
  memo TEXT NOT NULL DEFAULT '',
  order_id TEXT NOT NULL DEFAULT '',
  app_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  created_height BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ,
  expires_at TIMESTAMPTZ,
  revoked_at TIMESTAMPTZ,
  spent_in_period TEXT NOT NULL DEFAULT '0',
  total_spent TEXT NOT NULL DEFAULT '0',
  charge_count INT NOT NULL DEFAULT 0,
  updated_height BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS mandates_owner ON mandates(owner, created_height DESC);
CREATE INDEX IF NOT EXISTS mandates_payee ON mandates(payee, created_height DESC);
CREATE INDEX IF NOT EXISTS mandates_app ON mandates(app_id);
CREATE INDEX IF NOT EXISTS mandates_status ON mandates(status);

CREATE TABLE IF NOT EXISTS mandate_charges (
  id TEXT PRIMARY KEY,
  mandate_id TEXT NOT NULL,
  order_id TEXT NOT NULL DEFAULT '',
  amount TEXT NOT NULL DEFAULT '',
  denom TEXT NOT NULL DEFAULT '',
  height BIGINT NOT NULL,
  block_time TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS mandate_charges_mandate ON mandate_charges(mandate_id, height DESC);

CREATE TABLE IF NOT EXISTS balances (
  address TEXT NOT NULL,
  denom TEXT NOT NULL,
  amount NUMERIC(78, 0) NOT NULL DEFAULT 0,
  updated_height BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (address, denom)
);
CREATE INDEX IF NOT EXISTS balances_address ON balances(address);

CREATE TABLE IF NOT EXISTS indexer_meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS webhook_endpoints (
  id TEXT PRIMARY KEY,
  url TEXT NOT NULL,
  secret TEXT NOT NULL,
  events TEXT[] NOT NULL DEFAULT '{}',
  app_id TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS webhook_deliveries (
  id TEXT PRIMARY KEY,
  endpoint_id TEXT NOT NULL REFERENCES webhook_endpoints(id) ON DELETE CASCADE,
  event_id TEXT NOT NULL,
  event_type TEXT NOT NULL,
  payload JSONB NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending',
  attempts INT NOT NULL DEFAULT 0,
  next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_error TEXT NOT NULL DEFAULT '',
  response_code INT NOT NULL DEFAULT 0,
  response_body TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  delivered_at TIMESTAMPTZ,
  UNIQUE (endpoint_id, event_id)
);
CREATE INDEX IF NOT EXISTS webhook_deliveries_due ON webhook_deliveries(status, next_attempt_at);
CREATE INDEX IF NOT EXISTS webhook_deliveries_endpoint ON webhook_deliveries(endpoint_id, created_at DESC);
