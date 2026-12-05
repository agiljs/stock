import { useState } from "react";
import MainLayout, { type PageName } from "./components/layout/MainLayout";

import DashboardPage from "./features/dashboard/DashboardPage";
import ProductsPage from "./features/products/ProductsPage";
import CreateOrderPage from "./features/orders/CreateOrderPage";
import OrderDetailPage from "./features/orders/OrderDetailPage";

function App() {
  const [activePage, setActivePage] = useState<PageName>("dashboard");

  function renderPage() {
    switch (activePage) {
      case "dashboard":
        return <DashboardPage />;

      case "products":
        return <ProductsPage />;

      case "create-order":
        return <CreateOrderPage />;

      case "order-detail":
        return <OrderDetailPage />;

      default:
        return <DashboardPage />;
    }
  }

  return (
    <MainLayout activePage={activePage} onNavigate={setActivePage}>
      {renderPage()}
    </MainLayout>
  );
}

export default App;
