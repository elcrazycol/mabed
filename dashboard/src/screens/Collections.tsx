import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  addressToBytes,
  type AppInfo,
  type NftCollectionInfo,
} from "@mabed/sdk";

import {
  IconChevronRight,
  IconImage,
  IconRefresh,
  IconSparkle,
} from "../components/icons";
import { Button, EmptyState } from "../components/ui";
import { humanizeError } from "../lib/errors";
import { appGradient, appInitial } from "../lib/format";
import { useWallet } from "../lib/wallet";

export function Collections() {
  const { session, refreshKey, refresh } = useWallet();
  const [collections, setCollections] = useState<NftCollectionInfo[]>([]);
  const [apps, setApps] = useState<Map<string, AppInfo>>(new Map());
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const load = useCallback(async () => {
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const [classesRes, appsRes] = await Promise.all([
        session.queries.nftfactory.ClassesByCreator({
          creator: addressToBytes(session.address),
        }),
        session.queries.apps.AppsByOwner({
          owner: addressToBytes(session.address),
        }),
      ]);
      setCollections(classesRes.classes ?? []);
      setApps(
        new Map(
          (appsRes.apps ?? []).map((app) => [app.appId, app] as const),
        ),
      );
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  const stats = useMemo(() => {
    const appIds = new Set(
      collections.map((collection) => collection.appId).filter(Boolean),
    );
    return {
      total: collections.length,
      apps: appIds.size,
      mintable: collections.filter((collection) => collection.mintable).length,
    };
  }, [collections]);

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Коллекции</h1>
          <p className="page__subtitle">
            NFT-коллекции ваших приложений и быстрый переход к выпуску.
          </p>
        </div>
        <div className="page__actions">
          <Button variant="ghost" onClick={refresh}>
            <IconRefresh size={16} />
            Обновить
          </Button>
        </div>
      </header>

      <div className="stat-grid">
        <div className="stat-card stat-card--purple">
          <div className="stat-card__label">
            <IconImage size={14} />
            Всего коллекций
          </div>
          <div className="stat-card__value">{stats.total}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">Приложений</div>
          <div className="stat-card__value">{stats.apps}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">Открыты для минта</div>
          <div className="stat-card__value">{stats.mintable}</div>
        </div>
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
          <h2 className="section__title">Ваши коллекции</h2>
          <span className="muted">{collections.length}</span>
        </div>

        {loading ? (
          <div className="list">
            {[0, 1, 2].map((index) => (
              <div className="skeleton" key={index}>
                <div className="skeleton__line" style={{ width: "45%" }} />
                <div className="skeleton__line" style={{ width: "25%" }} />
              </div>
            ))}
          </div>
        ) : collections.length === 0 ? (
          <EmptyState
            icon={<IconSparkle size={26} />}
            title="Пока нет коллекций"
            text="Создайте коллекцию на экране приложения, затем выпускайте в неё NFT."
            action={
              <Link to="/" className="btn btn--primary">
                <IconImage size={16} />
                Перейти к приложениям
              </Link>
            }
          />
        ) : (
          <div className="list">
            {collections.map((collection) => {
              const app = collection.appId
                ? apps.get(collection.appId)
                : undefined;
              return (
                <Link
                  to={collection.appId ? `/apps/${collection.appId}` : "/"}
                  className="asset-row"
                  key={collection.classId}
                >
                  <div
                    className="asset-row__icon"
                    style={
                      app
                        ? { background: appGradient(app.appId) }
                        : undefined
                    }
                  >
                    {app ? (
                      appInitial(app.name)
                    ) : (
                      <IconImage size={17} />
                    )}
                  </div>
                  <div className="asset-row__body">
                    <div className="asset-row__name">{collection.name}</div>
                    <div className="asset-row__meta">
                      {collection.symbol} · {collection.subdenom}
                      {app ? ` · ${app.name}` : ""}
                    </div>
                  </div>
                  <span
                    className={`badge ${
                      collection.mintable ? "badge--active" : "badge--muted"
                    }`}
                  >
                    {collection.mintable ? "минт" : "закрыто"}
                  </span>
                  <IconChevronRight
                    size={18}
                    className="row-card__chevron"
                  />
                </Link>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
