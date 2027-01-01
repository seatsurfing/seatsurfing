import { describe, it, expect, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";
import { IoCalendarNumber as CalendarIcon } from "react-icons/io5";

import IconButton from "@/components/IconButton";

describe("IconButton", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
  });

  async function render(props: { active: boolean; disabled?: boolean }) {
    await act(async () => {
      root.render(
        React.createElement(IconButton, {
          icon: CalendarIcon,
          title: "toggle",
          onClick: () => {},
          ...props,
        }),
      );
    });
  }

  const button = () => container.querySelector("button") as HTMLButtonElement;
  const icon = () => container.querySelector("svg") as SVGElement;

  it("lets the icon inherit the button color instead of a hardcoded fill", async () => {
    await render({ active: false });
    // no hardcoded color on the svg - the icon inherits the button's
    // color, so stylesheet overrides (the floating controls' hover rule
    // in Search.css) keep icon and background contrasting in both light
    // and dark mode. A hardcoded white fill was invisible on the light
    // hover background in light mode.
    expect(icon().style.color).toBe("");
    expect(button().style.color).not.toBe("");
  });

  it("keeps the icon inheriting on hover so hover overrides stay in sync", async () => {
    await render({ active: false });
    await act(async () => {
      button().dispatchEvent(new MouseEvent("mouseover", { bubbles: true }));
    });
    // the button turns white for the standalone look, but the icon must
    // not carry a hardcoded white fill - stylesheet !important overrides
    // (floating controls) recolor the button and the icon must follow
    expect(icon().style.color).toBe("");
    expect(button().style.color).toMatch(/#fff|rgb\(255, 255, 255\)/i);
  });

  it("keeps a white icon on the primary background when active", async () => {
    await render({ active: true });
    expect(button().className).toContain("btn-primary");
    expect(icon().style.color).toMatch(/#fff|rgb\(255, 255, 255\)/i);
  });
});
