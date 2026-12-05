import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./client";

describe("apiRequest", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
    fetchMock.mockReset();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("mengembalikan data ketika API berhasil", async () => {
    const mockProduct = {
      id: 1,
      sku: "SKU-001",
      name: "Laptop",
      price: 5000000,
      stock: 10,
      is_active: true,
    };

    fetchMock.mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => mockProduct,
    });

    const result = await apiRequest<typeof mockProduct>("/api/products");

    expect(result).toEqual(mockProduct);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/products",
      expect.objectContaining({
        headers: expect.objectContaining({
          "Content-Type": "application/json",
        }),
      }),
    );
  });

  it("melempar ApiError ketika API mengembalikan error", async () => {
    fetchMock.mockResolvedValue({
      ok: false,
      status: 409,
      json: async () => ({
        error: {
          code: "INSUFFICIENT_STOCK",
          message: "Stok tidak mencukupi",
          sku: "SKU-001",
          available: 5,
        },
      }),
    });

    await expect(apiRequest("/api/orders")).rejects.toMatchObject({
      name: "ApiError",
      status: 409,
      code: "INSUFFICIENT_STOCK",
      sku: "SKU-001",
      available: 5,
    });
  });

  it("mengembalikan undefined ketika server mengirim status 204", async () => {
    fetchMock.mockResolvedValue({
      ok: true,
      status: 204,
    });

    const result = await apiRequest<void>("/api/products/1", {
      method: "DELETE",
    });

    expect(result).toBeUndefined();
  });
});
