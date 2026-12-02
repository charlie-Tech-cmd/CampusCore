import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError, apiRequest, apiRequestPage } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("apiRequest", () => {
  it("includes cookies and adds a JSON content type for request bodies", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response('{"saved":true}', { status: 200 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(apiRequest<{ saved: boolean }>("/api/test", {
      method: "POST",
      body: JSON.stringify({ value: 1 }),
    })).resolves.toEqual({ saved: true });

    const [url, options] = fetchMock.mock.calls[0];
    expect(url).toBe("/api/test");
    expect(options?.credentials).toBe("include");
    expect(new Headers(options?.headers).get("Content-Type")).toBe("application/json");
  });

  it("uses a structured server error in ApiError", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response('{"error":"forbidden"}', { status: 403 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(apiRequest("/api/private")).rejects.toMatchObject({
      name: "ApiError",
      message: "forbidden",
      status: 403,
    });
  });
});

describe("apiRequestPage", () => {
  it("returns items with validated pagination metadata", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response('[{"id":1}]', {
        status: 200,
        headers: {
          "X-Page-Limit": "25",
          "X-Page-Offset": "50",
          "X-Page-Has-More": "true",
        },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(apiRequestPage<{ id: number }>("/api/items")).resolves.toEqual({
      items: [{ id: 1 }],
      limit: 25,
      offset: 50,
      hasMore: true,
    });
  });

  it("rejects malformed pagination metadata", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response("[]", { status: 200 }),
    );
    vi.stubGlobal("fetch", fetchMock);

    await expect(apiRequestPage("/api/items")).rejects.toBeInstanceOf(ApiError);
  });
});
