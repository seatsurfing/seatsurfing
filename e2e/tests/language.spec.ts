import { test, expect } from "@playwright/test";

const uiURL = process.env.UI_URL ?? "http://localhost:8080";

test.use({ locale: "en-GB" });

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.setItem("mfaEncouragementDismissed", "1");
  });
  await page.goto(uiURL + "/ui/login/");
  await expect(
    page.getByRole("button", { name: "Sign in", exact: true }),
  ).toBeVisible();
});

for (const language of [
  { code: "fr", name: "Français", emailLabel: "Adresse e-mail" },
  {
    code: "fr-CA",
    name: "Français (Canada)",
    emailLabel: "Adresse courriel",
  },
]) {
  test(`${language.name} selection translates the login page and survives reload`, async ({
    page,
  }) => {
    await page
      .getByRole("button", { name: "English (UK)", exact: true })
      .click();
    await page.getByText(language.name, { exact: true }).click();

    const assertSelectedLanguage = async () => {
      await expect(
        page.getByRole("button", { name: language.name, exact: true }),
      ).toBeVisible();
      await expect(
        page.getByText("Connectez-vous à votre compte", { exact: true }),
      ).toBeVisible();
      await expect(
        page.getByText(language.emailLabel, { exact: true }),
      ).toBeVisible();
      await expect(
        page.getByRole("button", { name: "Connexion", exact: true }),
      ).toBeVisible();
      expect(
        await page.evaluate(() =>
          window.localStorage.getItem("next-export-i18n-lang"),
        ),
      ).toBe(language.code);
    };

    await assertSelectedLanguage();
    await page.reload();
    await assertSelectedLanguage();
  });
}
