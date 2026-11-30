import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";
import { Share2 } from "react-feather";
import CopyToClipboardButton from "../CopyToClipboardButton";

describe("CopyToClipboardButton", () => {
  let container: HTMLDivElement;
  let root: Root;
  let writeText: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText },
      configurable: true,
    });
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
  });

  it("copies the text, calls onCopied and keeps the icon size", async () => {
    const onCopied = vi.fn();
    await act(async () => {
      root.render(
        <CopyToClipboardButton
          text="https://example.com"
          small
          icon={Share2}
          ariaLabel="Copy"
          onCopied={onCopied}
        />,
      );
    });
    const button = container.querySelector("button")!;
    expect(button.getAttribute("aria-label")).toBe("Copy");
    expect(button.hasAttribute("title")).toBe(false);
    const before = container.querySelector("svg")!;
    expect(before.getAttribute("class")).toBe("feather");
    expect(before.style.width).toBe("14px");

    await act(async () => {
      button.click();
    });

    expect(writeText).toHaveBeenCalledWith("https://example.com");
    expect(onCopied).toHaveBeenCalledTimes(1);
    const after = container.querySelector("svg")!;
    expect(after).not.toBe(before);
    expect(after.getAttribute("class")).toBe("feather");
    expect(after.style.width).toBe("14px");
  });

  it("does not call onCopied when copying fails", async () => {
    writeText.mockRejectedValue(new Error("denied"));
    const onCopied = vi.fn();
    await act(async () => {
      root.render(<CopyToClipboardButton text="x" onCopied={onCopied} />);
    });
    await act(async () => {
      container.querySelector("button")!.click();
    });
    expect(onCopied).not.toHaveBeenCalled();
  });
});
