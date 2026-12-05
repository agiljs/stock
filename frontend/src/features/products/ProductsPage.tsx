import { useEffect, useMemo, useState, type FormEvent } from "react";

import { getProducts } from "../../api/products.api";
import { adjustProductStock } from "../../api/stock.api";
import { ApiError } from "../../api/client";

import type { Product, StockMovementType } from "../../types/api.types";

import { useDebounce } from "../../hooks/useDebounce";
import { formatCurrency, formatDate } from "../../utils/formatCurrency";
import ProductFormModal from "../../components/products/ProductFormModal";
import { deleteProduct } from "../../api/products.api";

import "./ProductsPage.css";

type ProductFilter = "all" | "active" | "inactive" | "low-stock";

function ProductsPage() {
  // Data produk dari backend
  const [products, setProducts] = useState<Product[]>([]);

  // Status pengambilan data
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>("");

  // Search dan filter
  const [search, setSearch] = useState<string>("");
  const [filter, setFilter] = useState<ProductFilter>("all");

  // Debounce pencarian
  const debouncedSearch = useDebounce(search, 350);

  // Modal penyesuaian stok
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null);

  const [stockType, setStockType] = useState<StockMovementType>("in");

  const [quantity, setQuantity] = useState<string>("");
  const [note, setNote] = useState<string>("");

  const [saving, setSaving] = useState<boolean>(false);
  const [stockError, setStockError] = useState<string>("");

  const [showProductForm, setShowProductForm] = useState(false);

  const [editingProduct, setEditingProduct] = useState<Product | null>(null);

  // Mengambil produk dari backend
  async function fetchProducts() {
    setLoading(true);
    setError("");

    try {
      const response = await getProducts({
        search: debouncedSearch.trim(),
        page: 1,
        limit: 100,
      });

      setProducts(response.data ?? []);
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Gagal mengambil data produk.";

      setError(message);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    let cancelled = false;

    async function loadProducts() {
      setLoading(true);
      setError("");

      try {
        const response = await getProducts({
          search: debouncedSearch.trim(),
          page: 1,
          limit: 100,
        });

        if (!cancelled) {
          setProducts(response.data ?? []);
        }
      } catch (err) {
        if (!cancelled) {
          setError(
            err instanceof Error ? err.message : "Gagal mengambil data produk.",
          );
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    loadProducts();

    return () => {
      cancelled = true;
    };
  }, [debouncedSearch]);

  // Filter produk berdasarkan status
  const filteredProducts = useMemo(() => {
    switch (filter) {
      case "active":
        return products.filter((product) => product.is_active);

      case "inactive":
        return products.filter((product) => !product.is_active);

      case "low-stock":
        return products.filter((product) => product.stock <= 10);

      default:
        return products;
    }
  }, [products, filter]);

  // Data untuk ringkasan dashboard
  const totalProducts = products.length;

  const activeProducts = products.filter((product) => product.is_active).length;

  const lowStockProducts = products.filter(
    (product) => product.stock <= 10,
  ).length;

  const totalStockValue = products.reduce(
    (total, product) => total + product.price * product.stock,
    0,
  );

  // Membuka modal stok
  function openStockModal(product: Product) {
    setSelectedProduct(product);
    setStockType("in");
    setQuantity("");
    setNote("");
    setStockError("");
  }

  // Menutup modal stok
  function closeStockModal() {
    if (saving) return;

    setSelectedProduct(null);
    setStockError("");
  }

  // Mengirim penyesuaian stok
  async function handleStockSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();

    if (!selectedProduct) return;

    const qty = Number(quantity);

    if (!Number.isInteger(qty) || qty <= 0) {
      setStockError("Jumlah stok harus berupa bilangan bulat lebih dari 0.");
      return;
    }

    setSaving(true);
    setStockError("");

    try {
      await adjustProductStock(selectedProduct.id, {
        type: stockType,
        qty,
        note: note.trim(),
      });

      setSelectedProduct(null);
      setQuantity("");
      setNote("");

      // Ambil data terbaru setelah stok berhasil diubah
      await fetchProducts();
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) {
          setStockError(
            `Stok tidak mencukupi. Stok tersedia: ${err.available ?? 0}.`,
          );
        } else {
          setStockError(err.message);
        }
      } else {
        setStockError("Terjadi kesalahan saat mengubah stok.");
      }
    } finally {
      setSaving(false);
    }
  }

  function openCreateProduct() {
    setEditingProduct(null);
    setShowProductForm(true);
  }

  function openEditProduct(product: Product) {
    setEditingProduct(product);
    setShowProductForm(true);
  }

  async function handleDeleteProduct(product: Product) {
    const confirmed = window.confirm(
      `Apakah Anda yakin ingin menghapus produk ${product.name} (${product.sku})?`,
    );

    if (!confirmed) return;

    try {
      await deleteProduct(product.id);
      await fetchProducts();
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Gagal menghapus produk.";

      window.alert(message);
    }
  }

  async function handleProductSaved() {
    setShowProductForm(false);
    setEditingProduct(null);
    await fetchProducts();
  }

  return (
    <main className="products-page">
      <div className="page-heading">
        <div>
          <h1>Products</h1>
          <p>Kelola produk dan pantau persediaan barang.</p>
        </div>

        <button className="stock-action-button" onClick={openCreateProduct}>
          + Add Product
        </button>
      </div>

      {/* Ringkasan produk */}
      <section className="summary-grid">
        <article className="summary-card">
          <span>Total Products</span>
          <strong>{totalProducts}</strong>
          <small>Produk terdaftar</small>
        </article>

        <article className="summary-card">
          <span>Active Products</span>
          <strong>{activeProducts}</strong>
          <small>Produk aktif</small>
        </article>

        <article className="summary-card">
          <span>Low Stock</span>
          <strong>{lowStockProducts}</strong>
          <small>Stok 10 atau kurang</small>
        </article>

        <article className="summary-card">
          <span>Total Stock Value</span>
          <strong>{formatCurrency(totalStockValue)}</strong>
          <small>Harga dikali jumlah stok</small>
        </article>
      </section>

      {/* Daftar produk */}
      <section className="products-panel">
        <div className="products-toolbar">
          <div>
            <h2>Product Inventory</h2>
            <p>Daftar seluruh produk dalam inventaris.</p>
          </div>

          <input
            type="search"
            className="search-input"
            placeholder="Cari SKU atau nama produk..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>

        {/* Filter produk */}
        <div className="filter-list">
          <button
            className={
              filter === "all" ? "filter-button active" : "filter-button"
            }
            onClick={() => setFilter("all")}
          >
            All
          </button>

          <button
            className={
              filter === "active" ? "filter-button active" : "filter-button"
            }
            onClick={() => setFilter("active")}
          >
            Active
          </button>

          <button
            className={
              filter === "inactive" ? "filter-button active" : "filter-button"
            }
            onClick={() => setFilter("inactive")}
          >
            Inactive
          </button>

          <button
            className={
              filter === "low-stock" ? "filter-button active" : "filter-button"
            }
            onClick={() => setFilter("low-stock")}
          >
            Low Stock
          </button>
        </div>

        {/* Loading */}
        {loading && (
          <div className="table-message">Sedang mengambil data produk...</div>
        )}

        {/* Error */}
        {!loading && error && (
          <div className="table-message error-message">
            <p>{error}</p>
            <button onClick={fetchProducts}>Coba Lagi</button>
          </div>
        )}

        {/* Tabel */}
        {!loading && !error && (
          <>
            {filteredProducts.length === 0 ? (
              <div className="table-message">
                Tidak ada produk yang ditemukan.
              </div>
            ) : (
              <div className="table-wrapper">
                <table className="products-table">
                  <thead>
                    <tr>
                      <th>SKU</th>
                      <th>Product Name</th>
                      <th>Price</th>
                      <th>Stock</th>
                      <th>Status</th>
                      <th>Last Movement</th>
                      <th>Action</th>
                    </tr>
                  </thead>

                  <tbody>
                    {filteredProducts.map((product) => (
                      <tr key={product.id}>
                        <td className="sku-cell">{product.sku}</td>

                        <td className="product-name">{product.name}</td>

                        <td>{formatCurrency(product.price)}</td>

                        <td>
                          <span
                            className={
                              product.stock <= 10
                                ? "stock-value low"
                                : "stock-value"
                            }
                          >
                            {product.stock}
                          </span>
                        </td>

                        <td>
                          <span
                            className={
                              product.is_active
                                ? "status-badge active-status"
                                : "status-badge inactive-status"
                            }
                          >
                            {product.is_active ? "Active" : "Inactive"}
                          </span>
                        </td>

                        <td>{formatDate(product.last_movement_at)}</td>

                        <td>
                          <div className="product-row-actions">
                            <button
                              className="stock-action-button"
                              onClick={() => openStockModal(product)}
                            >
                              Atur Stok
                            </button>

                            <button
                              className="edit-product-button"
                              onClick={() => openEditProduct(product)}
                            >
                              Edit
                            </button>

                            <button
                              className="delete-product-button"
                              onClick={() => handleDeleteProduct(product)}
                            >
                              Delete
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}

        {!loading && !error && (
          <div className="table-footer">
            Menampilkan {filteredProducts.length} dari {products.length} produk
          </div>
        )}
      </section>

      {/* Modal penyesuaian stok */}
      {selectedProduct && (
        <div className="modal-overlay">
          <section
            className="stock-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="stock-modal-title"
          >
            <div className="modal-heading">
              <div>
                <h2 id="stock-modal-title">Atur Stok</h2>
                <p>
                  {selectedProduct.name} ({selectedProduct.sku})
                </p>
              </div>

              <button
                className="modal-close"
                onClick={closeStockModal}
                disabled={saving}
                aria-label="Tutup modal"
              >
                ×
              </button>
            </div>

            <div className="current-stock">
              Stok saat ini: <strong>{selectedProduct.stock}</strong>
            </div>

            <form onSubmit={handleStockSubmit}>
              <label>Jenis Pergerakan</label>

              <div className="stock-type-options">
                <button
                  type="button"
                  className={
                    stockType === "in" ? "type-button selected" : "type-button"
                  }
                  onClick={() => setStockType("in")}
                >
                  Stock In
                </button>

                <button
                  type="button"
                  className={
                    stockType === "out" ? "type-button selected" : "type-button"
                  }
                  onClick={() => setStockType("out")}
                >
                  Stock Out
                </button>
              </div>

              <label htmlFor="stock-quantity">Jumlah</label>

              <input
                id="stock-quantity"
                type="number"
                min="1"
                step="1"
                required
                value={quantity}
                onChange={(e) => setQuantity(e.target.value)}
                placeholder="Masukkan jumlah stok"
              />

              <label htmlFor="stock-note">Catatan</label>

              <textarea
                id="stock-note"
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="Contoh: Pembelian stok baru"
                rows={3}
              />

              {stockError && <p className="stock-error">{stockError}</p>}

              <div className="modal-actions">
                <button
                  type="button"
                  className="cancel-button"
                  onClick={closeStockModal}
                  disabled={saving}
                >
                  Batal
                </button>

                <button type="submit" className="save-button" disabled={saving}>
                  {saving ? "Menyimpan..." : "Simpan Perubahan"}
                </button>
              </div>
            </form>
          </section>
        </div>
      )}

      {showProductForm && (
        <ProductFormModal
          product={editingProduct}
          onClose={() => {
            setShowProductForm(false);
            setEditingProduct(null);
          }}
          onSaved={handleProductSaved}
        />
      )}
    </main>
  );
}

export default ProductsPage;
