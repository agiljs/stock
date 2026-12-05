import type { ReactNode } from "react";
import "./MainLayout.css";

export type PageName =
  | "dashboard"
  | "products"
  | "create-order"
  | "order-detail";

interface MainLayoutProps {
  activePage: PageName;
  onNavigate: (page: PageName) => void;
  children: ReactNode;
}

const navigationItems: { label: string; page: PageName; icon: string }[] = [
  { label: "Dashboard", page: "dashboard", icon: "▦" },
  { label: "Products", page: "products", icon: "▤" },
  { label: "Create Order", page: "create-order", icon: "+" },
  { label: "Order Detail", page: "order-detail", icon: "≡" },
];

function MainLayout({ activePage, onNavigate, children }: MainLayoutProps) {
  const activeItem = navigationItems.find((item) => item.page === activePage);

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="sidebar-brand">
          <div className="brand-icon">S</div>
          <div>
            <h2>StockFlow</h2>
            <span>Inventory Management</span>
          </div>
        </div>

        <div className="sidebar-section-label">MENU UTAMA</div>

        <nav className="sidebar-nav">
          {navigationItems.map((item) => (
            <button
              key={item.page}
              type="button"
              className={`nav-item ${activePage === item.page ? "active" : ""}`}
              onClick={() => onNavigate(item.page)}
            >
              <span className="nav-icon">{item.icon}</span>
              <span>{item.label}</span>
            </button>
          ))}
        </nav>

        <div className="sidebar-footer">
          <div className="sidebar-footer-icon">S</div>
          <div>
            <strong>StockFlow</strong>
            <span>Inventory System</span>
          </div>
        </div>
      </aside>

      <main className="main-content">
        <header className="topbar">
          <div>
            <span className="topbar-label">STOCKFLOW / MANAGEMENT</span>
            <h1>{activeItem?.label ?? "Dashboard"}</h1>
          </div>

          <div className="topbar-user">
            <div className="user-avatar">A</div>
            <div>
              <strong>Administrator</strong>
              <span>Admin</span>
            </div>
          </div>
        </header>

        <section className="page-content">{children}</section>
      </main>
    </div>
  );
}

export default MainLayout;
