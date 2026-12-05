import {
  useCallback,
  useEffect,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { Link, useParams, useSearchParams } from "react-router-dom";
import { toBech32 } from "@cosmjs/encoding";
import {
  createNftCollection,
  createToken,
  mintNft,
  type AppInfo,
  type AppParams,
  type NftCollectionInfo,
  type TokenInfo,
} from "@mabed/sdk";

import {
  IconAlert,
  IconChevronLeft,
  IconChevronRight,
  IconCoin,
  IconImage,
  IconPlus,
  IconRefresh,
} from "../components/icons";
import { Button, CopyButton, Field, Modal, StatusBadge } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  denomLabel,
  formatDate,
  percent,
  shortenAddress,
  slugify,
} from "../lib/format";
import { useToast } from "../lib/toast";
import { useWallet } from "../lib/wallet";

export function AppDetail() {
  const { session, refreshKey, refresh } = useWallet();
  const toast = useToast();
  const routeParams = useParams();
  const [searchParams, setSearchParams] = useSearchParams();
  const appId = decodeURIComponent(routeParams["*"] ?? "");

  const [app, setApp] = useState<AppInfo>();
  const [params, setParams] = useState<AppParams>();
  const [tokens, setTokens] = useState<TokenInfo[]>([]);
  const [collections, setCollections] = useState<NftCollectionInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const [tokenOpen, setTokenOpen] = useState(false);
  const [collectionOpen, setCollectionOpen] = useState(false);
  const [mintOpen, setMintOpen] = useState(false);
  const [mintTarget, setMintTarget] = useState<string | undefined>();

  const load = useCallback(async () => {
    if (!session || !appId) return;
    setLoading(true);
    setError(undefined);
    try {
      const appRes = await session.queries.apps.App({ appId });
      const info = appRes.app;
      if (!info) {
        throw new Error("Приложение не найдено.");
      }
      const [paramsRes, tokensRes, classesRes] = await Promise.all([
        session.queries.apps.Params({}),
        session.queries.tokenfactory.DenomsByCreator({ creator: info.owner }),
        session.queries.nftfactory.ClassesByCreator({ creator: info.owner }),
      ]);
      setApp(info);
      setParams(paramsRes.params);
      setTokens((tokensRes.denoms ?? []).filter((t) => t.appId === appId));
      setCollections(
        (classesRes.classes ?? []).filter((c) => c.appId === appId),
      );
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session, appId]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  useEffect(() => {
    const mode = searchParams.get("new");
    if (mode !== "token" && mode !== "collection") return;
    if (mode === "token") setTokenOpen(true);
    else setCollectionOpen(true);
    const next = new URLSearchParams(searchParams);
    next.delete("new");
    setSearchParams(next, { replace: true });
  }, [searchParams, setSearchParams]);

  if (loading) {
    return (
      <div className="page">
        <div className="skeleton" style={{ height: 110, marginBottom: 14 }} />
        <div className="stat-grid">
          {[0, 1, 2].map((index) => (
            <div className="skeleton" key={index} style={{ height: 96 }} />
          ))}
        </div>
        <div className="skeleton" style={{ height: 160, marginTop: 14 }} />
      </div>
    );
  }

  if (!app) {
    return (
      <div className="page">
        <Link to="/" className="back-link">
          <IconChevronLeft size={16} />
          Все приложения
        </Link>
        <div className="error-banner" style={{ marginTop: 18 }}>
          <span>{error ?? "Приложение не найдено."}</span>
          <Button size="sm" variant="ghost" onClick={refresh}>
            Повторить
          </Button>
        </div>
      </div>
    );
  }

  const maxTokens = params?.maxDenomsPerApp ?? 20;
  const maxCollections = params?.maxClassesPerApp ?? 20;
  const frozen = app.status === 2;

  return (
    <div className="page">
      <div className="dash">
        <div className="dash__main">
      <Link to="/" className="back-link">
        <IconChevronLeft size={16} />
        Все приложения
      </Link>

      <header className="detail__head">
        <div
          className="row-card__avatar detail__avatar"
          style={{ background: appGradient(app.appId) }}
        >
          {appInitial(app.name)}
        </div>
        <div style={{ minWidth: 0 }}>
          <div className="row" style={{ flexWrap: "wrap" }}>
            <h1 className="detail__title">{app.name}</h1>
            <StatusBadge status={app.status} />
          </div>
          <div className="detail__id">
            <span>{app.appId}</span>
            <CopyButton value={app.appId} />
          </div>
          {app.description ? (
            <p className="detail__description">{app.description}</p>
          ) : null}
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

      {frozen ? (
        <div className="notice" style={{ marginBottom: 16 }}>
          <IconAlert size={16} style={{ flexShrink: 0, marginTop: 1 }} />
          <span>
            Приложение заморожено оператором. Существующие ассеты работают, но
            новые токены и коллекции создать нельзя.
          </span>
        </div>
      ) : null}

      <div className="stat-grid">
        <div className="stat-card stat-card--blue">
          <div className="stat-card__label">
            <IconCoin size={14} />
            Токены
          </div>
          <div className="stat-card__value">
            {app.denomCount} <small>/ {maxTokens}</small>
          </div>
          <div className="progress">
            <div
              className="progress__fill"
              style={{ width: `${percent(app.denomCount, maxTokens)}%` }}
            />
          </div>
        </div>

        <div className="stat-card stat-card--purple">
          <div className="stat-card__label">
            <IconImage size={14} />
            Коллекции
          </div>
          <div className="stat-card__value">
            {app.classCount} <small>/ {maxCollections}</small>
          </div>
          <div className="progress">
            <div
              className="progress__fill"
              style={{ width: `${percent(app.classCount, maxCollections)}%` }}
            />
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-card__label">Создано</div>
          <div className="stat-card__date">{formatDate(app.createdAt)}</div>
        </div>
      </div>

      <div className="quick">
        <QuickAction
          icon={<IconCoin size={21} />}
          label="Токен"
          onClick={() => setTokenOpen(true)}
          disabled={frozen}
        />
        <QuickAction
          icon={<IconImage size={21} />}
          label="Коллекция"
          onClick={() => setCollectionOpen(true)}
          disabled={frozen}
        />
        <QuickAction
          icon={<IconPlus size={21} />}
          label="Минт NFT"
          onClick={() => {
            setMintTarget(collections[0]?.classId);
            setMintOpen(true);
          }}
          disabled={collections.length === 0}
        />
        <QuickAction
          icon={<IconRefresh size={21} />}
          label="Обновить"
          onClick={refresh}
        />
      </div>

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Токены</h2>
          {!frozen ? (
            <button className="section__link" onClick={() => setTokenOpen(true)}>
              + Создать
            </button>
          ) : (
            <span className="muted">заморожено</span>
          )}
        </div>
        {tokens.length === 0 ? (
          <div className="muted-card">
            Токенов пока нет. Создайте первый — он сразу привяжется к этому
            приложению.
          </div>
        ) : (
          <div className="list">
            {tokens.map((token) => (
              <Link
                className="asset-row"
                key={token.denom}
                to={`/tokens/${token.denom}`}
              >
                <div className="asset-row__icon">
                  {(token.symbol || "TK").slice(0, 2).toUpperCase()}
                </div>
                <div className="asset-row__body">
                  <div className="asset-row__name">{token.name}</div>
                  <div className="asset-row__meta">
                    {token.symbol} · {denomLabel(token.denom)}
                  </div>
                </div>
                <span className="badge badge--muted">
                  {token.decimals} dec
                </span>
                <IconChevronRight
                  size={18}
                  className="row-card__chevron"
                />
              </Link>
            ))}
          </div>
        )}
      </section>

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Коллекции</h2>
          {!frozen ? (
            <button
              className="section__link"
              onClick={() => setCollectionOpen(true)}
            >
              + Создать
            </button>
          ) : (
            <span className="muted">заморожено</span>
          )}
        </div>
        {collections.length === 0 ? (
          <div className="muted-card">
            Коллекций пока нет. Создайте коллекцию, чтобы выпускать NFT.
          </div>
        ) : (
          <div className="list">
            {collections.map((collection) => (
              <div className="asset-row" key={collection.classId}>
                <div className="asset-row__icon">
                  <IconImage size={17} />
                </div>
                <div className="asset-row__body">
                  <div className="asset-row__name">{collection.name}</div>
                  <div className="asset-row__meta">
                    {collection.symbol} · {collection.subdenom}
                  </div>
                </div>
                <div className="asset-row__right">
                  <Button
                    size="sm"
                    variant="subtle"
                    onClick={() => {
                      setMintTarget(collection.classId);
                      setMintOpen(true);
                    }}
                  >
                    Минт
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
        </div>

        <aside className="dash__side">
          <div className="side-card">
            <div className="side-card__title">Информация</div>
            <div className="side-card__row">
              <span>Владелец</span>
              <b className="mono">
                {shortenAddress(toBech32("mbd", app.owner))}
              </b>
            </div>
            <div className="side-card__row">
              <span>Создано</span>
              <b>{formatDate(app.createdAt)}</b>
            </div>
            <div className="side-card__row">
              <span>Статус</span>
              <StatusBadge status={app.status} />
            </div>
            <div className="side-card__row">
              <span>App ID</span>
              <CopyButton value={app.appId} />
            </div>
          </div>

          <div className="side-card">
            <div className="side-card__title">Квоты</div>
            <div className="side-card__row">
              <span>Токены</span>
              <b>
                {app.denomCount} / {maxTokens}
              </b>
            </div>
            <div className="side-card__row">
              <span>Коллекции</span>
              <b>
                {app.classCount} / {maxCollections}
              </b>
            </div>
          </div>
        </aside>
      </div>

      <CreateTokenModal
        open={tokenOpen}
        onClose={() => setTokenOpen(false)}
        appId={appId}
        onCreated={() => {
          setTokenOpen(false);
          toast.show("Токен создан и привязан к приложению", "success");
          refresh();
        }}
      />
      <CreateCollectionModal
        open={collectionOpen}
        onClose={() => setCollectionOpen(false)}
        appId={appId}
        onCreated={() => {
          setCollectionOpen(false);
          toast.show("Коллекция создана", "success");
          refresh();
        }}
      />
      <MintNftModal
        open={mintOpen}
        onClose={() => setMintOpen(false)}
        collections={collections}
        presetClassId={mintTarget}
        onMinted={(nftId) => {
          setMintOpen(false);
          toast.show(`NFT ${nftId} выпущен`, "success");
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

function CreateTokenModal({
  open,
  onClose,
  appId,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  appId: string;
  onCreated: () => void;
}) {
  const { session } = useWallet();
  const [name, setName] = useState("");
  const [symbol, setSymbol] = useState("");
  const [subdenom, setSubdenom] = useState("");
  const [subdenomTouched, setSubdenomTouched] = useState(false);
  const [decimals, setDecimals] = useState(6);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) {
      setName("");
      setSymbol("");
      setSubdenom("");
      setSubdenomTouched(false);
      setDecimals(6);
      setSubmitting(false);
      setError(undefined);
    }
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const cleanName = name.trim();
    const cleanSymbol = symbol.trim();
    const cleanSubdenom = subdenom.trim();
    if (!cleanName || !cleanSymbol) {
      setError("Заполните название и символ.");
      return;
    }
    if (!/^[a-z][a-z0-9-]{1,31}$/.test(cleanSubdenom)) {
      setError(
        "Имя токена: 2–32 символа, строчные латинские буквы, цифры и дефис.",
      );
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const { response } = await createToken(session.ctx, {
        subdenom: cleanSubdenom,
        name: cleanName,
        symbol: cleanSymbol,
        decimals,
        appId,
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onCreated();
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
      title="Новый токен"
      subtitle="Токен выпускается внутри приложения и учитывается в его квоте."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="create-token-form"
            loading={submitting}
          >
            Выпустить
          </Button>
        </>
      }
    >
      <form
        id="create-token-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Название">
          <input
            className="input"
            value={name}
            onChange={(event) => {
              const value = event.target.value;
              setName(value);
              if (!subdenomTouched) setSubdenom(slugify(value));
            }}
            placeholder="Beans"
            autoFocus
          />
        </Field>

        <div className="field__row">
          <Field label="Символ">
            <input
              className="input"
              value={symbol}
              onChange={(event) => setSymbol(event.target.value.toUpperCase())}
              placeholder="BEAN"
              maxLength={16}
            />
          </Field>
          <Field label="Decimals">
            <select
              className="select"
              value={decimals}
              onChange={(event) => setDecimals(Number(event.target.value))}
            >
              {[0, 2, 6, 9, 18].map((value) => (
                <option key={value} value={value}>
                  {value}
                </option>
              ))}
            </select>
          </Field>
        </div>

        <Field label="Имя деноминации" hint="factory/<кошелёк>/<имя>">
          <input
            className="input mono"
            value={subdenom}
            onChange={(event) => {
              setSubdenom(event.target.value);
              setSubdenomTouched(true);
            }}
            placeholder="beans"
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
          <span>
            Комиссия сети спишется с кошелька. Токен сразу появится в списке
            приложения.
          </span>
        </div>
      </form>
    </Modal>
  );
}

function CreateCollectionModal({
  open,
  onClose,
  appId,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  appId: string;
  onCreated: () => void;
}) {
  const { session } = useWallet();
  const [name, setName] = useState("");
  const [symbol, setSymbol] = useState("");
  const [subdenom, setSubdenom] = useState("");
  const [subdenomTouched, setSubdenomTouched] = useState(false);
  const [description, setDescription] = useState("");
  const [uri, setUri] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) {
      setName("");
      setSymbol("");
      setSubdenom("");
      setSubdenomTouched(false);
      setDescription("");
      setUri("");
      setSubmitting(false);
      setError(undefined);
    }
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const cleanName = name.trim();
    const cleanSymbol = symbol.trim();
    const cleanSubdenom = subdenom.trim();
    if (!cleanName || !cleanSymbol) {
      setError("Заполните название и символ.");
      return;
    }
    if (!/^[a-z][a-z0-9-]{1,31}$/.test(cleanSubdenom)) {
      setError(
        "Имя коллекции: 2–32 символа, строчные латинские буквы, цифры и дефис.",
      );
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const { response } = await createNftCollection(session.ctx, {
        subdenom: cleanSubdenom,
        name: cleanName,
        symbol: cleanSymbol,
        description: description.trim(),
        uri: uri.trim(),
        appId,
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onCreated();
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
      title="Новая коллекция"
      subtitle="Коллекция NFT внутри приложения."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="create-collection-form"
            loading={submitting}
          >
            Создать
          </Button>
        </>
      }
    >
      <form
        id="create-collection-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Название">
          <input
            className="input"
            value={name}
            onChange={(event) => {
              const value = event.target.value;
              setName(value);
              if (!subdenomTouched) setSubdenom(slugify(value));
            }}
            placeholder="Coffee Passes"
            autoFocus
          />
        </Field>

        <div className="field__row">
          <Field label="Символ">
            <input
              className="input"
              value={symbol}
              onChange={(event) => setSymbol(event.target.value.toUpperCase())}
              placeholder="PASS"
              maxLength={16}
            />
          </Field>
          <Field label="Имя коллекции" hint="class/<кошелёк>/<имя>">
            <input
              className="input mono"
              value={subdenom}
              onChange={(event) => {
                setSubdenom(event.target.value);
                setSubdenomTouched(true);
              }}
              placeholder="passes"
              spellCheck={false}
            />
          </Field>
        </div>

        <Field label="Описание" hint="Необязательно">
          <input
            className="input"
            value={description}
            onChange={(event) => setDescription(event.target.value)}
            placeholder="Что это за коллекция"
          />
        </Field>

        <Field label="URI метаданных" hint="Необязательно">
          <input
            className="input"
            value={uri}
            onChange={(event) => setUri(event.target.value)}
            placeholder="https://example.com/collection.json"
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

function MintNftModal({
  open,
  onClose,
  collections,
  presetClassId,
  onMinted,
}: {
  open: boolean;
  onClose: () => void;
  collections: NftCollectionInfo[];
  presetClassId?: string;
  onMinted: (nftId: string) => void;
}) {
  const { session } = useWallet();
  const [classId, setClassId] = useState("");
  const [nftId, setNftId] = useState("");
  const [recipient, setRecipient] = useState("");
  const [uri, setUri] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setClassId(presetClassId ?? collections[0]?.classId ?? "");
    setNftId("");
    setRecipient(session?.address ?? "");
    setUri("");
    setSubmitting(false);
    setError(undefined);
  }, [open, presetClassId, collections, session?.address]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    const cleanId = nftId.trim();
    const cleanRecipient = recipient.trim();
    if (!classId) {
      setError("Выберите коллекцию.");
      return;
    }
    if (!/^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$/.test(cleanId)) {
      setError("NFT id: 1–64 символа, буквы, цифры, дефис и подчёркивание.");
      return;
    }
    if (!cleanRecipient) {
      setError("Укажите получателя.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await mintNft(session.ctx, {
        classId,
        nftId: cleanId,
        recipient: cleanRecipient,
        uri: uri.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onMinted(cleanId);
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
      title="Выпуск NFT"
      subtitle="NFT можно выпустить только в коллекцию этого приложения."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="mint-nft-form"
            loading={submitting}
          >
            Выпустить
          </Button>
        </>
      }
    >
      <form
        id="mint-nft-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Коллекция">
          <select
            className="select"
            value={classId}
            onChange={(event) => setClassId(event.target.value)}
          >
            {collections.map((collection) => (
              <option key={collection.classId} value={collection.classId}>
                {collection.name}
              </option>
            ))}
          </select>
        </Field>

        <Field label="NFT id" hint="Например, ticket-1">
          <input
            className="input mono"
            value={nftId}
            onChange={(event) => setNftId(event.target.value)}
            placeholder="ticket-1"
            spellCheck={false}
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

        <Field label="URI метаданных" hint="Необязательно">
          <input
            className="input"
            value={uri}
            onChange={(event) => setUri(event.target.value)}
            placeholder="https://example.com/ticket-1.json"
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
