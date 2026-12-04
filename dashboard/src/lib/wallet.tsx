import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import {
  connectMabed,
  connectMabedQueries,
  type MabedContext,
  type MabedQueries,
} from "@mabed/sdk";

import { humanizeError } from "./errors";

const STORAGE_KEY = "mabed.dashboard.session.v1";

export interface Session {
  ctx: MabedContext;
  queries: MabedQueries;
  address: string;
  rpc: string;
  mnemonic: string;
}

interface WalletValue {
  session: Session | null;
  bootstrapping: boolean;
  connecting: boolean;
  error?: string;
  connect(rpc: string, mnemonic: string): Promise<void>;
  disconnect(): void;
  refreshKey: number;
  refresh(): void;
}

const WalletContext = createContext<WalletValue | undefined>(undefined);

export function WalletProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const [bootstrapping, setBootstrapping] = useState(true);
  const [connecting, setConnecting] = useState(false);
  const [error, setError] = useState<string | undefined>();
  const [refreshKey, setRefreshKey] = useState(0);
  const bootedRef = useRef(false);

  const connect = useCallback(async (rpc: string, mnemonic: string) => {
    setConnecting(true);
    setError(undefined);
    try {
      const ctx = await connectMabed({ rpc, mnemonic });
      const queries = await connectMabedQueries(rpc);
      setSession({ ctx, queries, address: ctx.address, rpc, mnemonic });
      sessionStorage.setItem(STORAGE_KEY, JSON.stringify({ rpc, mnemonic }));
    } catch (cause) {
      setSession(null);
      sessionStorage.removeItem(STORAGE_KEY);
      setError(humanizeError(cause));
      throw cause;
    } finally {
      setConnecting(false);
      setBootstrapping(false);
    }
  }, []);

  useEffect(() => {
    if (bootedRef.current) return;
    bootedRef.current = true;

    const raw = sessionStorage.getItem(STORAGE_KEY);
    if (!raw) {
      setBootstrapping(false);
      return;
    }
    try {
      const saved = JSON.parse(raw) as { rpc?: string; mnemonic?: string };
      if (saved.rpc && saved.mnemonic) {
        void connect(saved.rpc, saved.mnemonic).catch(() => undefined);
      } else {
        setBootstrapping(false);
      }
    } catch {
      sessionStorage.removeItem(STORAGE_KEY);
      setBootstrapping(false);
    }
  }, [connect]);

  const disconnect = useCallback(() => {
    session?.ctx.client.disconnect();
    session?.queries.disconnect();
    setSession(null);
    setError(undefined);
    sessionStorage.removeItem(STORAGE_KEY);
  }, [session]);

  const refresh = useCallback(() => setRefreshKey((key) => key + 1), []);

  const value = useMemo<WalletValue>(
    () => ({
      session,
      bootstrapping,
      connecting,
      error,
      connect,
      disconnect,
      refreshKey,
      refresh,
    }),
    [session, bootstrapping, connecting, error, connect, disconnect, refreshKey, refresh],
  );

  return <WalletContext.Provider value={value}>{children}</WalletContext.Provider>;
}

export function useWallet(): WalletValue {
  const value = useContext(WalletContext);
  if (!value) {
    throw new Error("useWallet must be used inside WalletProvider");
  }
  return value;
}
