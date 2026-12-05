import { useCallback, useEffect, useState } from "react";
import { toBech32 } from "@cosmjs/encoding";
import {
  reviewFeeToken,
  setAppStatus,
  type AppInfo,
  type AppParams,
  type FeeProposalInfo,
  type FeesParams,
} from "@mabed/sdk";

import {
  IconAlert,
  IconCoin,
  IconImage,
  IconRefresh,
  IconShield,
} from "../components/icons";
import { Button, StatusBadge } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  denomLabel,
  formatDate,
  shortenAddress,
} from "../lib/format";
import { useToast } from "../lib/toast";
import { useWallet } from "../lib/wallet";

export function Operator() {
  const { session, refreshKey, refresh } = useWallet();
  const toast = useToast();

  const [feesParams, setFeesParams] = useState<FeesParams>();
  const [appsParams, setAppsParams] = useState<AppParams>();
  const [proposals, setProposals] = useState<FeeProposalInfo[]>([]);
  const [apps, setApps] = useState<AppInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();
  const [busyDenom, setBusyDenom] = useState<string | undefined>();
  const [busyApp, setBusyApp] = useState<string | undefined>();

  const load = useCallback(async () => {
    if (!session) return;
    setLoading(true);
    setError(undefined);
    try {
      const [feesRes, appsRes, proposalsRes, allAppsRes] = await Promise.all([
        session.queries.fees.Params({}),
        session.queries.apps.Params({}),
        session.queries.fees.FeeProposals({ status: 0 }),
        session.queries.apps.Apps({ status: 0 }),
      ]);
      setFeesParams(feesRes.params);
      setAppsParams(appsRes.params);
      setProposals(proposalsRes.proposals ?? []);
      setApps(allAppsRes.apps ?? []);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  if (!session) return null;

  const isFeeOperator = feesParams?.operator === session.address;
  const isAppOperator = appsParams?.operator === session.address;
  const isOperator = isFeeOperator || isAppOperator;

  const pending = proposals.filter((proposal) => proposal.status === 1);
  const history = proposals
    .filter((proposal) => proposal.status !== 1)
    .sort((a, b) => (b.reviewedAt ?? 0) - (a.reviewedAt ?? 0));

  const review = async (denom: string, approve: boolean) => {
    setBusyDenom(denom);
    try {
      const response = await reviewFeeToken(session.ctx, { denom, approve });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      toast.show(
        approve ? "Токен добавлен в оплату комиссий" : "Заявка отклонена",
        "success",
      );
      refresh();
    } catch (cause) {
      toast.show(humanizeError(cause), "error");
    } finally {
      setBusyDenom(undefined);
    }
  };

  const toggleApp = async (app: AppInfo) => {
    setBusyApp(app.appId);
    const next = app.status === 2 ? 1 : 2;
    try {
      const response = await setAppStatus(session.ctx, {
        appId: app.appId,
        status: next === 2 ? "frozen" : "active",
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      toast.show(
        next === 2 ? "Приложение заморожено" : "Приложение разморожено",
        "success",
      );
      refresh();
    } catch (cause) {
      toast.show(humanizeError(cause), "error");
    } finally {
      setBusyApp(undefined);
    }
  };

  return (
    <div className="page">
      <header className="page__header">
        <div>
          <h1 className="page__title">Оператор</h1>
          <p className="page__subtitle">
            Заявки на оплату комиссий токенами и заморозка приложений.
          </p>
        </div>
        <div className="page__actions">
          <Button variant="ghost" onClick={refresh}>
            <IconRefresh size={16} />
            Обновить
          </Button>
        </div>
      </header>

      {error ? (
        <div className="error-banner">
          <span>{error}</span>
          <Button size="sm" variant="ghost" onClick={() => void load()}>
            Повторить
          </Button>
        </div>
      ) : null}

      {!loading && !isOperator ? (
        <div className="notice notice--info" style={{ marginBottom: 18 }}>
          <IconAlert size={16} style={{ flexShrink: 0, marginTop: 1 }} />
          <span>
            Подключённый кошелёк не является оператором. Списки доступны для
            чтения, действия отключены. Оператор комиссий:{" "}
            <span className="mono">
              {feesParams?.operator
                ? shortenAddress(feesParams.operator)
                : "не назначен"}
            </span>
            .
          </span>
        </div>
      ) : null}

      <div className="dash">
        <div className="dash__main">
          <section className="section" style={{ marginTop: 0 }}>
            <div className="section__head">
              <h2 className="section__title">Заявки на комиссии</h2>
              <span className="muted">{pending.length} в ожидании</span>
            </div>

            {loading ? (
              <div className="skeleton" style={{ height: 90 }} />
            ) : pending.length === 0 ? (
              <div className="muted-card">
                Нет заявок на приём токенов в оплату комиссий.
              </div>
            ) : (
              <div className="list">
                {pending.map((proposal) => (
                  <div className="asset-row" key={proposal.denom}>
                    <div className="asset-row__icon">
                      <IconCoin size={17} />
                    </div>
                    <div className="asset-row__body">
                      <div className="asset-row__name">
                        {denomLabel(proposal.denom)}
                      </div>
                      <div className="asset-row__meta">
                        {proposal.priceUmbd} umbd / 1 единица · от{" "}
                        {shortenAddress(toBech32("mbd", proposal.proposer))}
                      </div>
                    </div>
                    <div className="asset-row__right">
                      <Button
                        size="sm"
                        variant="primary"
                        loading={busyDenom === proposal.denom}
                        disabled={!isFeeOperator || busyDenom !== undefined}
                        onClick={() => void review(proposal.denom, true)}
                      >
                        Одобрить
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={!isFeeOperator || busyDenom !== undefined}
                        onClick={() => void review(proposal.denom, false)}
                      >
                        Отклонить
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            )}

            <div className="section__head" style={{ marginTop: 22 }}>
              <h2 className="section__title">История</h2>
              <span className="muted">{history.length}</span>
            </div>
            {loading ? null : history.length === 0 ? (
              <div className="muted-card">Пока нет рассмотренных заявок.</div>
            ) : (
              <div className="list">
                {history.map((proposal) => (
                  <div className="asset-row" key={proposal.denom}>
                    <div className="asset-row__icon">
                      {proposal.status === 2 ? (
                        <IconCoin size={17} />
                      ) : (
                        <IconAlert size={17} />
                      )}
                    </div>
                    <div className="asset-row__body">
                      <div className="asset-row__name">
                        {denomLabel(proposal.denom)}
                      </div>
                      <div className="asset-row__meta">
                        {proposal.priceUmbd} umbd ·{" "}
                        {formatDate(proposal.reviewedAt)}
                      </div>
                    </div>
                    <span
                      className={`badge ${
                        proposal.status === 2
                          ? "badge--active"
                          : "badge--danger"
                      }`}
                    >
                      {proposal.status === 2 ? "Одобрена" : "Отклонена"}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </section>
        </div>

        <aside className="dash__side">
          <div className="side-card">
            <div className="side-card__title">
              <IconShield size={15} />
              Оператор
            </div>
            <div className="side-card__row">
              <span>Комиссии</span>
              <b className="mono">
                {feesParams?.operator
                  ? shortenAddress(feesParams.operator)
                  : "—"}
              </b>
            </div>
            <div className="side-card__row">
              <span>Приложения</span>
              <b className="mono">
                {appsParams?.operator
                  ? shortenAddress(appsParams.operator)
                  : "—"}
              </b>
            </div>
            <div className="side-card__row">
              <span>Кошелёк</span>
              <b className="mono">{shortenAddress(session.address)}</b>
            </div>
          </div>

          <div className="side-card">
            <div className="side-card__title">
              <IconImage size={15} />
              Приложения
            </div>
            {loading ? (
              <div className="skeleton__line" style={{ width: "80%" }} />
            ) : apps.length === 0 ? (
              <p className="side-card__text">Приложений пока нет.</p>
            ) : (
              <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
                {apps.map((app) => (
                  <div key={app.appId}>
                    <div className="row" style={{ gap: 9 }}>
                      <div
                        className="row-card__avatar"
                        style={{
                          width: 30,
                          height: 30,
                          fontSize: 12,
                          background: appGradient(app.appId),
                        }}
                      >
                        {appInitial(app.name)}
                      </div>
                      <div
                        className="row-card__body"
                        style={{ flex: 1, minWidth: 0 }}
                      >
                        <div
                          className="row-card__name"
                          style={{ fontSize: 12.5 }}
                        >
                          {app.name}
                        </div>
                        <div
                          className="row-card__sub"
                          style={{ fontSize: 10.5 }}
                        >
                          {app.slug}
                        </div>
                      </div>
                      <StatusBadge status={app.status} />
                    </div>
                    <Button
                      size="sm"
                      variant={app.status === 2 ? "subtle" : "ghost"}
                      style={{ width: "100%", marginTop: 6 }}
                      loading={busyApp === app.appId}
                      disabled={!isAppOperator || busyApp !== undefined}
                      onClick={() => void toggleApp(app)}
                    >
                      {app.status === 2 ? "Разморозить" : "Заморозить"}
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </aside>
      </div>
    </div>
  );
}
