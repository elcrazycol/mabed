import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";
import {
  connectIndexer,
  type IndexedPayment,
  type IndexerStatus,
  type WebhookDelivery,
  type WebhookEndpoint,
} from "@mabed/sdk";

import {
  IconAlert,
  IconCheck,
  IconGlobe,
  IconPlus,
  IconRefresh,
  IconSparkle,
} from "../components/icons";
import { Button, CopyButton, EmptyState, Field, Modal } from "../components/ui";
import { humanizeError } from "../lib/errors";
import { shortenAddress } from "../lib/format";
import { useToast } from "../lib/toast";

const URL_STORAGE_KEY = "mabed.indexer.url";
const DEFAULT_INDEXER =
  (import.meta.env.VITE_INDEXER_URL as string | undefined) ??
  "http://127.0.0.1:8088";

function statusTone(status: string): string {
  switch (status) {
    case "succeeded":
      return "badge--active";
    case "failed":
      return "badge--frozen";
    case "retrying":
      return "badge--danger";
    default:
      return "badge--muted";
  }
}

export function Indexer() {
  const toast = useToast();
  const [url, setUrl] = useState(() => {
    try {
      return window.localStorage.getItem(URL_STORAGE_KEY) ?? DEFAULT_INDEXER;
    } catch {
      return DEFAULT_INDEXER;
    }
  });
  const [urlDraft, setUrlDraft] = useState(url);
  const client = useMemo(() => connectIndexer(url), [url]);

  const [status, setStatus] = useState<IndexerStatus>();
  const [webhooks, setWebhooks] = useState<WebhookEndpoint[]>([]);
  const [payments, setPayments] = useState<IndexedPayment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const [createOpen, setCreateOpen] = useState(false);
  const [secretReveal, setSecretReveal] = useState<
    { endpoint: WebhookEndpoint; secret: string } | undefined
  >();
  const [deliveriesFor, setDeliveriesFor] = useState<WebhookEndpoint>();
  const [deliveries, setDeliveries] = useState<WebhookDelivery[]>([]);
  const [deliveriesLoading, setDeliveriesLoading] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(undefined);
    try {
      const [statusRow, endpoints, recent] = await Promise.all([
        client.status(),
        client.webhooks(),
        client.payments({ limit: 12 }),
      ]);
      setStatus(statusRow);
      setWebhooks(endpoints);
      setPayments(recent);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [client]);

  useEffect(() => {
    void load();
  }, [load]);

  const applyUrl = (event: FormEvent) => {
    event.preventDefault();
    const clean = urlDraft.trim().replace(/\/+$/, "");
    if (!clean) return;
    setUrl(clean);
    try {
      window.localStorage.setItem(URL_STORAGE_KEY, clean);
    } catch {
      // Ignore storage failures.
    }
  };

  const openDeliveries = async (endpoint: WebhookEndpoint) => {
    setDeliveriesFor(endpoint);
    setDeliveries([]);
    setDeliveriesLoading(true);
    try {
      setDeliveries(await client.deliveries(endpoint.id, 50));
    } catch (cause) {
      toast.show(humanizeError(cause), "error");
    } finally {
      setDeliveriesLoading(false);
    }
  };

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Индексер</h1>
          <p className="page__subtitle">
            История платежей, живые события и вебхуки. Сайдкар читает блоки и
            отдаёт их приложениям.
          </p>
        </div>
        <div className="page__actions">
          <Button variant="ghost" onClick={load}>
            <IconRefresh size={16} />
            Обновить
          </Button>
          <Button variant="primary" onClick={() => setCreateOpen(true)}>
            <IconPlus size={16} />
            Новый вебхук
          </Button>
        </div>
      </header>

      <form className="indexer-url" onSubmit={applyUrl}>
        <span>API</span>
        <input
          className="input mono"
          value={urlDraft}
          onChange={(event) => setUrlDraft(event.target.value)}
          spellCheck={false}
          aria-label="Адрес индексера"
        />
        <Button size="sm" variant="subtle" type="submit">
          Применить
        </Button>
      </form>

      {error ? (
        <div className="indexer-offline">
          <div className="indexer-offline__icon">
            <IconAlert size={22} />
          </div>
          <div>
            <h2 className="indexer-offline__title">Индексер не отвечает</h2>
            <p className="indexer-offline__text">
              Запустите <span className="mono">make indexer</span> и обновите
              страницу. Адрес API можно изменить выше.
            </p>
            <p className="indexer-offline__error mono">{error}</p>
          </div>
        </div>
      ) : (
        <>
          <div className="stat-grid stat-grid--four">
            <div className="stat-card stat-card--purple">
              <div className="stat-card__label">Индекс</div>
              <div className="stat-card__value">
                {status ? status.indexed_height.toLocaleString("ru-RU") : "—"}
              </div>
            </div>
            <div className="stat-card">
              <div className="stat-card__label">
                <IconGlobe size={14} />
                Отставание
              </div>
              <div className="stat-card__value">{status?.lag ?? "—"}</div>
            </div>
            <div className="stat-card">
              <div className="stat-card__label">
                <IconSparkle size={14} />
                Вебхуки
              </div>
              <div className="stat-card__value">{webhooks.length}</div>
            </div>
            <div className="stat-card">
              <div className="stat-card__label">
                <IconCheck size={14} />
                Сеть
              </div>
              <div className="stat-card__date" style={{ fontSize: 15 }}>
                {status?.chain_id || "—"}
              </div>
            </div>
          </div>

          <section className="section">
            <div className="section__head">
              <h2 className="section__title">Вебхуки</h2>
              <span className="muted">{webhooks.length}</span>
            </div>
            {loading ? (
              <div className="skeleton" style={{ height: 74 }} />
            ) : webhooks.length === 0 ? (
              <EmptyState
                icon={<IconGlobe size={26} />}
                title="Пока нет вебхуков"
                text="Зарегистрируйте HTTPS-эндпоинт и получайте подписанные события о платежах."
                action={
                  <Button variant="primary" onClick={() => setCreateOpen(true)}>
                    Создать вебхук
                  </Button>
                }
              />
            ) : (
              <div className="list">
                {webhooks.map((endpoint) => (
                  <div className="payment-row" key={endpoint.id}>
                    <div className="payment-row__icon">
                      <IconGlobe size={17} />
                    </div>
                    <div className="payment-row__body">
                      <div className="payment-row__title">
                        <span className="mono" style={{ fontSize: 12.5 }}>
                          {shortenAddress(endpoint.url, 44, 10)}
                        </span>
                        <span className="badge badge--active">активен</span>
                        {endpoint.app_id ? (
                          <span className="app-chip">{endpoint.app_id}</span>
                        ) : null}
                      </div>
                      <div className="payment-row__meta">
                        {endpoint.events.join(", ")}
                        <span className="dot-sep">·</span>
                        создан {new Date(endpoint.created_at).toLocaleDateString("ru-RU")}
                      </div>
                      <div className="payment-row__id mono">{endpoint.id}</div>
                    </div>
                    <div className="payment-row__actions">
                      <Button
                        size="sm"
                        variant="subtle"
                        onClick={() => void openDeliveries(endpoint)}
                      >
                        Доставки
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={async () => {
                          try {
                            await client.testWebhook(endpoint.id);
                            toast.show("Тестовое событие в очереди", "success");
                          } catch (cause) {
                            toast.show(humanizeError(cause), "error");
                          }
                        }}
                      >
                        Тест
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={async () => {
                          if (!window.confirm(`Удалить вебхук ${endpoint.id}?`)) return;
                          try {
                            await client.deleteWebhook(endpoint.id);
                            toast.show("Вебхук удалён", "success");
                            void load();
                          } catch (cause) {
                            toast.show(humanizeError(cause), "error");
                          }
                        }}
                      >
                        Удалить
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </section>

          <section className="section">
            <div className="section__head">
              <h2 className="section__title">Последние события</h2>
              <span className="muted">{payments.length}</span>
            </div>
            {payments.length === 0 ? (
              <div className="muted-card">
                Индексер пока не видел платёжных событий. Отправьте платёж или
                создайте интент.
              </div>
            ) : (
              <div className="list">
                {payments.map((event) => (
                  <div className="payment-row" key={event.id}>
                    <div className="payment-row__icon payment-row__icon--mandate">
                      <IconSparkle size={17} />
                    </div>
                    <div className="payment-row__body">
                      <div className="payment-row__title">
                        {event.type}
                        <span className="badge badge--muted">
                          #{event.height}
                        </span>
                      </div>
                      <div className="payment-row__meta">
                        {typeof event.data.amount === "string"
                          ? event.data.amount
                          : "без суммы"}
                        {typeof event.data.order_id === "string" &&
                        event.data.order_id ? (
                          <>
                            <span className="dot-sep">·</span>
                            {event.data.order_id}
                          </>
                        ) : null}
                        {event.object_id ? (
                          <>
                            <span className="dot-sep">·</span>
                            <span className="mono">{event.object_id}</span>
                          </>
                        ) : null}
                      </div>
                      <div className="payment-row__id mono">
                        {event.id} · {event.tx_hash.slice(0, 12)}…
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </section>
        </>
      )}

      <CreateWebhookModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreate={async (input) => {
          const result = await client.createWebhook(input);
          setCreateOpen(false);
          setSecretReveal({ endpoint: result.webhook, secret: result.secret });
          void load();
        }}
      />

      <Modal
        open={secretReveal !== undefined}
        onClose={() => setSecretReveal(undefined)}
        title="Вебхук создан"
        subtitle="Секрет показывается один раз. Сохраните его на сервере."
        footer={
          <Button variant="primary" onClick={() => setSecretReveal(undefined)}>
            Готово
          </Button>
        }
      >
        <div className="secret-box">
          <span className="secret-box__label">Секрет для HMAC</span>
          <div className="secret-box__value mono">{secretReveal?.secret}</div>
          <CopyButton value={secretReveal?.secret ?? ""} />
        </div>
        <p className="hint" style={{ marginTop: 12 }}>
          Подпись: <span className="mono">sha256=HMAC(secret, timestamp + "." + body)</span>.
          Заголовки и формат событий описаны в <span className="mono">docs/indexer.md</span>.
        </p>
      </Modal>

      <Modal
        open={deliveriesFor !== undefined}
        onClose={() => setDeliveriesFor(undefined)}
        title="Доставки вебхука"
        subtitle={deliveriesFor?.url}
      >
        {deliveriesLoading ? (
          <div className="skeleton" style={{ height: 80 }} />
        ) : deliveries.length === 0 ? (
          <div className="muted-card">
            Доставок пока нет. Нажмите «Тест» или отправьте платёж.
          </div>
        ) : (
          <div className="list">
            {deliveries.map((delivery) => (
              <div className="delivery-row" key={delivery.id}>
                <div>
                  <div className="delivery-row__title">
                    {delivery.event_type}
                    <span className={`badge ${statusTone(delivery.status)}`}>
                      {delivery.status}
                    </span>
                  </div>
                  <div className="delivery-row__meta">
                    попыток {delivery.attempts}
                    {delivery.response_code
                      ? ` · HTTP ${delivery.response_code}`
                      : ""}
                    {delivery.last_error ? ` · ${delivery.last_error}` : ""}
                  </div>
                  <div className="delivery-row__id mono">{delivery.id}</div>
                </div>
                <span className="muted" style={{ fontSize: 11 }}>
                  {new Date(delivery.created_at).toLocaleString("ru-RU")}
                </span>
              </div>
            ))}
          </div>
        )}
      </Modal>
    </div>
  );
}

function CreateWebhookModal({
  open,
  onClose,
  onCreate,
}: {
  open: boolean;
  onClose: () => void;
  onCreate: (input: {
    url: string;
    events: string[];
    appId?: string;
    secret?: string;
  }) => Promise<void>;
}) {
  const [url, setUrl] = useState("http://127.0.0.1:8787/hook");
  const [events, setEvents] = useState("payment.*");
  const [appId, setAppId] = useState("");
  const [secret, setSecret] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setUrl("http://127.0.0.1:8787/hook");
    setEvents("payment.*");
    setAppId("");
    setSecret("");
    setSubmitting(false);
    setError(undefined);
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSubmitting(true);
    setError(undefined);
    try {
      const filters = events
        .split(",")
        .map((value) => value.trim())
        .filter(Boolean);
      await onCreate({
        url: url.trim(),
        events: filters.length > 0 ? filters : ["*"],
        appId: appId.trim() || undefined,
        secret: secret.trim() || undefined,
      });
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Новый вебхук"
      subtitle="События приходят с HMAC-подписью и ключом идемпотентности."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="create-webhook-form"
            loading={submitting}
          >
            Создать
          </Button>
        </>
      }
    >
      <form
        id="create-webhook-form"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="URL" hint="HTTPS или localhost для разработки">
          <input
            className="input mono"
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/mabed"
            spellCheck={false}
          />
        </Field>
        <Field
          label="События"
          hint="Через запятую: payment.*, payment.intent.paid, *"
        >
          <input
            className="input mono"
            value={events}
            onChange={(event) => setEvents(event.target.value)}
            spellCheck={false}
          />
        </Field>
        <Field label="App ID" hint="Необязательно: только события этого приложения">
          <input
            className="input mono"
            value={appId}
            onChange={(event) => setAppId(event.target.value)}
            placeholder="app/mbd1…/coffee"
            spellCheck={false}
          />
        </Field>
        <Field label="Секрет" hint="Оставьте пустым — индексер сгенерирует сам">
          <input
            className="input mono"
            value={secret}
            onChange={(event) => setSecret(event.target.value)}
            placeholder="whsec_…"
            spellCheck={false}
          />
        </Field>
        {error ? (
          <div className="error-banner" style={{ marginBottom: 0 }}>
            <IconAlert size={16} style={{ flexShrink: 0 }} />
            <span>{error}</span>
          </div>
        ) : null}
      </form>
    </Modal>
  );
}
