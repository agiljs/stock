import { useCallback, useEffect, useState } from "react";
import { getProducts } from "../../api/products.api";
import type { Product } from "../../types/api.types";
import { formatCurrency } from "../../utils/formatCurrency";
import "./DashboardPage.css";

function DashboardPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const fetchDashboardData = useCallback(async () => {
    try {
      setLoading(true);
      setError("");

      const response = await getProducts({
        page: 1,
        limit: 100,
      });

      setProducts(response.data);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Gagal mengambil data dashboard.",
      );
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void fetchDashboardData();
  }, [fetchDashboardData]);

  const totalProducts = products.length;

  const activeProducts = products.filter((product) => product.is_active).length;

  const lowStockProducts = products.filter(
    (product) => product.stock <= 10,
  ).length;

  const inventoryValue = products.reduce(
    (total, product) => total + product.price * product.stock,
    0,
  );

  if (loading) {
    return <div className="dashboard-message">Memuat dashboard...</div>;
  }

  if (error) {
    return (
      <div className="dashboard-error">
        <p>{error}</p>
        <button type="button" onClick={fetchDashboardData}>
          Coba Lagi
        </button>
      </div>
    );
  }

  return (
    <div className="dashboard">
      <div className="dashboard-heading">
        <div>
          <h2>Overview</h2>
          <p>Ringkasan kondisi inventaris StockFlow.</p>
        </div>

        <button
          type="button"
          className="dashboard-refresh"
          onClick={fetchDashboardData}
        >
          ↻ Refresh Data
        </button>
      </div>

      <div className="dashboard-cards">
        <article className="dashboard-card">
          <div className="dashboard-card-top">
            <span>Total Products</span>
            <span className="dashboard-card-icon blue">▤</span>
          </div>
          <strong>{totalProducts}</strong>
          <p>Produk terdaftar</p>
        </article>

        <article className="dashboard-card">
          <div className="dashboard-card-top">
            <span>Active Products</span>
            <span className="dashboard-card-icon green">✓</span>
          </div>
          <strong>{activeProducts}</strong>
          <p>Produk berstatus aktif</p>
        </article>

        <article className="dashboard-card">
          <div className="dashboard-card-top">
            <span>Low Stock</span>
            <span className="dashboard-card-icon orange">!</span>
          </div>
          <strong>{lowStockProducts}</strong>
          <p>Produk dengan stok ≤ 10</p>
        </article>

        <article className="dashboard-card">
          <div className="dashboard-card-top">
            <span>Inventory Value</span>
            <span className="dashboard-card-icon purple">Rp</span>
          </div>
          <strong className="inventory-value">
            {formatCurrency(inventoryValue)}
          </strong>
          <p>Estimasi nilai seluruh stok</p>
        </article>
      </div>

      <section className="dashboard-section">
        <div className="dashboard-section-heading">
          <div>
            <h3>Low Stock Products</h3>
            <p>Produk yang perlu diperhatikan karena stoknya 10 atau kurang.</p>
          </div>
        </div>

        {lowStockProducts === 0 ? (
          <div className="dashboard-empty">
            Tidak ada produk dengan stok menipis.
          </div>
        ) : (
          <div className="dashboard-table-wrapper">
            <table className="dashboard-table">
              <thead>
                <tr>
                  <th>SKU</th>
                  <th>Product Name</th>
                  <th>Stock</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {products
                  .filter((product) => product.stock <= 10)
                  .sort((a, b) => a.stock - b.stock)
                  .map((product) => (
                    <tr key={product.id}>
                      <td>{product.sku}</td>
                      <td>{product.name}</td>
                      <td>
                        <strong>{product.stock}</strong>
                      </td>
                      <td>
                        <span
                          className={`stock-status ${
                            product.stock === 0 ? "out" : "low"
                          }`}
                        >
                          {product.stock === 0 ? "Out of Stock" : "Low Stock"}
                        </span>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}

export default DashboardPage;
