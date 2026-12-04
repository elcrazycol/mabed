import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import type {
  AppInfo,
  AppParams,
  NftCollectionInfo,
  TokenInfo,
} from "@mabed/sdk";

import {
  IconAlert,
  IconChevronLeft,
  IconCoin,
  IconImage,
} from "../components/icons";
import { Button, CopyButton, StatusBadge } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  denomLabel,
  formatDate,
  percent,
} from "../lib/format";
import { useWallet } from "../lib/wallet";

export function AppDetail() {
  const { session, refreshKey, refresh } = useWallet();
  const routeParams = useParams();
  const appId = decodeURIComponent(routeParams["*"] ?? "");

  const [app, setApp] = useState<AppInfo>();
  const [params, setParams] = useState<AppParams>();
  const [tokens, setTokens] = useState<TokenInfo[]>([]);
  const [collections, setCollections] = useState<NftCollectionInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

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

  if (loading) {
    return (
      <div className="page">
        <div className="skeleton" style={{ height: 120, marginBottom: 18 }} />
        <div className="stats">
          {[0, 1, 2].map((index) => (
            <div className="skeleton" key={index} style={{ height: 86 }} />
          ))}
        </div>
        <div className="skeleton" style={{ height: 180 }} />
      </div>
    );
  }

  if (!app) {
    return (
      <div className="page">
        <Link to="/" className="nav__item" style={{ width: "fit-content" }}>
          <IconChevronLeft size={16} />
          Все приложения
        </Link>
        <div className="error-banner" style={{ marginTop: 20 }}>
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
      <Link to="/" className="nav__item" style={{ width: "fit-content" }}>
        <IconChevronLeft size={16} />
        Все приложения
      </Link>

      <header className="detail__head" style={{ marginTop: 18 }}>
        <div
          className="app-avatar detail__avatar"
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
            <p className="page__subtitle" style={{ marginTop: 10 }}>
              {app.description}
            </p>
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
        <div className="notice" style={{ marginBottom: 22 }}>
          <IconAlert size={16} style={{ flexShrink: 0, marginTop: 1 }} />
          <span>
            Приложение заморожено оператором. Существующие ассеты работают, но
            новые токены и коллекции создать нельзя.
          </span>
        </div>
      ) : null}

      <div className="stats">
        <div className="stat">
          <div className="stat__label">
            <IconCoin size={16} />
            Токены
          </div>
          <div className="stat__value">
            {app.denomCount}{" "}
            <span style={{ color: "var(--text-3)", fontSize: 14 }}>
              / {maxTokens}
            </span>
          </div>
          <QuotaBar value={app.denomCount} max={maxTokens} />
        </div>
        <div className="stat">
          <div className="stat__label">
            <IconImage size={16} />
            Коллекции
          </div>
          <div className="stat__value">
            {app.classCount}{" "}
            <span style={{ color: "var(--text-3)", fontSize: 14 }}>
              / {maxCollections}
            </span>
          </div>
          <QuotaBar value={app.classCount} max={maxCollections} />
        </div>
        <div className="stat">
          <div className="stat__label">Создано</div>
          <div className="stat__value" style={{ fontSize: 20 }}>
            {formatDate(app.createdAt)}
          </div>
        </div>
      </div>

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Токены</h2>
          <span className="hint">
            {tokens.length === 0
              ? "Пока пусто"
              : `${tokens.length} в этом приложении`}
          </span>
        </div>
        {tokens.length === 0 ? (
          <div className="muted-card">
            Токенов пока нет. Создание токена из дашборда — следующий шаг.
          </div>
        ) : (
          <div className="asset-list">
            {tokens.map((token) => (
              <div className="asset" key={token.denom}>
                <div className="asset__icon">
                  {(token.symbol || "TK").slice(0, 2).toUpperCase()}
                </div>
                <div className="asset__body">
                  <div className="asset__name">{token.name}</div>
                  <div className="asset__meta">
                    {token.symbol} · {denomLabel(token.denom)}
                  </div>
                </div>
                <span className="badge badge--muted">
                  {token.decimals} dec
                </span>
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="section">
        <div className="section__head">
          <h2 className="section__title">Коллекции</h2>
          <span className="hint">
            {collections.length === 0
              ? "Пока пусто"
              : `${collections.length} в этом приложении`}
          </span>
        </div>
        {collections.length === 0 ? (
          <div className="muted-card">
            Коллекций пока нет. Создание коллекции и минт NFT — следующий шаг.
          </div>
        ) : (
          <div className="asset-list">
            {collections.map((collection) => (
              <div className="asset" key={collection.classId}>
                <div className="asset__icon">
                  <IconImage size={16} />
                </div>
                <div className="asset__body">
                  <div className="asset__name">{collection.name}</div>
                  <div className="asset__meta">
                    {collection.symbol} · {collection.subdenom}
                  </div>
                </div>
                <span className="badge badge--muted">
                  {collection.mintable ? "минт" : "закрыто"}
                </span>
              </div>
            ))}
          </div>
        )}
      </section>

      <div className="notice notice--info" style={{ marginTop: 28 }}>
        <span>
          Создание токенов, коллекций и минт NFT из дашборда появятся на
          следующем шаге. Пока это доступно через SDK и CLI.
        </span>
      </div>
    </div>
  );
}

function QuotaBar({ value, max }: { value: number; max: number }) {
  return (
    <div className="quota" style={{ marginTop: 10 }}>
      <div className="quota__track">
        <div
          className="quota__fill"
          style={{ width: `${percent(value, max)}%` }}
        />
      </div>
    </div>
  );
}
