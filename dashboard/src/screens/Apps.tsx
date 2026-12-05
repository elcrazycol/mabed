import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  addressToBytes,
  createApp,
  type AppInfo,
  type AppParams,
} from "@mabed/sdk";

import {
  IconAlert,
  IconChevronRight,
  IconCoin,
  IconGlobe,
  IconImage,
  IconPlus,
  IconRefresh,
  IconShield,
  IconSparkle,
} from "../components/icons";
import { Button, EmptyState, Field, Modal, StatusBadge } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  plural,
  shortenAddress,
  slugify,
} from "../lib/format";
import { useWallet } from "../lib/wallet";

type AssetMode = "token" | "collection";

export function Apps() {
  const { session, refreshKey, refresh } = useWallet();
  const navigate = useNavigate();
  const [apps, setApps] = useState<AppInfo[]>([]);
  const [params, setParams] = useState<AppParams>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();
  const [createOpen, setCreateOpen] = useState(false);
  const [pickerMode, setPickerMode] = useState<AssetMode | null>(null);

  const load = useCallback(async () => {
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const [appsRes, paramsRes] = await Promise.all([
        session.queries.apps.AppsByOwner({
          owner: addressToBytes(session.address),
        }),
        session.queries.apps.Params({}),
      ]);
      setApps(appsRes.apps ?? []);
      setParams(paramsRes.params);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  const totals = useMemo(
    () =>
      apps.reduce(
        (acc, app) => ({
          tokens: acc.tokens + app.denomCount,
          collections: acc.collections + app.classCount,
        }),
        { tokens: 0, collections: 0 },
      ),
    [apps],
  );

  const openAssetFlow = (mode: AssetMode) => {
    if (apps.length === 0) {
      setCreateOpen(true);
      return;
    }
    if (apps.length === 1) {
      navigate(`/apps/${apps[0].appId}?new=${mode}`);
      return;
    }
    setPickerMode(mode);
  };

  const maxTokens = params?.maxDenomsPerApp ?? 20;
  const maxCollections = params?.maxClassesPerApp ?? 20;

  return (
    <div className="page">
      <div className="dash">
        <div className="dash__main">
      <section className="hero">
        <div className="hero__head">
          <span className="hero__eyebrow">Mabed devnet</span>
          <span className="hero__badge">
            <span className="dot" style={{ background: "#4ade80" }} />
            online
          </span>
        </div>
        <div className="hero__value">{apps.length}</div>
        <div className="hero__label">
          {plural(apps.length, "приложение", "приложения", "приложений")}
        </div>
        <div className="hero__pill">
          {totals.tokens} {plural(totals.tokens, "токен", "токена", "токенов")}
          <span style={{ opacity: 0.45 }}>·</span>
          {totals.collections}{" "}
          {plural(totals.collections, "коллекция", "коллекции", "коллекций")}
        </div>
        <div className="hero__bottom">
          <span className="hero__stat">Ваш проект в сети</span>
          <button
            className="hero__cta"
            onClick={() => setCreateOpen(true)}
          >
            <IconPlus size={16} />
            Новое приложение
          </button>
        </div>
      </section>

      <div className="quick">
        <QuickAction
          icon={<IconPlus size={21} />}
          label="Приложение"
          onClick={() => setCreateOpen(true)}
        />
        <QuickAction
          icon={<IconCoin size={21} />}
          label="Токен"
          onClick={() => openAssetFlow("token")}
        />
        <QuickAction
          icon={<IconImage size={21} />}
          label="Коллекция"
          onClick={() => openAssetFlow("collection")}
        />
        <QuickAction
          icon={<IconRefresh size={21} />}
          label="Обновить"
          onClick={refresh}
        />
      </div>

      {error ? (
        <div className="error-banner">
          <span>{error}</span>
          <Button size="sm" variant="ghost" onClick={() => void load()}>
            Повторить
          </Button>
        </div>
      ) : null}

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Ваши приложения</h2>
          <span className="muted">
            {apps.length} из {params?.maxAppsPerOwner ?? 10}
          </span>
        </div>

        {loading ? (
          <div className="list">
            {[0, 1, 2].map((index) => (
              <div className="skeleton" key={index}>
                <div className="skeleton__line" style={{ width: "42%" }} />
                <div className="skeleton__line" style={{ width: "24%" }} />
              </div>
            ))}
          </div>
        ) : apps.length === 0 ? (
          <EmptyState
            icon={<IconSparkle size={26} />}
            title="Пока нет приложений"
            text="Создайте namespace, чтобы выпускать токены и NFT, управлять квотами и видеть все ассеты проекта в одном месте."
            action={
              <Button variant="primary" onClick={() => setCreateOpen(true)}>
                <IconPlus size={16} />
                Создать приложение
              </Button>
            }
          />
        ) : (
          <div className="list">
            {apps.map((app) => (
              <AppRow
                key={app.appId}
                app={app}
                maxTokens={maxTokens}
                maxCollections={maxCollections}
              />
            ))}
          </div>
        )}
      </section>
        </div>

        <aside className="dash__side">
          <Link to="/operator" className="side-card">
            <div className="side-card__title">
              <IconShield size={15} />
              Оператор
            </div>
            <p className="side-card__text">
              Заявки на приём токенов в оплату комиссий и заморозка приложений.
            </p>
            <div className="side-card__actions">
              <span className="btn btn--subtle btn--sm">Открыть консоль</span>
            </div>
          </Link>

          <div className="side-card">
            <div className="side-card__title">
              <IconGlobe size={15} />
              Сеть
            </div>
            <div className="side-card__row">
              <span>Сеть</span>
              <b>devnet</b>
            </div>
            <div className="side-card__row">
              <span>RPC</span>
              <b className="mono" style={{ fontSize: 11 }}>
                {rpcHost(session?.rpc)}
              </b>
            </div>
            <div className="side-card__row">
              <span>Кошелёк</span>
              <b className="mono">
                {session ? shortenAddress(session.address) : "—"}
              </b>
            </div>
          </div>

          <div className="side-card">
            <div className="side-card__title">
              <IconSparkle size={15} />
              Как это работает
            </div>
            <div className="steps">
              <div className="step">
                <span className="step__num">1</span>
                <span>Создайте приложение — namespace проекта.</span>
              </div>
              <div className="step">
                <span className="step__num">2</span>
                <span>Выпустите токен или коллекцию внутри него.</span>
              </div>
              <div className="step">
                <span className="step__num">3</span>
                <span>
                  Включите оплату комиссий токеном и принимайте платежи.
                </span>
              </div>
            </div>
          </div>
        </aside>
      </div>

      <CreateAppModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={(appId) => {
          setCreateOpen(false);
          refresh();
          navigate(`/apps/${appId}`);
        }}
      />

      <Modal
        open={pickerMode !== null}
        onClose={() => setPickerMode(null)}
        title={
          pickerMode === "collection"
            ? "Куда добавить коллекцию"
            : "Куда добавить токен"
        }
        subtitle="Выберите приложение — ассет привяжется к его квотам."
      >
        <div className="list">
          {apps.map((app) => (
            <button
              key={app.appId}
              className="row-card"
              style={{
                width: "100%",
                textAlign: "left",
                cursor: "pointer",
                font: "inherit",
              }}
              onClick={() => {
                const mode = pickerMode;
                setPickerMode(null);
                if (mode) navigate(`/apps/${app.appId}?new=${mode}`);
              }}
            >
              <div
                className="row-card__avatar"
                style={{ background: appGradient(app.appId) }}
              >
                {appInitial(app.name)}
              </div>
              <div className="row-card__body">
                <div className="row-card__name">{app.name}</div>
                <div className="row-card__sub">{app.slug}</div>
              </div>
              <IconChevronRight size={18} className="row-card__chevron" />
            </button>
          ))}
        </div>
      </Modal>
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

function AppRow({
  app,
  maxTokens,
  maxCollections,
}: {
  app: AppInfo;
  maxTokens: number;
  maxCollections: number;
}) {
  return (
    <Link to={`/apps/${app.appId}`} className="row-card">
      <div
        className="row-card__avatar"
        style={{ background: appGradient(app.appId) }}
      >
        {appInitial(app.name)}
      </div>
      <div className="row-card__body">
        <div className="row-card__name">{app.name}</div>
        <div className="row-card__sub">{app.slug}</div>
      </div>
      <div className="row-card__meta">
        <span>
          <b>{app.denomCount}</b> / {maxTokens} токенов
        </span>
        <span>
          <b>{app.classCount}</b> / {maxCollections} коллекций
        </span>
      </div>
      <StatusBadge status={app.status} />
      <IconChevronRight size={18} className="row-card__chevron" />
    </Link>
  );
}

function CreateAppModal({
  open,
  onClose,
  onCreated,
}: {
  open: boolean;
  onClose: () => void;
  onCreated: (appId: string) => void;
}) {
  const { session } = useWallet();
  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [slugTouched, setSlugTouched] = useState(false);
  const [description, setDescription] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) {
      setName("");
      setSlug("");
      setSlugTouched(false);
      setDescription("");
      setSubmitting(false);
      setError(undefined);
    }
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;

    const cleanName = name.trim();
    const cleanSlug = slug.trim();
    if (!cleanName) {
      setError("Введите название приложения.");
      return;
    }
    if (!/^[a-z][a-z0-9-]{1,31}$/.test(cleanSlug)) {
      setError(
        "Slug: 2–32 символа, строчные латинские буквы, цифры и дефис, начиная с буквы.",
      );
      return;
    }

    setSubmitting(true);
    setError(undefined);
    try {
      const { appId, response } = await createApp(session.ctx, {
        slug: cleanSlug,
        name: cleanName,
        description: description.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onCreated(appId);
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
      title="Новое приложение"
      subtitle="Namespace для токенов, NFT и квот вашего проекта."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="create-app-form"
            loading={submitting}
          >
            Создать
          </Button>
        </>
      }
    >
      <form
        id="create-app-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Название" hint="Как приложение будет называться в списке">
          <input
            className="input"
            value={name}
            onChange={(event) => {
              const value = event.target.value;
              setName(value);
              if (!slugTouched) setSlug(slugify(value));
            }}
            placeholder="Coffee App"
            autoFocus
          />
        </Field>

        <Field label="Slug" hint="Используется в app id: app/<кошелёк>/<slug>">
          <input
            className="input mono"
            value={slug}
            onChange={(event) => {
              setSlug(event.target.value);
              setSlugTouched(true);
            }}
            placeholder="coffee-app"
            spellCheck={false}
            autoComplete="off"
          />
        </Field>

        <Field label="Описание" hint="Необязательно">
          <textarea
            className="textarea"
            value={description}
            onChange={(event) => setDescription(event.target.value)}
            placeholder="Что делает приложение"
            style={{ fontFamily: "var(--font)", fontSize: 14 }}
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
            Комиссия сети списывается с подключённого кошелька. Приложение
            создаётся в статусе «Активно».
          </span>
        </div>
      </form>
    </Modal>
  );
}

function rpcHost(rpc?: string): string {
  if (!rpc) return "—";
  try {
    return new URL(rpc).host;
  } catch {
    return rpc;
  }
}
