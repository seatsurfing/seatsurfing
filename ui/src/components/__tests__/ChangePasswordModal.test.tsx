import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React, { act } from "react";
import { createRoot, Root } from "react-dom/client";

vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en" }),
}));

import ChangePasswordModal from "../ChangePasswordModal";
import Ajax from "@/util/Ajax";
import AjaxError from "@/util/AjaxError";

describe("ChangePasswordModal", () => {
  let container: HTMLDivElement;
  let root: Root;
  let onHide: ReturnType<typeof vi.fn>;
  let onSuccess: ReturnType<typeof vi.fn>;

  const typeInto = (id: string, value: string) =>
    act(() => {
      const input = document.getElementById(id) as HTMLInputElement;
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        "value",
      )!.set!.call(input, value);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });

  const submit = async () => {
    typeInto("currentPassword", "Old!Pass1");
    typeInto("newPassword", "New!Pass1");
    await act(async () => {
      document
        .querySelector("form")!
        .dispatchEvent(
          new Event("submit", { bubbles: true, cancelable: true }),
        );
    });
  };

  const isMarkedInvalid = () =>
    document
      .getElementById("currentPassword")!
      .classList.contains("is-invalid");

  beforeEach(() => {
    onHide = vi.fn();
    onSuccess = vi.fn();
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
    act(() => {
      root.render(
        React.createElement(ChangePasswordModal as any, {
          show: true,
          onHide,
          onSuccess,
        }),
      );
    });
  });

  afterEach(() => {
    act(() => root.unmount());
    document.body.removeChild(container);
    vi.restoreAllMocks();
  });

  it("submits the current and the new password", async () => {
    const putData = vi.spyOn(Ajax, "putData").mockResolvedValue({} as any);
    await submit();
    expect(putData).toHaveBeenCalledWith(
      "/user/me/password",
      { currentPassword: "Old!Pass1", password: "New!Pass1" },
      expect.any(Function),
    );
    expect(onSuccess).toHaveBeenCalledTimes(1);
  });

  it("marks a wrong current password", async () => {
    vi.spyOn(Ajax, "putData").mockRejectedValue(new AjaxError(400, 5002));
    await submit();
    expect(isMarkedInvalid()).toBe(true);
    expect(onSuccess).not.toHaveBeenCalled();
  });

  it("shows a generic message for other errors", async () => {
    vi.spyOn(Ajax, "putData").mockRejectedValue(new AjaxError(400, 0));
    await submit();
    expect(isMarkedInvalid()).toBe(false);
    expect(document.body.textContent).toContain("errorSave");
    expect(onSuccess).not.toHaveBeenCalled();
  });
});
