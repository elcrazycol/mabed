import { useState, type FormEvent } from "react";

import { useWallet } from "../lib/wallet";
import { IconEye, IconEyeOff, IconLock, IconWallet } from "../components/icons";
import { Button, Field } from "../components/ui";

const DEFAULT_RPC = "http://127.0.0.1:26657";
const DEV_MNEMONIC =
  "alcohol woman abuse must during monitor noble actual mixed trade anger aisle";

export function Connect() {
  const { connect, connecting, error } = useWallet();
  const [rpc, setRpc] = useState(DEFAULT_RPC);
  const [mnemonic, setMnemonic] = useState("");
  const [reveal, setReveal] = useState(false);
  const [localError, setLocalError] = useState<string | undefined>();

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setLocalError(undefined);
    if (!mnemonic.trim()) {
      setLocalError("Введите мнемонику девнет-ключа.");
      return;
    }
    try {
      await connect(rpc.trim(), mnemonic.trim());
    } catch {
      // The wallet context already stores a human-readable error.
    }
  };

  return (
    <div className="connect">
      <div className="connect__card">
        <div className="connect__brand">
          <img className="brand__mark brand__mark--img" src="/mbd-logo.png" alt="" />
          <div className="brand__text">
            <span className="brand__name">mabed</span>
            <span className="brand__tag">developer dashboard</span>
          </div>
        </div>

        <h1 className="connect__title">Вход в дашборд</h1>
        <p className="connect__subtitle">
          Подключите девнет-кошелёк, чтобы создавать приложения, токены и
          коллекции.
        </p>

        <form className="connect__form" onSubmit={submit}>
          <Field label="RPC-нода" hint="Локальный девнет по умолчанию">
            <input
              className="input"
              value={rpc}
              onChange={(event) => setRpc(event.target.value)}
              spellCheck={false}
              autoComplete="off"
            />
          </Field>

          <Field
            label="Мнемоника"
            hint="12 или 24 слова. Ключ не покидает браузер."
          >
            <div className="field__row">
              <input
                className="input"
                type={reveal ? "text" : "password"}
                value={mnemonic}
                onChange={(event) => setMnemonic(event.target.value)}
                placeholder="word1 word2 word3 …"
                spellCheck={false}
                autoComplete="off"
              />
              <button
                type="button"
                className="icon-btn"
                onClick={() => setReveal((value) => !value)}
                title={reveal ? "Скрыть" : "Показать"}
              >
                {reveal ? <IconEyeOff size={17} /> : <IconEye size={17} />}
              </button>
            </div>
          </Field>

          <button
            type="button"
            className="link-btn"
            style={{ alignSelf: "flex-start" }}
            onClick={() => {
              setRpc(DEFAULT_RPC);
              setMnemonic(DEV_MNEMONIC);
              setReveal(true);
            }}
          >
            Использовать тестовый ключ девнета
          </button>

          {localError || error ? (
            <div className="error-banner" style={{ marginBottom: 0 }}>
              <span>{localError ?? error}</span>
            </div>
          ) : null}

          <Button
            variant="primary"
            type="submit"
            loading={connecting}
            style={{ width: "100%", height: 46 }}
          >
            <IconWallet size={17} />
            Подключиться
          </Button>
        </form>

        <div className="notice" style={{ marginTop: 18 }}>
          <IconLock size={16} style={{ flexShrink: 0, marginTop: 1 }} />
          <span>
            Ключ хранится только в этой вкладке (sessionStorage) и никуда не
            отправляется. Используйте только девнет-ключ.
          </span>
        </div>

        <div className="connect__footer">
          Mabed devnet · Cosmos SDK · CometBFT
        </div>
      </div>
    </div>
  );
}
