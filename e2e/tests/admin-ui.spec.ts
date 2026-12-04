import { test, expect } from "@playwright/test";
import { cancelAllBookings, login } from "../util/helper";

test.beforeEach(async ({ page }) => {
  // Suppress the MFA encouragement modal
  await page.addInitScript(() => {
    window.localStorage.setItem("mfaEncouragementDismissed", "1");
  });

  // Enter credentials and log in
  await login(page, "admin@seatsurfing.local", "Sea!surf1ng");

  // Ensure we've reached the dashboard
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // Navigate to "Administration"
  await page.getByRole("link", { name: "Administration" }).click();
  await expect(page).toHaveURL(/admin\/dashboard\/$/);
});

test("crud location", async ({ page }) => {
  const name = "Location " + Math.random().toString().substr(2);

  // Navigate to "Areas"
  await page.getByRole("link", { name: "Areas" }).click();
  await expect(page).toHaveURL(/locations\/$/);

  // Add a new area
  await page.getByRole("link", { name: "Add" }).click();
  await expect(page).toHaveURL(/locations\/add\/$/);

  // Fill the basic information
  await page.getByPlaceholder("Name").fill(name);
  await page.getByPlaceholder("Description").fill(name);
  await page.locator("#check-limitConcurrentBookings").check();
  await page.getByRole("spinbutton").first().fill("5");
  await page
    .locator('input[type="file"]')
    .setInputFiles("../server/res/floorplan.jpg");
  await page.getByRole("button", { name: "Save" }).click();

  // Add one space
  await page.getByRole("button", { name: "Add space" }).click();
  await page.locator(".space-dragger").getByRole("textbox").fill("Test 1");

  // Add another space
  await page.getByRole("button", { name: "Add space" }).click();
  await page
    .locator(".space-dragger")
    .getByRole("textbox")
    .nth(1)
    .fill("Test 2");

  // Save & go back to area list
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();
  await expect(page).toHaveURL(/locations\/.+\/$/);
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/locations\/$/);

  // Filter area list by name
  await page.getByRole("searchbox", { name: "Search areas" }).fill(name);
  await expect(page.getByTestId("location-card")).toHaveCount(1);

  // Re-open area from list
  await page.getByRole("link", { name: name, exact: true }).click();
  await expect(page).toHaveURL(/locations\/.+\/$/);

  // Delete area
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();

  // Check that area is not included in list anymore
  await expect(page).toHaveURL(/locations\/$/);
  await expect(page.getByRole("link", { name: name, exact: true })).toHaveCount(
    0,
  );
});

test("auth events", async ({ page }) => {
  // Navigate to "Audit"
  await page.getByRole("link", { name: "Audit" }).click();
  await expect(page).toHaveURL(/audit\//);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // The login from beforeEach must show up as a successful event
  const table = page.locator("#datatable");
  await expect(
    table.getByRole("cell", { name: "admin@seatsurfing.local" }).first(),
  ).toBeVisible();
  await expect(
    table.getByText("Success", { exact: true }).first(),
  ).toBeVisible();

  // Open the details modal
  await table
    .getByRole("cell", { name: "admin@seatsurfing.local" })
    .first()
    .click();
  await expect(page.getByRole("dialog").getByText("Outcome")).toBeVisible();
  await page
    .getByRole("dialog")
    .locator(".modal-footer")
    .getByRole("button", { name: "Close" })
    .click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // Filter for failures only
  await page
    .getByRole("group", { name: "Outcome" })
    .getByRole("button", { name: "Failure" })
    .click();
  await expect(page).toHaveURL(/outcome=failure/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(
    page.locator("#datatable").getByText("Success", { exact: true }),
  ).toHaveCount(0);
});

test("filter bookings for next 7 days", async ({ page }) => {
  // Navigate to "Bookings"
  await page.getByRole("link", { name: "Bookings", exact: true }).click();
  await expect(page).toHaveURL(/admin\/bookings\/$/);

  // Select period "Next 7 days", which loads the results immediately
  const period = page
    .getByRole("group", { name: "Period" })
    .getByRole("button", { name: "Next 7 days" });
  await period.click();
  await expect(page).toHaveURL(/filter=next_7_days/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(period).toHaveAttribute("aria-pressed", "true");

  // Searching keeps the selected period
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(period).toHaveAttribute("aria-pressed", "true");
});

test("view, edit and cancel booking from list", async ({ page }) => {
  await cancelAllBookings(page);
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
  const desk = spaces.find((s: any) => s.name === "Desk 3");

  // Book Desk 3 for tomorrow 14:00-15:00 with a unique subject
  const subject = "E2E " + Math.random().toString().substr(2);
  const day = new Date();
  day.setDate(day.getDate() + 1);
  const date = [
    day.getFullYear(),
    String(day.getMonth() + 1).padStart(2, "0"),
    String(day.getDate()).padStart(2, "0"),
  ].join("-");
  const created = await page.request.post(uiURL + "/booking/", {
    headers,
    data: {
      spaceId: desk.id,
      enter: `${date}T14:00:00.000Z`,
      leave: `${date}T15:00:00.000Z`,
      subject: subject,
    },
  });
  expect(created.status()).toBe(201);

  // Find the booking in the list via the quick filter
  await page.getByRole("link", { name: "Bookings", exact: true }).click();
  await expect(page).toHaveURL(/admin\/bookings\/$/);
  await page
    .getByRole("group", { name: "Period" })
    .getByRole("button", { name: "Tomorrow" })
    .click();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("searchbox", { name: "Filter results" }).fill(subject);
  const row = page.locator("#datatable tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Desk 3");

  // Open the details page
  await row.click();
  await expect(page).toHaveURL(/admin\/bookings\/[0-9a-f-]+\/?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Edit Booking" }),
  ).toBeVisible();
  await expect(page.getByLabel("Subject")).toHaveValue(subject);

  // Edit the subject
  await page.getByLabel("Subject").fill(subject + " updated");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  // Cancel the booking
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/bookings\/?(\?.*)?$/);
});

test("create, find, edit and delete user", async ({ page }) => {
  const suffix = Math.random().toString().substr(2, 8);
  const email = `e2e-${suffix}@seatsurfing.local`;

  // Navigate to "Users" and add a new user
  await page.getByRole("link", { name: "Users", exact: true }).click();
  await expect(page).toHaveURL(/admin\/users\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("link", { name: "Add" }).click();
  await expect(page).toHaveURL(/admin\/users\/add\/$/);
  await expect(page.getByRole("heading", { name: "New user" })).toBeVisible();

  // Fill the account and sign-in details
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Firstname").fill("Erika");
  await page.getByLabel("Lastname").fill("Tester");
  await page.getByRole("radio", { name: "Password authentication" }).check();
  await page.getByLabel("Password", { exact: true }).fill("Sea!surf1ng-E2E");

  // The summary card reflects the form while typing
  await expect(page.getByText("Erika Tester")).toBeVisible();

  // Creating the user stays on its (now persisted) details page
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record created.")).toBeVisible();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/?$/);
  await expect(page.getByRole("heading", { name: "Edit user" })).toBeVisible();

  // Edit the last name
  await page.getByLabel("Lastname").fill("Edited");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  // Find the user in the list: account type chip and user search
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/users\/?(\?.*)?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  const people = page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /People/ });
  await people.click();
  await expect(people).toHaveAttribute("aria-pressed", "true");
  await expect(page).toHaveURL(/type=person/);
  await page.getByRole("searchbox", { name: "User", exact: true }).fill(email);
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page).toHaveURL(/q=/);
  const row = page.locator("#datatable tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Erika Edited");

  // Service accounts don't include the new user
  await page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /Service accounts/ })
    .click();
  await expect(page.getByText("No records found.")).toBeVisible();

  // Open the details page via the list and delete the user
  await page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /All/ })
    .click();
  await row.click();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/?$/);
  await expect(page.getByLabel("Email address")).toHaveValue(email);
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/users\/?(\?.*)?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("searchbox", { name: "User", exact: true }).fill(email);
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page.getByText("No records found.")).toBeVisible();

  // Reset clears the search again
  await page.getByRole("button", { name: "Reset" }).click();
  await expect(
    page.getByRole("searchbox", { name: "User", exact: true }),
  ).toHaveValue("");
  await expect(page.locator("#datatable tbody tr").first()).toBeVisible();
});

test("presence analysis with period preset", async ({ page }) => {
  // Navigate to "Analysis"
  await page.getByRole("link", { name: "Analysis" }).click();
  await expect(page).toHaveURL(/admin\/report\/analysis\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // Select the "Last month" preset
  const preset = page.getByRole("button", { name: "Last month" });
  await preset.click();
  await expect(preset).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(
    page.getByText("Attendance rate").or(page.getByText("No records found.")),
  ).toBeVisible();

  // Searching keeps the selected period
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(preset).toHaveAttribute("aria-pressed", "true");
});

test("settings tabs", async ({ page }) => {
  // Navigate to "Settings"
  await page.getByRole("link", { name: "Settings" }).click();
  await expect(page).toHaveURL(/admin\/settings\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // "General" is the default tab
  await expect(page.getByRole("tab", { name: "General" })).toHaveClass(
    /active/,
  );
  await expect(page.getByLabel("Default time zone")).toBeVisible();
  await expect(page.getByLabel("Max. bookings per user")).not.toBeVisible();

  // Switching tabs shows the tab's settings and updates the URL hash
  await page.getByRole("tab", { name: "Bookings" }).click();
  await expect(page).toHaveURL(/admin\/settings\/#bookings$/);
  await expect(page.getByLabel("Max. bookings per user")).toBeVisible();
  await expect(page.getByLabel("Default time zone")).not.toBeVisible();

  // The URL hash selects the tab when opening the page
  await page.goto(page.url().replace("#bookings", "#users"));
  await page.reload();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(page.getByRole("tab", { name: "Users" })).toHaveClass(/active/);
  await expect(
    page.getByLabel("Enforce two-factor authentication"),
  ).toBeVisible();

  // Saving with an invalid field in another tab switches to that tab
  await page.getByRole("tab", { name: "Bookings" }).click();
  await page.getByLabel("Max. bookings per user").fill("");
  await page.getByRole("tab", { name: "General" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByRole("tab", { name: "Bookings" })).toHaveClass(
    /active/,
  );
  await expect(page.getByLabel("Max. bookings per user")).toBeFocused();
});

test("search results", async ({ page }) => {
  // Search for the admin user via the admin navbar
  const searchBox = page.getByRole("textbox", { name: "Search" });
  await searchBox.fill("admin@seatsurfing");
  await searchBox.press("Enter");
  await expect(page).toHaveURL(/admin\/search\/.+\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // Results are grouped by category and the match links to the user
  const users = page.getByRole("region", { name: "Users" });
  await expect(users).toBeVisible();
  await expect(
    users.getByRole("link", { name: /admin@seatsurfing\.local/ }),
  ).toBeVisible();

  // Filtering by category shows only that category
  await page.getByRole("tab", { name: /Users/ }).click();
  await expect(page.getByRole("region", { name: "Users" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Areas" })).toHaveCount(0);

  // Clicking a result opens the user details
  await users.getByRole("link", { name: /admin@seatsurfing\.local/ }).click();
  await expect(page).toHaveURL(/admin\/users\/.+\/$/);

  // A search without matches shows an empty state
  await searchBox.fill("no-match-" + Math.random().toString().substr(2));
  await searchBox.press("Enter");
  await expect(page.getByText("No results.")).toBeVisible();
  await expect(
    page.getByText("Check the spelling or try a different search term."),
  ).toBeVisible();
});
