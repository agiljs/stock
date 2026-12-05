import { apiRequest } from "./client";
import type { AdjustStockRequest, StockMovement } from "../types/api.types";

export async function adjustProductStock(
  productId: number,
  payload: AdjustStockRequest,
): Promise<StockMovement> {
  return apiRequest<StockMovement>(`/api/products/${productId}/stock`, {
    method: "POST",
    body: JSON.stringify(payload),
  });
}
