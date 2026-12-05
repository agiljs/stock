import { apiRequest } from "./client";

import type {
  CreateOrderRequest,
  Order,
  OrderListResponse,
} from "../types/api.types";

// Mengambil daftar pesanan
export async function getOrders(
  page: number = 1,
  limit: number = 10,
): Promise<OrderListResponse> {
  return apiRequest<OrderListResponse>(
    `/api/orders?page=${page}&limit=${limit}`,
  );
}

// Mengambil detail pesanan
export async function getOrder(orderId: number): Promise<Order> {
  return apiRequest<Order>(`/api/orders/${orderId}`);
}

// Membuat pesanan baru
export async function createOrder(payload: CreateOrderRequest): Promise<Order> {
  return apiRequest<Order>("/api/orders", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

// Membatalkan pesanan
export async function cancelOrder(orderId: number): Promise<Order> {
  return apiRequest<Order>(`/api/orders/${orderId}/cancel`, {
    method: "POST",
  });
}
