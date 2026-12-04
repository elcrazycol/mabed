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

import { IconAlert, IconCoin, IconGrid, IconImage, IconPlus, IconSparkle } from "../components/icons";
import { Button, EmptyState, Field, Modal, StatusBadge } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  formatDate,
  percent,
  plural,
  slugify,
} from "../lib/format";
import { useWallet } from "../lib/wallet";

export function Apps() {
  const { session, refreshKey, refresh } = useWallet();
  const navigate = useNavigate();
  const [apps, setApps] = useState<AppInfo[]>([]);
  const [params, setParams] = useState<AppParams>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();
  const [createOpen, setCreateOpen] = useState(false);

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

  const totals = useMemo(() => {
    return apps.reduce(
      (acc, app) => ({
        tokens: acc.tokens + app.denomCount,
        collections: acc.collections + app.classCount,
      }),
      { tokens: 0, collections: 0 },
    );
  }, [apps]);

  const maxTokens = params?.maxDenomsPerApp ?? 20;
  const maxCollections = params?.maxClassesPerApp ?? 20;

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Мои приложения</h1>
          <p className="page__subtitle">
            Проекты, к которым привязаны ваши токены и NFT-коллекции.
          </p>
        </div>
        <div className="page__actions">
          <Button variant="primary" onClick={() => setCreateOpen(true)}>
            <IconPlus size={17} />
            Новое приложение
          </Button>
        </div>
      </header>

      <div className="stats">
        <StatCard
          icon={<IconGrid size={16} />}
          label="Приложения"
          value={apps.length}
        />
        <StatCard
          icon={<IconCoin size={16} />}
          label="Токены"
          value={totals.tokens}
        />
        <StatCard
          icon={<IconImage size={16} />}
          label="Коллекции"
          value={totals.collections}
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

      {loading ? (
        <div className="grid">
          {[0, 1, 2].map((index) => (
            <div className="skeleton" key={index}>
              <div className="skeleton__line" style={{ width: "55%" }} />
              <div className="skeleton__line" style={{ width: "35%" }} />
              <div className="skeleton__line" style={{ width: "100%", height: 46 }} />
            </div>
          ))}
        </div>
      ) : apps.length === 0 ? (
        <EmptyState
          icon={<IconSparkle size={28} />}
          title="Пока нет приложений"
          text="Создайте namespace, чтобы выпускать токены и NFT, управлять квотами и видеть все ассеты проекта в одном месте."
          action={
            <Button variant="primary" onClick={() => setCreateOpen(true)}>
              <IconPlus size={17} />
              Создать приложение
            </Button>
          }
        />
      ) : (
        <div className="grid">
          {apps.map((app) => (
            <AppCard
              key={app.appId}
              app={app}
              maxTokens={maxTokens}
              maxCollections={maxCollections}
            />
          ))}
        </div>
      )}

      <CreateAppModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onCreated={(appId) => {
          setCreateOpen(false);
          refresh();
          navigate(`/apps/${appId}`);
        }}
      />
    </div>
  );
}

function StatCard({
  icon,
  label,
  value,
}: {
  icon: ReactNode;
  label: string;
  value: number;
}) {
  return (
    <div className="stat">
      <div className="stat__label">
        {icon}
        {label}
      </div>
      <div className="stat__value">{value}</div>
    </div>
  );
}

function AppCard({
  app,
  maxTokens,
  maxCollections,
}: {
  app: AppInfo;
  maxTokens: number;
  maxCollections: number;
}) {
  const tokenPct = percent(app.denomCount, maxTokens);
  const collectionPct = percent(app.classCount, maxCollections);

  return (
    <Link to={`/apps/${app.appId}`} className="card app-card">
      <div className="app-card__top">
        <div
          className="app-avatar"
          style={{ background: appGradient(app.appId) }}
        >
          {appInitial(app.name)}
        </div>
        <div className="app-card__title">
          <h2 className="app-card__name">{app.name}</h2>
          <div className="app-card__slug">{app.slug}</div>
        </div>
        <StatusBadge status={app.status} />
      </div>

      <div className="app-card__counts">
        <div className="count">
          <div className="count__icon">
            <IconCoin size={16} />
          </div>
          <div>
            <div className="count__value">{app.denomCount}</div>
            <div className="count__label">
              {plural(app.denomCount, "токен", "токена", "токенов")}
            </div>
          </div>
        </div>
        <div className="count">
          <div className="count__icon">
            <IconImage size={16} />
          </div>
          <div>
            <div className="count__value">{app.classCount}</div>
            <div className="count__label">
              {plural(app.classCount, "коллекция", "коллекции", "коллекций")}
            </div>
          </div>
        </div>
      </div>

      <div className="quota">
        <div className="quota__head">
          <span>Токены</span>
          <span>
            {app.denomCount} / {maxTokens}
          </span>
        </div>
        <div className="quota__track">
          <div className="quota__fill" style={{ width: `${tokenPct}%` }} />
        </div>
      </div>
      <div className="quota">
        <div className="quota__head">
          <span>Коллекции</span>
          <span>
            {app.classCount} / {maxCollections}
          </span>
        </div>
        <div className="quota__track">
          <div className="quota__fill" style={{ width: `${collectionPct}%` }} />
        </div>
      </div>

      <div className="app-card__footer">
        <span>Создано {formatDate(app.createdAt)}</span>
        <span className="app-card__open">Открыть →</span>
      </div>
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
        style={{ display: "flex", flexDirection: "column", gap: 16 }}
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

        <Field
          label="Slug"
          hint="Используется в app id: app/<кошелёк>/<slug>"
        >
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
