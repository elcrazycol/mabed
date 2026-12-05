import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";
import { toBech32 } from "@cosmjs/encoding";
import { Link, useSearchParams } from "react-router-dom";
import {
  EscrowStatus,
  IntentStatus,
  MandateStatus,
  addressToBytes,
  cancelIntent,
  chargeMandate,
  createEscrow,
  createIntent,
  createMandate,
  payIntent,
  refundEscrow,
  refundIntent,
  releaseEscrow,
  revokeMandate,
  settleIntent,
  type AppInfo,
  type EscrowInfo,
  type IntentInfo,
  type MandateInfo,
} from "@mabed/sdk";

import {
  IconAlert,
  IconCoin,
  IconLock,
  IconPlus,
  IconRefresh,
  IconSparkle,
} from "../components/icons";
import { Button, EmptyState, Field, Modal } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  bytesEqual,
  denomLabel,
  formatDate,
  formatTokenAmount,
  shortenAddress,
} from "../lib/format";
import { useToast } from "../lib/toast";
import { useWallet } from "../lib/wallet";

type PaymentTab = "intents" | "escrows" | "mandates";

const TAB_LABEL: Record<PaymentTab, string> = {
  intents: "Интенты",
  escrows: "Эскроу",
  mandates: "Подписки",
};

const INTENT_LABEL: Record<number, string> = {
  [IntentStatus.INTENT_STATUS_OPEN]: "открыт",
  [IntentStatus.INTENT_STATUS_PAID]: "оплачен",
  [IntentStatus.INTENT_STATUS_SETTLED]: "закрыт",
  [IntentStatus.INTENT_STATUS_REFUNDED]: "возврат",
  [IntentStatus.INTENT_STATUS_EXPIRED]: "истёк",
  [IntentStatus.INTENT_STATUS_CANCELLED]: "отменён",
};

const ESCROW_LABEL: Record<number, string> = {
  [EscrowStatus.ESCROW_STATUS_FUNDED]: "в холде",
  [EscrowStatus.ESCROW_STATUS_RELEASED]: "выплачен",
  [EscrowStatus.ESCROW_STATUS_REFUNDED]: "возврат",
  [EscrowStatus.ESCROW_STATUS_EXPIRED]: "истёк",
};

const MANDATE_LABEL: Record<number, string> = {
  [MandateStatus.MANDATE_STATUS_ACTIVE]: "активна",
  [MandateStatus.MANDATE_STATUS_REVOKED]: "отозвана",
  [MandateStatus.MANDATE_STATUS_EXPIRED]: "истекла",
};

const HINT_STORAGE_KEY = "mabed.payments.hints.v1";

interface PaymentHint {
  title: string;
  text: string;
  steps: string[];
  example: string;
  note?: string;
}

const HINTS: Record<PaymentTab, PaymentHint> = {
  intents: {
    title: "Интент — это счёт с номером",
    text:
      "Продавец выставляет счёт, покупатель оплачивает его по коду. Деньги попадают " +
      "в протокольный холд и уходят продавцу только после подтверждения — до этого " +
      "их можно вернуть.",
    steps: [
      "Создайте счёт",
      "Покупатель платит по коду",
      "Получите деньги или верните",
    ],
    example: "Пример: 0.0025 MBD за кофе, order id order-42, срок 1 час.",
    note:
      "Повторная оплата с тем же order id отклоняется — двойного списания не будет.",
  },
  escrows: {
    title: "Эскроу — это безопасная сделка",
    text:
      "Плательщик сразу кладёт деньги в протокольный холд. Получатель видит, что " +
      "деньги есть, но забирает их только после подтверждения. Если сделка " +
      "сорвалась — деньги возвращаются.",
    steps: [
      "Плательщик создаёт холд",
      "Получатель выполняет работу",
      "Отправьте деньги или верните их",
    ],
    example: "Пример: диван за 3 MBD. Магазин получает деньги после доставки.",
    note:
      "Если плательщик пропал, деньги вернутся автоматически по истечении срока. " +
      "Арбитра в v0.1 нет — спорные случаи решают сами стороны.",
  },
  mandates: {
    title: "Подписка — это разрешение на автоплатёж",
    text:
      "Владелец один раз разрешает списывать деньги в пределах лимита за период. " +
      "Получатель списывает сам, но не больше лимита и не дольше срока.",
    steps: [
      "Подпишитесь один раз",
      "Получатель списывает в пределах лимита",
      "Отозвать можно в любой момент",
    ],
    example: "Пример: 2 MBD в месяц, максимум 12 списаний.",
    note:
      "Деньги списываются только в момент платежа. Если на балансе пусто, " +
      "списание не пройдёт.",
  },
};

function coinLabel(denom: string, amount: string): string {
  // Token factory defaults to 6 decimals; the base denom uses 6 as well.
  const decimals = 6;
  const symbol = denom === "umbd" ? "MBD" : denomLabel(denom).toUpperCase();
  return `${formatTokenAmount(amount, decimals)} ${symbol}`;
}

function intentTone(status: number): string {
  switch (status) {
    case IntentStatus.INTENT_STATUS_PAID:
      return "badge--active";
    case IntentStatus.INTENT_STATUS_REFUNDED:
      return "badge--frozen";
    case IntentStatus.INTENT_STATUS_OPEN:
      return "badge--muted";
    default:
      return "badge--muted";
  }
}

function shortId(id: string): string {
  return id.length > 18 ? `${id.slice(0, 10)}…${id.slice(-5)}` : id;
}

export function Payments() {
  const { session, refreshKey, refresh } = useWallet();
  const toast = useToast();
  const [searchParams, setSearchParams] = useSearchParams();
  const presetAppId = searchParams.get("app") ?? "";
  const appFilter = presetAppId;

  const [tab, setTab] = useState<PaymentTab>("intents");
  const [mode, setMode] = useState<"merchant" | "test">("merchant");
  const [apps, setApps] = useState<AppInfo[]>([]);
  const [hintDismissed, setHintDismissed] = useState<PaymentTab[]>([]);
  const [intents, setIntents] = useState<IntentInfo[]>([]);
  const [escrows, setEscrows] = useState<EscrowInfo[]>([]);
  const [mandates, setMandates] = useState<MandateInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const [createOpen, setCreateOpen] = useState(false);
  const [lookupOpen, setLookupOpen] = useState(false);
  const [payTarget, setPayTarget] = useState<IntentInfo>();
  const [chargeTarget, setChargeTarget] = useState<MandateInfo>();
  const [busyId, setBusyId] = useState<string>();

  const load = useCallback(async () => {
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const me = addressToBytes(session.address);
      const [
        payeeIntents,
        payerIntents,
        payerEscrows,
        payeeEscrows,
        ownerMandates,
        payeeMandates,
        appsRes,
      ] = await Promise.all([
        session.queries.payments.IntentsByPayee({
          payee: me,
          status: IntentStatus.INTENT_STATUS_UNSPECIFIED,
        }),
        session.queries.payments.IntentsByPayer({
          payer: me,
          status: IntentStatus.INTENT_STATUS_UNSPECIFIED,
        }),
        session.queries.payments.EscrowsByPayer({
          payer: me,
          status: EscrowStatus.ESCROW_STATUS_UNSPECIFIED,
        }),
        session.queries.payments.EscrowsByPayee({
          payee: me,
          status: EscrowStatus.ESCROW_STATUS_UNSPECIFIED,
        }),
        session.queries.payments.MandatesByOwner({
          owner: me,
          status: MandateStatus.MANDATE_STATUS_UNSPECIFIED,
        }),
        session.queries.payments.MandatesByPayee({
          payee: me,
          status: MandateStatus.MANDATE_STATUS_UNSPECIFIED,
        }),
        session.queries.apps.AppsByOwner({ owner: me }),
      ]);
      setApps(appsRes.apps ?? []);
      const intentMap = new Map<string, IntentInfo>();
      for (const intent of [...payeeIntents.intents, ...payerIntents.intents]) {
        intentMap.set(intent.intentId, intent);
      }
      const escrowMap = new Map<string, EscrowInfo>();
      for (const escrow of [...payerEscrows.escrows, ...payeeEscrows.escrows]) {
        escrowMap.set(escrow.escrowId, escrow);
      }
      const mandateMap = new Map<string, MandateInfo>();
      for (const mandate of [...ownerMandates.mandates, ...payeeMandates.mandates]) {
        mandateMap.set(mandate.mandateId, mandate);
      }
      const matchesApp = (appId: string) =>
        !appFilter || appId === appFilter;
      setIntents(
        [...intentMap.values()]
          .filter((intent) => matchesApp(intent.appId))
          .sort((a, b) => b.createdAt - a.createdAt),
      );
      setEscrows(
        [...escrowMap.values()]
          .filter((escrow) => matchesApp(escrow.appId))
          .sort((a, b) => b.createdAt - a.createdAt),
      );
      setMandates(
        [...mandateMap.values()]
          .filter((mandate) => matchesApp(mandate.appId))
          .sort((a, b) => b.createdAt - a.createdAt),
      );
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session, appFilter]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  useEffect(() => {
    try {
      const raw = window.localStorage.getItem(HINT_STORAGE_KEY);
      if (!raw) return;
      const parsed: unknown = JSON.parse(raw);
      if (!Array.isArray(parsed)) return;
      const valid = parsed.filter(
        (value): value is PaymentTab =>
          value === "intents" || value === "escrows" || value === "mandates",
      );
      setHintDismissed(valid);
    } catch {
      // A broken storage entry should never block the screen.
    }
  }, []);

  const saveHints = (next: PaymentTab[]) => {
    setHintDismissed(next);
    try {
      window.localStorage.setItem(HINT_STORAGE_KEY, JSON.stringify(next));
    } catch {
      // Ignore storage quota or private-mode failures.
    }
  };

  const me = session ? addressToBytes(session.address) : new Uint8Array();
  const appLabel = useCallback(
    (appId: string) =>
      apps.find((app) => app.appId === appId)?.name ?? denomLabel(appId),
    [apps],
  );
  const stats = useMemo(() => {
    const openIntents = intents.filter(
      (intent) => intent.status === IntentStatus.INTENT_STATUS_OPEN,
    ).length;
    const paidIntents = intents.filter(
      (intent) => intent.status === IntentStatus.INTENT_STATUS_PAID,
    ).length;
    const funded = escrows.filter(
      (escrow) => escrow.status === EscrowStatus.ESCROW_STATUS_FUNDED,
    ).length;
    const active = mandates.filter(
      (mandate) => mandate.status === MandateStatus.MANDATE_STATUS_ACTIVE,
    ).length;
    return { openIntents, paidIntents, funded, active };
  }, [intents, escrows, mandates]);

  const run = async (id: string, action: () => Promise<{ code: number; rawLog?: string }>, success: string) => {
    setBusyId(id);
    try {
      const response = await action();
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      toast.show(success, "success");
      refresh();
    } catch (cause) {
      toast.show(humanizeError(cause), "error");
    } finally {
      setBusyId(undefined);
    }
  };

  const counts: Record<PaymentTab, number> = {
    intents: intents.length,
    escrows: escrows.length,
    mandates: mandates.length,
  };

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Платежи</h1>
          <p className="page__subtitle">
            Бэк-офис мерчанта и песочница интеграции: счета, холды и подписки.
          </p>
        </div>
        <div className="page__actions">
          <Button variant="ghost" onClick={refresh}>
            <IconRefresh size={16} />
            Обновить
          </Button>
          {tab === "intents" && mode === "test" ? (
            <Button variant="ghost" onClick={() => setLookupOpen(true)}>
              <IconSparkle size={16} />
              Оплатить по коду
            </Button>
          ) : null}
          <Button variant="primary" onClick={() => setCreateOpen(true)}>
            <IconPlus size={16} />
            {tab === "intents"
              ? "Новый интент"
              : tab === "escrows"
                ? "Новый холд"
                : "Новая подписка"}
          </Button>
        </div>
      </header>

      {appFilter ? (
        <div className="scope-chip">
          <span>Приложение</span>
          <b>{appLabel(appFilter)}</b>
          <button type="button" onClick={() => setSearchParams({})}>
            Показать все
          </button>
        </div>
      ) : null}

      <div className="stat-grid stat-grid--four">
        <div className="stat-card stat-card--purple">
          <div className="stat-card__label">
            <IconCoin size={14} />
            Открытые интенты
          </div>
          <div className="stat-card__value">{stats.openIntents}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">
            <IconSparkle size={14} />
            Ждут выплаты
          </div>
          <div className="stat-card__value">{stats.paidIntents}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">
            <IconLock size={14} />
            В холде
          </div>
          <div className="stat-card__value">{stats.funded}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">
            <IconRefresh size={14} />
            Активные подписки
          </div>
          <div className="stat-card__value">{stats.active}</div>
        </div>
      </div>

      <div className="seg-row">
        <div className="seg">
          {(Object.keys(TAB_LABEL) as PaymentTab[]).map((key) => (
            <button
              key={key}
              type="button"
              className={`seg__item ${tab === key ? "seg__item--active" : ""}`}
              onClick={() => setTab(key)}
            >
              {TAB_LABEL[key]}
              <span className="seg__count">{counts[key]}</span>
            </button>
          ))}
        </div>
        {hintDismissed.includes(tab) ? (
          <button
            type="button"
            className="hint-reopen"
            aria-label="Как это работает"
            title="Как это работает"
            onClick={() => saveHints(hintDismissed.filter((value) => value !== tab))}
          >
            ?
          </button>
        ) : null}
        <div className="mode-switch" role="group" aria-label="Режим работы">
          <button
            type="button"
            className={`mode-switch__item ${
              mode === "merchant" ? "mode-switch__item--active" : ""
            }`}
            onClick={() => setMode("merchant")}
          >
            Мерчант
          </button>
          <button
            type="button"
            className={`mode-switch__item ${
              mode === "test" ? "mode-switch__item--active" : ""
            }`}
            onClick={() => setMode("test")}
          >
            Тест покупателя
            <span className="mode-switch__badge">тест</span>
          </button>
        </div>
      </div>

      {mode === "test" ? (
        <div className="test-banner">
          <IconSparkle size={15} style={{ flexShrink: 0 }} />
          <span>
            Тестовый покупатель платит этим же ключом. В продакшене оплату
            делает кошелёк покупателя, а дашборд остаётся бэк-офисом мерчанта.
          </span>
        </div>
      ) : null}

      {hintDismissed.includes(tab) ? null : (
        <HintCard
          tab={tab}
          onDismiss={() => saveHints([...hintDismissed, tab])}
        />
      )}

      {error ? (
        <div className="error-banner">
          <span>{error}</span>
          <Button size="sm" variant="ghost" onClick={refresh}>
            Повторить
          </Button>
        </div>
      ) : null}

      {loading ? (
        <div className="list">
          {[0, 1, 2].map((index) => (
            <div className="skeleton" key={index} style={{ height: 74 }} />
          ))}
        </div>
      ) : tab === "intents" ? (
        intents.length === 0 ? (
          <EmptyState
            icon={<IconCoin size={26} />}
            title="Пока нет интентов"
            text="Интент — это счёт с order id. Создайте его и отправьте покупателю."
            action={
              <Button variant="primary" onClick={() => setCreateOpen(true)}>
                Создать интент
              </Button>
            }
          />
        ) : (
          <div className="list">
            {intents.map((intent) => {
              const isPayee = bytesEqual(intent.payee, me);
              const canPay =
                mode === "test" &&
                intent.status === IntentStatus.INTENT_STATUS_OPEN &&
                !isPayee &&
                (intent.payer.length === 0 || bytesEqual(intent.payer, me));
              return (
                <div className="payment-row" key={intent.intentId}>
                  <div className="payment-row__icon">
                    <IconCoin size={17} />
                  </div>
                  <div className="payment-row__body">
                    <div className="payment-row__title">
                      {intent.memo || `Счёт ${intent.orderId}`}
                      <span className={`badge ${intentTone(intent.status)}`}>
                        {INTENT_LABEL[intent.status] ?? "—"}
                      </span>
                      {intent.appId ? (
                        <Link to={`/apps/${intent.appId}`} className="app-chip">
                          {appLabel(intent.appId)}
                        </Link>
                      ) : null}
                    </div>
                    <div className="payment-row__meta">
                      {coinLabel(intent.amount[0]?.denom ?? "umbd", intent.amount[0]?.amount ?? "0")}
                      <span className="dot-sep">·</span>
                      {isPayee ? "вы получаете" : "вы платите"}
                      <span className="dot-sep">·</span>
                      {isPayee
                        ? intent.payer.length
                          ? shortenAddress(toBech32("mbd", intent.payer))
                          : "ожидает оплаты"
                        : shortenAddress(toBech32("mbd", intent.payee))}
                      <span className="dot-sep">·</span>
                      до {formatDate(intent.expiresAt)}
                    </div>
                    <div className="payment-row__id mono">{shortId(intent.intentId)}</div>
                  </div>
                  <div className="payment-row__actions">
                    {canPay ? (
                      <Button
                        size="sm"
                        variant="primary"
                        onClick={() => setPayTarget(intent)}
                      >
                        Оплатить (тест)
                      </Button>
                    ) : null}
                    {isPayee && intent.status === IntentStatus.INTENT_STATUS_OPEN ? (
                      <Button
                        size="sm"
                        variant="ghost"
                        loading={busyId === intent.intentId}
                        onClick={() =>
                          run(
                            intent.intentId,
                            () => cancelIntent(session!.ctx, intent.intentId),
                            "Интент отменён",
                          )
                        }
                      >
                        Отменить
                      </Button>
                    ) : null}
                    {isPayee && intent.status === IntentStatus.INTENT_STATUS_PAID ? (
                      <>
                        <Button
                          size="sm"
                          variant="primary"
                          loading={busyId === intent.intentId}
                          onClick={() =>
                            run(
                              intent.intentId,
                              () => settleIntent(session!.ctx, intent.intentId),
                              "Деньги зачислены",
                            )
                          }
                        >
                          Получить
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          loading={busyId === intent.intentId}
                          onClick={() =>
                            run(
                              intent.intentId,
                              () => refundIntent(session!.ctx, intent.intentId, "refund"),
                              "Возврат отправлен",
                            )
                          }
                        >
                          Вернуть
                        </Button>
                      </>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>
        )
      ) : tab === "escrows" ? (
        escrows.length === 0 ? (
          <EmptyState
            icon={<IconLock size={26} />}
            title="Пока нет холдов"
            text="Холд держит деньги до подтверждения. Если не подтвердить — они вернутся сами."
            action={
              <Button variant="primary" onClick={() => setCreateOpen(true)}>
                Создать холд
              </Button>
            }
          />
        ) : (
          <div className="list">
            {escrows.map((escrow) => {
              const isPayer = bytesEqual(escrow.payer, me);
              const isPayee = bytesEqual(escrow.payee, me);
              const funded =
                escrow.status === EscrowStatus.ESCROW_STATUS_FUNDED;
              const expired = Date.now() / 1000 >= escrow.expiresAt;
              return (
                <div className="payment-row" key={escrow.escrowId}>
                  <div className="payment-row__icon payment-row__icon--lock">
                    <IconLock size={17} />
                  </div>
                  <div className="payment-row__body">
                    <div className="payment-row__title">
                      {escrow.memo || `Холд ${escrow.orderId}`}
                      <span
                        className={`badge ${
                          funded ? "badge--muted" : "badge--active"
                        }`}
                      >
                        {ESCROW_LABEL[escrow.status] ?? "—"}
                      </span>
                      {escrow.appId ? (
                        <Link to={`/apps/${escrow.appId}`} className="app-chip">
                          {appLabel(escrow.appId)}
                        </Link>
                      ) : null}
                    </div>
                    <div className="payment-row__meta">
                      {coinLabel(escrow.amount[0]?.denom ?? "umbd", escrow.amount[0]?.amount ?? "0")}
                      <span className="dot-sep">·</span>
                      {isPayer ? "вы платите" : "вы получаете"}
                      <span className="dot-sep">·</span>
                      {isPayer
                        ? shortenAddress(toBech32("mbd", escrow.payee))
                        : shortenAddress(toBech32("mbd", escrow.payer))}
                      <span className="dot-sep">·</span>
                      до {formatDate(escrow.expiresAt)}
                    </div>
                    <div className="payment-row__id mono">{shortId(escrow.escrowId)}</div>
                  </div>
                  <div className="payment-row__actions">
                    {funded && isPayer ? (
                      <Button
                        size="sm"
                        variant="primary"
                        loading={busyId === escrow.escrowId}
                        onClick={() =>
                          run(
                            escrow.escrowId,
                            () => releaseEscrow(session!.ctx, escrow.escrowId),
                            "Холд выплачен",
                          )
                        }
                      >
                        Отправить
                      </Button>
                    ) : null}
                    {funded && (isPayee || (isPayer && expired)) ? (
                      <Button
                        size="sm"
                        variant="ghost"
                        loading={busyId === escrow.escrowId}
                        onClick={() =>
                          run(
                            escrow.escrowId,
                            () =>
                              refundEscrow(
                                session!.ctx,
                                escrow.escrowId,
                                "refund",
                              ),
                            "Холд возвращён",
                          )
                        }
                      >
                        Вернуть
                      </Button>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>
        )
      ) : mandates.length === 0 ? (
        <EmptyState
          icon={<IconRefresh size={26} />}
          title="Пока нет подписок"
          text="Подписка разрешает списывать не больше лимита за период. Отозвать можно в любой момент."
          action={
            <Button variant="primary" onClick={() => setCreateOpen(true)}>
              Создать подписку
            </Button>
          }
        />
      ) : (
        <div className="list">
          {mandates.map((mandate) => {
            const isOwner = bytesEqual(mandate.owner, me);
            const isPayee = bytesEqual(mandate.payee, me);
            const active = mandate.status === MandateStatus.MANDATE_STATUS_ACTIVE;
            return (
              <div className="payment-row" key={mandate.mandateId}>
                <div className="payment-row__icon payment-row__icon--mandate">
                  <IconRefresh size={17} />
                </div>
                <div className="payment-row__body">
                  <div className="payment-row__title">
                    {mandate.memo || `Подписка ${mandate.orderId}`}
                    <span
                      className={`badge ${
                        active ? "badge--active" : "badge--muted"
                      }`}
                    >
                      {MANDATE_LABEL[mandate.status] ?? "—"}
                    </span>
                    {mandate.appId ? (
                      <Link to={`/apps/${mandate.appId}`} className="app-chip">
                        {appLabel(mandate.appId)}
                      </Link>
                    ) : null}
                  </div>
                  <div className="payment-row__meta">
                    {coinLabel(mandate.denom, mandate.limitPerPeriod)} /{" "}
                    {Math.round(mandate.periodSeconds / 86400)} дн
                    <span className="dot-sep">·</span>
                    {isOwner ? "вы платите" : "вы получаете"}
                    <span className="dot-sep">·</span>
                    {isOwner
                      ? shortenAddress(toBech32("mbd", mandate.payee))
                      : shortenAddress(toBech32("mbd", mandate.owner))}
                  </div>
                  <div className="payment-row__id mono">
                    {shortId(mandate.mandateId)} · списано{" "}
                    {coinLabel(mandate.denom, mandate.spentInPeriod)} ·{" "}
                    {mandate.chargeCount} платежей
                  </div>
                </div>
                <div className="payment-row__actions">
                  {active && isPayee ? (
                    <Button
                      size="sm"
                      variant="primary"
                      onClick={() => setChargeTarget(mandate)}
                    >
                      Списать
                    </Button>
                  ) : null}
                  {active && isOwner ? (
                    <Button
                      size="sm"
                      variant="ghost"
                      loading={busyId === mandate.mandateId}
                      onClick={() =>
                        run(
                          mandate.mandateId,
                          () => revokeMandate(session!.ctx, mandate.mandateId),
                          "Подписка отозвана",
                        )
                      }
                    >
                      Отозвать
                    </Button>
                  ) : null}
                </div>
              </div>
            );
          })}
        </div>
      )}

      <CreatePaymentModal
        open={createOpen}
        tab={tab}
        apps={apps}
        presetAppId={presetAppId}
        onClose={() => setCreateOpen(false)}
        onCreated={(message) => {
          setCreateOpen(false);
          toast.show(message, "success");
          refresh();
        }}
      />

      <LookupIntentModal
        open={lookupOpen}
        onClose={() => setLookupOpen(false)}
        onFound={(intent) => {
          setLookupOpen(false);
          setPayTarget(intent);
        }}
      />

      <PayIntentModal
        intent={payTarget}
        onClose={() => setPayTarget(undefined)}
        onPaid={() => {
          setPayTarget(undefined);
          toast.show("Интент оплачен", "success");
          refresh();
        }}
      />

      <ChargeMandateModal
        mandate={chargeTarget}
        onClose={() => setChargeTarget(undefined)}
        onCharged={() => {
          setChargeTarget(undefined);
          toast.show("Списание прошло", "success");
          refresh();
        }}
      />
    </div>
  );
}

function HintCard({
  tab,
  onDismiss,
}: {
  tab: PaymentTab;
  onDismiss: () => void;
}) {
  const hint = HINTS[tab];
  return (
    <section className={`hint-card hint-card--${tab}`}>
      <div className="hint-card__icon">
        {tab === "intents" ? (
          <IconCoin size={22} />
        ) : tab === "escrows" ? (
          <IconLock size={22} />
        ) : (
          <IconRefresh size={22} />
        )}
      </div>
      <div className="hint-card__body">
        <div className="hint-card__head">
          <h2 className="hint-card__title">{hint.title}</h2>
          <button type="button" className="hint-card__close" onClick={onDismiss}>
            Понятно
          </button>
        </div>
        <p className="hint-card__text">{hint.text}</p>
        <ol className="hint-steps">
          {hint.steps.map((step, index) => (
            <li className="hint-steps__item" key={step}>
              <span className="hint-steps__num">{index + 1}</span>
              {step}
            </li>
          ))}
        </ol>
        <p className="hint-card__example">{hint.example}</p>
        {hint.note ? <p className="hint-card__note">{hint.note}</p> : null}
      </div>
    </section>
  );
}

// ---------------------------------------------------------------------------
// Create modal
// ---------------------------------------------------------------------------

function CreatePaymentModal({
  open,
  tab,
  apps,
  presetAppId,
  onClose,
  onCreated,
}: {
  open: boolean;
  tab: PaymentTab;
  apps: AppInfo[];
  presetAppId: string;
  onClose: () => void;
  onCreated: (message: string) => void;
}) {
  const { session } = useWallet();
  const [amount, setAmount] = useState("2500");
  const [denom, setDenom] = useState("umbd");
  const [memo, setMemo] = useState("");
  const [orderId, setOrderId] = useState("");
  const [ttlHours, setTtlHours] = useState("24");
  const [payee, setPayee] = useState("");
  const [periodDays, setPeriodDays] = useState("30");
  const [maxCharges, setMaxCharges] = useState("0");
  const [appId, setAppId] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setAmount("2500");
    setDenom("umbd");
    setMemo("");
    setOrderId(`order-${Date.now()}`);
    setTtlHours(tab === "escrows" ? "24" : "1");
    setPayee("");
    setPeriodDays("30");
    setMaxCharges("0");
    setAppId(presetAppId);
    setSubmitting(false);
    setError(undefined);
  }, [open, tab, presetAppId]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    setSubmitting(true);
    setError(undefined);
    try {
      if (!/^[ -~]{1,64}$/.test(orderId.trim())) {
        throw new Error("order id: 1–64 печатных символа.");
      }
      if (!/^\d+$/.test(amount.trim()) || amount.trim() === "0") {
        throw new Error("Сумма должна быть целым числом в базовых единицах.");
      }
      const common = {
        amount: amount.trim(),
        denom: denom.trim() || "umbd",
        memo: memo.trim(),
        orderId: orderId.trim(),
        appId: appId || undefined,
      };
      let response;
      let message: string;
      if (tab === "intents") {
        const ttlSeconds = Math.max(60, Math.round(Number(ttlHours) * 3600));
        const created = await createIntent(session.ctx, {
          ...common,
          ttlSeconds,
          metadata: "",
        });
        response = created.response;
        message = `Интент ${shortId(created.intentId)} создан`;
      } else if (tab === "escrows") {
        if (!payee.trim()) throw new Error("Укажите адрес получателя.");
        const ttlSeconds = Math.max(60, Math.round(Number(ttlHours) * 3600));
        const created = await createEscrow(session.ctx, {
          payee: payee.trim(),
          amount: common.amount,
          denom: common.denom,
          memo: common.memo,
          orderId: common.orderId,
          appId: common.appId,
          ttlSeconds,
        });
        response = created.response;
        message = `Холд ${shortId(created.escrowId)} создан`;
      } else {
        if (!payee.trim()) throw new Error("Укажите адрес получателя.");
        const periodSeconds = Math.max(
          60,
          Math.round(Number(periodDays) * 86400),
        );
        const created = await createMandate(session.ctx, {
          payee: payee.trim(),
          denom: common.denom,
          limitPerPeriod: common.amount,
          periodSeconds,
          maxCharges: Number(maxCharges) || 0,
          memo: common.memo,
          orderId: common.orderId,
          appId: common.appId,
        });
        response = created.response;
        message = `Подписка ${shortId(created.mandateId)} создана`;
      }
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onCreated(message);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setSubmitting(false);
    }
  };

  const title =
    tab === "intents"
      ? "Новый интент"
      : tab === "escrows"
        ? "Новый холд"
        : "Новая подписка";

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={title}
      subtitle={
        tab === "intents"
          ? "Счёт с order id. Деньги придут после подтверждения, до тех пор их можно вернуть."
          : tab === "escrows"
            ? "Деньги уходят в холд сразу. Если не выплатить — вернутся по истечении срока."
            : "Получатель сможет списывать не больше лимита за период, пока вы не отзовёте."
      }
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="create-payment-form"
            loading={submitting}
          >
            Создать
          </Button>
        </>
      }
    >
      <form
        id="create-payment-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        {tab !== "intents" ? (
          <Field label="Получатель" hint="mbd1…">
            <input
              className="input mono"
              value={payee}
              onChange={(event) => setPayee(event.target.value)}
              placeholder="mbd1…"
              spellCheck={false}
            />
          </Field>
        ) : null}

        {apps.length > 0 ? (
          <Field label="Приложение" hint="Необязательно: привяжет платёж к app_id">
            <select
              className="select"
              value={appId}
              onChange={(event) => setAppId(event.target.value)}
            >
              <option value="">Без приложения</option>
              {apps.map((app) => (
                <option key={app.appId} value={app.appId}>
                  {app.name}
                </option>
              ))}
            </select>
          </Field>
        ) : null}

        <div className="field-row">
          <Field label={tab === "mandates" ? "Лимит за период" : "Сумма"}>
            <input
              className="input mono"
              value={amount}
              onChange={(event) => setAmount(event.target.value)}
              inputMode="numeric"
            />
          </Field>
          <Field label="Деноминация">
            <input
              className="input mono"
              value={denom}
              onChange={(event) => setDenom(event.target.value)}
              spellCheck={false}
            />
          </Field>
        </div>

        <Field label="Order id" hint="Ключ идемпотентности, только латиница и цифры">
          <input
            className="input mono"
            value={orderId}
            onChange={(event) => setOrderId(event.target.value)}
            spellCheck={false}
          />
        </Field>

        <Field label="Комментарий" hint="Необязательно">
          <input
            className="input"
            value={memo}
            onChange={(event) => setMemo(event.target.value)}
            placeholder={tab === "intents" ? "Счёт за кофе" : "За что холд"}
          />
        </Field>

        {tab === "mandates" ? (
          <div className="field-row">
            <Field label="Период, дней">
              <input
                className="input mono"
                value={periodDays}
                onChange={(event) => setPeriodDays(event.target.value)}
                inputMode="numeric"
              />
            </Field>
            <Field label="Лимит списаний" hint="0 — без лимита">
              <input
                className="input mono"
                value={maxCharges}
                onChange={(event) => setMaxCharges(event.target.value)}
                inputMode="numeric"
              />
            </Field>
          </div>
        ) : (
          <Field
            label="Срок жизни, часов"
            hint={
              tab === "intents"
                ? "После этого интент истекает"
                : "После этого холд вернёт деньги"
            }
          >
            <input
              className="input mono"
              value={ttlHours}
              onChange={(event) => setTtlHours(event.target.value)}
              inputMode="numeric"
            />
          </Field>
        )}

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


function LookupIntentModal({
  open,
  onClose,
  onFound,
}: {
  open: boolean;
  onClose: () => void;
  onFound: (intent: IntentInfo) => void;
}) {
  const { session } = useWallet();
  const [code, setCode] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setCode("");
    setLoading(false);
    setError(undefined);
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const response = await session.queries.payments.Intent({
        intentId: code.trim(),
      });
      const intent = response.intent;
      if (!intent) throw new Error("Интент не найден.");
      if (intent.status !== IntentStatus.INTENT_STATUS_OPEN) {
        throw new Error(
          `Интент уже ${INTENT_LABEL[intent.status]?.toLowerCase() ?? "закрыт"}.`,
        );
      }
      onFound(intent);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Оплатить по коду"
      subtitle="Вставьте код интента из счёта или ссылки."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={loading}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="lookup-intent-form"
            loading={loading}
          >
            Найти
          </Button>
        </>
      }
    >
      <form
        id="lookup-intent-form"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Код интента" hint="Начинается с pi_">
          <input
            className="input mono"
            value={code}
            onChange={(event) => setCode(event.target.value)}
            placeholder="pi_…"
            spellCheck={false}
            autoFocus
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

// ---------------------------------------------------------------------------
// Pay and charge modals
// ---------------------------------------------------------------------------

function PayIntentModal({
  intent,
  onClose,
  onPaid,
}: {
  intent?: IntentInfo;
  onClose: () => void;
  onPaid: () => void;
}) {
  const { session } = useWallet();
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!intent) return;
    setSubmitting(false);
    setError(undefined);
  }, [intent]);

  if (!intent) return null;
  const coin = intent.amount[0];

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await payIntent(session.ctx, {
        intentId: intent.intentId,
        amount: coin?.amount ?? "0",
        denom: coin?.denom ?? "umbd",
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onPaid();
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open={true}
      onClose={onClose}
      title="Оплатить интент"
      subtitle={intent.memo || `Счёт ${intent.orderId}`}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="pay-intent-form"
            loading={submitting}
          >
            Оплатить {coin ? coinLabel(coin.denom, coin.amount) : ""}
          </Button>
        </>
      }
    >
      <form id="pay-intent-form" onSubmit={submit} style={{ display: "grid", gap: 14 }}>
        <div className="side-card">
          <div className="side-card__row">
            <span>Получатель</span>
            <b className="mono">{shortenAddress(toBech32("mbd", intent.payee))}</b>
          </div>
          <div className="side-card__row">
            <span>Сумма</span>
            <b>{coin ? coinLabel(coin.denom, coin.amount) : "—"}</b>
          </div>
          <div className="side-card__row">
            <span>Order id</span>
            <b className="mono">{intent.orderId}</b>
          </div>
        </div>
        <p className="hint" style={{ margin: 0 }}>
          Деньги попадут в протокольный холд. Получатель сможет их забрать или
          вернуть вам.
        </p>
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

function ChargeMandateModal({
  mandate,
  onClose,
  onCharged,
}: {
  mandate?: MandateInfo;
  onClose: () => void;
  onCharged: () => void;
}) {
  const { session } = useWallet();
  const [amount, setAmount] = useState("");
  const [orderId, setOrderId] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!mandate) return;
    setAmount(mandate.limitPerPeriod);
    setOrderId(`charge-${Date.now()}`);
    setSubmitting(false);
    setError(undefined);
  }, [mandate]);

  if (!mandate) return null;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    setSubmitting(true);
    setError(undefined);
    try {
      if (!/^\d+$/.test(amount.trim()) || amount.trim() === "0") {
        throw new Error("Сумма должна быть целым числом в базовых единицах.");
      }
      const response = await chargeMandate(session.ctx, {
        mandateId: mandate.mandateId,
        amount: amount.trim(),
        orderId: orderId.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onCharged();
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open={true}
      onClose={onClose}
      title="Списать по подписке"
      subtitle={`${mandate.memo || mandate.orderId} · осталось ${coinLabel(
        mandate.denom,
        Math.max(
          0,
          Number(mandate.limitPerPeriod) - Number(mandate.spentInPeriod),
        ).toString(),
      )} в этом периоде`}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="charge-mandate-form"
            loading={submitting}
          >
            Списать
          </Button>
        </>
      }
    >
      <form
        id="charge-mandate-form"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Сумма">
          <input
            className="input mono"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            inputMode="numeric"
            autoFocus
          />
        </Field>
        <Field label="Order id списания">
          <input
            className="input mono"
            value={orderId}
            onChange={(event) => setOrderId(event.target.value)}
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
