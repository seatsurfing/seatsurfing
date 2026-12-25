import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

let mockQuery: Record<string, any> = {};

vi.mock("next/router", () => ({
  useRouter: () => ({
    isReady: true,
    query: mockQuery,
    pathname: "/search",
    asPath: "/search",
    replace: vi.fn(),
    push: vi.fn(),
  }),
}));
vi.mock("next/head", () => ({ default: () => null }));
vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en-GB" }),
}));
vi.mock("@/components/NavBar", () => ({ default: () => null }));
vi.mock("@/components/PluginEmbed", () => ({ default: () => null }));
vi.mock("@/components/MarkdownRenderer", () => ({
  default: (props: any) => React.createElement("div", null, props.children),
}));
vi.mock("@/components/DateTimePicker", () => ({
  default: (props: any) =>
    React.createElement("input", {
      readOnly: true,
      "data-testid": "dtp",
      value: props.value instanceof Date ? props.value.toISOString() : "",
    }),
}));
vi.mock("react-tooltip", () => ({ Tooltip: () => null }));
vi.mock("react-big-calendar", () => ({
  Calendar: () => null,
  momentLocalizer: () => ({}),
}));
vi.mock("react-zoom-pan-pinch", () => ({
  TransformWrapper: React.forwardRef((props: any, ref: any) => {
    React.useImperativeHandle(ref, () => ({
      instance: { wrapperComponent: null, contentComponent: null },
      centerView: () => {},
    }));
    return props.children({
      zoomIn: () => {},
      zoomOut: () => {},
      resetTransform: () => {},
      setTransform: () => {},
      centerView: () => {},
    });
  }),
  TransformComponent: (props: any) =>
    React.createElement(
      "div",
      { className: "react-transform-component" },
      props.children,
    ),
  MiniMap: (props: any) =>
    React.createElement(React.Fragment, null, props.children),
}));

import SearchPage from "@/pages/search";
import RuntimeConfig from "@/components/RuntimeConfig";
import Formatting from "@/util/Formatting";
import Ajax from "@/util/Ajax";
import Location from "@/types/Location";
import UserPreference from "@/types/UserPreference";
import Booking from "@/types/Booking";
import SpaceAttribute from "@/types/SpaceAttribute";
import Space from "@/types/Space";
import Buddy from "@/types/Buddy";

describe("search floating controls", () => {
  let container: HTMLDivElement;
  let root: Root;
  let location: Location;

  const setWindowWidth = (width: number) => {
    Object.defineProperty(window, "innerWidth", {
      writable: true,
      configurable: true,
      value: width,
    });
  };

  beforeEach(() => {
    localStorage.clear();
    mockQuery = {};
    Formatting.t = ((key: string) => key) as any;
    setWindowWidth(1024);

    RuntimeConfig.resetInfos();
    Object.assign(RuntimeConfig.INFOS, {
      isLoading: false,
      username: "admin@seatsurfing.local",
      userId: "user-1",
      maxBookingsPerUser: 10,
      maxDaysInAdvance: 365,
      // >= 24 enables the multi-day / all-day toggles
      maxBookingDurationHours: 25,
      defaultTimezone: "UTC",
      dateFormat: "Y-m-d",
      weekStartDay: 1,
      uiLanguage: "en-GB",
      orgLanguage: "en-GB",
      showNames: true,
      permissions: {},
    });

    location = new Location();
    location.id = "loc-1";
    location.name = "Sample Floor";
    location.timezone = "UTC";

    vi.spyOn(Ajax, "hasAccessToken").mockReturnValue(true);
    vi.spyOn(Ajax, "get").mockResolvedValue({
      status: 200,
      json: {
        width: 100,
        height: 100,
        scale: 1,
        mimeType: "image/png",
        data: "",
      },
    } as any);
    vi.spyOn(Location, "list").mockResolvedValue([location]);
    vi.spyOn(Location, "get").mockResolvedValue(location);
    vi.spyOn(Location.prototype, "getAttributes").mockResolvedValue([]);
    vi.spyOn(UserPreference, "list").mockResolvedValue([]);
    vi.spyOn(Booking, "list").mockResolvedValue([]);
    vi.spyOn(SpaceAttribute, "list").mockResolvedValue([]);
    vi.spyOn(Space, "listAvailability").mockResolvedValue([]);
    vi.spyOn(Buddy, "list").mockResolvedValue([]);

    // jsdom has no pointer capture
    (Element.prototype as any).setPointerCapture = vi.fn();
    (Element.prototype as any).releasePointerCapture = vi.fn();

    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    setWindowWidth(1024);
  });

  async function mount() {
    await act(async () => {
      root.render(React.createElement(SearchPage));
      // let the loadItems() promise chain (locations -> dates -> map) settle
      await new Promise((resolve) => setTimeout(resolve, 0));
      await new Promise((resolve) => setTimeout(resolve, 0));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
  }

  const $ = (selector: string): Element | null =>
    container.querySelector(selector);
  const $$ = (selector: string): Element[] =>
    Array.from(container.querySelectorAll(selector));
  const buttonByTitle = (title: string): HTMLButtonElement | undefined =>
    $$("button").find((b) => b.getAttribute("title") === title) as
      HTMLButtonElement | undefined;

  async function click(el: Element) {
    await act(async () => {
      el.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
  }

  async function pointer(type: string, el: Element, clientY: number) {
    await act(async () => {
      el.dispatchEvent(new MouseEvent(type, { bubbles: true, clientY }));
    });
  }

  it("renders the location selector and view buttons with map active by default", async () => {
    await mount();
    const select = $(
      "select[aria-label='Select location']",
    ) as HTMLSelectElement;
    expect(select).toBeTruthy();
    expect(select.value).toBe("loc-1");
    expect($("button[aria-label='map']")!.getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect($("button[aria-label='list']")!.getAttribute("aria-pressed")).toBe(
      "false",
    );
  });

  it("switches between map and list view and persists the choice", async () => {
    await mount();
    await click($("button[aria-label='list']")!);
    expect($("button[aria-label='list']")!.getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect($("button[aria-label='map']")!.getAttribute("aria-pressed")).toBe(
      "false",
    );
    expect(localStorage.getItem("searchListView")).toBe("1");
    // the names toggle is only offered on the map
    expect($("button[aria-label='names']")).toBeNull();
    expect($(".floating-view-separator")).toBeNull();

    await click($("button[aria-label='map']")!);
    expect(localStorage.getItem("searchListView")).toBe("0");
    expect($("button[aria-label='map']")!.getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect($("button[aria-label='names']")).toBeTruthy();
  });

  it("restores the list view from localStorage on load", async () => {
    localStorage.setItem("searchListView", "1");
    await mount();
    expect($("button[aria-label='list']")!.getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect($("button[aria-label='map']")!.getAttribute("aria-pressed")).toBe(
      "false",
    );
  });

  it("toggles booker names via the names button and persists the choice", async () => {
    await mount();
    const namesButton = $("button[aria-label='names']")!;
    expect(namesButton.getAttribute("aria-pressed")).toBe("false");
    expect($(".floating-view-separator")).toBeTruthy();

    await click(namesButton);
    expect($("button[aria-label='names']")!.getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect(localStorage.getItem("searchBookerNames")).toBe("1");

    await click($("button[aria-label='names']")!);
    expect($("button[aria-label='names']")!.getAttribute("aria-pressed")).toBe(
      "false",
    );
    expect(localStorage.getItem("searchBookerNames")).toBe("0");
  });

  it("hides the names button and separator when showNames is disabled", async () => {
    RuntimeConfig.INFOS.showNames = false;
    await mount();
    expect($("button[aria-label='names']")).toBeNull();
    expect($(".floating-view-separator")).toBeNull();
  });

  it("shows a dash between start and end time but not between the dates in single-day mode", async () => {
    await mount();
    const rows = $$(".floating-control-datetime .floating-selection-row");
    expect(rows.length).toBe(2);
    expect(rows[0].querySelector(".picker-dash")).toBeNull();
    expect(rows[1].querySelector(".picker-dash")).toBeTruthy();
  });

  it("shows a dash between start and end date in multi-day mode", async () => {
    await mount();
    const multiDayButton = buttonByTitle("multiDay");
    expect(multiDayButton).toBeTruthy();
    await click(multiDayButton!);
    const rows = $$(".floating-control-datetime .floating-selection-row");
    expect(rows[0].querySelector(".picker-dash")).toBeTruthy();
    expect(rows[0].querySelectorAll("[data-testid='dtp']").length).toBe(2);
  });

  it("places the next-day button after the time pickers on desktop", async () => {
    // wide enough for the one-liner (compact widths stack the rows)
    setWindowWidth(1600);
    await mount();
    const datetimeRow = $(".floating-control-datetime-row")!;
    expect(
      datetimeRow.querySelector(":scope > button[title='nextDay']"),
    ).toBeTruthy();
    const dateRow = datetimeRow.querySelector(".floating-selection-row")!;
    expect(dateRow.querySelector("button[title='nextDay']")).toBeNull();
  });

  it("renders date and time on separate rows with icons on mobile", async () => {
    setWindowWidth(390);
    await mount();
    const datetimeRow = $(".floating-control-datetime-row")!;
    const rows = datetimeRow.querySelectorAll(".floating-selection-row");
    expect(rows.length).toBe(2);
    // react-icons renders the title prop as a <title> child of the svg
    const iconTitles = (row: Element) =>
      Array.from(row.querySelectorAll("svg > title")).map((t) => t.textContent);
    // date row: calendar icon, prev/next day buttons inline
    expect(iconTitles(rows[0])).toContain("date");
    expect(rows[0].querySelector("button[title='previousDay']")).toBeTruthy();
    expect(rows[0].querySelector("button[title='nextDay']")).toBeTruthy();
    // time row: clock icon, dash and all-day toggle
    expect(iconTitles(rows[1])).toContain("time");
    expect(rows[1].querySelector(".picker-dash")).toBeTruthy();
    expect(rows[1].querySelector("button[title='allDay']")).toBeTruthy();
    // nothing appended after the two rows
    expect(datetimeRow.querySelector(":scope > button")).toBeNull();
  });

  it("groups all mobile row buttons on the right like the location selector", async () => {
    setWindowWidth(390);
    await mount();
    const rows = $$(".floating-control-datetime .floating-selection-row");
    // date row: pickers on the left, prev/next/multi-day buttons grouped
    // in a right-aligned (ms-auto) container
    const dateButtons = rows[0].querySelector(":scope > .ms-auto")!;
    expect(dateButtons).toBeTruthy();
    expect(
      dateButtons.querySelector("button[title='previousDay']"),
    ).toBeTruthy();
    expect(dateButtons.querySelector("button[title='nextDay']")).toBeTruthy();
    expect(dateButtons.querySelector("button[title='multiDay']")).toBeTruthy();
    // the date picker itself stays outside the button group
    expect(
      rows[0].querySelector("[data-testid='dtp']")!.closest(".ms-auto"),
    ).toBeNull();
    // time row: all-day toggle right-aligned
    const timeButtons = rows[1].querySelector(":scope > .ms-auto")!;
    expect(timeButtons).toBeTruthy();
    expect(timeButtons.querySelector("button[title='allDay']")).toBeTruthy();
  });

  it("toggles the collapsed state when the handle is tapped or activated by keyboard", async () => {
    setWindowWidth(390);
    await mount();
    const panel = $(".search-floating-controls-row")!;
    const handle = $(".floating-panel-handle")!;
    expect(handle.getAttribute("aria-expanded")).toBe("true");
    expect(panel.classList.contains("collapsed")).toBe(false);

    // tap = pointerdown + pointerup without movement
    await pointer("pointerdown", handle, 100);
    await pointer("pointerup", handle, 100);
    expect(panel.classList.contains("collapsed")).toBe(true);
    expect(handle.getAttribute("aria-expanded")).toBe("false");

    await pointer("pointerdown", handle, 100);
    await pointer("pointerup", handle, 100);
    expect(panel.classList.contains("collapsed")).toBe(false);
    expect(handle.getAttribute("aria-expanded")).toBe("true");

    await act(async () => {
      handle.dispatchEvent(
        new KeyboardEvent("keydown", { bubbles: true, key: "Enter" }),
      );
    });
    expect(panel.classList.contains("collapsed")).toBe(true);
  });

  it("collapses the panel when the handle is dragged down past halfway", async () => {
    setWindowWidth(390);
    await mount();
    const panel = $(".search-floating-controls-row") as HTMLElement;
    Object.defineProperty(panel, "offsetHeight", {
      configurable: true,
      value: 200,
    });
    const handle = $(".floating-panel-handle")!;

    await pointer("pointerdown", handle, 100);
    await pointer("pointermove", handle, 250);
    // the panel follows the pointer while dragging
    expect(panel.style.transform).toBe("translateY(150px)");
    await pointer("pointerup", handle, 250);
    expect(panel.classList.contains("collapsed")).toBe(true);
    expect(panel.style.transform).toBe("");
  });

  it("snaps back open when the drag ends near the top", async () => {
    setWindowWidth(390);
    await mount();
    const panel = $(".search-floating-controls-row") as HTMLElement;
    Object.defineProperty(panel, "offsetHeight", {
      configurable: true,
      value: 200,
    });
    const handle = $(".floating-panel-handle")!;

    await pointer("pointerdown", handle, 100);
    await pointer("pointermove", handle, 130);
    await pointer("pointerup", handle, 130);
    expect(panel.classList.contains("collapsed")).toBe(false);
    expect(panel.style.transform).toBe("");
  });

  it("places the location and date/time selectors in the top row on desktop", async () => {
    await mount();
    const top = $(".search-floating-controls-top")!;
    expect(top).toBeTruthy();
    expect(
      top.querySelector("select[aria-label='Select location']"),
    ).toBeTruthy();
    expect(top.querySelector(".floating-control-datetime")).toBeTruthy();
    const bottomRow = $(".search-floating-controls-row")!;
    expect(
      bottomRow.querySelector("select[aria-label='Select location']"),
    ).toBeNull();
    expect(bottomRow.querySelector(".floating-control-datetime")).toBeNull();
  });

  it("integrates the names toggle into the map legend on desktop", async () => {
    await mount();
    const legend = $(".search-floating-controls-row .map-legend")!;
    expect(legend).toBeTruthy();
    expect(legend.querySelector("button[aria-label='names']")).toBeTruthy();
    const viewGroup = $(".floating-control-view")!;
    expect(viewGroup.querySelector("button[aria-label='names']")).toBeNull();
    expect(viewGroup.querySelector("button[aria-label='map']")).toBeTruthy();
    expect(viewGroup.querySelector("button[aria-label='list']")).toBeTruthy();
  });

  it("positions the zoom controls at the bottom on desktop", async () => {
    await mount();
    const zoom = $(".map-zoom-controls") as HTMLElement;
    expect(zoom).toBeTruthy();
    expect(zoom.style.bottom).toBe("10px");
    expect(zoom.style.top).toBe("");
  });

  it("keeps all controls in the bottom panel on mobile", async () => {
    setWindowWidth(390);
    await mount();
    expect($(".search-floating-controls-top")).toBeNull();
    const panel = $(".search-floating-controls-row")!;
    expect(
      panel.querySelector("select[aria-label='Select location']"),
    ).toBeTruthy();
    expect(panel.querySelector(".floating-control-datetime")).toBeTruthy();
    // the names toggle stays next to the map/list buttons, not in the legend
    const namesButton = panel.querySelector("button[aria-label='names']")!;
    expect(namesButton).toBeTruthy();
    expect(namesButton.closest(".map-legend")).toBeNull();
    // zoom controls stay at the top where the bottom panel cannot cover them
    const zoom = $(".map-zoom-controls") as HTMLElement;
    expect(zoom.style.top).toBe("70px");
    expect(zoom.style.bottom).toBe("");
  });

  it("places the map/list switch in the top row on desktop", async () => {
    await mount();
    const top = $(".search-floating-controls-top")!;
    expect(top.querySelector(".floating-control-view")).toBeTruthy();
    const bottomRow = $(".search-floating-controls-row")!;
    expect(bottomRow.querySelector(".floating-control-view")).toBeNull();
    // the legend stays in the bottom row
    expect(bottomRow.querySelector(".map-legend")).toBeTruthy();
  });

  it("positions the minimap at the bottom on desktop", async () => {
    await mount();
    const minimap = $(".map-minimap") as HTMLElement;
    expect(minimap).toBeTruthy();
    expect(minimap.style.bottom).toBe("10px");
    expect(minimap.style.top).toBe("");
  });

  it("keeps the minimap at the top on smaller screens", async () => {
    setWindowWidth(800);
    await mount();
    const minimap = $(".map-minimap") as HTMLElement;
    expect(minimap).toBeTruthy();
    expect(minimap.style.top).toBe("70px");
    expect(minimap.style.bottom).toBe("");
  });

  it("hides the minimap on small phones", async () => {
    setWindowWidth(390);
    await mount();
    expect($(".map-minimap")).toBeNull();
  });

  it("expands the date/time panel to full width on narrow desktop widths", async () => {
    setWindowWidth(1100);
    await mount();
    const top = $(".search-floating-controls-top")!;
    // the date/time panel is a direct child of the top container, spanning
    // the full width, with the one-liner intact
    const datetimePanel = top.querySelector(
      ":scope > .floating-control-datetime",
    )!;
    expect(datetimePanel).toBeTruthy();
    expect(
      datetimePanel.querySelector(".floating-control-datetime-row.compact"),
    ).toBeTruthy();
    expect(
      datetimePanel.querySelector(
        ".floating-control-datetime-row > button[title='nextDay']",
      ),
    ).toBeTruthy();
    // the location selector and map/list switch sit in the row below
    const row = top.querySelector(".search-floating-controls-top-row")!;
    expect(row.querySelector(".floating-control-location")).toBeTruthy();
    expect(row.querySelector(".floating-control-view")).toBeTruthy();
    expect(row.querySelector(".floating-control-datetime")).toBeNull();
  });

  it("keeps all top-row panels on one line on wide desktop screens", async () => {
    setWindowWidth(1600);
    await mount();
    expect($(".floating-control-datetime-row.compact")).toBeNull();
    const row = $(".search-floating-controls-top-row")!;
    expect(row.querySelector(".floating-control-location")).toBeTruthy();
    expect(row.querySelector(".floating-control-datetime")).toBeTruthy();
    expect(row.querySelector(".floating-control-view")).toBeTruthy();
  });

  it("switches to the compact top row earlier when multi-day booking is enabled", async () => {
    setWindowWidth(1300);
    await mount();
    // the single-day one-liner still fits next to the other panels at 1300px
    expect($(".floating-control-datetime-row.compact")).toBeNull();
    await click(buttonByTitle("multiDay")!);
    // two date pickers need more room, so the compact layout kicks in
    expect($(".floating-control-datetime-row.compact")).toBeTruthy();
  });
});
