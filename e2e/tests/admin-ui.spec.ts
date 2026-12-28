import { test, expect } from "@playwright/test";
import {
  cancelAllBookings,
  deleteAuthProvidersByName,
  login,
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

test("disable and re-enable user", async ({ page }) => {
  const suffix = Math.random().toString().substr(2, 8);
  const email = `e2e-disable-${suffix}@seatsurfing.local`;

  await page.getByRole("link", { name: "Users", exact: true }).click();
  await expect(page).toHaveURL(/admin\/users\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByRole("link", { name: "Add" }).click();
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Firstname").fill("Dora");
  await page.getByLabel("Lastname").fill("Disabled");
  await page.getByRole("radio", { name: "Password authentication" }).check();
  await page.getByLabel("Password", { exact: true }).fill("Sea!surf1ng-E2E");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record created.")).toBeVisible();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/?$/);

  // Disable the account
  const enabled = page.getByLabel("Account enabled");
  await expect(enabled).toBeChecked();
  await enabled.uncheck();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  // Editing something else must keep it disabled
  await page.reload();
  await expect(enabled).not.toBeChecked();
  await page.getByLabel("Lastname").fill("Edited");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();
  await page.reload();
  await expect(enabled).not.toBeChecked();

  // Re-enable it explicitly
  await enabled.check();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();
  await page.reload();
  await expect(enabled).toBeChecked();

  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/users\/?(\?.*)?$/);
});

test("own password cannot be changed in user administration", async ({
  page,
}) => {
  await page.getByRole("link", { name: "Users", exact: true }).click();
  await expect(page).toHaveURL(/admin\/users\/$/);
  await page.getByText("admin@seatsurfing.local").first().click();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/?$/);
  await expect(page.getByLabel("Account enabled")).toBeDisabled();
  await expect(page.getByLabel("New password")).toBeHidden();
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

  // A newly created user has a known creation date
  await expect(page.getByText("Created on", { exact: true })).toBeVisible();
  await expect(page.getByText("Unknown", { exact: true })).toHaveCount(0);

  // Edit the last name
  await page.getByLabel("Lastname").fill("Edited");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  // Booking calendar shows the user's identity and leads back to the details
  await page.getByRole("link", { name: "Booking calendar" }).click();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/calendar\/?$/);
  await expect(
    page.getByRole("heading", { name: "Booking calendar" }),
  ).toBeVisible();
  await expect(page.getByText("Erika Edited")).toBeVisible();
  await expect(page.getByText(email)).toBeVisible();
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/users\/[0-9a-f-]+\/?$/);
  await expect(page.getByLabel("Email address")).toHaveValue(email);

  // Find the user in the list: account type chip and quick filter
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/users\/?(\?.*)?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  const people = page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /People/ });
  await people.click();
  await expect(people).toHaveAttribute("aria-pressed", "true");
  await expect(page).toHaveURL(/type=person/);
  await page.getByRole("searchbox", { name: "Filter results" }).fill(email);
  await expect(page).toHaveURL(/q=/);
  const row = page.locator("#datatable tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("Erika Edited");
  await expect(
    page.getByRole("columnheader", { name: "Created on" }),
  ).toBeVisible();
  await expect(row).not.toContainText("Unknown");

  // A user who has never been active is outside any activity range
  await page.goto(
    page.url() + "&activityFrom=2000-01-01&activityTo=2099-12-31",
  );
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(page.getByLabel("Last activity from")).not.toHaveValue("");
  await expect(page.getByLabel("Last activity until")).not.toHaveValue("");
  await expect(page.getByText("No records found.")).toBeVisible();
  await page
    .getByRole("button", { name: "clear", exact: true })
    .first()
    .click();
  await expect(page.getByLabel("Last activity from")).toHaveValue("");
  await page.getByRole("button", { name: "Search" }).click();
  await expect(page).not.toHaveURL(/activityFrom=/);
  await expect(page).toHaveURL(/activityTo=/);
  await page.getByRole("button", { name: "Reset" }).click();
  await expect(page).not.toHaveURL(/activityTo=/);
  await expect(page.getByLabel("Last activity until")).toHaveValue("");
  await page.getByRole("searchbox", { name: "Filter results" }).fill(email);
  await page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /People/ })
    .click();
  await expect(row).toHaveCount(1);

  // The "never active" switch applies right away and replaces the range
  const never = page.getByRole("switch", { name: "Never active" });
  await never.check();
  await expect(page).toHaveURL(/activityNever=1/);
  await expect(page.getByLabel("Last activity from")).toBeDisabled();
  await expect(row).toHaveCount(1);
  await never.uncheck();
  await expect(page).not.toHaveURL(/activityNever=/);

  // Creation date range: the new user was created just now
  await page.goto(page.url() + "&createdFrom=2000-01-01");
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(page.getByLabel("Created from")).not.toHaveValue("");
  await expect(row).toHaveCount(1);
  await page.goto(page.url() + "&createdTo=2000-01-01");
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(page.getByText("No records found.")).toBeVisible();
  await page.getByRole("button", { name: "Reset" }).click();
  await expect(page).not.toHaveURL(/created(From|To)=/);
  await page.getByRole("searchbox", { name: "Filter results" }).fill(email);
  await page
    .getByRole("group", { name: "Account type" })
    .getByRole("button", { name: /People/ })
    .click();
  await expect(row).toHaveCount(1);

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
  await page.getByRole("searchbox", { name: "Filter results" }).fill(email);
  await expect(page.getByText("No records found.")).toBeVisible();

  // Reset clears the quick filter again
  await page.getByRole("button", { name: "Reset" }).click();
  await expect(
    page.getByRole("searchbox", { name: "Filter results" }),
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
  await expect(page.getByRole("heading", { name: "Edit user" })).toBeVisible();
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // A search without matches shows an empty state
  const noMatch = "no-match-" + Math.random().toString().substr(2);
  await searchBox.fill(noMatch);
  await expect(searchBox).toHaveValue(noMatch);
  await searchBox.press("Enter");
  await expect(page).toHaveURL(/admin\/search\/.+\/$/);
  await expect(page.getByText("No results.")).toBeVisible();
  await expect(
    page.getByText("Check the spelling or try a different search term."),
  ).toBeVisible();
});

test("crud role", async ({ page }) => {
  const name = "Role " + Math.random().toString().substr(2);

  // Navigate to "Roles"
  await page.getByRole("link", { name: "Roles" }).click();
  await expect(page).toHaveURL(/admin\/roles\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  // Add a new role
  await page.getByRole("link", { name: "Add" }).click();
  await expect(page).toHaveURL(/roles\/add\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByLabel("Name").fill(name);
  await page.getByLabel("Description").fill("E2E test role");

  // Grant full access to users and read access to groups
  const users = page.getByRole("group", { name: "Users", exact: true });
  await users.getByText("Full access").click();
  await expect(users.getByRole("radio", { name: "Full access" })).toBeChecked();
  const groups = page.getByRole("group", { name: "Groups", exact: true });
  await groups.getByText("Read only").click();
  await expect(groups.getByRole("radio", { name: "Read only" })).toBeChecked();
  await expect(page.getByText("2 of", { exact: false }).first()).toBeVisible();

  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record created.")).toBeVisible();
  await expect(page).toHaveURL(/roles\/[0-9a-f-]+\/?$/);
  await expect(page.getByText("Users: 0")).toBeVisible();

  // Find the role in the list via the search
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/roles\/$/);
  await page.getByRole("searchbox", { name: "Filter results" }).fill(name);
  const row = page.locator("tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("E2E test role");

  // Re-open the role and check the stored levels
  await row.click();
  await expect(page).toHaveURL(/roles\/[0-9a-f-]+\/?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(
    page
      .getByRole("group", { name: "Users", exact: true })
      .getByRole("radio", { name: "Full access" }),
  ).toBeChecked();

  // Delete the role
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/roles\/?$/);
  await page.getByRole("searchbox", { name: "Filter results" }).fill(name);
  await expect(page.getByText("No records found.")).toBeVisible();
});

test("crud attribute", async ({ page }) => {
  const name = "Attribute " + Math.random().toString().substr(2);

  await page.getByRole("link", { name: "Areas" }).click();
  await expect(page).toHaveURL(/admin\/locations\/$/);
  await page.getByRole("link", { name: "Attributes" }).click();
  await expect(page).toHaveURL(/admin\/attributes\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  await page.getByRole("link", { name: "Add" }).click();
  await expect(page).toHaveURL(/attributes\/add\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByLabel("Name").fill(name);
  const types = page.getByRole("radiogroup", { name: "Type" });
  await types.getByText("True / False", { exact: true }).click();
  await expect(
    page.getByRole("radio", { name: /True \/ False/ }),
  ).toBeChecked();
  await page.getByLabel("Areas", { exact: true }).check();
  await page.getByLabel("Spaces", { exact: true }).uncheck();

  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record created.")).toBeVisible();
  await expect(page).toHaveURL(/attributes\/[0-9a-f-]+\/?$/);

  // Find the attribute in the list via the search
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/attributes\/$/);
  await page.getByRole("searchbox", { name: "Filter results" }).fill(name);
  const row = page.locator("tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row).toContainText("True / False");
  await expect(row.locator("td").nth(2)).toHaveText("yes");
  await expect(row.locator("td").nth(3)).toHaveText("no");

  // Re-open the attribute and change the type
  await row.click();
  await expect(page).toHaveURL(/attributes\/[0-9a-f-]+\/?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(
    page.getByRole("radio", { name: /True \/ False/ }),
  ).toBeChecked();
  await expect(page.getByLabel("Areas", { exact: true })).toBeChecked();
  await page
    .getByRole("radiogroup", { name: "Type" })
    .getByText("Text", { exact: true })
    .click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  // Delete the attribute
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/attributes\/?$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await expect(page.getByText(name)).toHaveCount(0);
});

test("approvals page", async ({ page }) => {
  await page.goto(page.url().replace(/dashboard\/$/, "approvals/"));
  await expect(page).toHaveURL(/admin\/approvals\/$/);
  await expect(
    page.getByRole("heading", { name: "Approvals", exact: true }),
  ).toBeVisible();

  // Either the empty state or the list of pending requests is shown
  await expect(
    page
      .getByText("There are no booking requests waiting for your approval.")
      .or(page.getByText("# Records")),
  ).toBeVisible();

  // Toggle the email notification preference and restore it afterwards
  const notifySwitch = page.getByRole("switch", {
    name: "Notify me via email",
  });
  await expect(notifySwitch).toBeEnabled();
  const initial = await notifySwitch.isChecked();
  const isPreferenceSave = (res: { url(): string; request(): any }) =>
    res.url().includes("/approval_notifications") &&
    res.request().method() === "PUT";
  let saved = page.waitForResponse(isPreferenceSave);
  await notifySwitch.click();
  await expect(notifySwitch).toBeChecked({ checked: !initial });
  await saved;

  // The preference is persisted
  await page.reload();
  await expect(notifySwitch).toBeEnabled();
  await expect(notifySwitch).toBeChecked({ checked: !initial });

  saved = page.waitForResponse(isPreferenceSave);
  await notifySwitch.click();
  await expect(notifySwitch).toBeChecked({ checked: initial });
  await saved;
});

test("crud group with members", async ({ page }) => {
  const name = "Group " + Math.random().toString().substr(2);

  // Navigate to "Groups" and add a new group
  await page.getByRole("link", { name: "Groups" }).click();
  await expect(page).toHaveURL(/admin\/groups\/$/);
  await page.getByRole("link", { name: "Add", exact: true }).click();
  await expect(page).toHaveURL(/admin\/groups\/add\/$/);
  await expect(
    page.getByText("Save the group first to add members."),
  ).toBeVisible();

  // Save the group, which enables member management
  await page.getByLabel("Name").fill(name);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record created.")).toBeVisible();
  await expect(page).toHaveURL(/admin\/groups\/[0-9a-f-]{36}\/$/);
  await expect(page.getByText("This group has no members yet.")).toBeVisible();

  // Add the admin user as a member
  await page.getByPlaceholder("Search for user …").fill("admin@seatsurfing");
  await page.getByRole("option", { name: /admin@seatsurfing\.local/ }).click();
  await page.getByRole("button", { name: "Add", exact: true }).click();
  const member = page
    .getByRole("list", { name: "Members" })
    .getByRole("listitem")
    .filter({ hasText: "admin@seatsurfing.local" });
  await expect(member).toHaveCount(1);
  await expect(
    member.getByRole("link", { name: "Organization Admin" }),
  ).toBeVisible();

  // Remove the member again
  await member.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(page.getByText("This group has no members yet.")).toBeVisible();

  // Go back and find the group via the quick filter
  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/groups\/$/);
  await page.getByRole("searchbox", { name: "Filter results …" }).fill(name);
  const row = page.getByRole("row", { name: new RegExp(name) });
  await expect(row).toHaveCount(1);

  // Re-open and delete the group
  await row.click();
  await expect(page).toHaveURL(/admin\/groups\/[0-9a-f-]{36}\/$/);
  await page.getByRole("button", { name: "Delete" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();
  await expect(page).toHaveURL(/admin\/groups\/$/);
  await expect(page.getByRole("row", { name: new RegExp(name) })).toHaveCount(
    0,
  );
});

test("edit organization", async ({ page }) => {
  await page.getByRole("link", { name: "Settings" }).click();
  await expect(page).toHaveURL(/admin\/settings\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  await page.getByRole("button", { name: "Edit", exact: true }).click();
  await expect(page).toHaveURL(/admin\/settings\/org\/$/);
  await expect(page.getByText("Loading …")).not.toBeVisible();

  const nameInput = page.getByLabel("Name", { exact: true });
  const originalName = await nameInput.inputValue();
  const newName = "Org " + Math.random().toString().substr(2, 8);

  await nameInput.fill(newName);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();

  await page.getByRole("link", { name: "Back" }).click();
  await expect(page).toHaveURL(/admin\/settings\/$/);
  await expect(page.getByText(newName)).toBeVisible();

  // Restore the original name
  await page.getByRole("button", { name: "Edit", exact: true }).click();
  await expect(page.getByText("Loading …")).not.toBeVisible();
  await page.getByLabel("Name", { exact: true }).fill(originalName);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Record saved.")).toBeVisible();
});

test("auth provider requires client secret after token url change", async ({
  page,
}) => {
  const name = "Auth Provider " + Math.random().toString().substr(2);
  const hint = "Token URL changed – please enter the client secret again";

  try {
    await page.getByRole("link", { name: "Settings" }).click();
    await expect(page).toHaveURL(/admin\/settings\/$/);
    await expect(page.getByText("Loading …")).not.toBeVisible();
    await page.getByRole("tab", { name: "Auth providers" }).click();
    await page.getByRole("link", { name: "Add" }).click();
    await expect(page).toHaveURL(/auth-providers\/add\/$/);
    await expect(page.getByText("Loading …")).not.toBeVisible();

    // Create a provider from the Google template
    await page.getByRole("button", { name: "Google" }).click();
    await page.getByPlaceholder("Name", { exact: true }).fill(name);
    await page.getByPlaceholder("Client ID").fill("e2e-client");
    await page
      .getByPlaceholder("Client Secret", { exact: true })
      .fill("e2e-secret");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Record created.")).toBeVisible();
    await expect(page).toHaveURL(/auth-providers\/[0-9a-f-]+\/?$/);
    await expect(page.getByPlaceholder(hint)).toHaveCount(0);

    // Changing the token URL makes the client secret mandatory
    const tokenUrl = page.getByPlaceholder("https://...").nth(1);
    await tokenUrl.fill("https://oauth2.googleapis.com/token2");
    await expect(page.getByPlaceholder(hint)).toBeVisible();
    await expect(tokenUrl).toBeFocused();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByPlaceholder(hint)).toBeFocused();

    // Reverting the token URL makes it optional again
    await tokenUrl.fill("https://oauth2.googleapis.com/token");
    await expect(page.getByPlaceholder(hint)).toHaveCount(0);

    // Saving with a new secret succeeds
    await tokenUrl.fill("https://oauth2.googleapis.com/token2");
    await page.getByPlaceholder(hint).fill("e2e-secret-2");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Record saved.")).toBeVisible();
    await expect(page.getByPlaceholder(hint)).toHaveCount(0);

    // Delete the provider
    await page.getByRole("button", { name: "Delete" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "OK" }).click();
    await expect(page).toHaveURL(/admin\/settings\/?$/);
  } finally {
    await deleteAuthProvidersByName(page, name);
  }
});

test("auth provider templates configure email field and verification", async ({
  page,
}) => {
  const name = "Auth Provider " + Math.random().toString().substr(2);
  const emailField = page.locator("#authprovider-emailfield");
  const allowUnverified = page.getByRole("checkbox", {
    name: "Accept unverified email addresses",
  });

  try {
    await page.getByRole("link", { name: "Settings" }).click();
    await expect(page).toHaveURL(/admin\/settings\/$/);
    await expect(page.getByText("Loading …")).not.toBeVisible();
    await page.getByRole("tab", { name: "Auth providers" }).click();
    await page.getByRole("link", { name: "Add" }).click();
    await expect(page.getByText("Loading …")).not.toBeVisible();

    for (const template of ["Google", "Microsoft", "Okta", "Keycloak"]) {
      await page.getByRole("button", { name: template }).click();
      await expect(emailField).toHaveValue("email");
      // Keycloak reports accounts created by an administrator as unverified
      await expect(allowUnverified).toBeChecked({
        checked: template === "Keycloak",
      });
    }

    // The choice is saved with the provider
    await page.getByPlaceholder("Name", { exact: true }).fill(name);
    await page.getByPlaceholder("Client ID").fill("e2e-client");
    await page
      .getByPlaceholder("Client Secret", { exact: true })
      .fill("e2e-secret");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Record created.")).toBeVisible();
    await page.reload();
    await expect(allowUnverified).toBeChecked();
    await allowUnverified.uncheck();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Record saved.")).toBeVisible();
    await page.reload();
    await expect(allowUnverified).not.toBeChecked();
  } finally {
    await deleteAuthProvidersByName(page, name);
  }
});

test("dashboard users by bookings per week", async ({ page }) => {
  const heading = page.getByRole("heading", {
    name: "Users by bookings per week",
  });
  await expect(heading).toBeVisible();
  const panel = page.locator(".dashboard-panel").filter({ has: heading });

  // Switch the period and expect the chart to be reloaded for it
  const response = page.waitForResponse(
    /\/stats\/bookings-per-week\?period=lastMonth/,
  );
  await panel.getByRole("button", { name: "All time" }).click();
  await panel.getByText("Last month").click();
  expect((await response).status()).toBe(200);
  await expect(panel.getByRole("button", { name: "Last month" })).toBeVisible();

  // Switch to pie chart
  await panel.getByRole("button", { name: "Pie chart" }).click();
  await expect(
    panel.getByRole("button", { name: "Pie chart" }),
  ).toHaveAttribute("aria-pressed", "true");
});

test("dashboard bookings by duration", async ({ page }) => {
  const heading = page.getByRole("heading", { name: "Bookings by duration" });
  await expect(heading).toBeVisible();
  const panel = page.locator(".dashboard-panel").filter({ has: heading });

  // Switch the period and expect the chart to be reloaded for it
  const response = page.waitForResponse(
    /\/stats\/booking-duration\?period=lastWeek/,
  );
  await panel.getByRole("button", { name: "All time" }).click();
  await panel.getByText("Last week").click();
  expect((await response).status()).toBe(200);
  await expect(panel.getByRole("button", { name: "Last week" })).toBeVisible();

  // Switch to pie chart
  await panel.getByRole("button", { name: "Pie chart" }).click();
  await expect(
    panel.getByRole("button", { name: "Pie chart" }),
  ).toHaveAttribute("aria-pressed", "true");
});
