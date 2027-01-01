import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en-GB" }),
}));

import DateTimePicker from "@/components/DateTimePicker";
import RuntimeConfig from "@/components/RuntimeConfig";

describe("DateTimePicker", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    localStorage.clear();
    RuntimeConfig.resetInfos();
    Object.assign(RuntimeConfig.INFOS, {
      dateFormat: "Y-m-d",
      use24HourTime: true,
      weekStartDay: 1,
    });
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
  });

  async function render(value: Date | null, enableTime = false) {
    await act(async () => {
      root.render(
        React.createElement(DateTimePicker as any, {
          value,
          enableTime,
          onChange: () => {},
        }),
      );
      // locale loading + flatpickr init are async
      await new Promise((resolve) => setTimeout(resolve, 0));
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
  }

  const input = (): HTMLInputElement =>
    container.querySelector("input.form-control")!;

  it("never paints the raw Date.toString() into the input", async () => {
    await render(new Date(2026, 11, 25, 9, 0, 0));
    const el = input();
    // flatpickr formatted value (the format string ends with a space),
    // not "Fri Dec 25 2026 09:00:00 GMT+..."
    expect(el.value.trim()).toBe("2026-12-25");
    expect(el.value).not.toContain("GMT");
    // uncontrolled input: no value attribute with the raw date string
    expect(el.getAttribute("value")).toBeNull();
    // visible once flatpickr is ready
    expect(el.style.visibility).not.toBe("hidden");
  });

  it("formats time pickers with the configured time format", async () => {
    await render(new Date(2026, 11, 25, 9, 30, 0), true);
    expect(input().value).toBe("2026-12-25 09:30");
  });

  it("propagates value updates to the input", async () => {
    await render(new Date(2026, 11, 25, 9, 0, 0));
    expect(input().value.trim()).toBe("2026-12-25");
    await render(new Date(2026, 11, 26, 9, 0, 0));
    expect(input().value.trim()).toBe("2026-12-26");
  });

  it("renders an empty input for a null value", async () => {
    await render(null);
    expect(input().value).toBe("");
  });
});
