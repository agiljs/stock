import { useEffect, useMemo, useState, type FormEvent } from "react";

import { getProducts } from "../../api/products.api";
import { createOrder } from "../../api/orders.api";
import { ApiError } from "../../api/client";

import type {
  Product,
  Order,
  CreateOrderItemRequest,
} from "../../types/api.types";

import { formatCurrency } from "../../utils/formatCurrency";

import "./CreateOrderPage.css";

interface OrderDraftItem {
  id: number;
  sku: string;
  qty: number;
}

function CreateOrderPage() {
  const [products, setProducts] = useState<Product[]>([]);
  const [customer, setCustomer] = useState("");
  const [items, setItems] = useState<OrderDraftItem[]>([
    { id: 1, sku: "", qty: 1 },
  ]);

  const [loadingProducts, setLoadingProducts] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  const [pageError, setPageError] = useState("");
  const [orderError, setOrderError] = useState("");

  const [createdOrder, setCreatedOrder] = useState<Order | null>(null);

  const [nextItemId, setNextItemId] = useState(2);

  // Mengambil daftar produk aktif dari backend
  useEffect(() => {
    let cancelled = false;

    async function loadProducts() {
      setLoadingProducts(true);
      setPageError("");

      try {
        const response = await getProducts({
          page: 1,
          limit: 100,
        });

        if (!cancelled) {
          setProducts(
            (response.data ?? []).filter((product) => product.is_active),
          );
        }
      } catch (err) {
        if (!cancelled) {
          setPageError(
            err instanceof Error
              ? err.message
              : "Gagal mengambil daftar produk.",
          );
        }
      } finally {
        if (!cancelled) {
          setLoadingProducts(false);
        }
      }
    }

    loadProducts();

    return () => {
      cancelled = true;
    };
  }, []);

  // Menghitung total estimasi berdasarkan produk yang dipilih
  const estimatedTotal = useMemo(() => {
    return items.reduce((total, item) => {
      const product = products.find((product) => product.sku === item.sku);

      if (!product) return total;

      return total + product.price * item.qty;
    }, 0);
  }, [items, products]);

  // Menghitung jumlah produk berbeda
  const selectedItemsCount = items.filter((item) => item.sku !== "").length;

  // Menambahkan baris produk
  function addItem() {
    setItems((currentItems) => [
      ...currentItems,
      {
        id: nextItemId,
        sku: "",
        qty: 1,
      },
    ]);

    setNextItemId((current) => current + 1);
  }

  // Menghapus baris produk
  function removeItem(itemId: number) {
    setItems((currentItems) =>
      currentItems.filter((item) => item.id !== itemId),
    );
  }

  // Mengubah produk pada baris tertentu
  function updateItemProduct(itemId: number, sku: string) {
    setItems((currentItems) =>
      currentItems.map((item) =>
        item.id === itemId ? { ...item, sku } : item,
      ),
    );

    setOrderError("");
  }

  // Mengubah kuantitas produk
  function updateItemQuantity(itemId: number, qty: number) {
    setItems((currentItems) =>
      currentItems.map((item) =>
        item.id === itemId ? { ...item, qty } : item,
      ),
    );

    setOrderError("");
  }

  // Mengirim pesanan ke backend
  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setOrderError("");

    if (!customer.trim()) {
      setOrderError("Nama pelanggan wajib diisi.");
      return;
    }

    if (items.length === 0) {
      setOrderError("Tambahkan minimal satu produk.");
      return;
    }

    const invalidItem = items.find(
      (item) => !item.sku || !Number.isInteger(item.qty) || item.qty <= 0,
    );

    if (invalidItem) {
      setOrderError(
        "Pilih produk dan masukkan jumlah berupa bilangan bulat lebih dari 0.",
      );
      return;
    }

    const selectedSkus = items.map((item) => item.sku);

    if (new Set(selectedSkus).size !== selectedSkus.length) {
      setOrderError("Produk yang sama tidak boleh ditambahkan dua kali.");
      return;
    }

    const orderItems: CreateOrderItemRequest[] = items.map((item) => ({
      sku: item.sku,
      qty: item.qty,
    }));

    setSubmitting(true);

    try {
      const order = await createOrder({
        customer: customer.trim(),
        items: orderItems,
      });

      setCreatedOrder(order);
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409 && err.code === "INSUFFICIENT_STOCK") {
          setOrderError(
            `Stok produk ${err.sku ?? ""} tidak mencukupi. Stok tersedia: ${err.available ?? 0}.`,
          );
        } else {
          setOrderError(err.message);
        }
      } else {
        setOrderError("Terjadi kesalahan saat membuat pesanan.");
      }
    } finally {
      setSubmitting(false);
    }
  }

  // Memulai pembuatan pesanan baru setelah pesanan berhasil
  function createAnotherOrder() {
    setCreatedOrder(null);
    setCustomer("");
    setItems([{ id: nextItemId, sku: "", qty: 1 }]);
    setNextItemId((current) => current + 1);
    setOrderError("");
  }

  // Tampilan setelah pesanan berhasil dibuat
  if (createdOrder) {
    return (
      <main className="create-order-page">
        <section className="order-success-card">
          <div className="success-icon">✓</div>

          <h1>Order Created Successfully!</h1>

          <p>Pesanan berhasil disimpan dan stok telah diperbarui.</p>

          <div className="order-receipt">
            <div>
              <span>Order ID</span>
              <strong>#{createdOrder.id}</strong>
            </div>

            <div>
              <span>Customer</span>
              <strong>{createdOrder.customer}</strong>
            </div>

            <div>
              <span>Status</span>
              <strong>{createdOrder.status}</strong>
            </div>

            <div>
              <span>Total</span>
              <strong>{formatCurrency(createdOrder.total)}</strong>
            </div>
          </div>

          <h3>Order Items</h3>

          <div className="receipt-items">
            {createdOrder.items?.map((item) => (
              <div className="receipt-item" key={item.id}>
                <span>
                  {item.sku} × {item.qty}
                </span>

                <strong>{formatCurrency(item.unit_price * item.qty)}</strong>
              </div>
            ))}
          </div>

          <button className="create-order-submit" onClick={createAnotherOrder}>
            Buat Pesanan Baru
          </button>
        </section>
      </main>
    );
  }

  return (
    <main className="create-order-page">
      <div className="order-page-heading">
        <div>
          <h1>Create Order</h1>
          <p>Buat pesanan baru dan kelola produk yang dibeli pelanggan.</p>
        </div>
      </div>

      {pageError && (
        <div className="order-error">
          {pageError}
          <button type="button" onClick={() => window.location.reload()}>
            Muat Ulang
          </button>
        </div>
      )}

      <form className="create-order-layout" onSubmit={handleSubmit}>
        <section className="order-form-panel">
          <div className="order-section-heading">
            <h2>Customer Information</h2>
            <p>Masukkan informasi pelanggan.</p>
          </div>

          <label htmlFor="customer-name">Nama Pelanggan</label>

          <input
            id="customer-name"
            type="text"
            placeholder="Contoh: Budi Santoso"
            value={customer}
            onChange={(e) => setCustomer(e.target.value)}
            required
            disabled={submitting}
          />

          <div className="order-section-heading order-items-heading">
            <div>
              <h2>Order Items</h2>
              <p>Pilih produk dan tentukan jumlah pembelian.</p>
            </div>

            <button
              type="button"
              className="add-order-item-button"
              onClick={addItem}
              disabled={submitting || loadingProducts}
            >
              + Tambah Produk
            </button>
          </div>

          {loadingProducts ? (
            <div className="order-loading">Memuat daftar produk...</div>
          ) : products.length === 0 ? (
            <div className="order-loading">
              Tidak ada produk aktif yang tersedia.
            </div>
          ) : (
            <div className="order-item-list">
              {items.map((item) => {
                const selectedProduct = products.find(
                  (product) => product.sku === item.sku,
                );

                const usedSkus = items
                  .filter((other) => other.id !== item.id)
                  .map((other) => other.sku);

                return (
                  <div className="order-item-row" key={item.id}>
                    <div className="order-product-field">
                      <label htmlFor={`product-${item.id}`}>Produk</label>

                      <select
                        id={`product-${item.id}`}
                        value={item.sku}
                        onChange={(e) =>
                          updateItemProduct(item.id, e.target.value)
                        }
                        required
                        disabled={submitting}
                      >
                        <option value="">Pilih produk</option>

                        {products
                          .filter((product) => !usedSkus.includes(product.sku))
                          .map((product) => (
                            <option key={product.id} value={product.sku}>
                              {product.name} ({product.sku}) —{" "}
                              {formatCurrency(product.price)}
                            </option>
                          ))}
                      </select>

                      {selectedProduct && (
                        <small>Stok tersedia: {selectedProduct.stock}</small>
                      )}
                    </div>

                    <div className="order-quantity-field">
                      <label htmlFor={`quantity-${item.id}`}>Jumlah</label>

                      <input
                        id={`quantity-${item.id}`}
                        type="number"
                        min="1"
                        step="1"
                        value={item.qty}
                        onChange={(e) =>
                          updateItemQuantity(item.id, Number(e.target.value))
                        }
                        required
                        disabled={submitting}
                      />
                    </div>

                    <button
                      type="button"
                      className="remove-order-item-button"
                      onClick={() => removeItem(item.id)}
                      disabled={submitting || items.length === 1}
                      aria-label="Hapus produk"
                      title="Hapus produk"
                    >
                      ×
                    </button>
                  </div>
                );
              })}
            </div>
          )}
        </section>

        <aside className="order-summary-panel">
          <h2>Order Summary</h2>

          <div className="order-summary-line">
            <span>Customer</span>
            <strong>{customer.trim() || "-"}</strong>
          </div>

          <div className="order-summary-line">
            <span>Jenis Produk</span>
            <strong>{selectedItemsCount}</strong>
          </div>

          <div className="order-summary-divider" />

          <div className="order-total-line">
            <span>Estimated Total</span>
            <strong>{formatCurrency(estimatedTotal)}</strong>
          </div>

          <p className="order-summary-note">
            Total akhir akan dihitung kembali oleh backend berdasarkan harga
            produk yang tersimpan di database.
          </p>

          {orderError && <div className="order-error">{orderError}</div>}

          <button
            type="submit"
            className="create-order-submit"
            disabled={submitting || loadingProducts || products.length === 0}
          >
            {submitting ? "Memproses Pesanan..." : "Buat Pesanan"}
          </button>
        </aside>
      </form>
    </main>
  );
}

export default CreateOrderPage;
