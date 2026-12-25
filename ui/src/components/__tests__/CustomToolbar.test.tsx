import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

import CustomToolbar from "@/components/calendar/CustomToolbar";
import Formatting from "@/util/Formatting";

describe("calendar toolbar", () => {
  let container: HTMLDivElement;
  let root: Root;

  const t = (key: string) => key;

  const makeToolbar = (overrides: Record<string, any> = {}) =>
    ({
      view: "week",
      date: new Date("2026-01-15T12:00:00Z"),
      views: ["week", "month"],
      onNavigate: vi.fn(),
      onView: vi.fn(),
      ...overrides,
    }) as any;

  beforeEach(() => {
    Formatting.Language = "en-GB";
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
  });

  async function render(props: {
    toolbar: any;
    events?: any[];
    timezone?: string;
    minDate?: Date;
    variant?: "panels" | "plain";
    listViewToggle?: {
      calendarActive: boolean;
      onSelect: (cal: boolean) => void;
    };
  }) {
    await act(async () => {
      root.render(React.createElement(CustomToolbar, { t, ...props } as any));
    });
  }

  const $ = (selector: string): Element | null =>
    container.querySelector(selector);
  const $$ = (selector: string): Element[] =>
    Array.from(container.querySelectorAll(selector));

  async function click(el: Element) {
    await act(async () => {
      el.dispatchEvent(new MouseEvent("click", { bubbles: true }));
    });
  }

  it("splits the controls into three panels in order: nav, bookings, view", async () => {
    await render({
      toolbar: makeToolbar(),
      events: [{ enter: new Date("2026-01-15T09:00:00Z") }],
      timezone: "Europe/Berlin",
    });
    const groups = $$(".custom-toolbar .toolbar-group");
    expect(groups.length).toBe(3);
    expect(groups[0].classList.contains("toolbar-group-nav")).toBe(true);
    expect(groups[1].classList.contains("toolbar-group-bookings")).toBe(true);
    expect(groups[2].classList.contains("toolbar-group-view")).toBe(true);
    // the view panel holds the timezone and the week/month switch
    expect(
      groups[2].querySelector("[data-testid='calendar-timezone']"),
    ).toBeTruthy();
    expect(groups[2].querySelector(".toolbar-view-switch")).toBeTruthy();
  });

  it("omits the booking jump panel when there are no events", async () => {
    await render({ toolbar: makeToolbar(), events: [] });
    const groups = $$(".custom-toolbar .toolbar-group");
    expect(groups.length).toBe(2);
    expect(groups[0].classList.contains("toolbar-group-nav")).toBe(true);
    expect(groups[1].classList.contains("toolbar-group-view")).toBe(true);
    expect($(".toolbar-group-bookings")).toBeNull();
  });

  it("renders plain controls by default and glass panels in panels mode", async () => {
    await render({ toolbar: makeToolbar() });
    expect(
      $(".custom-toolbar")!.classList.contains("custom-toolbar-panels"),
    ).toBe(false);
    await render({ toolbar: makeToolbar(), variant: "panels" });
    expect(
      $(".custom-toolbar")!.classList.contains("custom-toolbar-panels"),
    ).toBe(true);
    await render({ toolbar: makeToolbar(), variant: "plain" });
    expect(
      $(".custom-toolbar")!.classList.contains("custom-toolbar-panels"),
    ).toBe(false);
  });

  it("navigates via today, previous and next", async () => {
    const toolbar = makeToolbar();
    await render({ toolbar });
    await click($(".toolbar-today")!);
    expect(toolbar.onNavigate).toHaveBeenCalledWith("TODAY");
    await click($("button[aria-label='next']")!);
    expect(toolbar.onNavigate).toHaveBeenCalledWith("NEXT");
    await click($("button[aria-label='previous']")!);
    expect(toolbar.onNavigate).toHaveBeenCalledWith("PREV");
  });

  it("disables previous when the min date is reached", async () => {
    const toolbar = makeToolbar();
    // minDate within the displayed week blocks navigating back
    await render({
      toolbar,
      minDate: new Date("2026-01-13T00:00:00Z"),
    });
    expect($("button[aria-label='previous']")!.hasAttribute("disabled")).toBe(
      true,
    );
    expect($("button[aria-label='next']")!.hasAttribute("disabled")).toBe(
      false,
    );
  });

  it("switches between week and month view", async () => {
    const toolbar = makeToolbar();
    await render({ toolbar });
    const weekButton = $$(".toolbar-view-switch button")[0];
    const monthButton = $$(".toolbar-view-switch button")[1];
    expect(weekButton.getAttribute("aria-pressed")).toBe("true");
    expect(monthButton.getAttribute("aria-pressed")).toBe("false");
    // compact day-count labels with translated accessible names
    expect(weekButton.textContent).toBe("7");
    expect(monthButton.textContent).toBe("30");
    expect(weekButton.getAttribute("aria-label")).toBe("week");
    expect(monthButton.getAttribute("aria-label")).toBe("month");
    await click(monthButton);
    expect(toolbar.onView).toHaveBeenCalledWith("month");
    await click(weekButton);
    expect(toolbar.onView).toHaveBeenCalledWith("week");
  });

  it("jumps to the previous and next booking week", async () => {
    const toolbar = makeToolbar();
    const prevWeekEvent = { enter: new Date("2026-01-08T09:00:00Z") };
    const nextWeekEvent = { enter: new Date("2026-01-22T09:00:00Z") };
    await render({
      toolbar,
      events: [prevWeekEvent, nextWeekEvent],
    });
    const buttons = $$(".toolbar-group-bookings button");
    expect(buttons.length).toBe(2);
    expect(buttons[0].hasAttribute("disabled")).toBe(false);
    expect(buttons[1].hasAttribute("disabled")).toBe(false);
    await click(buttons[0]);
    expect(toolbar.onNavigate).toHaveBeenCalledWith(
      "DATE",
      prevWeekEvent.enter,
    );
    await click(buttons[1]);
    expect(toolbar.onNavigate).toHaveBeenCalledWith(
      "DATE",
      nextWeekEvent.enter,
    );
  });

  it("disables the booking jumps when there is no adjacent event week", async () => {
    await render({
      toolbar: makeToolbar(),
      events: [{ enter: new Date("2026-01-15T09:00:00Z") }],
    });
    const buttons = $$(".toolbar-group-bookings button");
    expect(buttons[0].hasAttribute("disabled")).toBe(true);
    expect(buttons[1].hasAttribute("disabled")).toBe(true);
  });

  it("renders the page-level calendar/list toggle in the view panel when provided", async () => {
    const onSelect = vi.fn();
    await render({
      toolbar: makeToolbar(),
      listViewToggle: { calendarActive: true, onSelect },
    });
    const viewPanel = $(".toolbar-group-view")!;
    const calendarButton = viewPanel.querySelector(
      "button[aria-label='calendar']",
    )!;
    const listButton = viewPanel.querySelector("button[aria-label='list']")!;
    expect(calendarButton.getAttribute("aria-pressed")).toBe("true");
    expect(listButton.getAttribute("aria-pressed")).toBe("false");
    // separator between the page toggle and the week/month switch
    expect(viewPanel.querySelector(".floating-view-separator")).toBeTruthy();
    await click(listButton);
    expect(onSelect).toHaveBeenCalledWith(false);
    await click(calendarButton);
    expect(onSelect).toHaveBeenCalledWith(true);
  });

  it("omits the calendar/list toggle when the prop is not provided", async () => {
    await render({ toolbar: makeToolbar() });
    expect($("button[aria-label='calendar']")).toBeNull();
    expect($("button[aria-label='list']")).toBeNull();
    expect($(".floating-view-separator")).toBeNull();
  });
});
