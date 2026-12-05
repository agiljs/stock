import { useState, type FormEvent } from "react";

import { getOrder, cancelOrder } from "../../api/orders.api";
import { ApiError } from "../../api/client";

import type { Order } from "../../types/api.types";

import { formatCurrency, formatDate } from "../../utils/formatCurrency";

import "./OrderDetailPage.css";

function OrderDetailPage() {
  const [orderId, setOrderId] = useState("");
  const [order, setOrder] = useState<Order | null>(null);

  const [loading, setLoading] = useState(false);
  const [cancelling, setCancelling] = useState(false);

  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  async function handleSearch(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    const id = Number(orderId);

    if (!Number.isInteger(id) || id <= 0) {
      setError("Masukkan ID pesanan yang valid.");
      return;
    }

    setLoading(true);
    setError("");
    setSuccess("");
    setOrder(null);

    try {
      const response = await getOrder(id);
      setOrder(response);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Gagal mengambil detail pesanan.",
      );
    } finally {
      setLoading(false);
    }
  }

  async function handleCancel() {
    if (!order) return;

    if (order.status === "CANCELLED") {
      setError("Pesanan ini sudah dibatalkan.");
      return;
    }

    const confirmed = window.confirm(
      `Batalkan pesanan #${order.id}? Stok produk akan dikembalikan.`,
    );

    if (!confirmed) return;

    setCancelling(true);
    setError("");
    setSuccess("");

    try {
      const updatedOrder = await cancelOrder(order.id);

      setOrder(updatedOrder);
      setSuccess("Pesanan berhasil dibatalkan. Stok telah dikembalikan.");
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError(
          "Pesanan tidak dapat dibatalkan. Pesanan mungkin sudah dibatalkan sebelumnya.",
        );
      } else {
        setError(
          err instanceof Error ? err.message : "Gagal membatalkan pesanan.",
        );
      }
    }
  }

  return (
    <main className="order-detail-page">
      <div className="order-detail-heading">
        <h1>Order Details</h1>
        <p>Cari dan lihat informasi lengkap pesanan.</p>
      </div>

      <section className="order-search-panel">
        <form onSubmit={handleSearch}>
          <label htmlFor="order-id">Order ID</label>

          <div className="order-search-controls">
            <input
              id="order-id"
              type="number"
              min="1"
              step="1"
              placeholder="Contoh: 1"
              value={orderId}
              onChange={(e) => setOrderId(e.target.value)}
              required
              disabled={loading}
            />

            <button type="submit" disabled={loading}>
              {loading ? "Mencari..." : "Cari Pesanan"}
            </button>
          </div>
        </form>
      </section>

      {error && (
        <div className="order-detail-error" role="alert">
          {error}
        </div>
      )}

      {success && (
        <div className="order-detail-success" role="status">
          {success}
        </div>
      )}

      {order && (
        <section className="order-detail-card">
          <div className="order-detail-card-heading">
            <div>
              <span className="order-detail-label">Order Number</span>
              <h2>#{order.id}</h2>
            </div>

            <span
              className={
                order.status === "CREATED"
                  ? "order-status created"
                  : "order-status cancelled"
              }
            >
              {order.status}
            </span>
          </div>

          <div className="order-detail-information">
            <div>
              <span>Customer</span>
              <strong>{order.customer}</strong>
            </div>

            <div>
              <span>Order Date</span>
              <strong>{formatDate(order.created_at)}</strong>
            </div>

            <div>
              <span>Cancelled At</span>
              <strong>
                {order.cancelled_at ? formatDate(order.cancelled_at) : "-"}
              </strong>
            </div>
          </div>

          <div className="order-detail-items">
            <h3>Order Items</h3>

            <div className="order-detail-table-wrapper">
              <table>
                <thead>
                  <tr>
                    <th>SKU</th>
                    <th>Quantity</th>
                    <th>Unit Price</th>
                    <th>Subtotal</th>
                  </tr>
                </thead>

                <tbody>
                  {order.items?.map((item) => (
                    <tr key={item.id}>
                      <td>{item.sku}</td>
                      <td>{item.qty}</td>
                      <td>{formatCurrency(item.unit_price)}</td>
                      <td>{formatCurrency(item.unit_price * item.qty)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="order-detail-total">
            <span>Order Total</span>
            <strong>{formatCurrency(order.total)}</strong>
          </div>

          {order.status === "CREATED" && (
            <div className="order-detail-actions">
              <button
                className="cancel-order-button"
                onClick={handleCancel}
                disabled={cancelling}
              >
                {cancelling ? "Membatalkan..." : "Cancel Order"}
              </button>
            </div>
          )}

          {order.status === "CANCELLED" && (
            <p className="cancelled-information">
              Pesanan ini sudah dibatalkan. Stok telah dikembalikan oleh
              backend.
            </p>
          )}
        </section>
      )}

      {!order && !loading && !error && (
        <div className="order-detail-empty">
          Masukkan ID pesanan untuk melihat detail transaksi.
        </div>
      )}
    </main>
  );
}

export default OrderDetailPage;
