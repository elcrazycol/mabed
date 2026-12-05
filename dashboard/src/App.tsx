import { Route, Routes } from "react-router-dom";

import { Layout } from "./components/Layout";
import { useWallet } from "./lib/wallet";
import { AppDetail } from "./screens/AppDetail";
import { CollectionDetail } from "./screens/CollectionDetail";
import { Collections } from "./screens/Collections";
import { Apps } from "./screens/Apps";
import { Connect } from "./screens/Connect";
import { Operator } from "./screens/Operator";
import { Indexer } from "./screens/Indexer";
import { Payments } from "./screens/Payments";
import { Tokens } from "./screens/Tokens";
import { TokenDetail } from "./screens/TokenDetail";

export default function App() {
  const { session, bootstrapping } = useWallet();

  if (bootstrapping) {
    return <Splash />;
  }
  if (!session) {
    return <Connect />;
  }

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Apps />} />
        <Route path="apps/*" element={<AppDetail />} />
        <Route path="tokens" element={<Tokens />} />
        <Route path="tokens/*" element={<TokenDetail />} />
        <Route path="collections" element={<Collections />} />
        <Route path="collections/*" element={<CollectionDetail />} />
        <Route path="payments" element={<Payments />} />
        <Route path="indexer" element={<Indexer />} />
        <Route path="operator" element={<Operator />} />
        <Route path="*" element={<Apps />} />
      </Route>
    </Routes>
  );
}

function Splash() {
  return (
    <div className="connect">
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          gap: 16,
        }}
      >
        <img
          className="brand__mark brand__mark--img"
          src="/mbd-logo.png"
          alt=""
          style={{ width: 52, height: 52, borderRadius: 16 }}
        />
        <div className="spinner" style={{ width: 22, height: 22 }} />
        <div className="hint">Подключение к девнету…</div>
      </div>
    </div>
  );
}
