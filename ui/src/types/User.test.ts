import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import Ajax from "../util/Ajax";
import AjaxError from "../util/AjaxError";
import User from "./User";

function mockResponse(status: number): Response {
  return {
    status,
    headers: new Headers(),
    json: async () => ({}),
    text: async () => "",
  } as Response;
}

describe("User.validateTotp", () => {
  beforeEach(() => {
    window.localStorage.clear();
    Ajax.onBadRequest = vi.fn();
    Ajax.onServerError = vi.fn();
    Ajax.onTooManyRequests = vi.fn();
  });

  afterEach(() => {
    vi.restoreAllMocks();
    Ajax.onBadRequest = null;
    Ajax.onServerError = null;
    Ajax.onTooManyRequests = null;
  });

  it("resolves on a valid code", async () => {
    vi.spyOn(global, "fetch").mockResolvedValue(mockResponse(204));

    await expect(User.validateTotp("state", "123456")).resolves.toBe(undefined);
    expect(Ajax.onBadRequest).not.toHaveBeenCalled();
  });

  it("rejects on a wrong code without showing the global bad request modal", async () => {
    vi.spyOn(global, "fetch").mockResolvedValue(mockResponse(400));

    const err = await User.validateTotp("state", "000000").catch((e) => e);

    expect(err).toBeInstanceOf(AjaxError);
    expect((err as AjaxError).httpStatusCode).toBe(400);
    expect(Ajax.onBadRequest).not.toHaveBeenCalled();
  });

  it("still uses the global handler for other errors", async () => {
    vi.spyOn(global, "fetch").mockResolvedValue(mockResponse(500));

    // Globally handled errors leave the promise pending
    void User.validateTotp("state", "123456");
    await vi.waitFor(() => expect(Ajax.onServerError).toHaveBeenCalled());
    expect(Ajax.onBadRequest).not.toHaveBeenCalled();
  });

  it("shows the global too many requests modal after too many attempts", async () => {
    vi.spyOn(global, "fetch").mockResolvedValue(mockResponse(429));

    void User.validateTotp("state", "000000");
    await vi.waitFor(() => expect(Ajax.onTooManyRequests).toHaveBeenCalled());
    expect(Ajax.onServerError).not.toHaveBeenCalled();
    expect(Ajax.onBadRequest).not.toHaveBeenCalled();
  });
});
