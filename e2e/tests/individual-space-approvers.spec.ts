import { expect, test } from "@playwright/test";
import { createUser, login } from "../util/helper";

const uiURL = process.env.UI_URL || "http://localhost:8080";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.setItem("mfaEncouragementDismissed", "1");
  });
  await login(page, "admin@seatsurfing.local", "Sea!surf1ng");
  await expect(page).toHaveURL(/search\/(\?.*)?$/);
});

test("an individual space approver handles a booking and assignments survive editing", async ({
  page,
  browser,
}) => {
  test.setTimeout(90_000);
  const suffix = `${Date.now()}-${test.info().project.name}`;
  const approverEmail = `approver-${suffix}@example.com`;
  const bookerEmail = `booker-${suffix}@example.com`;
  const spaceName = `Approval space ${suffix}`;
  const adminToken = await page.evaluate(() =>
    localStorage.getItem("accessToken"),
  );
  const headers = { Authorization: `Bearer ${adminToken}` };
  const users: string[] = [];
  let roleID = "";
  let groupID = "";
  let locationID = "";
  const bookerContext = await browser.newContext({
    timezoneId: "Europe/Berlin",
  });
  const approverContext = await browser.newContext({
    timezoneId: "Europe/Berlin",
  });
  for (const context of [bookerContext, approverContext]) {
    await context.addInitScript(() => {
      window.localStorage.setItem("mfaEncouragementDismissed", "1");
    });
  }

  try {
    const approverID = await createUser(
      page,
      approverEmail,
      "Individual",
      "Approver",
    );
    users.push(approverID);
    users.push(await createUser(page, bookerEmail, "Booking", "Requester"));
    const roleResponse = await page.request.post(`${uiURL}/role/`, {
      headers,
      data: {
        name: `Limited approver ${suffix}`,
        permissions: { approvals: 20 },
      },
    });
    expect(roleResponse.status()).toBe(201);
    roleID = roleResponse.headers()["x-object-id"];
    const assignmentResponse = await page.request.put(
      `${uiURL}/user/${approverID}/roles`,
      {
        headers,
        data: { roleIds: [roleID] },
      },
    );
    expect(assignmentResponse.status()).toBe(204);

    const locationResponse = await page.request.post(`${uiURL}/location/`, {
      headers,
      data: {
        name: `Approval area ${suffix}`,
        enabled: true,
        timezone: "Europe/Berlin",
        mapType: "designed",
        mapScale: 1,
      },
    });
    expect(locationResponse.status()).toBe(201);
    locationID = locationResponse.headers()["x-object-id"];
    const planResponse = await page.request.post(
      `${uiURL}/location/${locationID}/floorplan-design`,
      {
        headers,
        data: { designData: JSON.stringify({ version: 1, elements: [] }) },
      },
    );
    expect(planResponse.status()).toBe(204);
    const spaceResponse = await page.request.post(
      `${uiURL}/location/${locationID}/space/`,
      {
        headers,
        data: {
          name: spaceName,
          enabled: true,
          x: 20,
          y: 20,
          width: 100,
          height: 100,
          shape: "rect",
          fontSize: "normal",
        },
      },
    );
    expect(spaceResponse.status()).toBe(201);
    const spaceID = spaceResponse.headers()["x-object-id"];
    const spaceURL = `${uiURL}/location/${locationID}/space/${spaceID}`;

    // Configure the direct assignment through the existing space editor.
    await page.goto(`${uiURL}/ui/admin/locations/${locationID}/`);
    await page.getByRole("cell", { name: spaceName, exact: true }).click();
    const editor = page.getByRole("dialog");
    const expectSelectedExcluded = async (
      label: string,
      query: string,
      resultKey: "users" | "groups",
      id: string,
    ) => {
      const input = editor.getByRole("combobox", { name: label });
      const searchResponse = page.waitForResponse((response) => {
        const url = new URL(response.url());
        return (
          url.pathname === "/search/" && url.searchParams.get("query") === query
        );
      });
      await input.fill(query);
      const result = await (await searchResponse).json();
      expect(
        result[resultKey].some((entity: { id: string }) => entity.id === id),
      ).toBe(true);
      await expect(editor.getByText("No matches found.")).toBeVisible();
      await expect(
        editor.getByRole("option").filter({ hasText: query }),
      ).toHaveCount(0);
      await input.clear();
    };
    await expect(
      editor.getByRole("combobox", { name: "Approver groups" }),
    ).toBeVisible();
    await editor
      .getByRole("combobox", { name: "Individual approvers" })
      .fill(approverEmail);
    await editor.getByRole("option").filter({ hasText: approverEmail }).click();
    await editor.getByRole("button", { name: "OK", exact: true }).click();
    await expect(editor).toBeHidden();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Record saved.")).toBeVisible();

    await page.reload();
    await page.getByRole("cell", { name: spaceName, exact: true }).click();
    await expect(editor.getByText(approverEmail)).toBeVisible();
    await expectSelectedExcluded(
      "Individual approvers",
      approverEmail,
      "users",
      approverID,
    );
    await editor.getByRole("button", { name: "OK", exact: true }).click();
    const saved = await (await page.request.get(spaceURL, { headers })).json();
    expect(saved.approverUserIds).toEqual([approverID]);
    expect(saved.approverGroupIds || []).toEqual([]);

    // Another user requests the space. Direct assignment must require approval.
    const bookerPage = await bookerContext.newPage();
    await login(bookerPage, bookerEmail, "Sea!surf1ng-E2E");
    await bookerPage
      .getByLabel("New password", { exact: true })
      .fill("Sea!surf1ng-Requester");
    await bookerPage.getByRole("button", { name: "Save", exact: true }).click();
    await expect(bookerPage).toHaveURL(/search\/(\?.*)?$/);
    const day = new Date();
    day.setDate(day.getDate() + 2);
    const date = `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, "0")}-${String(day.getDate()).padStart(2, "0")}`;
    await bookerPage.goto(
      `${uiURL}/ui/search/?lid=${locationID}&sid=${spaceID}&enter=${date}T10:00&leave=${date}T11:00`,
    );
    await expect(
      bookerPage.getByRole("dialog").getByText("Book a space"),
    ).toBeVisible();
    const creation = bookerPage.waitForResponse(
      (response) =>
        response.url() === `${uiURL}/booking/` &&
        response.request().method() === "POST",
    );
    await bookerPage.getByRole("button", { name: "Confirm booking" }).click();
    const created = await creation;
    expect(created.status()).toBe(201);
    const bookingID = created.headers()["x-object-id"];
    await expect(
      bookerPage
        .getByRole("dialog")
        .getByText("Your booking needs to be confirmed first."),
    ).toBeVisible();

    // The user has only limited approval permission, with no group membership.
    const approverPage = await approverContext.newPage();
    await login(approverPage, approverEmail, "Sea!surf1ng-E2E");
    await approverPage
      .getByLabel("New password", { exact: true })
      .fill("Sea!surf1ng-Approver");
    await approverPage
      .getByRole("button", { name: "Save", exact: true })
      .click();
    await expect(approverPage).toHaveURL(/search\/(\?.*)?$/);
    await approverPage.goto(`${uiURL}/ui/admin/approvals/`);
    const approvalRow = approverPage
      .getByRole("row")
      .filter({ hasText: spaceName });
    await expect(approvalRow).toHaveCount(1);
    await approvalRow
      .getByRole("button", { name: "Approve", exact: true })
      .click();
    await expect(approvalRow).toHaveCount(0);
    const approved = await (
      await page.request.get(`${uiURL}/booking/${bookingID}`, { headers })
    ).json();
    expect(approved.approved).toBe(true);

    // Groups are also unique, including after saved entities are reloaded.
    const groupName = `Approver group ${suffix}`;
    const groupResponse = await page.request.post(`${uiURL}/group/`, {
      headers,
      data: { name: groupName },
    });
    expect(groupResponse.status()).toBe(201);
    groupID = groupResponse.headers()["x-object-id"];
    await page.getByRole("cell", { name: spaceName, exact: true }).click();
    await editor
      .getByRole("combobox", { name: "Approver groups" })
      .fill(groupName);
    await editor.getByRole("option").filter({ hasText: groupName }).click();
    await editor.getByRole("button", { name: "OK", exact: true }).click();
    await expect(editor).toBeHidden();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Record saved.")).toBeVisible();
    await page.reload();
    await page.getByRole("cell", { name: spaceName, exact: true }).click();
    await expectSelectedExcluded(
      "Approver groups",
      groupName,
      "groups",
      groupID,
    );
    const mixed = await (await page.request.get(spaceURL, { headers })).json();
    expect(mixed.approverGroupIds).toEqual([groupID]);
    expect(mixed.approverUserIds).toEqual([approverID]);

    // Clearing both sources is also persisted after reload.
    const removeButtons = editor.getByRole("button", {
      name: "Remove",
      exact: true,
    });
    await expect(removeButtons).toHaveCount(2);
    await removeButtons.first().click();
    await removeButtons.first().click();
    await editor.getByRole("button", { name: "OK", exact: true }).click();
    await expect(editor).toBeHidden();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Record saved.")).toBeVisible();
    await page.reload();
    await page.getByRole("cell", { name: spaceName, exact: true }).click();
    await expect(editor.getByText(approverEmail)).toHaveCount(0);
    await expect(editor.getByText(groupName)).toHaveCount(0);
    const cleared = await (
      await page.request.get(spaceURL, { headers })
    ).json();
    expect(cleared.approverUserIds).toEqual([]);
    expect(cleared.approverGroupIds || []).toEqual([]);
  } finally {
    await bookerContext.close();
    await approverContext.close();
    if (locationID)
      await page.request.delete(`${uiURL}/location/${locationID}`, { headers });
    if (groupID)
      await page.request.delete(`${uiURL}/group/${groupID}`, { headers });
    for (const id of users)
      await page.request.delete(`${uiURL}/user/${id}`, { headers });
    if (roleID)
      await page.request.delete(`${uiURL}/role/${roleID}`, { headers });
  }
});
