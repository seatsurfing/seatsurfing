import { test, expect } from "@playwright/test";
import {
  login,
  cancelAllBookings,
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
  await expect(page.getByText("Loading …")).not.toBeVisible();

  await cancelAllBookings(page);
});

test.describe("desktop floating controls", () => {
  test("map and list buttons switch the view and persist the choice", async ({
    page,
  }) => {
    const mapButton = page.getByRole("button", { name: "Map", exact: true });
    const listButton = page.getByRole("button", { name: "List", exact: true });
    await expect(mapButton).toHaveAttribute("aria-pressed", "true");
    await expect(listButton).toHaveAttribute("aria-pressed", "false");
    await expect(page.locator(".react-transform-wrapper")).toBeVisible();

    await listButton.click();
    await expect(listButton).toHaveAttribute("aria-pressed", "true");
    await expect(mapButton).toHaveAttribute("aria-pressed", "false");
    await expect(page.locator(".space-list")).toBeVisible();
    await expect
      .poll(() =>
        page.evaluate(() => window.localStorage.getItem("searchListView")),
      )
      .toBe("1");

    await mapButton.click();
    await expect(mapButton).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator(".react-transform-wrapper")).toBeVisible();
    await expect
      .poll(() =>
        page.evaluate(() => window.localStorage.getItem("searchListView")),
      )
      .toBe("0");
  });

  test("names button toggles booker names with a separator", async ({
    page,
  }) => {
    const showNames = await getSetting(page, "show_names");
    await setSetting(page, "show_names", "1");
    try {
      await page.reload();
      await expect(page.getByText("Loading …")).not.toBeVisible();

      const namesButton = page.getByRole("button", {
        name: "Names",
        exact: true,
      });
      await expect(namesButton).toBeVisible();
      await expect(namesButton).toHaveAttribute("aria-pressed", "false");
      await expect(page.locator(".floating-view-separator")).toBeVisible();

      await namesButton.click();
      await expect(namesButton).toHaveAttribute("aria-pressed", "true");
      await expect
        .poll(() =>
          page.evaluate(() => window.localStorage.getItem("searchBookerNames")),
        )
        .toBe("1");

      await namesButton.click();
      await expect(namesButton).toHaveAttribute("aria-pressed", "false");
      await expect
        .poll(() =>
          page.evaluate(() => window.localStorage.getItem("searchBookerNames")),
        )
        .toBe("0");

      // the names toggle is only offered on the map, not in the list view
      await page.getByRole("button", { name: "List", exact: true }).click();
      await expect(namesButton).toBeHidden();
      await expect(page.locator(".floating-view-separator")).toBeHidden();
    } finally {
      await setSetting(page, "show_names", showNames);
    }
  });

  test("names button is hidden when the show names feature is disabled", async ({
    page,
  }) => {
    const showNames = await getSetting(page, "show_names");
    await setSetting(page, "show_names", "0");
    try {
      await page.reload();
      await expect(page.getByText("Loading …")).not.toBeVisible();
      await expect(
        page.getByRole("button", { name: "Names", exact: true }),
      ).toBeHidden();
      await expect(page.locator(".floating-view-separator")).toBeHidden();
    } finally {
      await setSetting(page, "show_names", showNames);
    }
  });

  test("shows a dash between start and end time", async ({ page }) => {
    // the multi-day toggle only renders when bookings may span more than
    // 24h; the seeded default of max_booking_duration_hours is 12
    const maxDuration = await getSetting(page, "max_booking_duration_hours");
    await setSetting(page, "max_booking_duration_hours", "25");
    try {
      await page.reload();
      await expect(page.getByText("Loading …")).not.toBeVisible();

      const datetime = page.locator(".floating-control-datetime");
      // single-day mode: only the time row has a dash
      await expect(datetime.locator(".picker-dash")).toHaveCount(1);

      // multi-day mode adds a dash between the start and end date
      await page.locator("button[title='Multiple days']").click();
      await expect(datetime.locator(".picker-dash")).toHaveCount(2);
      await page.locator("button[title='Multiple days']").click();
      await expect(datetime.locator(".picker-dash")).toHaveCount(1);
    } finally {
      await setSetting(page, "max_booking_duration_hours", maxDuration);
    }
  });

  test("places the next-day button right of the time pickers", async ({
    page,
  }) => {
    // direct child of the one-liner, after the date and time rows
    await expect(
      page.locator(".floating-control-datetime-row > button[title='Next day']"),
    ).toBeVisible();
    await expect(
      page
        .locator(".floating-control-datetime .floating-selection-row")
        .first()
        .locator("button[title='Next day']"),
    ).toHaveCount(0);
  });

  test("places the location and date/time selectors at the top and the zoom controls at the bottom", async ({
    page,
  }) => {
    const viewport = page.viewportSize()!;
    // location selector lives in the top control row below the navbar
    const locationBox = await page.getByLabel("Select location").boundingBox();
    expect(locationBox).not.toBeNull();
    expect(locationBox!.y + locationBox!.height).toBeLessThan(
      viewport.height / 2,
    );
    // date/time selector is in the same top row
    const datetimeBox = await page
      .locator(".floating-control-datetime")
      .boundingBox();
    expect(datetimeBox).not.toBeNull();
    expect(datetimeBox!.y + datetimeBox!.height).toBeLessThan(
      viewport.height / 2,
    );
    // zoom controls moved to the lower left corner of the map
    const zoomBox = await page
      .getByRole("button", { name: "Zoom in" })
      .boundingBox();
    expect(zoomBox).not.toBeNull();
    expect(zoomBox!.y).toBeGreaterThan(viewport.height / 2);
    expect(zoomBox!.x).toBeLessThan(viewport.width / 2);
  });

  test("integrates the names toggle into the centered map legend", async ({
    page,
  }) => {
    const showNames = await getSetting(page, "show_names");
    await setSetting(page, "show_names", "1");
    try {
      await page.reload();
      await expect(page.getByText("Loading …")).not.toBeVisible();

      const legend = page.locator(".map-legend");
      await expect(legend).toBeVisible();
      await expect(
        legend.getByRole("button", { name: "Names", exact: true }),
      ).toBeVisible();
      // the map/list switch no longer carries the names toggle
      await expect(
        page
          .locator(".floating-control-view")
          .getByRole("button", { name: "Names", exact: true }),
      ).toHaveCount(0);

      // the legend floats in the lower middle of the map
      const viewport = page.viewportSize()!;
      const legendBox = await legend.boundingBox();
      expect(legendBox).not.toBeNull();
      expect(legendBox!.y).toBeGreaterThan(viewport.height / 2);
      const centerX = legendBox!.x + legendBox!.width / 2;
      expect(Math.abs(centerX - viewport.width / 2)).toBeLessThan(40);
    } finally {
      await setSetting(page, "show_names", showNames);
    }
  });

  test("expands the date/time panel to full width when the one-liner does not fit", async ({
    page,
  }) => {
    // the multi-day toggle only renders when bookings may span more than
    // 24h; the seeded default of max_booking_duration_hours is 12
    const maxDuration = await getSetting(page, "max_booking_duration_hours");
    await setSetting(page, "max_booking_duration_hours", "25");
    try {
      await page.reload();
      await expect(page.getByText("Loading …")).not.toBeVisible();

      // default viewport (1280px): the single-day one-liner still fits
      // next to the other panels
      await expect(
        page.locator(".floating-control-datetime-row.compact"),
      ).toHaveCount(0);

      // two date pickers need more room: the date/time panel spans the
      // full width and the location selector and map/list switch move
      // below it
      await page.locator("button[title='Multiple days']").click();
      await expect(
        page.locator(".floating-control-datetime-row.compact"),
      ).toBeVisible();

      const viewport = page.viewportSize()!;
      const datetimeBox = await page
        .locator(".floating-control-datetime")
        .boundingBox();
      expect(datetimeBox).not.toBeNull();
      expect(datetimeBox!.width).toBeGreaterThan(viewport.width - 40);

      const locationBox = await page
        .getByLabel("Select location")
        .boundingBox();
      expect(locationBox).not.toBeNull();
      expect(locationBox!.y).toBeGreaterThan(
        datetimeBox!.y + datetimeBox!.height,
      );
    } finally {
      await setSetting(page, "max_booking_duration_hours", maxDuration);
    }
  });

  test("places the map/list switch at the top right and the minimap at the lower right", async ({
    page,
  }) => {
    const viewport = page.viewportSize()!;

    const viewBox = await page.locator(".floating-control-view").boundingBox();
    expect(viewBox).not.toBeNull();
    expect(viewBox!.y + viewBox!.height).toBeLessThan(viewport.height / 2);
    expect(viewBox!.x).toBeGreaterThan(viewport.width / 2);

    const minimap = page.locator(".map-minimap");
    await expect(minimap).toBeVisible();
    const minimapBox = await minimap.boundingBox();
    expect(minimapBox).not.toBeNull();
    expect(minimapBox!.y).toBeGreaterThan(viewport.height / 2);
    expect(minimapBox!.x).toBeGreaterThan(viewport.width / 2);

    // glass style like the floating control panels
    const backdrop = await minimap.evaluate(
      (el) => getComputedStyle(el).backdropFilter,
    );
    expect(backdrop).toContain("blur");
  });
});

test.describe("mobile bottom panel", () => {
  test.beforeEach(async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.reload();
    await expect(page.getByText("Loading …")).not.toBeVisible();
  });

  test("renders date and time on separate rows", async ({ page }) => {
    const rows = page.locator(
      ".floating-control-datetime .floating-selection-row",
    );
    await expect(rows).toHaveCount(2);
    // date row: calendar icon and the next-day button inline. Assert the
    // svg itself - the <title> child of an svg icon has no layout box and
    // is never "visible" to Playwright.
    await expect(
      rows.nth(0).locator('svg:has(title:text-is("Date"))'),
    ).toBeVisible();
    await expect(rows.nth(0).locator("button[title='Next day']")).toBeVisible();
    // time row: clock icon and the dash between start and end time
    await expect(
      rows.nth(1).locator('svg:has(title:text-is("Time"))'),
    ).toBeVisible();
    await expect(rows.nth(1).locator(".picker-dash")).toBeVisible();
    // nothing appended after the two rows
    await expect(
      page.locator(".floating-control-datetime-row > button"),
    ).toHaveCount(0);

    // all buttons are grouped at the right edge like the location
    // selector buttons: the date row's button group ends where the row
    // ends, and the view buttons are right-aligned
    const rowBox = await rows.nth(0).boundingBox();
    const buttonsBox = await rows
      .nth(0)
      .locator(":scope > .ms-auto")
      .boundingBox();
    expect(rowBox).not.toBeNull();
    expect(buttonsBox).not.toBeNull();
    expect(
      Math.abs(buttonsBox!.x + buttonsBox!.width - (rowBox!.x + rowBox!.width)),
    ).toBeLessThan(2);
    const viewButtons = page.locator(".floating-view-buttons");
    const viewButtonsBox = await viewButtons.boundingBox();
    const firstViewButtonBox = await viewButtons
      .locator(":scope > *")
      .first()
      .boundingBox();
    const lastViewButtonBox = await viewButtons
      .locator(":scope > *")
      .last()
      .boundingBox();
    expect(viewButtonsBox).not.toBeNull();
    expect(firstViewButtonBox).not.toBeNull();
    expect(lastViewButtonBox).not.toBeNull();
    expect(
      Math.abs(
        lastViewButtonBox!.x +
          lastViewButtonBox!.width -
          (viewButtonsBox!.x + viewButtonsBox!.width),
      ),
    ).toBeLessThan(2);
    expect(firstViewButtonBox!.x).toBeGreaterThan(viewButtonsBox!.x);
  });

  test("handle tap toggles the collapsed state", async ({ page }) => {
    const panel = page.locator(".search-floating-controls-row");
    const handle = page.getByRole("button", { name: "Toggle controls" });
    await expect(handle).toBeVisible();
    await expect(handle).toHaveAttribute("aria-expanded", "true");
    await expect(panel).not.toHaveClass(/collapsed/);

    await handle.click();
    await expect(panel).toHaveClass(/collapsed/);
    await expect(handle).toHaveAttribute("aria-expanded", "false");

    await handle.click();
    await expect(panel).not.toHaveClass(/collapsed/);
    await expect(handle).toHaveAttribute("aria-expanded", "true");
  });

  test("handle drag down collapses the panel", async ({ page }) => {
    const panel = page.locator(".search-floating-controls-row");
    const handle = page.getByRole("button", { name: "Toggle controls" });
    const handleBox = await handle.boundingBox();
    expect(handleBox).not.toBeNull();

    // drag from the handle to the bottom of the viewport (past halfway)
    await page.mouse.move(
      handleBox!.x + handleBox!.width / 2,
      handleBox!.y + handleBox!.height / 2,
    );
    await page.mouse.down();
    await page.mouse.move(handleBox!.x + handleBox!.width / 2, 840, {
      steps: 10,
    });
    await page.mouse.up();
    await expect(panel).toHaveClass(/collapsed/);
  });
});
