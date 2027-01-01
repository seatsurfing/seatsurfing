import { test, expect } from "@playwright/test";
import {
  login,
  cancelAllBookings,
  createUser,
  deleteUser,
  getSetting,
  setSetting,
} from "../util/helper";

test.beforeEach(async ({ page }) => {
  // Suppress the MFA encouragement modal
  await page.addInitScript(() => {
    window.localStorage.setItem("mfaEncouragementDismissed", "1");
  });

  // Enter credentials and log in
  await login(page, "admin@seatsurfing.local", "Sea!surf1ng");

  // Ensure we've reached the dashboard
  await expect(page).toHaveURL(/search\/(\?.*)?$/);

  // Start with a clean slate: a previous failed/retried run (or another
  // browser project sharing the same backend) may have left Desk 1 booked,
  // which would make this test fail before it even gets to clean up itself.
  await cancelAllBookings(page);
});

test("crud booking", async ({ page }) => {
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("combobox").selectOption({ label: "Sample Floor" });
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByText("Desk 1", { exact: true }).click();
  await expect(
    page.getByRole("dialog").getByText("Book a space"),
  ).toBeVisible();
  await page.getByRole("button", { name: "Confirm booking" }).click();
  await expect(
    page.getByRole("dialog").getByText("Your booking has been confirmed!"),
  ).toBeVisible();
  await page.getByRole("button", { name: "My bookings" }).click();
  await expect(page).toHaveURL(/bookings\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("button", { name: "List", exact: true }).click(); // switch to list view
  await page
    .getByRole("listitem")
    .filter({ hasText: "Sample Floor" })
    .first()
    .getByRole("button", { name: "Cancel booking" })
    .click();
  await page.getByRole("dialog").getByRole("button", { name: "Back" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await page
    .getByRole("listitem")
    .filter({ hasText: "Sample Floor" })
    .first()
    .getByRole("button", { name: "Cancel booking" })
    .click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Cancel booking" })
    .click();
  await expect(page.getByText("No bookings.")).toBeVisible();
  await page.getByRole("button", { name: "Book a space" }).click();
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
  await page.getByRole("link", { name: "My bookings" }).click();
  await expect(page).toHaveURL(/bookings\/$/);
  await expect(page.getByText("No bookings.")).toBeVisible();
  await page.getByRole("link", { name: "Book a space" }).click();
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
});

test("calendar and list view toggle", async ({ page }) => {
  await page.getByRole("link", { name: "My bookings" }).click();
  await expect(page).toHaveURL(/bookings\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  const calendarButton = page.getByRole("button", {
    name: "Calendar",
    exact: true,
  });
  const listButton = page.getByRole("button", { name: "List", exact: true });

  // the calendar is the default view
  await expect(calendarButton).toHaveAttribute("aria-pressed", "true");
  await expect(listButton).toHaveAttribute("aria-pressed", "false");
  await expect(page.locator(".rbc-calendar")).toBeVisible();

  // the toolbar sits at the top of the calendar in panels mode
  await expect(
    page.locator(".custom-toolbar.custom-toolbar-panels"),
  ).toBeVisible();
  const toolbarBox = await page.locator(".custom-toolbar").boundingBox();
  const gridBox = await page.locator(".rbc-time-view").boundingBox();
  expect(toolbarBox).not.toBeNull();
  expect(gridBox).not.toBeNull();
  expect(toolbarBox!.y).toBeLessThan(gridBox!.y);

  await listButton.click();
  await expect(listButton).toHaveAttribute("aria-pressed", "true");
  await expect(calendarButton).toHaveAttribute("aria-pressed", "false");
  await expect(page.locator(".card-list")).toBeVisible();
  await expect
    .poll(() =>
      page.evaluate(() => window.localStorage.getItem("myBookingsListView")),
    )
    .toBe("0");

  // the choice survives a reload
  await page.reload();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(listButton).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator(".card-list")).toBeVisible();

  await calendarButton.click();
  await expect(calendarButton).toHaveAttribute("aria-pressed", "true");
  await expect(listButton).toHaveAttribute("aria-pressed", "false");
  await expect(page.locator(".rbc-calendar")).toBeVisible();
  await expect
    .poll(() =>
      page.evaluate(() => window.localStorage.getItem("myBookingsListView")),
    )
    .toBe("1");

  // the week/month switch of the calendar toolbar
  const weekButton = page.getByRole("button", { name: "Week", exact: true });
  const monthButton = page.getByRole("button", { name: "Month", exact: true });
  await expect(weekButton).toHaveAttribute("aria-pressed", "true");
  await expect(monthButton).toHaveAttribute("aria-pressed", "false");
  await monthButton.click();
  await expect(monthButton).toHaveAttribute("aria-pressed", "true");
  await expect(weekButton).toHaveAttribute("aria-pressed", "false");
  await weekButton.click();
  await expect(weekButton).toHaveAttribute("aria-pressed", "true");
});

test("direct link with multiple spaces and enter=now", async ({ page }) => {
  const uiURL = process.env.UI_URL
    ? process.env.UI_URL
    : "http://localhost:8080";
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${accessToken}` };
  const locations = await (
    await page.request.get(uiURL + "/location/", { headers })
  ).json();
  const location = locations.find((l: any) => l.name === "Sample Floor");
  const spaces = await (
    await page.request.get(uiURL + `/location/${location.id}/space/`, {
      headers,
    })
  ).json();
  const desk1 = spaces.find((s: any) => s.name === "Desk 1");
  const desk2 = spaces.find((s: any) => s.name === "Desk 2");

  await page.goto(
    `${uiURL}/ui/search/?lid=${location.id}&sid=${desk1.id},${desk2.id}&enter=now`,
  );
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Book a space")).toBeVisible({
    timeout: 20000,
  });

  // The user can choose between the linked spaces only
  const spaceSelect = dialog.getByLabel("Space");
  await expect(spaceSelect.getByRole("option")).toHaveText([
    "Please select...",
    "Desk 1",
    "Desk 2",
  ]);
  await spaceSelect.selectOption({ label: "Desk 2" });

  // Enter/leave times can be adjusted in the dialog
  await expect(dialog.getByTitle("Previous day")).toBeVisible();
  await expect(dialog.getByTitle("Next day")).toBeVisible();
  // Hidden because the default max. booking duration (12h) is <= 24h
  await expect(dialog.getByTitle("All day")).toHaveCount(0);
  await expect(dialog.getByTitle("Multiple days")).toHaveCount(0);

  await dialog.getByRole("button", { name: "Confirm booking" }).click();
  await expect(
    dialog.getByText("Your booking has been confirmed!"),
  ).toBeVisible();

  const bookings = await (
    await page.request.get(uiURL + "/booking/", { headers })
  ).json();
  expect(bookings.length).toBe(1);
  expect(bookings[0].space.id).toBe(desk2.id);

  // The running booking is highlighted in the list view of my bookings
  await page.evaluate(() =>
    window.localStorage.setItem("myBookingsListView", "0"),
  );
  await page.goto(uiURL + "/ui/bookings/");
  const item = page
    .getByRole("list", { name: "My bookings" })
    .getByRole("listitem")
    .filter({ hasText: "Desk 2" });
  await expect(item.getByText("Active now")).toBeVisible();

  // The map icon links to the floor plan with the space highlighted, even if
  // the list view was used last
  await page.evaluate(() => window.localStorage.setItem("searchListView", "1"));
  await item.getByRole("link", { name: "Show on map" }).click();
  await expect(page).toHaveURL(/search\/\?.*/);
  expect(new URL(page.url()).searchParams.get("hl")).toBe(desk2.id);
  await expect(page.getByTestId("space-highlight")).toBeVisible();
});

test("direct link reloads availability when the date changes", async ({
  page,
}) => {
  const uiURL = process.env.UI_URL
    ? process.env.UI_URL
    : "http://localhost:8080";
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${accessToken}` };
  const locations = await (
    await page.request.get(uiURL + "/location/", { headers })
  ).json();
  const location = locations.find((l: any) => l.name === "Sample Floor");
  const spaces = await (
    await page.request.get(uiURL + `/location/${location.id}/space/`, {
      headers,
    })
  ).json();
  const desk1 = spaces.find((s: any) => s.name === "Desk 1");
  const desk2 = spaces.find((s: any) => s.name === "Desk 2");

  // Book Desk 1 for 10:00-11:00 on a day two days ahead
  const day = new Date();
  day.setDate(day.getDate() + 2);
  const date = [
    day.getFullYear(),
    String(day.getMonth() + 1).padStart(2, "0"),
    String(day.getDate()).padStart(2, "0"),
  ].join("-");
  const created = await page.request.post(uiURL + "/booking/", {
    headers,
    data: {
      spaceId: desk1.id,
      enter: `${date}T10:00:00.000Z`,
      leave: `${date}T10:59:59.000Z`,
      subject: "",
    },
  });
  expect(created.status()).toBe(201);

  await page.goto(
    `${uiURL}/ui/search/?lid=${location.id}&sid=${desk1.id},${desk2.id}&enter=${date}T10:00&leave=${date}T11:00`,
  );
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Book a space")).toBeVisible({
    timeout: 20000,
  });

  // Desk 1 is taken: it is disabled and the available Desk 2 is preselected
  const spaceSelect = dialog.getByLabel("Space");
  await expect(spaceSelect.getByRole("option")).toHaveText([
    "Please select...",
    "Desk 1 (not available)",
    "Desk 2",
  ]);
  await expect(spaceSelect).toHaveValue(desk2.id);

  // Moving to the next day reloads availability: Desk 1 is free again and
  // the current choice is kept
  await dialog.getByTitle("Next day").click();
  await expect(spaceSelect.getByRole("option")).toHaveText([
    "Please select...",
    "Desk 1",
    "Desk 2",
  ]);
  await expect(spaceSelect).toHaveValue(desk2.id);
  await expect(
    dialog.getByRole("button", { name: "Confirm booking" }),
  ).toBeEnabled();

  await cancelAllBookings(page);
});

test("map legend toggles visibility of spaces by status", async ({ page }) => {
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("combobox").selectOption({ label: "Sample Floor" });
  await expect(page.getByText("Loading …")).not.toBeVisible();
  const desk = page.getByText("Desk 1", { exact: true });
  await expect(desk).toBeVisible();

  const availableToggle = page
    .getByRole("list", { name: "Booking colors" })
    .getByRole("button", { name: /^Available/ });
  await expect(availableToggle).toHaveAttribute("aria-pressed", "true");

  // Hide all available spaces
  await availableToggle.click();
  await expect(availableToggle).toHaveAttribute("aria-pressed", "false");
  await expect(desk).not.toBeVisible();

  // Show them again
  await availableToggle.click();
  await expect(availableToggle).toHaveAttribute("aria-pressed", "true");
  await expect(desk).toBeVisible();
});

test("preferences modal via navbar gear icon", async ({ page }) => {
  await expect(
    page.getByRole("navigation").getByText("Preferences", { exact: true }),
  ).toBeHidden();
  await page.getByRole("button", { name: "Preferences" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Preferences", { exact: true })).toBeVisible();
  await expect(dialog.getByLabel("Preferred area")).toBeVisible();
  await dialog.getByRole("button", { name: "Style" }).click();
  await expect(dialog.getByText("Booking colors")).toBeVisible();
  await dialog.getByRole("button", { name: "Security" }).click();
  await expect(
    dialog.getByRole("heading", { name: "Active sessions" }),
  ).toBeVisible();
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(dialog).toBeHidden();
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
});

test("changing the password requires the current password", async ({
  page,
}) => {
  await page.getByRole("button", { name: "Preferences" }).click();
  const preferences = page.getByRole("dialog", { name: "Preferences" });
  await preferences.getByRole("button", { name: "Security" }).click();
  await preferences.getByRole("button", { name: "Change password" }).click();

  const dialog = page.getByRole("dialog", { name: "Change password" });
  await expect(preferences).toBeHidden();
  await dialog.getByLabel("Current password").fill("Wrong!Pass1");
  await dialog.getByLabel("New password").fill("Changed!Pass1");
  await dialog.getByRole("button", { name: "Change password" }).click();
  await expect(
    dialog.getByText("The current password is incorrect."),
  ).toBeVisible();

  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  await expect(preferences).toBeVisible();
});

test("changing the password leads to the login page", async ({
  page,
  browser,
}) => {
  const email = `e2e-pw-${Math.random().toString().substr(2, 8)}@seatsurfing.local`;
  const userId = await createUser(page, email, "Pat", "Word");
  const context = await browser.newContext();
  try {
    const userPage = await context.newPage();
    await userPage.addInitScript(() => {
      window.localStorage.setItem("mfaEncouragementDismissed", "1");
    });
    await login(userPage, email, "Sea!surf1ng-E2E");
    // New users have to replace their initial password first
    await userPage.getByLabel("New password").fill("Sea!surf1ng-E2E2");
    await userPage.getByRole("button", { name: "Save" }).click();
    await expect(userPage).toHaveURL(/search\/(\?.*)?$/);
    await userPage.getByRole("button", { name: "Preferences" }).click();
    const preferences = userPage.getByRole("dialog", { name: "Preferences" });
    await preferences.getByRole("button", { name: "Security" }).click();
    await preferences.getByRole("button", { name: "Change password" }).click();

    const dialog = userPage.getByRole("dialog", { name: "Change password" });
    await dialog.getByLabel("Current password").fill("Sea!surf1ng-E2E2");
    await dialog.getByLabel("New password").fill("Changed!Pass1");
    await dialog.getByRole("button", { name: "Change password" }).click();
    await expect(userPage.getByText("You need to log in again.")).toBeVisible();
    await userPage.getByRole("button", { name: "OK", exact: true }).click();
    await expect(userPage).toHaveURL(/login\/?\?noredirect=1$/);
    await expect(userPage.getByPlaceholder("you@company.com")).toBeVisible();
    await expect(userPage.getByText("Session expired")).toBeHidden();

    await login(userPage, email, "Changed!Pass1");
    await expect(userPage).toHaveURL(/search\/(\?.*)?$/);
  } finally {
    await context.close();
    await deleteUser(page, userId);
  }
});

test("arrow keys in preferences modal do not change booking search", async ({
  page,
}) => {
  await expect(page.getByText("Loading …")).not.toBeVisible();
  const areaSelect = page.getByRole("combobox");
  await areaSelect.selectOption({ label: "Sample Floor" });
  await expect(page.getByText("Loading …")).not.toBeVisible();
  const enterDate = page
    .getByLabel("Reservation start date")
    .first()
    .locator("input")
    .first();
  const dateBefore = await enterDate.inputValue();
  const areaBefore = await areaSelect.inputValue();

  await page.getByRole("button", { name: "Preferences" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByLabel("Preferred area")).toBeVisible();
  const styleNav = dialog.getByRole("button", { name: "Style" });
  await styleNav.focus();
  for (const key of ["ArrowRight", "ArrowLeft", "ArrowDown", "ArrowUp"]) {
    await page.keyboard.press(key);
  }
  await dialog.getByRole("button", { name: "Close" }).focus();
  await page.keyboard.press("ArrowRight");
  await page.keyboard.press("ArrowDown");
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(dialog).toBeHidden();

  await expect(enterDate).toHaveValue(dateBefore);
  await expect(areaSelect).toHaveValue(areaBefore);
});

test("working hours in preferences modal can be edited by keyboard", async ({
  page,
}) => {
  await page.getByRole("button", { name: "Preferences" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByLabel("Preferred area")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Save" })).toBeEnabled();
  const workdayStart = dialog.locator("#workdayStart");
  const valueBefore = await workdayStart.inputValue();
  await workdayStart.click();

  // The picker popup must be rendered inside the dialog's focus trap.
  const hour = dialog.getByRole("spinbutton", { name: "Hour" }).first();
  await expect(hour).toBeVisible();
  await hour.click();
  await expect(hour).toBeFocused();
  await page.keyboard.press("ArrowUp");
  await expect(hour).toBeFocused();
  await page.keyboard.press("ControlOrMeta+a");
  await page.keyboard.type("6");
  await expect(hour).toBeFocused();
  await expect(hour).toHaveValue(/^0?6$/);

  // Close the popup without saving the preferences.
  await dialog.getByText("Working hours").click();
  await expect(workdayStart).not.toHaveValue(valueBefore);
  await expect(workdayStart).toHaveValue(/^0?6:/);

  // Closing with unsaved changes asks first; cancelling keeps the changes.
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(dialog.getByText("Discard unsaved changes?")).toBeVisible();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog.getByText("Discard unsaved changes?")).toBeHidden();
  await expect(workdayStart).toHaveValue(/^0?6:/);

  await dialog.getByRole("button", { name: "Close" }).click();
  await dialog.getByRole("button", { name: "Discard" }).click();
  await expect(dialog).toBeHidden();
});

test("legacy preferences page opens preferences modal", async ({ page }) => {
  const uiURL = process.env.UI_URL
    ? process.env.UI_URL
    : "http://localhost:8080";
  await page.goto(uiURL + "/ui/preferences/?tab=style");
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Booking colors")).toBeVisible();
});

test("add and remove buddy", async ({ page }) => {
  const email = `buddy-${Math.random().toString().substr(2, 8)}@seatsurfing.local`;
  const userId = await createUser(page, email, "Bud", "Dy");
  const showNames = await getSetting(page, "show_names");
  await setSetting(page, "show_names", "1");
  try {
    await page.reload();
    await page.getByRole("link", { name: "My buddies" }).click();
    await expect(page).toHaveURL(/buddies\/$/);
    await expect(page.getByText("Loading …")).not.toBeVisible();

    await page.getByRole("combobox", { name: "Add buddy" }).fill(email);
    await page.getByRole("option", { name: new RegExp(email) }).click();
    await page.getByRole("button", { name: "Add buddy" }).click();

    const list = page.getByRole("list", { name: "My buddies" });
    const item = list.getByRole("listitem").filter({ hasText: email });
    await expect(item).toBeVisible();
    await expect(item.getByText("Bud Dy")).toBeVisible();
    await expect(item.getByText("No booking")).toBeVisible();

    await item.getByRole("button", { name: "Remove buddy: " + email }).click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Back" })
      .click();
    await expect(page.getByRole("dialog")).toBeHidden();
    await expect(item).toBeVisible();

    await item.getByRole("button", { name: "Remove buddy: " + email }).click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Remove buddy" })
      .click();
    await expect(item).not.toBeVisible();
  } finally {
    await setSetting(page, "show_names", showNames);
    await deleteUser(page, userId);
  }
});

test("book near buddy", async ({ page }) => {
  const uiURL = process.env.UI_URL
    ? process.env.UI_URL
    : "http://localhost:8080";
  const email = `buddy-${Math.random().toString().substr(2, 8)}@seatsurfing.local`;
  const userId = await createUser(page, email, "Bud", "Dy");
  const showNames = await getSetting(page, "show_names");
  await setSetting(page, "show_names", "1");
  try {
    const accessToken = await page.evaluate(() =>
      window.localStorage.getItem("accessToken"),
    );
    const headers = { Authorization: `Bearer ${accessToken}` };
    const locations = await (
      await page.request.get(uiURL + "/location/", { headers })
    ).json();
    const location = locations.find((l: any) => l.name === "Sample Floor");
    const spaces = await (
      await page.request.get(uiURL + `/location/${location.id}/space/`, {
        headers,
      })
    ).json();
    const desk = spaces.find((s: any) => s.name === "Desk 3");
    const tomorrow = await page.evaluate(() => {
      const d = new Date();
      d.setDate(d.getDate() + 1);
      const pad = (n: number) => String(n).padStart(2, "0");
      return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
    });
    const created = await page.request.post(uiURL + "/booking/", {
      headers,
      data: {
        spaceId: desk.id,
        userEmail: email,
        enter: `${tomorrow}T09:00:00Z`,
        leave: `${tomorrow}T17:00:00Z`,
      },
    });
    expect(created.status()).toBe(201);

    await page.reload();
    await page.getByRole("link", { name: "My buddies" }).click();
    await expect(page).toHaveURL(/buddies\/$/);
    await expect(page.getByText("Loading …")).not.toBeVisible();
    await page.getByRole("combobox", { name: "Add buddy" }).fill(email);
    await page.getByRole("option", { name: new RegExp(email) }).click();
    await page.getByRole("button", { name: "Add buddy" }).click();

    const item = page
      .getByRole("list", { name: "My buddies" })
      .getByRole("listitem")
      .filter({ hasText: email });
    await expect(item.getByText("Desk 3")).toBeVisible();
    await expect(item.getByText("Active now")).toHaveCount(0);
    await item.getByRole("button", { name: "Book nearby" }).click();

    await expect(page).toHaveURL(/\/search\//);
    const url = new URL(page.url());
    expect(url.searchParams.get("lid")).toBe(location.id);
    expect(url.searchParams.get("enter")).toBe(`${tomorrow}T09:00`);
    expect(url.searchParams.get("leave")).toBe(`${tomorrow}T17:00`);
    expect(url.searchParams.get("hl")).toBe(desk.id);
    await expect(page.getByTestId("space-highlight")).toBeVisible();

    // A running booking of the buddy is highlighted
    const [enter, leave] = await page.evaluate(() => {
      const pad = (n: number) => String(n).padStart(2, "0");
      const format = (d: Date) =>
        `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` +
        `T${pad(d.getHours())}:${pad(d.getMinutes())}:00Z`;
      const now = new Date();
      return [
        format(now),
        format(new Date(now.getTime() + 2 * 60 * 60 * 1000)),
      ];
    });
    const running = await page.request.post(uiURL + "/booking/", {
      headers,
      data: { spaceId: desk.id, userEmail: email, enter, leave },
    });
    expect(running.status()).toBe(201);
    await page.goto(uiURL + "/ui/buddies/");
    await expect(item.getByText("Active now")).toBeVisible();
  } finally {
    await setSetting(page, "show_names", showNames);
    await deleteUser(page, userId);
  }
});

test("public booking details link that is invalid", async ({ page }) => {
  await page.goto(
    page.url().replace(/\/ui\/.*/, "") +
      "/ui/book/details/00000000-0000-4000-8000-000000000000/",
  );
  await expect(
    page.getByText("This booking details link is invalid or has expired."),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Request a new booking" }),
  ).toBeVisible();
});

test("past bookings are listed read-only", async ({ page }) => {
  const hour = await page.evaluate(() => new Date().getHours());
  // Starts after midnight UTC: earlier slots are rejected as being in the past.
  test.skip(hour < 5, "needs a booking that ended earlier today");

  const uiURL = process.env.UI_URL
    ? process.env.UI_URL
    : "http://localhost:8080";
  const accessToken = await page.evaluate(() =>
    window.localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${accessToken}` };
  const locations = await (
    await page.request.get(uiURL + "/location/", { headers })
  ).json();
  const location = locations.find((l: any) => l.name === "Sample Floor");
  const spaces = await (
    await page.request.get(uiURL + `/location/${location.id}/space/`, {
      headers,
    })
  ).json();
  const desk3 = spaces.find((s: any) => s.name === "Desk 3");
  const today = await page.evaluate(() => {
    const d = new Date();
    const pad = (n: number) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  });
  const created = await page.request.post(uiURL + "/booking/", {
    headers,
    data: {
      spaceId: desk3.id,
      enter: `${today}T03:00:00Z`,
      leave: `${today}T04:00:00Z`,
    },
  });
  expect(created.status()).toBe(201);
  const bookingId = created.headers()["x-object-id"];

  try {
    await page.evaluate(() =>
      window.localStorage.setItem("myBookingsListView", "0"),
    );
    await page.goto(uiURL + "/ui/bookings/");
    await expect(page.getByText("Loading …")).not.toBeVisible();

    // The ended booking is not among the upcoming ones
    await expect(page.getByText("No bookings.")).toBeVisible();

    // The most recent past bookings are shown right away
    const item = page
      .getByRole("list", { name: "Past bookings" })
      .getByRole("listitem")
      .filter({ hasText: "Desk 3" });
    await expect(item).toBeVisible();
    await expect(item.getByRole("button", { name: "Download" })).toBeVisible();
    await expect(
      item.getByRole("button", { name: "Cancel booking" }),
    ).toHaveCount(0);
  } finally {
    await page.request.delete(uiURL + "/booking/" + bookingId, { headers });
  }
});
