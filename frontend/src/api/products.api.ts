import { apiRequest } from "./client";

import type {
  Product,
  ProductListParams,
  ProductListResponse,
  CreateProductRequest,
  UpdateProductRequest,
} from "../types/api.types";

export async function getProducts(
  params: ProductListParams = {},
): Promise<ProductListResponse> {
  const queryParams = new URLSearchParams();

  if (params.search) queryParams.set("search", params.search);
  if (params.page !== undefined) {
    queryParams.set("page", String(params.page));
  }
  if (params.limit !== undefined) {
    queryParams.set("limit", String(params.limit));
  }

  const queryString = queryParams.toString();
  const endpoint = queryString
    ? `/api/products?${queryString}`
    : "/api/products";

  return apiRequest<ProductListResponse>(endpoint);
}

export async function createProduct(
  payload: CreateProductRequest,
): Promise<Product> {
  return apiRequest<Product>("/api/products", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function updateProduct(
  productId: number,
  payload: UpdateProductRequest,
): Promise<Product> {
  return apiRequest<Product>(`/api/products/${productId}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function deleteProduct(productId: number): Promise<void> {
  return apiRequest<void>(`/api/products/${productId}`, {
    method: "DELETE",
  });
}
