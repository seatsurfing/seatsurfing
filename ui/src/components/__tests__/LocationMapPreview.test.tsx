import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

vi.mock("@/util/Ajax", () => ({
  default: {
    get: vi.fn(),
    path: (strings: TemplateStringsArray, ...values: string[]) =>
      strings.reduce((acc, s, i) => acc + values[i - 1] + s),
  },
}));

import LocationMapPreview from "../LocationMapPreview";
import Location from "@/types/Location";
import Ajax from "@/util/Ajax";

/**
 * Mimics Ajax.query for a failed request: the error is thrown only if the
 * caller's handleError claims the status, otherwise the global handler takes
 * over and the promise never settles.
 */
const failingAjaxGet =
  (status: number) =>
  (_url: string, handleError?: (status: number) => boolean) => {
    if (handleError?.(status)) {
      return Promise.reject(new Error(`HTTP ${status}`));
    }
    return new Promise(() => {});
  };

// ---------------------------------------------------------------------------
// IntersectionObserver stub: lets tests decide when an element becomes visible
// ---------------------------------------------------------------------------

let observerCallbacks: ((entries: any[]) => void)[] = [];

class FakeIntersectionObserver {
  cb: (entries: any[]) => void;
  constructor(cb: (entries: any[]) => void) {
    this.cb = cb;
    observerCallbacks.push(cb);
  }
  observe() {}
  disconnect() {}
}

const scrollIntoView = async () => {
  await act(async () => {
    observerCallbacks.forEach((cb) => cb([{ isIntersecting: true }]));
  });
};

const makeLocation = (withMap: boolean): Location => {
  const loc = new Location();
  loc.id = "loc-1";
  loc.name = "Floor 1";
  loc.mapWidth = withMap ? 800 : 0;
  loc.mapHeight = withMap ? 600 : 0;
  return loc;
};

describe("LocationMapPreview", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    observerCallbacks = [];
    vi.stubGlobal("IntersectionObserver", FakeIntersectionObserver);
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  const render = async (location: Location) => {
    await act(async () => {
      root.render(<LocationMapPreview location={location} />);
    });
  };

  it("shows a placeholder and does not fetch when the location has no map", async () => {
    const loc = makeLocation(false);
    const getMap = vi.spyOn(loc, "getMap");
    await render(loc);
    await scrollIntoView();

    const preview = container.querySelector(".location-map-preview")!;
    expect(preview.classList.contains("placeholder-map")).toBe(true);
    expect(container.querySelector("img")).toBeNull();
    expect(getMap).not.toHaveBeenCalled();
    expect(container.querySelector(".location-map-preview-size")).toBeNull();
  });

  it("only loads the map once the preview becomes visible", async () => {
    const loc = makeLocation(true);
    const getMap = vi.spyOn(loc, "getMap").mockResolvedValue({
      width: 800,
      height: 600,
      scale: 1,
      mimeType: "png",
      data: "AAAA",
    });
    await render(loc);

    expect(getMap).not.toHaveBeenCalled();
    expect(
      container
        .querySelector(".location-map-preview")!
        .classList.contains("loading"),
    ).toBe(true);

    await scrollIntoView();

    expect(getMap).toHaveBeenCalledTimes(1);
    const img = container.querySelector("img")!;
    expect(img.getAttribute("src")).toBe("data:image/png;base64,AAAA");
    // Decorative: the card title already names the area
    expect(img.getAttribute("alt")).toBe("");
    expect(
      container.querySelector(".location-map-preview-size")!.textContent,
    ).toBe("800\u00a0×\u00a0600\u00a0px");
  });

  it("falls back to the placeholder when loading the map fails", async () => {
    const loc = makeLocation(true);
    vi.spyOn(loc, "getMap").mockRejectedValue(new Error("boom"));
    await render(loc);
    await scrollIntoView();

    expect(container.querySelector("img")).toBeNull();
    expect(
      container
        .querySelector(".location-map-preview")!
        .classList.contains("placeholder-map"),
    ).toBe(true);
  });

  it.each([404, 500])(
    "shows the placeholder when the map request returns HTTP %i",
    async (status) => {
      vi.mocked(Ajax.get).mockImplementation(failingAjaxGet(status) as any);
      const loc = makeLocation(true);
      await render(loc);
      await scrollIntoView();

      const preview = container.querySelector(".location-map-preview")!;
      expect(preview.classList.contains("placeholder-map")).toBe(true);
      expect(preview.classList.contains("loading")).toBe(false);
    },
  );

  it("leaves 401 to the global handler so the session logout still happens", async () => {
    let handled: boolean | undefined;
    vi.mocked(Ajax.get).mockImplementation(((
      url: string,
      handleError?: (status: number) => boolean,
    ) => {
      handled = handleError?.(401);
      return failingAjaxGet(401)(url, handleError);
    }) as any);
    const loc = makeLocation(true);
    await render(loc);
    await scrollIntoView();

    expect(handled).toBe(false);
  });
});
