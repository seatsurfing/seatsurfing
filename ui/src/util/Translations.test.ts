import { describe, it, expect } from "vitest";
import fs from "fs";
import path from "path";
import i18n from "../../i18n";
import RuntimeConfig from "@/components/RuntimeConfig";

const MASTER = "en-GB";
const translations = i18n.translations as Record<
  string,
  Record<string, unknown>
>;
const master = translations[MASTER] as Record<string, string>;

const placeholders = (s: string): string[] =>
  (s.match(/\{\{\s*[\w.]+\s*\}\}/g) ?? []).map((p) => p.replace(/\s/g, ""));

describe("translations", () => {
  it("registers every catalog file in i18n/index.js", () => {
    const files = fs
      .readdirSync(path.resolve(__dirname, "../../i18n"))
      .map((f) => /^translations\.(.+)\.json$/.exec(f)?.[1])
      .filter((l): l is string => !!l);
    expect(Object.keys(translations).sort()).toEqual(files.sort());
  });

  it("offers exactly the registered languages in the language selector", () => {
    expect(Object.keys(RuntimeConfig.getAvailableLanguages()).sort()).toEqual(
      Object.keys(translations).sort(),
    );
  });

  describe.each(Object.keys(translations).filter((l) => l !== MASTER))(
    "%s",
    (lang) => {
      const catalog = translations[lang];

      it(`has the same keys as ${MASTER}`, () => {
        expect(Object.keys(catalog).sort()).toEqual(Object.keys(master).sort());
      });

      it("has a non-empty string for every key", () => {
        const invalid = Object.keys(catalog).filter(
          (k) => typeof catalog[k] !== "string" || !catalog[k].trim(),
        );
        expect(invalid).toEqual([]);
      });

      it(`uses the same placeholders as ${MASTER}`, () => {
        const mismatched = Object.keys(master)
          .filter((k) => typeof catalog[k] === "string")
          .filter(
            (k) =>
              placeholders(master[k]).sort().join() !==
              placeholders(catalog[k] as string)
                .sort()
                .join(),
          );
        expect(mismatched).toEqual([]);
      });
    },
  );
});
