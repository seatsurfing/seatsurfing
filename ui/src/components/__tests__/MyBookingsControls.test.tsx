import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

let mockQuery: Record<string, any> = {};

vi.mock("next/router", () => ({
  useRouter: () => ({
    isReady: true,
    query: mockQuery,
    pathname: "/bookings",
    asPath: "/bookings",
    replace: vi.fn(),
    push: vi.fn(),
  }),
}));
vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en-GB" }),
}));
vi.mock("@/components/NavBar", () => ({ default: () => null }));
vi.mock("react-big-calendar", () => ({
  // render the custom toolbar like the real calendar does, so the
  // integrated calendar/list toggle can be tested
  Calendar: (props: any) =>
    React.createElement(
      "div",
      { className: "rbc-calendar" },
      props.components?.toolbar?.({
        view: props.view,
        date: props.date,
        views: props.views,
        onNavigate: () => {},
        onView: props.onView ?? (() => {}),
      }),
    ),
  momentLocalizer: () => ({}),
}));

import BookingsPage from "@/pages/bookings";
import Formatting from "@/util/Formatting";
import Booking from "@/types/Booking";
import UserPreference from "@/types/UserPreference";

describe("my bookings view toggle", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    localStorage.clear();
    mockQuery = {};
    Formatting.t = ((key: string) => key) as any;

    vi.spyOn(Booking, "list").mockResolvedValue([]);
    vi.spyOn(Booking, "listPast").mockResolvedValue([]);
    vi.spyOn(Booking, "listPastPage").mockResolvedValue([]);
    vi.spyOn(UserPreference, "getOne").mockResolvedValue("");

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
      root.render(React.createElement(BookingsPage));
      // let the loadData()/loadPastPage() promise chains settle
      await new Promise((resolve) => setTimeout(resolve, 0));
      await new Promise((resolve) => setTimeout(resolve, 0));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
  }

  const $ = (selector: string): Element | null =>
    container.querySelector(selector);

  // in calendar view the toggle lives in the toolbar's view panel
  const toolbarCalendarButton = () =>
    $(".toolbar-group-view button[aria-label='calendar']")!;
  const toolbarListButton = () =>
    $(".toolbar-group-view button[aria-label='list']")!;
  // in list view the calendar (and its toolbar) is hidden and the page
  // offers the same toggle as a floating pill
  const pill = () => $(".my-bookings-floating-controls");
  const pillCalendarButton = () =>
    $(".my-bookings-floating-controls button[aria-label='calendar']")!;
  const pillListButton = () =>
    $(".my-bookings-floating-controls button[aria-label='list']")!;
  // wrapper divs whose responsive classes control which view is visible
  const calendarWrapper = () => $(".rbc-calendar")!.parentElement!;
  const listWrapper = () => $(".my-bookings-list")!;

  async function click(el: Element) {
    await act(async () => {
      el.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
  }

  it("shows the calendar view by default with the toggle in the toolbar view panel", async () => {
    await mount();
    expect(toolbarCalendarButton().getAttribute("aria-pressed")).toBe("true");
    expect(toolbarListButton().getAttribute("aria-pressed")).toBe("false");
    // no separate pill while the calendar is shown
    expect(pill()).toBeNull();
    expect(calendarWrapper().className).toContain("d-lg-block");
    expect(listWrapper().className).toContain("d-lg-none");
  });

  it("switches to the list view via the toolbar toggle and back via the pill", async () => {
    await mount();
    await click(toolbarListButton());
    // list view: the toolbar is hidden, the pill offers the toggle
    expect(pill()).toBeTruthy();
    expect(pillListButton().getAttribute("aria-pressed")).toBe("true");
    expect(pillCalendarButton().getAttribute("aria-pressed")).toBe("false");
    expect(listWrapper().className).not.toContain("d-lg-none");
    expect(calendarWrapper().className).toBe("d-none");
    expect(localStorage.getItem("myBookingsListView")).toBe("0");

    await click(pillCalendarButton());
    // back to calendar view: the toggle returns to the toolbar panel
    expect(pill()).toBeNull();
    expect(toolbarCalendarButton().getAttribute("aria-pressed")).toBe("true");
    expect(toolbarListButton().getAttribute("aria-pressed")).toBe("false");
    expect(calendarWrapper().className).toContain("d-lg-block");
    expect(listWrapper().className).toContain("d-lg-none");
    expect(localStorage.getItem("myBookingsListView")).toBe("1");
  });

  it("restores the list view from localStorage on load", async () => {
    localStorage.setItem("myBookingsListView", "0");
    await mount();
    expect(pill()).toBeTruthy();
    expect(pillListButton().getAttribute("aria-pressed")).toBe("true");
    expect(pillCalendarButton().getAttribute("aria-pressed")).toBe("false");
    expect(listWrapper().className).not.toContain("d-lg-none");
    expect(calendarWrapper().className).toBe("d-none");
  });
});
