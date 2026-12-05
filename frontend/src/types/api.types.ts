/* ================================
   PRODUCT TYPES
================================ */

// Data produk yang diterima dari backend.
export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  created_at: string;
  last_movement_at: string | null;
}

// Parameter untuk mengambil daftar produk.
export interface ProductListParams {
  search?: string;
  page?: number;
  limit?: number;
}

// Bentuk response GET /api/products.
export interface ProductListResponse {
  data: Product[];
  page: number;
  limit: number;
  total: number;
}

// Data untuk membuat produk.
export interface CreateProductRequest {
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
}

// Data untuk memperbarui produk.
export interface UpdateProductRequest {
  name: string;
  price: number;
  is_active: boolean;
}

/* ================================
   STOCK TYPES
================================ */

export type StockMovementType = "in" | "out";

export interface AdjustStockRequest {
  type: StockMovementType;
  qty: number;
  note: string;
}

export interface StockMovement {
  id: number;
  product_id: number;
  type: StockMovementType;
  qty: number;
  note: string | null;
  created_at: string;
}

/* ================================
   ORDER TYPES
================================ */

export interface CreateOrderItemRequest {
  sku: string;
  qty: number;
}

export interface CreateOrderRequest {
  customer: string;
  items: CreateOrderItemRequest[];
}

export interface OrderItem {
  id: number;
  order_id: number;
  sku: string;
  qty: number;
  unit_price: number;
}

export type OrderStatus = "CREATED" | "CANCELLED";

export interface Order {
  id: number;
  customer: string;
  status: OrderStatus;
  total: number;
  created_at: string;
  cancelled_at: string | null;
  items: OrderItem[];
}

/* ================================
   API ERROR TYPES
================================ */

export interface ApiErrorDetail {
  code: string;
  message?: string;
  sku?: string;
  available?: number;
}

export interface ApiErrorResponse {
  error: ApiErrorDetail;
}

export interface OrderListResponse {
  data: Order[];
  page: number;
  limit: number;
  total: number;
}
