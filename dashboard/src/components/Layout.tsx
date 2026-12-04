import { NavLink, Outlet } from "react-router-dom";

import { shortenAddress } from "../lib/format";
import { useWallet } from "../lib/wallet";
import { IconCoin, IconGrid, IconImage, IconPower } from "./icons";
import { CopyButton } from "./ui";

export function Layout() {
  const { session, disconnect } = useWallet();
  if (!session) return null;

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand__mark">m</div>
          <div className="brand__text">
            <span className="brand__name">mabed</span>
            <span className="brand__tag">developer</span>
          </div>
        </div>

        <nav className="nav">
          <div className="nav__label">Проект</div>
          <NavLink
            to="/"
            end
            className={({ isActive }) =>
              `nav__item ${isActive ? "nav__item--active" : ""}`
            }
          >
            <IconGrid size={18} />
            <span>Приложения</span>
          </NavLink>
          <span className="nav__item nav__item--disabled">
            <IconCoin size={18} />
            <span>Токены</span>
            <span className="nav__soon">скоро</span>
          </span>
          <span className="nav__item nav__item--disabled">
            <IconImage size={18} />
            <span>Коллекции</span>
            <span className="nav__soon">скоро</span>
          </span>
        </nav>

        <div className="sidebar__footer">
          <div className="network" title={session.rpc}>
            <span className="dot" />
            <span>devnet</span>
            <span className="spacer" />
            <span className="mono" style={{ fontSize: 11 }}>
              mabed
            </span>
          </div>
          <div className="account">
            <div className="account__body">
              <span className="account__label">Кошелёк</span>
              <span className="account__value">
                {shortenAddress(session.address)}
              </span>
            </div>
            <CopyButton value={session.address} />
            <button
              className="icon-btn"
              title="Отключиться"
              onClick={disconnect}
            >
              <IconPower size={16} />
            </button>
          </div>
        </div>
      </aside>

      <main className="main">
        <Outlet />
      </main>
    </div>
  );
}
