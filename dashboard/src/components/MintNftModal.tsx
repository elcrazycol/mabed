import { useEffect, useState, type FormEvent } from "react";
import { mintNft, type NftCollectionInfo } from "@mabed/sdk";

import { IconAlert } from "./icons";
import { Button, Field, Modal } from "./ui";
import { humanizeError } from "../lib/errors";
import { useWallet } from "../lib/wallet";

export function MintNftModal({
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
      subtitle="NFT выпускается в выбранную коллекцию."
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
