import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

let mockQuery: Record<string, any> = {};

vi.mock("next/router", () => ({
  useRouter: () => ({ isReady: true, query: mockQuery, push: vi.fn() }),
}));
vi.mock("next/link", () => ({
  default: ({ children, href }: any) =>
    React.createElement("a", { href }, children),
}));
vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en" }),
}));
vi.mock("@/components/SeatsurfingAppLogo", () => ({ default: () => null }));
vi.mock("@/components/CopyrightFooter", () => ({ default: () => null }));

import Ajax from "@/util/Ajax";
import PublicBookingDetailsPage from "@/pages/book/details/[externalId]";

const UUID = "4271113d-5eaa-4ef1-8a4e-610faf27d5d0";

describe("public booking details page", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    mockQuery = { externalId: UUID };
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.restoreAllMocks();
  });

  async function mount() {
    await act(async () => {
      root.render(React.createElement(PublicBookingDetailsPage as any));
    });
  }

  function button(label: string): HTMLButtonElement {
    const found = Array.from(container.querySelectorAll("button")).find(
      (b) => b.textContent?.trim() === label,
    );
    if (!found) {
      throw new Error("button not found: " + label);
    }
    return found;
  }

  function mockDetails() {
    return vi.spyOn(Ajax, "get").mockResolvedValue({
      status: 200,
      json: {
        enter: "2030-01-15T09:00:00Z",
        leave: "2030-01-15T17:00:00Z",
        subject: "Workshop",
        spaceName: "Desk 7",
        locationName: "Main Floor",
      },
    } as any);
  }

  it("shows the booking details", async () => {
    const get = mockDetails();
    await mount();
    expect(get.mock.calls[0][0]).toBe("/public-booking/details/" + UUID);
    expect(container.querySelector("h1")?.textContent).toBe("Desk 7");
    expect(container.textContent).toContain("Main Floor");
    expect(container.textContent).toContain("Workshop");
    expect(container.textContent).toContain("publicBookingDetailsDelete");
  });

  it("asks for confirmation before cancelling and can go back", async () => {
    mockDetails();
    const del = vi.spyOn(Ajax, "delete");
    await mount();
    await act(async () => button("publicBookingDetailsDelete").click());
    expect(del).not.toHaveBeenCalled();
    expect(container.textContent).toContain(
      "publicBookingDetailsDeleteConfirm",
    );
    await act(async () => button("back").click());
    expect(container.textContent).not.toContain(
      "publicBookingDetailsDeleteConfirm",
    );
    expect(del).not.toHaveBeenCalled();
  });

  it("cancels the booking after confirmation", async () => {
    mockDetails();
    const del = vi
      .spyOn(Ajax, "delete")
      .mockResolvedValue({ status: 204 } as any);
    await mount();
    await act(async () => button("publicBookingDetailsDelete").click());
    await act(async () => button("publicBookingDetailsDelete").click());
    expect(del).toHaveBeenCalledTimes(1);
    expect(del.mock.calls[0][0]).toBe("/public-booking/details/" + UUID);
    expect(container.textContent).toContain("publicBookingDetailsDeleted");
    expect(container.querySelector('a[href="/book/"]')).not.toBeNull();
  });

  it("shows the invalid link message when the booking is not found", async () => {
    vi.spyOn(Ajax, "get").mockRejectedValue(new Error("not found"));
    await mount();
    expect(container.textContent).toContain("publicBookingDetailsInvalid");
    expect(container.querySelector("h1")).toBeNull();
  });

  it("shows the invalid link message without a request for a missing id", async () => {
    mockQuery = {};
    const get = vi.spyOn(Ajax, "get");
    await mount();
    expect(get).not.toHaveBeenCalled();
    expect(container.textContent).toContain("publicBookingDetailsInvalid");
  });
});
