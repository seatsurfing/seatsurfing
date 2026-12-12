import { Page, expect } from "@playwright/test";

const uiURL = process.env.UI_URL ? process.env.UI_URL : "http://localhost:8080";

export async function login(
  page: Page,
  email: string,
  password: string,
): Promise<void> {
  await page.goto(uiURL + "/ui/login/");
  await expect(page).toHaveURL(/login\/$/);
  await page.getByPlaceholder("you@company.com").fill(email);
  await page
    .locator("form[name='password-login'] input[type='password']")
    .fill(password);
  await page
    .locator("form[name='password-login'] button[type='submit']")
    .click();
}

// Cancels all bookings of the currently logged-in user via the API.
// Used to make tests independent of leftover bookings from a previous
// failed/retried run (e.g. a different browser project sharing the same
// backend within one test run).
export async function cancelAllBookings(page: Page): Promise<void> {
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${accessToken}` };
  const res = await page.request.get(uiURL + "/booking/", { headers });
  const bookings = await res.json();
  // Bookings that ended earlier today can still be deleted.
  const end = new Date(Date.now() + 24 * 60 * 60 * 1000);
  const start = new Date(end.getTime() - 3 * 24 * 60 * 60 * 1000);
  const pastRes = await page.request.get(
    uiURL +
      `/booking/past/?start=${encodeURIComponent(start.toISOString())}` +
      `&end=${encodeURIComponent(end.toISOString())}`,
    { headers },
  );
  if (pastRes.ok()) {
    bookings.push(...(await pastRes.json()));
  }
  for (const booking of bookings) {
    await page.request.delete(uiURL + "/booking/" + booking.id, { headers });
  }
}

async function authHeaders(page: Page): Promise<Record<string, string>> {
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  return { Authorization: `Bearer ${accessToken}` };
}

// Creates a user in the logged-in user's organization via the API and
// returns its ID.
export async function createUser(
  page: Page,
  email: string,
  firstname: string,
  lastname: string,
): Promise<string> {
  const res = await page.request.post(uiURL + "/user/", {
    headers: await authHeaders(page),
    data: { email, firstname, lastname, password: "Sea!surf1ng-E2E" },
  });
  expect(res.status()).toBe(201);
  return res.headers()["x-object-id"];
}

export async function deleteUser(page: Page, id: string): Promise<void> {
  await page.request.delete(uiURL + "/user/" + id, {
    headers: await authHeaders(page),
  });
}

export async function getSetting(page: Page, name: string): Promise<string> {
  const res = await page.request.get(uiURL + "/setting/" + name, {
    headers: await authHeaders(page),
  });
  expect(res.status()).toBe(200);
  return await res.json();
}

export async function setSetting(
  page: Page,
  name: string,
  value: string,
): Promise<void> {
  const res = await page.request.put(uiURL + "/setting/" + name, {
    headers: await authHeaders(page),
    data: { value },
  });
  expect(res.status()).toBe(204);
}

// A leftover auth provider hides the password login form for all later tests.
export async function deleteAuthProvidersByName(
  page: Page,
  name: string,
): Promise<void> {
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${accessToken}` };
  const res = await page.request.get(uiURL + "/auth-provider/", { headers });
  const providers = await res.json();
  for (const provider of providers) {
    if (provider.name === name) {
      await page.request.delete(uiURL + "/auth-provider/" + provider.id, {
        headers,
      });
    }
  }
}
