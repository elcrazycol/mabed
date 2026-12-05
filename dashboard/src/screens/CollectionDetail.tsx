import {
  useCallback,
  useEffect,
  useState,
  type FormEvent,
} from "react";
import { Link, useParams } from "react-router-dom";
import { toBech32 } from "@cosmjs/encoding";
import {
  addressToBytes,
  burnNft,
  transferNft,
  type AppInfo,
  type NftCollectionInfo,
  type NftRecordInfo,
} from "@mabed/sdk";

import {
  IconAlert,
  IconChevronLeft,
  IconImage,
  IconPlus,
  IconRefresh,
} from "../components/icons";
import { MintNftModal } from "../components/MintNftModal";
import { Button, CopyButton, Field, Modal } from "../components/ui";
import { humanizeError } from "../lib/errors";
import {
  appGradient,
  appInitial,
  bytesEqual,
  formatDate,
  shortenAddress,
} from "../lib/format";
import { useToast } from "../lib/toast";
import { useWallet } from "../lib/wallet";

export function CollectionDetail() {
  const { session, refreshKey, refresh } = useWallet();
  const toast = useToast();
  const routeParams = useParams();
  const classId = decodeURIComponent(routeParams["*"] ?? "");

  const [collection, setCollection] = useState<NftCollectionInfo>();
  const [nfts, setNfts] = useState<NftRecordInfo[]>([]);
  const [app, setApp] = useState<AppInfo>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | undefined>();

  const [mintOpen, setMintOpen] = useState(false);
  const [transferTarget, setTransferTarget] = useState<NftRecordInfo>();
  const [burnTarget, setBurnTarget] = useState<NftRecordInfo>();

  const load = useCallback(async () => {
    if (!session || !classId) return;
    setLoading(true);
    setError(undefined);
    try {
      const collectionRes = await session.queries.nftfactory.ClassInfo({
        classId,
      });
      const info = collectionRes.class;
      if (!info) {
        throw new Error("Коллекция не найдена.");
      }
      const [nftsRes, appInfo] = await Promise.all([
        session.queries.nftfactory.NFTsByClass({ classId }),
        info.appId
          ? session.queries.apps
              .App({ appId: info.appId })
              .then((res) => res.app)
              .catch(() => undefined)
          : Promise.resolve(undefined),
      ]);
      setCollection(info);
      setNfts(nftsRes.nfts ?? []);
      setApp(appInfo);
    } catch (cause) {
      setError(humanizeError(cause));
    } finally {
      setLoading(false);
    }
  }, [session, classId]);

  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  if (!session) return null;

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

  if (!collection) {
    return (
      <div className="page">
        <Link to="/collections" className="back-link">
          <IconChevronLeft size={16} />
          Все коллекции
        </Link>
        <div className="error-banner" style={{ marginTop: 18 }}>
          <span>{error ?? "Коллекция не найдена."}</span>
          <Button size="sm" variant="ghost" onClick={refresh}>
            Повторить
          </Button>
        </div>
      </div>
    );
  }

  const sessionBytes = addressToBytes(session.address);
  const isAdmin = bytesEqual(collection.admin, sessionBytes);
  const canMint = isAdmin && collection.mintable;

  return (
    <div className="page">
      <div className="dash">
        <div className="dash__main">
          <Link to="/collections" className="back-link">
            <IconChevronLeft size={16} />
            Все коллекции
          </Link>

          <header className="detail__head">
            <div
              className="row-card__avatar detail__avatar"
              style={
                app
                  ? { background: appGradient(app.appId) }
                  : { background: "var(--accent-soft)", color: "var(--accent-2)" }
              }
            >
              {app ? appInitial(app.name) : <IconImage size={24} />}
            </div>
            <div style={{ minWidth: 0 }}>
              <div className="row" style={{ flexWrap: "wrap" }}>
                <h1 className="detail__title">{collection.name}</h1>
                <span className="badge badge--muted">{collection.symbol}</span>
                <span
                  className={`badge ${
                    collection.mintable ? "badge--active" : "badge--muted"
                  }`}
                >
                  {collection.mintable ? "минт открыт" : "минт закрыт"}
                </span>
              </div>
              <div className="detail__id">
                <span>{collection.classId}</span>
                <CopyButton value={collection.classId} />
              </div>
              {collection.description ? (
                <p className="detail__description">{collection.description}</p>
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

          {!isAdmin ? (
            <div className="notice notice--info" style={{ marginBottom: 16 }}>
              <IconAlert size={16} style={{ flexShrink: 0, marginTop: 1 }} />
              <span>
                Вы не админ коллекции. Минт доступен админу{" "}
                <span className="mono">
                  {shortenAddress(toBech32("mbd", collection.admin))}
                </span>
                .
              </span>
            </div>
          ) : null}

          <div className="stat-grid">
            <div className="stat-card stat-card--purple">
              <div className="stat-card__label">
                <IconImage size={14} />
                NFT в коллекции
              </div>
              <div className="stat-card__value">{nfts.length}</div>
            </div>
            <div className="stat-card">
              <div className="stat-card__label">Приложение</div>
              <div className="stat-card__date" style={{ fontSize: 15 }}>
                {app ? app.name : "—"}
              </div>
            </div>
            <div className="stat-card">
              <div className="stat-card__label">Создано</div>
              <div className="stat-card__date" style={{ fontSize: 15 }}>
                {formatDate(collection.createdAt)}
              </div>
            </div>
          </div>

          <div className="quick">
            <button
              className="quick__item"
              onClick={() => setMintOpen(true)}
              disabled={!canMint}
              type="button"
            >
              <span className="quick__icon">
                <IconPlus size={21} />
              </span>
              <span className="quick__label">Минт NFT</span>
            </button>
            <button
              className="quick__item"
              onClick={refresh}
              type="button"
            >
              <span className="quick__icon">
                <IconRefresh size={21} />
              </span>
              <span className="quick__label">Обновить</span>
            </button>
          </div>

          <section className="section">
            <div className="section__head">
              <h2 className="section__title">NFT</h2>
              <span className="muted">{nfts.length}</span>
            </div>

            {nfts.length === 0 ? (
              <div className="muted-card">
                В коллекции пока нет NFT. Выпустите первый — он появится здесь.
              </div>
            ) : (
              <div className="list">
                {nfts.map((nft) => {
                  const owner = toBech32("mbd", nft.owner);
                  const isOwner = bytesEqual(nft.owner, sessionBytes);
                  return (
                    <div className="asset-row" key={nft.nftId}>
                      <div className="asset-row__icon">
                        <IconImage size={16} />
                      </div>
                      <div className="asset-row__body">
                        <div className="asset-row__name">
                          #{nft.nftId}
                        </div>
                        <div className="asset-row__meta">
                          {shortenAddress(owner)}
                          {nft.uri ? ` · ${nft.uri}` : ""}
                        </div>
                      </div>
                      <div className="asset-row__right">
                        {isOwner ? (
                          <Button
                            size="sm"
                            variant="subtle"
                            onClick={() => setTransferTarget(nft)}
                          >
                            Передать
                          </Button>
                        ) : null}
                        {isOwner || isAdmin ? (
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setBurnTarget(nft)}
                          >
                            Сжечь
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
          <div className="side-card">
            <div className="side-card__title">Информация</div>
            <div className="side-card__row">
              <span>Админ</span>
              <b className="mono">
                {shortenAddress(toBech32("mbd", collection.admin))}
              </b>
            </div>
            <div className="side-card__row">
              <span>Приложение</span>
              {app ? (
                <Link to={`/apps/${app.appId}`} className="section__link">
                  {app.name}
                </Link>
              ) : (
                <b>—</b>
              )}
            </div>
            <div className="side-card__row">
              <span>Class ID</span>
              <CopyButton value={collection.classId} />
            </div>
            <div className="side-card__row">
              <span>URI</span>
              <b className="mono" style={{ fontSize: 11 }}>
                {collection.uri || "—"}
              </b>
            </div>
          </div>

          {!canMint ? (
            <div className="side-card">
              <div className="side-card__title">Минт</div>
              <p className="side-card__text">
                {collection.mintable
                  ? "Выпуск доступен только админу коллекции."
                  : "Коллекция закрыта для новых NFT."}
              </p>
            </div>
          ) : null}
        </aside>
      </div>

      <MintNftModal
        open={mintOpen}
        onClose={() => setMintOpen(false)}
        collections={[collection]}
        presetClassId={classId}
        onMinted={(nftId) => {
          setMintOpen(false);
          toast.show(`NFT ${nftId} выпущен`, "success");
          refresh();
        }}
      />

      <TransferNftModal
        open={transferTarget !== undefined}
        onClose={() => setTransferTarget(undefined)}
        classId={classId}
        nftId={transferTarget?.nftId ?? ""}
        onTransferred={(nftId) => {
          setTransferTarget(undefined);
          toast.show(`NFT ${nftId} передан`, "success");
          refresh();
        }}
      />

      <BurnNftModal
        open={burnTarget !== undefined}
        onClose={() => setBurnTarget(undefined)}
        classId={classId}
        nftId={burnTarget?.nftId ?? ""}
        onBurned={(nftId) => {
          setBurnTarget(undefined);
          toast.show(`NFT ${nftId} сожжён`, "success");
          refresh();
        }}
      />
    </div>
  );
}

function TransferNftModal({
  open,
  onClose,
  classId,
  nftId,
  onTransferred,
}: {
  open: boolean;
  onClose: () => void;
  classId: string;
  nftId: string;
  onTransferred: (nftId: string) => void;
}) {
  const { session } = useWallet();
  const [recipient, setRecipient] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setRecipient("");
    setSubmitting(false);
    setError(undefined);
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    if (!recipient.trim()) {
      setError("Укажите получателя.");
      return;
    }
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await transferNft(session.ctx, {
        classId,
        nftId,
        recipient: recipient.trim(),
      });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onTransferred(nftId);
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
      title={`Передать NFT #${nftId}`}
      subtitle="Перевод доступен только текущему владельцу."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="primary"
            type="submit"
            form="transfer-nft-form"
            loading={submitting}
          >
            Передать
          </Button>
        </>
      }
    >
      <form
        id="transfer-nft-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <Field label="Получатель">
          <input
            className="input mono"
            value={recipient}
            onChange={(event) => setRecipient(event.target.value)}
            placeholder="mbd1…"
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

function BurnNftModal({
  open,
  onClose,
  classId,
  nftId,
  onBurned,
}: {
  open: boolean;
  onClose: () => void;
  classId: string;
  nftId: string;
  onBurned: (nftId: string) => void;
}) {
  const { session } = useWallet();
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | undefined>();

  useEffect(() => {
    if (!open) return;
    setSubmitting(false);
    setError(undefined);
  }, [open]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!session) return;
    setSubmitting(true);
    setError(undefined);
    try {
      const response = await burnNft(session.ctx, { classId, nftId });
      if (response.code !== 0) {
        throw { code: response.code, rawLog: response.rawLog };
      }
      onBurned(nftId);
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
      title={`Сжечь NFT #${nftId}`}
      subtitle="Действие необратимо."
      footer={
        <>
          <Button variant="ghost" onClick={onClose} disabled={submitting}>
            Отмена
          </Button>
          <Button
            variant="danger"
            type="submit"
            form="burn-nft-form"
            loading={submitting}
          >
            Сжечь
          </Button>
        </>
      }
    >
      <form
        id="burn-nft-form"
        className="modal__body"
        onSubmit={submit}
        style={{ display: "flex", flexDirection: "column", gap: 15 }}
      >
        <div className="notice">
          <span>
            NFT #{nftId} будет удалён из коллекции. Восстановить его нельзя.
          </span>
        </div>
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
