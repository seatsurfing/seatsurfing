import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React, { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import MarkdownTextarea from "../MarkdownTextarea";

vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

describe("MarkdownTextarea", () => {
  let div: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    div = document.createElement("div");
    document.body.appendChild(div);
    root = createRoot(div);
  });

  afterEach(() => {
    act(() => root.unmount());
    div.remove();
  });

  function render(value: string, onChange = vi.fn()) {
    act(() => {
      root.render(
        <MarkdownTextarea
          id="md"
          value={value}
          placeholder="placeholder"
          onChange={onChange}
        />,
      );
    });
  }

  function label() {
    return div.querySelector(".markdown-textarea-toggle span:not(.invisible)")!
      .textContent;
  }

  function toggle() {
    act(() => div.querySelector("button")!.click());
  }

  it("toggles between textarea and rendered preview", () => {
    render("**bold**");
    expect(div.querySelector("textarea")!.value).toBe("**bold**");
    expect(label()).toBe("preview");

    toggle();
    expect(div.querySelector("textarea")).toBeNull();
    expect(div.querySelector(".markdown-preview strong")!.textContent).toBe(
      "bold",
    );
    expect(label()).toBe("edit");

    toggle();
    expect(div.querySelector("textarea")!.value).toBe("**bold**");
  });

  it("shows the placeholder when previewing empty text", () => {
    render("  ");
    toggle();
    expect(div.querySelector(".markdown-preview")!.textContent).toBe(
      "placeholder",
    );
  });

  it("passes the textarea value to onChange", () => {
    const onChange = vi.fn();
    render("", onChange);
    const textarea = div.querySelector("textarea")!;
    act(() => {
      const setter = Object.getOwnPropertyDescriptor(
        HTMLTextAreaElement.prototype,
        "value",
      )!.set!;
      setter.call(textarea, "abc");
      textarea.dispatchEvent(new Event("input", { bubbles: true }));
    });
    expect(onChange).toHaveBeenCalledWith("abc");
  });

  it("renders a single-line input with inline preview", () => {
    act(() => {
      root.render(
        <MarkdownTextarea
          id="md"
          singleLine
          disabled
          value={"# Head\n\n*em*"}
          onChange={vi.fn()}
        />,
      );
    });
    const input = div.querySelector("input")!;
    expect(input.type).toBe("text");
    expect(input.disabled).toBe(true);
    expect(div.querySelector("textarea")).toBeNull();

    toggle();
    const preview = div.querySelector(".markdown-preview-single")!;
    expect(preview.querySelector("h1")).toBeNull();
    expect(preview.querySelector("em")!.textContent).toBe("em");
    expect(preview.getAttribute("aria-disabled")).toBe("true");
  });
});
