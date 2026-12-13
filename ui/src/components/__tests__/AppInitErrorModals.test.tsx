import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

vi.mock("next/router", () => ({
  default: { events: { on: vi.fn(), off: vi.fn() }, push: vi.fn() },
}));
vi.mock("next/head", () => ({
  default: ({ children }: any) => React.createElement(React.Fragment, null),
}));
vi.mock("next/font/google", () => ({
  Inter: () => ({ style: { fontFamily: "Inter" } }),
}));
vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en" }),
}));
vi.mock("react-bootstrap", () => {
  const Modal = ({ show, children }: any) =>
    show
      ? React.createElement("div", { "data-testid": "modal" }, children)
      : null;
  Modal.Header = ({ children }: any) =>
    React.createElement("div", null, children);
  Modal.Title = ({ children }: any) =>
    React.createElement("div", { "data-testid": "modal-title" }, children);
  Modal.Body = ({ children }: any) =>
    React.createElement("div", null, children);
  Modal.Footer = ({ children }: any) =>
    React.createElement("div", null, children);
  const Button = ({ children, onClick }: any) =>
    React.createElement("button", { onClick }, children);
  return { Modal, Button };
});

import App from "@/pages/_app";
import RuntimeConfig from "@/components/RuntimeConfig";
import Ajax from "@/util/Ajax";

describe("App initialization", () => {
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
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("shows the global error modal when a request fails before loading finishes", async () => {
    // A request failing during verifyToken() is handled by Ajax's global
    // error handler and never settles, so the app stays in its loading state.
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("offline")));
    vi.spyOn(RuntimeConfig, "verifyToken").mockImplementation(async () => {
      await Ajax.get("/user/me");
    });

    const Page = () => React.createElement("div", { "data-testid": "page" });
    await act(async () => {
      root.render(
        React.createElement(App as any, {
          Component: Page,
          pageProps: {},
          router: { pathname: "/search" },
        }),
      );
    });
    await act(async () => {
      await vi.runAllTimersAsync();
    });

    expect(container.querySelector(".loading-overlay")).not.toBeNull();
    expect(container.querySelector('[data-testid="page"]')).toBeNull();
    const titles = Array.from(
      container.querySelectorAll('[data-testid="modal-title"]'),
    ).map((e) => e.textContent);
    expect(titles).toEqual(["serverErrorTitle"]);
  });
});
