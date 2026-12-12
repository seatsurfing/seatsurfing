import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

vi.mock("../withTranslation", () => ({
  withTranslation: (Component: any) => (props: any) => (
    <Component {...props} t={(key: string) => key} />
  ),
}));

import TotpInput from "../TotpInput";

describe("TotpInput", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    vi.useFakeTimers();
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.useRealTimers();
  });

  const render = (props: any) => {
    act(() => {
      root.render(<TotpInput onChange={() => {}} {...props} />);
    });
    // Focus changes are deferred via setTimeout after the commit
    act(() => {
      vi.runAllTimers();
    });
  };

  const inputs = () =>
    Array.from(container.querySelectorAll("input")) as HTMLInputElement[];

  const pressBackspace = (input: HTMLInputElement) =>
    act(() => {
      input.dispatchEvent(
        new KeyboardEvent("keydown", { key: "Backspace", bubbles: true }),
      );
    });

  it("refocuses the last digit after being re-enabled so Backspace works", () => {
    const onChange = vi.fn();
    render({ value: "123456", disabled: true, onChange });
    expect(document.activeElement).toBe(document.body);

    render({ value: "123456", disabled: false, onChange });
    expect(document.activeElement).toBe(inputs()[5]);

    pressBackspace(inputs()[5]);
    expect(onChange).toHaveBeenLastCalledWith("12345");
  });

  it("refocuses the first empty field after being re-enabled", () => {
    render({ value: "123", disabled: true });
    render({ value: "123", disabled: false });
    expect(document.activeElement).toBe(inputs()[3]);
  });

  it("deletes the previous digit when Backspace is pressed in an empty field", () => {
    const onChange = vi.fn();
    render({ value: "123", onChange });
    act(() => inputs()[3].focus());

    pressBackspace(inputs()[3]);
    expect(onChange).toHaveBeenLastCalledWith("12");
    expect(document.activeElement).toBe(inputs()[2]);
  });

  const pressKey = (input: HTMLInputElement, key: string) =>
    act(() => {
      input.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true }));
    });

  it("replaces an existing digit and moves to the next field", () => {
    const onChange = vi.fn();
    render({ value: "123", onChange });
    act(() => inputs()[1].focus());

    pressKey(inputs()[1], "7");
    expect(onChange).toHaveBeenLastCalledWith("173");
    expect(document.activeElement).toBe(inputs()[2]);
  });

  it("moves on when the same digit is typed again", () => {
    const onChange = vi.fn();
    render({ value: "123", onChange });
    act(() => inputs()[1].focus());

    pressKey(inputs()[1], "2");
    expect(onChange).toHaveBeenLastCalledWith("123");
    expect(document.activeElement).toBe(inputs()[2]);
  });

  it("fires onComplete when the last digit is overwritten", () => {
    const onComplete = vi.fn();
    render({ value: "123456", onComplete });
    act(() => inputs()[5].focus());

    pressKey(inputs()[5], "9");
    expect(onComplete).toHaveBeenCalledWith("123459");
  });

  it("ignores non-digit keys", () => {
    const onChange = vi.fn();
    render({ value: "123", onChange });
    act(() => inputs()[1].focus());

    pressKey(inputs()[1], "a");
    expect(onChange).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(inputs()[1]);
  });

  it("does not steal focus when re-enabled while hidden", () => {
    render({ value: "123", disabled: true, hidden: true });
    render({ value: "123", disabled: false, hidden: true });
    expect(document.activeElement).toBe(document.body);
  });
});
