import type { ApiErrorResponse } from "../types/api.types";

// Error khusus untuk response dari backend.
export class ApiError extends Error {
  status: number;
  code: string;
  sku?: string;
  available?: number;

  constructor(
    status: number,
    code: string,
    message: string,
    sku?: string,
    available?: number,
  ) {
    super(message);

    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.sku = sku;
    this.available = available;
  }
}

// Fungsi utama untuk seluruh HTTP request.
export async function apiRequest<T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> {
  const response = await fetch(endpoint, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
  });

  // HTTP 204 berarti berhasil tanpa response body.
  if (response.status === 204) {
    return undefined as T;
  }

  // Membaca response sebagai JSON.
  const responseData: unknown = await response.json().catch(() => null);

  // Jika HTTP status bukan 2xx, ubah menjadi ApiError.
  if (!response.ok) {
    const errorResponse = responseData as ApiErrorResponse | null;

    const errorDetail = errorResponse?.error;

    throw new ApiError(
      response.status,
      errorDetail?.code ?? "UNKNOWN_ERROR",
      errorDetail?.message ?? "Terjadi kesalahan pada server",
      errorDetail?.sku,
      errorDetail?.available,
    );
  }

  return responseData as T;
}
