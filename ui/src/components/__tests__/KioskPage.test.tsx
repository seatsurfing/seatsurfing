import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

let mockQuery: Record<string, any> = {};

vi.mock("next/router", () => ({
  useRouter: () => ({
    isReady: true,
    query: mockQuery,
    pathname: "/kiosk/[id]",
    replace: vi.fn(),
  }),
}));
vi.mock("next/head", () => ({ default: () => null }));
vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en" }),
}));

import KioskPage from "@/pages/kiosk/[id]";
import Formatting from "@/util/Formatting";

const SPACE_ID = "4271113d-5eaa-4ef1-8a4e-610faf27d5d0";

const booking = (offsetStartMin: number, offsetEndMin: number) => ({
  id: "b",
  subject: "Planning",
  owner: "Erika Mustermann",
  ownerVisible: true,
  enter: new Date(Date.now() + offsetStartMin * 60000).toISOString(),
  leave: new Date(Date.now() + offsetEndMin * 60000).toISOString(),
});

const kioskData = (overrides: Record<string, any> = {}) => ({
  spaceId: SPACE_ID,
  spaceName: "Room 1",
  locationId: "l",
  locationName: "Floor 1",
  timezone: "UTC",
  status: "available",
  currentBooking: null,
  nextBooking: null,
  refreshedAt: new Date().toISOString(),
  ...overrides,
});

describe("kiosk page", () => {
  let container: HTMLDivElement;
  let root: Root;
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    localStorage.clear();
    Formatting.t = ((key: string) => key) as any;
    mockQuery = { id: SPACE_ID, secret: "s3cret" };
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.unstubAllGlobals();
  });

  function respond(status: number, body?: any) {
    fetchMock.mockResolvedValue({
      status,
      ok: status >= 200 && status < 300,
      json: async () => body,
    });
  }

  async function mount() {
    await act(async () => {
      root.render(React.createElement(KioskPage));
    });
  }

  const kioskRoot = () => container.querySelector(".kiosk-root")!;

  it("shows an available space with its next booking", async () => {
    respond(200, kioskData({ nextBooking: booking(60, 120) }));
    await mount();
    expect(fetchMock.mock.calls[0][1].headers.Authorization).toBe(
      "Bearer s3cret",
    );
    expect(kioskRoot().classList.contains("kiosk-available")).toBe(true);
    expect(container.querySelector("h1")?.textContent).toBe("Room 1");
    expect(container.querySelector('[role="status"]')?.textContent).toBe(
      "kioskAvailable",
    );
    expect(
      container.querySelector('[data-testid="kiosk-next"]'),
    ).not.toBeNull();
    expect(container.querySelector('[data-testid="kiosk-current"]')).toBeNull();
    expect(container.querySelector(".kiosk-clock")).not.toBeNull();
    expect(container.querySelector(".kiosk-footer")).not.toBeNull();
  });

  it("shows an occupied space with current booking progress", async () => {
    respond(
      200,
      kioskData({ status: "occupied", currentBooking: booking(-30, 30) }),
    );
    await mount();
    expect(kioskRoot().classList.contains("kiosk-occupied")).toBe(true);
    const current = container.querySelector('[data-testid="kiosk-current"]')!;
    expect(current.textContent).toContain("Planning");
    expect(current.textContent).toContain("Erika Mustermann");
    const progress = Number(
      current
        .querySelector('[role="progressbar"]')!
        .getAttribute("aria-valuenow"),
    );
    expect(progress).toBeGreaterThanOrEqual(45);
    expect(progress).toBeLessThanOrEqual(55);
  });

  it("hides the owner when it is not visible", async () => {
    respond(
      200,
      kioskData({
        status: "occupied",
        currentBooking: { ...booking(-30, 30), ownerVisible: false },
      }),
    );
    await mount();
    expect(container.textContent).not.toContain("Erika Mustermann");
  });

  it("omits clock and refresh footer in the mono variant", async () => {
    mockQuery = { ...mockQuery, variant: "mono" };
    respond(200, kioskData());
    await mount();
    expect(kioskRoot().classList.contains("kiosk-mono")).toBe(true);
    expect(container.querySelector(".kiosk-clock")).toBeNull();
    expect(container.querySelector(".kiosk-footer")).toBeNull();
  });

  it("shows an auth error for an invalid secret", async () => {
    respond(401);
    await mount();
    expect(container.querySelector('[role="alert"]')?.textContent).toBe(
      "kioskAuthError",
    );
    expect(kioskRoot().classList.contains("kiosk-neutral")).toBe(true);
  });

  it("asks for a secret without requesting the status", async () => {
    mockQuery = { id: SPACE_ID };
    await mount();
    expect(fetchMock).not.toHaveBeenCalled();
    expect(container.querySelector('[role="alert"]')?.textContent).toBe(
      "kioskSecretMissing",
    );
  });
});
