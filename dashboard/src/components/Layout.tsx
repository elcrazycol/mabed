import { useState } from "react";
import { NavLink, Outlet } from "react-router-dom";

import { useWallet } from "../lib/wallet";
import { IconPower } from "./icons";
import { CopyButton } from "./ui";

export function Layout() {
  const { session, disconnect } = useWallet();
  const [menuOpen, setMenuOpen] = useState(false);

  if (!session) return null;

  return (
    <>
      <header className="topbar">
        <div className="topbar__inner">
          <div className="brand">
            <img className="brand__logo" src="/mbd-logo.png" alt="" />
            <div className="brand__text">
              <span className="brand__name">mabed</span>
              <span className="brand__tag">developer</span>
            </div>
          </div>

          <nav className="tabs" aria-label="Разделы">
            <NavLink
              to="/"
              end
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Приложения
            </NavLink>
            <NavLink
              to="/tokens"
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Токены
            </NavLink>
            <NavLink
              to="/collections"
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Коллекции
            </NavLink>
            <NavLink
              to="/payments"
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Платежи
            </NavLink>
            <NavLink
              to="/indexer"
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Индексер
            </NavLink>
            <NavLink
              to="/operator"
              className={({ isActive }) =>
                `tab ${isActive ? "tab--active" : ""}`
              }
            >
              Оператор
            </NavLink>
          </nav>

          <div className="topbar__right">
            <span className="network-pill">
              <span className="dot" />
              devnet
            </span>

            {menuOpen ? (
              <div
                style={{ position: "fixed", inset: 0, zIndex: 35 }}
                onClick={() => setMenuOpen(false)}
              />
            ) : null}

            <div style={{ position: "relative", zIndex: 40 }}>
              <button
                className="avatar-btn"
                onClick={() => setMenuOpen((value) => !value)}
                aria-label="Кошелёк"
              >
                M
              </button>
              {menuOpen ? (
                <div className="menu">
                  <div className="menu__label">Кошелёк</div>
                  <div className="row" style={{ margin: "4px 0 10px" }}>
                    <div className="menu__address" style={{ margin: 0, flex: 1 }}>
                      {session.address}
                    </div>
                    <CopyButton value={session.address} />
                  </div>
                  <button className="menu__item" onClick={disconnect}>
                    <IconPower size={15} />
                    Отключиться
                  </button>
                </div>
              ) : null}
            </div>
          </div>
        </div>
      </header>

      <main>
        <Outlet />
      </main>
    </>
  );
}
