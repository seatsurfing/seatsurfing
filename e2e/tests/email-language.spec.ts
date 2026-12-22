import { test, expect } from "@playwright/test";
import { login } from "../util/helper";

const uiURL = process.env.UI_URL ?? "http://localhost:8080";

test.use({ locale: "en-GB" });

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.setItem("mfaEncouragementDismissed", "1");
  });
  await login(page, "admin@seatsurfing.local", "Sea!surf1ng");
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
});

for (const language of [
  { code: "fr", name: "French" },
  { code: "fr-CA", name: "French (Canada)" },
]) {
  test(`${language.name} email language persists for the organization and recipient`, async ({
    page,
  }) => {
    const headers = {
      Authorization: `Bearer ${await page.evaluate(() => window.localStorage.getItem("accessToken"))}`,
    };
    const preferencesResponse = await page.request.get(uiURL + "/preference/", {
      headers,
    });
    expect(preferencesResponse.status()).toBe(200);
    const preferences: { name: string; value: string }[] =
      await preferencesResponse.json();
    const originalPreference =
      preferences.find((preference) => preference.name === "mail_language")
        ?.value ?? "";

    const organizationResponse = page.waitForResponse(
      (response) =>
        response.request().method() === "GET" &&
        /\/organization\/[^/]+$/.test(new URL(response.url()).pathname),
    );
    await page.goto(uiURL + "/ui/admin/settings/org/");
    const response = await organizationResponse;
    expect(response.status()).toBe(200);
    const originalOrganization = await response.json();

    try {
      await page
        .getByRole("combobox", { name: "Language", exact: true })
        .selectOption({ label: language.name });
      await page.getByRole("button", { name: "Save", exact: true }).click();
      await expect(
        page.getByText("Record saved.", { exact: true }),
      ).toBeVisible();
      await page.reload();
      await expect(
        page.getByRole("combobox", { name: "Language", exact: true }),
      ).toHaveValue(language.code);

      const resetPreference = await page.request.put(
        uiURL + "/preference/mail_language",
        { headers, data: { value: "" } },
      );
      expect(resetPreference.status()).toBe(204);
      await page.goto(uiURL + "/ui/search/");
      await page
        .getByRole("button", { name: "Preferences", exact: true })
        .click();
      const dialog = page.getByRole("dialog");
      const selector = dialog.getByRole("combobox", {
        name: "Mail language",
        exact: true,
      });
      await expect(selector).toHaveValue("");
      await expect(
        selector.getByRole("option", {
          name: "Follow interface language",
          exact: true,
        }),
      ).toHaveCount(1);
      await selector.selectOption({ label: language.name });
      await dialog.getByRole("button", { name: "Save", exact: true }).click();
      await page.getByRole("button", { name: "Reload", exact: true }).click();
      await page
        .getByRole("button", { name: "Preferences", exact: true })
        .click();
      await expect(selector).toHaveValue(language.code);

      // Returning to the interface language must also survive a fresh load.
      await selector.selectOption("");
      await dialog.getByRole("button", { name: "Save", exact: true }).click();
      await page.getByRole("button", { name: "Reload", exact: true }).click();
      await page
        .getByRole("button", { name: "Preferences", exact: true })
        .click();
      await expect(selector).toHaveValue("");
      await expect(
        selector.getByRole("option", {
          name: "Follow interface language",
          exact: true,
        }),
      ).toHaveCount(1);
    } finally {
      const restoreOrganization = await page.request.put(
        uiURL + "/organization/" + originalOrganization.id,
        { headers, data: originalOrganization },
      );
      expect(restoreOrganization.status()).toBe(200);
      const restorePreference = await page.request.put(
        uiURL + "/preference/mail_language",
        { headers, data: { value: originalPreference } },
      );
      expect(restorePreference.status()).toBe(204);
    }
  });
}
