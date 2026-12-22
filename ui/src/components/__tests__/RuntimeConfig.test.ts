import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import RuntimeConfig from "../RuntimeConfig";
import UserPreference from "@/types/UserPreference";

describe("RuntimeConfig.parseArray", () => {
  it("returns parsed arrays", () => {
    expect(RuntimeConfig.parseArray('[{"id":"a"}]')).toEqual([{ id: "a" }]);
  });

  it("returns an empty array for non-arrays and invalid JSON", () => {
    for (const v of ["", "true", "1", '{"id":"a"}', "null", "[{"]) {
      expect(RuntimeConfig.parseArray(v)).toEqual([]);
    }
  });
});

describe("RuntimeConfig.getMailLanguages", () => {
  beforeEach(() => {
    RuntimeConfig.resetInfos();
  });

  it("parses the _sys_mail_languages setting", () => {
    RuntimeConfig.INFOS.mailLanguages = "de,en,fr,zh-TW";
    expect(RuntimeConfig.getMailLanguages()).toEqual([
      "de",
      "en",
      "fr",
      "zh-TW",
    ]);
  });

  it("falls back to de/en when the setting is missing", () => {
    expect(RuntimeConfig.getMailLanguages()).toEqual(["de", "en"]);
  });
});

describe("RuntimeConfig.syncUILanguage", () => {
  beforeEach(() => {
    RuntimeConfig.resetInfos();
    window.localStorage.clear();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("pushes the UI language to the server when it differs", async () => {
    window.localStorage.setItem("next-export-i18n-lang", "fr");
    RuntimeConfig.INFOS.uiLanguage = "de";
    const setOne = vi
      .spyOn(UserPreference, "setOne")
      .mockResolvedValue(undefined);

    await RuntimeConfig.syncUILanguage();

    expect(setOne).toHaveBeenCalledWith(UserPreference.PREF_UI_LANGUAGE, "fr");
    expect(RuntimeConfig.INFOS.uiLanguage).toBe("fr");
  });

  it("does nothing when the UI language is already synced", async () => {
    window.localStorage.setItem("next-export-i18n-lang", "fr");
    RuntimeConfig.INFOS.uiLanguage = "fr";
    const setOne = vi
      .spyOn(UserPreference, "setOne")
      .mockResolvedValue(undefined);

    await RuntimeConfig.syncUILanguage();

    expect(setOne).not.toHaveBeenCalled();
  });

  it("ignores server errors (best-effort)", async () => {
    window.localStorage.setItem("next-export-i18n-lang", "fr");
    vi.spyOn(UserPreference, "setOne").mockRejectedValue(new Error("fail"));

    await expect(RuntimeConfig.syncUILanguage()).resolves.toBeUndefined();
  });
});
