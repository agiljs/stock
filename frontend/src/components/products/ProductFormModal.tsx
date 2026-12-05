import { useEffect, useState, type FormEvent } from "react";

import type {
  Product,
  CreateProductRequest,
  UpdateProductRequest,
} from "../../types/api.types";

import { createProduct, updateProduct } from "../../api/products.api";

import "./ProductFormModal.css";

interface ProductFormModalProps {
  product: Product | null;
  onClose: () => void;
  onSaved: () => void;
}

function ProductFormModal({
  product,
  onClose,
  onSaved,
}: ProductFormModalProps) {
  const isEditMode = product !== null;

  const [sku, setSku] = useState("");
  const [name, setName] = useState("");
  const [price, setPrice] = useState("");
  const [stock, setStock] = useState("");
  const [isActive, setIsActive] = useState(true);

  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (product) {
      setSku(product.sku);
      setName(product.name);
      setPrice(String(product.price));
      setStock(String(product.stock));
      setIsActive(product.is_active);
    } else {
      setSku("");
      setName("");
      setPrice("");
      setStock("");
      setIsActive(true);
    }
  }, [product]);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError("");

    const numericPrice = Number(price);
    const numericStock = Number(stock);

    if (!name.trim()) {
      setError("Nama produk wajib diisi.");
      return;
    }

    if (!Number.isInteger(numericPrice) || numericPrice < 0) {
      setError("Harga harus berupa bilangan bulat minimal 0.");
      return;
    }

    if (!isEditMode && (!Number.isInteger(numericStock) || numericStock < 0)) {
      setError("Stok awal harus berupa bilangan bulat minimal 0.");
      return;
    }

    setLoading(true);

    try {
      if (isEditMode && product) {
        const payload: UpdateProductRequest = {
          name: name.trim(),
          price: numericPrice,
          is_active: isActive,
        };

        await updateProduct(product.id, payload);
      } else {
        const payload: CreateProductRequest = {
          sku: sku.trim(),
          name: name.trim(),
          price: numericPrice,
          stock: numericStock,
          is_active: isActive,
        };

        await createProduct(payload);
      }

      onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan produk.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="product-modal-overlay">
      <section
        className="product-form-modal"
        role="dialog"
        aria-modal="true"
        aria-labelledby="product-form-title"
      >
        <div className="product-form-heading">
          <div>
            <h2 id="product-form-title">
              {isEditMode ? "Edit Product" : "Add New Product"}
            </h2>
            <p>
              {isEditMode
                ? "Perbarui informasi produk."
                : "Masukkan informasi produk baru."}
            </p>
          </div>

          <button
            type="button"
            className="product-form-close"
            onClick={onClose}
            disabled={loading}
            aria-label="Tutup form"
          >
            ×
          </button>
        </div>

        <form onSubmit={handleSubmit}>
          <label htmlFor="product-sku">SKU</label>
          <input
            id="product-sku"
            value={sku}
            onChange={(e) => setSku(e.target.value)}
            placeholder="Contoh: SKU-015"
            required
            disabled={isEditMode || loading}
          />

          <label htmlFor="product-name">Nama Produk</label>
          <input
            id="product-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Masukkan nama produk"
            required
            disabled={loading}
          />

          <label htmlFor="product-price">Harga (Rp)</label>
          <input
            id="product-price"
            type="number"
            min="0"
            step="1"
            value={price}
            onChange={(e) => setPrice(e.target.value)}
            placeholder="Contoh: 150000"
            required
            disabled={loading}
          />

          {!isEditMode && (
            <>
              <label htmlFor="product-stock">Stok Awal</label>
              <input
                id="product-stock"
                type="number"
                min="0"
                step="1"
                value={stock}
                onChange={(e) => setStock(e.target.value)}
                placeholder="Masukkan stok awal"
                required
                disabled={loading}
              />
            </>
          )}

          <label htmlFor="product-status">Status Produk</label>
          <select
            id="product-status"
            value={isActive ? "active" : "inactive"}
            onChange={(e) => setIsActive(e.target.value === "active")}
            disabled={loading}
          >
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
          </select>

          {error && <p className="product-form-error">{error}</p>}

          <div className="product-form-actions">
            <button
              type="button"
              className="product-form-cancel"
              onClick={onClose}
              disabled={loading}
            >
              Batal
            </button>

            <button
              type="submit"
              className="product-form-save"
              disabled={loading}
            >
              {loading
                ? "Menyimpan..."
                : isEditMode
                  ? "Simpan Perubahan"
                  : "Tambah Produk"}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}

export default ProductFormModal;
