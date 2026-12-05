import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import {
  addressToBytes,
  type AppInfo,
  type TokenInfo,
} from "@mabed/sdk";

import {
  IconChevronRight,
  IconCoin,
  IconPlus,
  IconRefresh,
  IconSparkle,
} from "../components/icons";
import { Button, EmptyState } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  denomLabel,
  formatTokenAmount,
} from "../lib/format";
import { useWallet } from "../lib/wallet";

export function Tokens() {
  const { session, refreshKey, refresh } = useWallet();
  const [tokens, setTokens] = useState<TokenInfo[]>([]);
  const [apps, setApps] = useState<Map<string, AppInfo>>(new Map());
  const [supplies, setSupplies] = useState<Map<string, string>>(new Map());
  const [feeDenoms, setFeeDenoms] = useState<Set<string>>(new Set());
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const load = useCallback(async () => {
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const [tokensRes, appsRes, feesRes] = await Promise.all([
        session.queries.tokenfactory.DenomsByCreator({
          creator: addressToBytes(session.address),
        }),
        session.queries.apps.AppsByOwner({
          owner: addressToBytes(session.address),
        }),
        session.queries.fees.Params({}),
      ]);
      const list = tokensRes.denoms ?? [];
      const appMap = new Map(
        (appsRes.apps ?? []).map((app) => [app.appId, app] as const),
      );
      const supplyMap = new Map<string, string>();
      await Promise.all(
        list.map(async (token) => {
          try {
            const coin = await session.queries.bank.supplyOf(token.denom);
            supplyMap.set(token.denom, coin.amount);
          } catch {
            supplyMap.set(token.denom, "0");
          }
        }),
      );
      setTokens(list);
      setApps(appMap);
      setSupplies(supplyMap);
      setFeeDenoms(
        new Set((feesRes.params?.feeTokens ?? []).map((token) => token.denom)),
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
    const appIds = new Set(tokens.map((token) => token.appId).filter(Boolean));
    return {
      total: tokens.length,
      fee: tokens.filter((token) => feeDenoms.has(token.denom)).length,
      apps: appIds.size,
    };
  }, [tokens, feeDenoms]);

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Токены</h1>
          <p className="page__subtitle">
            Все токены, созданные вашим кошельком, и их привязка к приложениям.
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
        <div className="stat-card stat-card--blue">
          <div className="stat-card__label">
            <IconCoin size={14} />
            Всего токенов
          </div>
          <div className="stat-card__value">{stats.total}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">Принимают газ</div>
          <div className="stat-card__value">{stats.fee}</div>
        </div>
        <div className="stat-card">
          <div className="stat-card__label">Приложений</div>
          <div className="stat-card__value">{stats.apps}</div>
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
          <h2 className="section__title">Ваши токены</h2>
          <span className="muted">{tokens.length}</span>
        </div>

        {loading ? (
          <div className="list">
            {[0, 1, 2].map((index) => (
              <div className="skeleton" key={index}>
                <div className="skeleton__line" style={{ width: "40%" }} />
                <div className="skeleton__line" style={{ width: "22%" }} />
              </div>
            ))}
          </div>
        ) : tokens.length === 0 ? (
          <EmptyState
            icon={<IconSparkle size={26} />}
            title="Пока нет токенов"
            text="Токены выпускаются внутри приложения. Создайте приложение, затем токен на его экране."
            action={
              <Link to="/" className="btn btn--primary">
                <IconPlus size={16} />
                Перейти к приложениям
              </Link>
            }
          />
        ) : (
          <div className="list">
            {tokens.map((token) => {
              const app = token.appId ? apps.get(token.appId) : undefined;
              const supply = supplies.get(token.denom) ?? "0";
              return (
                <Link
                  to={`/tokens/${token.denom}`}
                  className="asset-row"
                  key={token.denom}
                >
                  <div
                    className="asset-row__icon"
                    style={{ background: appGradient(token.denom) }}
                  >
                    {(token.symbol || "TK").slice(0, 2).toUpperCase()}
                  </div>
                  <div className="asset-row__body">
                    <div className="asset-row__name">{token.name}</div>
                    <div className="asset-row__meta">
                      {token.symbol} · {denomLabel(token.denom)}
                      {app ? ` · ${app.name}` : ""}
                    </div>
                  </div>
                  <div className="asset-row__right">
                    {feeDenoms.has(token.denom) ? (
                      <span className="badge badge--active">газ</span>
                    ) : null}
                    <span className="muted">
                      <b style={{ color: "var(--text)" }}>
                        {formatTokenAmount(supply, token.decimals)}
                      </b>{" "}
                      {token.symbol}
                    </span>
                    <IconChevronRight
                      size={18}
                      className="row-card__chevron"
                    />
                  </div>
                </Link>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
