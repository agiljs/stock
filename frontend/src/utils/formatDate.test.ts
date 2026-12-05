import { describe, expect, it } from "vitest";
import { formatDate } from "./formatCurrency";

describe("formatDate", () => {
  it("memformat tanggal yang valid", () => {
    const result = formatDate("2026-12-05T10:00:00Z");

    expect(result).not.toBe("-");
    expect(result).not.toBe("");
    expect(result).not.toBe("Belum ada pergerakan");
  });

  it("mengembalikan teks 'Belum ada pergerakan' jika tanggal kosong", () => {
    const result = formatDate("");

    expect(result).toBe("Belum ada pergerakan");
  });

  it("mengembalikan tanda strip jika tanggal tidak valid", () => {
    const result = formatDate("tanggal-tidak-valid");

    expect(result).toBe("-");
  });
});
