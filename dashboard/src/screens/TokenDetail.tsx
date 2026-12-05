import {
  useCallback,
  useEffect,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { Link, useParams } from "react-router-dom";
import { toBech32 } from "@cosmjs/encoding";
import {
  addressToBytes,
  burnToken,
  freezeToken,
  mintToken,
  proposeFeeToken,
  type AppInfo,
  type FeeProposalInfo,
  type FeesParams,
  type TokenInfo,
} from "@mabed/sdk";

import {
  IconAlert,
  IconChevronLeft,
  IconChevronRight,
  IconCoin,
  IconLock,
  IconPlus,
  IconRefresh,
} from "../components/icons";
import { Button, CopyButton, Field, Modal } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  bytesEqual,
  formatTokenAmount,
  plural,
  shortenAddress,
} from "../lib/format";
import { useToast } from "../lib/toast";
import { useWallet } from "../lib/wallet";

export function TokenDetail() {
  const { session, refreshKey, refresh } = useWallet();
  const toast = useToast();
  const routeParams = useParams();
  const denom = decodeURIComponent(routeParams["*"] ?? "");

  const [token, setToken] = useState<TokenInfo>();
  const [app, setApp] = useState<AppInfo>();
  const [freezes, setFreezes] = useState<Uint8Array[]>([]);
  const [supply, setSupply] = useState("0");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const [mintOpen, setMintOpen] = useState(false);
  const [burnOpen, setBurnOpen] = useState(false);
  const [freezeOpen, setFreezeOpen] = useState(false);
  const [feeOpen, setFeeOpen] = useState(false);
  const [feeProposal, setFeeProposal] = useState<FeeProposalInfo>();
  const [feesParams, setFeesParams] = useState<FeesParams>();

  const load = useCallback(async () => {
    if (!session || !denom) return;
    setLoading(true);
    setError(undefined);
    try {
      const tokenRes = await session.queries.tokenfactory.Denom({ denom });
      const info = tokenRes.denom;
      if (!info) {
        throw new Error("Токен не найден.");
      }
      const [freezeRes, supplyRes, feesParamsRes] = await Promise.all([
        session.queries.tokenfactory.Freezes({ denom }),
        session.queries.bank.supplyOf(denom),
        session.queries.fees.Params({}),
      ]);
      let proposal: FeeProposalInfo | undefined;
      try {
        const proposalRes = await session.queries.fees.FeeProposal({ denom });
        proposal = proposalRes.proposal ?? undefined;
      } catch {
        proposal = undefined;
      }
      let appInfo: AppInfo | undefined;
      if (info.appId) {
        try {
          const appRes = await session.queries.apps.App({ appId: info.appId });
          appInfo = appRes.app;
        } catch {
          appInfo = undefined;
        }
      }
      setToken(info);
      setApp(appInfo);
      setFreezes(freezeRes.accounts ?? []);
      setSupply(supplyRes.amount);
      setFeeProposal(proposal);
      setFeesParams(feesParamsRes.params);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session, denom]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  if (loading) {
    return (
      <div className="page">
        <div className="skeleton" style={{ height: 110, marginBottom: 14 }} />
        <div className="stat-grid">
          {[0, 1, 2].map((index) => (
            <div className="skeleton" key={index} style={{ height: 96 }} />
          ))}
        </div>
      </div>
    );
  }

  if (!token) {
    return (
      <div className="page">
        <Link to="/" className="back-link">
          <IconChevronLeft size={16} />
          Все приложения
        </Link>
        <div className="error-banner" style={{ marginTop: 18 }}>
          <span>{error ?? "Токен не найден."}</span>
          <Button size="sm" variant="ghost" onClick={refresh}>
            Повторить
          </Button>
        </div>
      </div>
    );
  }

  const admin = toBech32("mbd", token.admin);
  const isAdmin = session
    ? bytesEqual(token.admin, addressToBytes(session.address))
    : false;
  const backTo = token.appId ? `/apps/${token.appId}` : "/";
  const backLabel = app ? app.name : "Все приложения";

  return (
    <div className="page">
      <div className="dash">
        <div className="dash__main">
      <Link to={backTo} className="back-link">
        <IconChevronLeft size={16} />
        {backLabel}
      </Link>

      <header className="detail__head">
        <div
          className="row-card__avatar detail__avatar"
          style={{ background: appGradient(token.denom) }}
        >
          {(token.symbol || "TK").slice(0, 2).toUpperCase()}
        </div>
        <div style={{ minWidth: 0 }}>
          <div className="row" style={{ flexWrap: "wrap" }}>
            <h1 className="detail__title">{token.name}</h1>
            <span className="badge badge--muted">{token.symbol}</span>
            <span className="badge badge--muted">{token.decimals} dec</span>
          </div>
          <div className="detail__id">
            <span>{token.denom}</span>
            <CopyButton value={token.denom} />
          </div>
          <div className="detail__description">
            Админ: <span className="mono">{shortenAddress(admin)}</span>
            <CopyButton value={admin} />
          </div>
        </div>
      </header>

      {error ? (
        <div className="error-banner">
          <span>{error}</span>
          <Button size="sm" variant="ghost" onClick={refresh}>
            Повторить
          </Button>
        </div>
      ) : null}

      {!isAdmin ? (
        <div className="notice notice--info" style={{ marginBottom: 16 }}>
          <IconAlert size={16} style={{ flexShrink: 0, marginTop: 1 }} />
          <span>
            Вы не админ этого токена. Минт, сжигание и заморозка доступны только
            админу{" "}
            <span className="mono">{shortenAddress(admin)}</span>.
          </span>
        </div>
      ) : null}

      <div className="stat-grid">
        <div className="stat-card stat-card--blue">
          <div className="stat-card__label">
            <IconCoin size={14} />
            Всего выпущено
          </div>
          <div className="stat-card__value">
            {formatTokenAmount(supply, token.decimals)}{" "}
            <small>{token.symbol}</small>
          </div>
        </div>

        <div className="stat-card stat-card--purple">
          <div className="stat-card__label">
            <IconLock size={14} />
            Заморожено
          </div>
          <div className="stat-card__value">
            {freezes.length}{" "}
            <small>
              {plural(freezes.length, "аккаунт", "аккаунта", "аккаунтов")}
            </small>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-card__label">Точность</div>
          <div className="stat-card__date">{token.decimals} decimals</div>
        </div>
      </div>

      <div className="quick">
        <QuickAction
          icon={<IconPlus size={21} />}
          label="Минт"
          onClick={() => setMintOpen(true)}
          disabled={!isAdmin}
        />
        <QuickAction
          icon={<IconCoin size={21} />}
          label="Сжечь"
          onClick={() => setBurnOpen(true)}
          disabled={!isAdmin}
        />
        <QuickAction
          icon={<IconLock size={21} />}
          label="Заморозить"
          onClick={() => setFreezeOpen(true)}
          disabled={!isAdmin}
        />
        <QuickAction
          icon={<IconRefresh size={21} />}
          label="Обновить"
          onClick={refresh}
        />
      </div>

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Замороженные аккаунты</h2>
          <span className="muted">{freezes.length}</span>
        </div>
        {freezes.length === 0 ? (
          <div className="muted-card">
            Замороженных аккаунтов нет. Заморозка блокирует переводы этого токена
            для выбранного адреса.
          </div>
        ) : (
          <div className="list">
            {freezes.map((account) => {
              const address = toBech32("mbd", account);
              return (
                <div className="asset-row" key={address}>
                  <div className="asset-row__icon">
                    <IconLock size={16} />
                  </div>
                  <div className="asset-row__body">
                    <div className="asset-row__name">
                      {shortenAddress(address)}
                    </div>
                    <div className="asset-row__meta">{address}</div>
                  </div>
                  <div className="asset-row__right">
                    <CopyButton value={address} />
                    {isAdmin ? (
                      <Button
                        size="sm"
                        variant="subtle"
                        onClick={async () => {
                          try {
                            const response = await freezeToken(session!.ctx, {
                              denom,
                              account: address,
                              frozen: false,
                            });
                            if (response.code !== 0) {
                              throw { code: response.code, rawLog: response.rawLog };
                            }
                            toast.show("Аккаунт разморожен", "success");
                            refresh();
                          } catch (cause) {
                            toast.show(humanizeError(cause), "error");
                          }
                        }}
                      >
                        Разморозить
                      </Button>
                    ) : null}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </section>
        </div>

        <aside className="dash__side">
          <FeeCard
            token={token}
            proposal={feeProposal}
            feesParams={feesParams}
            isAdmin={isAdmin}
            onPropose={() => setFeeOpen(true)}
          />

          <div className="side-card">
            <div className="side-card__title">Информация</div>
            <div className="side-card__row">
              <span>Админ</span>
              <b className="mono">{shortenAddress(admin)}</b>
            </div>
            <div className="side-card__row">
              <span>Точность</span>
              <b>{token.decimals} decimals</b>
            </div>
            <div className="side-card__row">
              <span>Деноминация</span>
              <CopyButton value={token.denom} />
            </div>
          </div>
        </aside>
      </div>

      <MintModal
        open={mintOpen}
        onClose={() => setMintOpen(false)}
        token={token}
        onMinted={(amount) => {
          setMintOpen(false);
          toast.show(
            `Выпущено ${formatTokenAmount(amount, token.decimals)} ${token.symbol}`,
            "success",
          );
          refresh();
        }}
      />
      <BurnModal
        open={burnOpen}
        onClose={() => setBurnOpen(false)}
        token={token}
        onBurned={(amount) => {
          setBurnOpen(false);
          toast.show(
            `Сожжено ${formatTokenAmount(amount, token.decimals)} ${token.symbol}`,
            "success",
          );
          refresh();
        }}
      />
      <FeeProposalModal
        open={feeOpen}
        onClose={() => setFeeOpen(false)}
        token={token}
        currentPrice={feeProposal?.priceUmbd}
        onProposed={() => {
          setFeeOpen(false);
          toast.show("Заявка на оплату комиссий отправлена оператору", "success");
          refresh();
        }}
      />
      <FreezeModal
        open={freezeOpen}
        onClose={() => setFreezeOpen(false)}
        denom={denom}
        onDone={(frozen) => {
          setFreezeOpen(false);
          toast.show(frozen ? "Аккаунт заморожен" : "Аккаунт разморожен", "success");
          refresh();
        }}
      />
    </div>
  );
}

function QuickAction({
  icon,
  label,
  onClick,
  disabled,
}: {
  icon: ReactNode;
  label: string;
  onClick?: () => void;
  disabled?: boolean;
}) {
  return (
    <button
      className="quick__item"
      onClick={onClick}
      disabled={disabled}
      type="button"
    >
      <span className="quick__icon">{icon}</span>
      <span className="quick__label">{label}</span>
    </button>
  );
}

function MintModal({
  open,
  onClose,
  token,
  onMinted,
}: {
  open: boolean;
  onClose: () => void;
  token: TokenInfo;
  onMinted: (amount: string) => void;
}) {
  const { session } = useWallet();
  const [amount, setAmount] = useState("");
  const [recipient, setRecipient] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setAmount("");
    setRecipient(session?.address ?? "");
    setSubmitting(false);
    setError(undefined);
  }, [open, session?.address]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const cleanAmount = amount.trim();
    if (!/^\d+$/.test(cleanAmount) || BigInt(cleanAmount) <= 0n) {
      setError("Введите целое количество в базовых единицах.");
      return;
    }
    if (!recipient.trim()) {
      setError("Укажите получателя.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await mintToken(session.ctx, {
        denom: token.denom,
        amount: cleanAmount,
        recipient: recipient.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onMinted(cleanAmount);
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
      title="Выпуск токена"
      subtitle={`Новые ${token.symbol} будут отправлены получателю.`}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="mint-token-form"
            loading={submitting}
          >
            Выпустить
          </Button>
        </>
      }
    >
      <form
        id="mint-token-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field
          label="Количество"
          hint={`В базовых единицах. ${token.decimals} decimals: 1000000 = 1.0`}
        >
          <input
            className="input mono"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            placeholder="1000000"
            inputMode="numeric"
            autoFocus
          />
        </Field>
        <Field label="Получатель">
          <input
            className="input mono"
            value={recipient}
            onChange={(event) => setRecipient(event.target.value)}
            placeholder="mbd1…"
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

function BurnModal({
  open,
  onClose,
  token,
  onBurned,
}: {
  open: boolean;
  onClose: () => void;
  token: TokenInfo;
  onBurned: (amount: string) => void;
}) {
  const { session } = useWallet();
  const [amount, setAmount] = useState("");
  const [from, setFrom] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setAmount("");
    setFrom(session?.address ?? "");
    setSubmitting(false);
    setError(undefined);
  }, [open, session?.address]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const cleanAmount = amount.trim();
    if (!/^\d+$/.test(cleanAmount) || BigInt(cleanAmount) <= 0n) {
      setError("Введите целое количество в базовых единицах.");
      return;
    }
    if (!from.trim()) {
      setError("Укажите аккаунт, с которого сжечь токены.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await burnToken(session.ctx, {
        denom: token.denom,
        amount: cleanAmount,
        from: from.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onBurned(cleanAmount);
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
      title="Сжигание токена"
      subtitle={`Токены ${token.symbol} будут уничтожены.`}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="danger"
            type="submit"
            form="burn-token-form"
            loading={submitting}
          >
            Сжечь
          </Button>
        </>
      }
    >
      <form
        id="burn-token-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field
          label="Количество"
          hint={`В базовых единицах. ${token.decimals} decimals: 1000000 = 1.0`}
        >
          <input
            className="input mono"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
            placeholder="1000000"
            inputMode="numeric"
            autoFocus
          />
        </Field>
        <Field label="С аккаунта">
          <input
            className="input mono"
            value={from}
            onChange={(event) => setFrom(event.target.value)}
            placeholder="mbd1…"
            spellCheck={false}
          />
        </Field>
        {error ? (
          <div className="error-banner" style={{ marginBottom: 0 }}>
            <IconAlert size={16} style={{ flexShrink: 0 }} />
            <span>{error}</span>
          </div>
        ) : null}
        <div className="notice">
          <span>Сжигание необратимо. Убедитесь в адресе и сумме.</span>
        </div>
      </form>
    </Modal>
  );
}

function FreezeModal({
  open,
  onClose,
  denom,
  onDone,
}: {
  open: boolean;
  onClose: () => void;
  denom: string;
  onDone: (frozen: boolean) => void;
}) {
  const { session } = useWallet();
  const [account, setAccount] = useState("");
  const [frozen, setFrozen] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setAccount("");
    setFrozen(true);
    setSubmitting(false);
    setError(undefined);
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    if (!account.trim()) {
      setError("Укажите адрес аккаунта.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await freezeToken(session.ctx, {
        denom,
        account: account.trim(),
        frozen,
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onDone(frozen);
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
      title={frozen ? "Заморозить аккаунт" : "Разморозить аккаунт"}
      subtitle="Заморозка блокирует переводы и приём этого токена для адреса."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="freeze-token-form"
            loading={submitting}
          >
            {frozen ? "Заморозить" : "Разморозить"}
          </Button>
        </>
      }
    >
      <form
        id="freeze-token-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Адрес аккаунта">
          <input
            className="input mono"
            value={account}
            onChange={(event) => setAccount(event.target.value)}
            placeholder="mbd1…"
            spellCheck={false}
            autoFocus
          />
        </Field>
        <Field label="Действие">
          <select
            className="select"
            value={frozen ? "freeze" : "unfreeze"}
            onChange={(event) => setFrozen(event.target.value === "freeze")}
          >
            <option value="freeze">Заморозить</option>
            <option value="unfreeze">Разморозить</option>
          </select>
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

function FeeCard({
  token,
  proposal,
  feesParams,
  isAdmin,
  onPropose,
}: {
  token: TokenInfo;
  proposal?: FeeProposalInfo;
  feesParams?: FeesParams;
  isAdmin: boolean;
  onPropose: () => void;
}) {
  const status = proposal?.status ?? 0;
  const pending = status === 1;
  const approved = status === 2;
  const rejected = status === 3;

  return (
    <div className="side-card">
      <div className="side-card__title">
        <IconCoin size={15} />
        Оплата комиссий
      </div>

      {proposal ? (
        <>
          <div className="side-card__row">
            <span>Статус</span>
            {approved ? (
              <span className="badge badge--active">Принимается</span>
            ) : pending ? (
              <span className="badge badge--frozen">На рассмотрении</span>
            ) : rejected ? (
              <span className="badge badge--danger">Отклонена</span>
            ) : (
              <span className="badge badge--muted">Черновик</span>
            )}
          </div>
          <div className="side-card__row">
            <span>Курс</span>
            <b>
              {proposal.priceUmbd} umbd / 1 {token.symbol}
            </b>
          </div>
        </>
      ) : null}

      <p className="side-card__text">
        {approved
          ? `Комиссии можно платить в ${token.symbol}. Курс утверждён оператором.`
          : pending
            ? "Заявка ожидает подтверждения оператора."
            : rejected
              ? "Оператор отклонил прошлый курс. Можно предложить новый."
              : `Токен не принимается для оплаты комиссий. Админ токена может предложить курс в umbd за 1 ${token.symbol}.`}
      </p>

      {feesParams?.operator ? (
        <p className="side-card__text" style={{ marginTop: 2 }}>
          Оператор: <span className="mono">{shortenAddress(feesParams.operator)}</span>
        </p>
      ) : null}

      {isAdmin && !pending ? (
        <div className="side-card__actions">
          <Button size="sm" variant="subtle" onClick={onPropose}>
            {approved
              ? "Изменить курс"
              : rejected
                ? "Предложить снова"
                : "Предложить курс"}
          </Button>
        </div>
      ) : null}
    </div>
  );
}

function FeeProposalModal({
  open,
  onClose,
  token,
  currentPrice,
  onProposed,
}: {
  open: boolean;
  onClose: () => void;
  token: TokenInfo;
  currentPrice?: string;
  onProposed: () => void;
}) {
  const { session } = useWallet();
  const [price, setPrice] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setPrice(currentPrice ?? "");
    setSubmitting(false);
    setError(undefined);
  }, [open, currentPrice]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const clean = price.trim();
    if (!/^\d+(\.\d+)?$/.test(clean) || Number(clean) <= 0) {
      setError("Введите положительный курс, например 0.001.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await proposeFeeToken(session.ctx, {
        denom: token.denom,
        priceUmbd: clean,
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onProposed();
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
      title="Курс для оплаты комиссий"
      subtitle={`Сколько umbd стоит 1 целый ${token.symbol}.`}
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="fee-proposal-form"
            loading={submitting}
          >
            Отправить
          </Button>
        </>
      }
    >
      <form
        id="fee-proposal-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field
          label="Курс в umbd"
          hint={`Например, 0.001 — это 0.001 umbd за 1 ${token.symbol}. Точность токена: ${token.decimals}.`}
        >
          <input
            className="input mono"
            value={price}
            onChange={(event) => setPrice(event.target.value)}
            placeholder="0.001"
            autoFocus
          />
        </Field>
        {error ? (
          <div className="error-banner" style={{ marginBottom: 0 }}>
            <IconAlert size={16} style={{ flexShrink: 0 }} />
            <span>{error}</span>
          </div>
        ) : null}
        <div className="notice">
          <span>
            Заявку рассмотрит оператор сети. После одобрения токен появится в
            allowlist комиссий.
          </span>
        </div>
      </form>
    </Modal>
  );
}
