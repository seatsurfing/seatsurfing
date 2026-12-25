import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { NextRouter } from "next/router";
import RuntimeConfig from "@/components/RuntimeConfig";
import { TranslationFunc } from "@/components/withTranslation";
import { EditGroup } from "@/pages/admin/groups/[id]";
import Group from "@/types/Group";
import { ResponseCode } from "@/types/ErrorText";
import AjaxError from "@/util/AjaxError";

function makePage() {
  const push = vi.fn();
  const t = vi.fn((key: string) => key) as unknown as TranslationFunc;
  const page = new EditGroup({
    router: { push } as unknown as NextRouter,
    t,
  });
  vi.spyOn(page, "setState").mockImplementation(() => {});
  return { page, push };
}

describe("EditGroup deletion", () => {
  beforeEach(() => {
    RuntimeConfig.resetInfos();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("shows the public-booking approver error without navigating", async () => {
    const { page, push } = makePage();
    page.entity = {
      delete: vi
        .fn()
        .mockRejectedValue(
          new AjaxError(400, ResponseCode.GroupLastApproverPublicBooking),
        ),
    } as unknown as Group;

    await page.onDeleteConfirmed();

    expect(page.setState).toHaveBeenNthCalledWith(1, {
      showDeleteConfirm: false,
      error: "",
    });
    expect(page.setState).toHaveBeenLastCalledWith({
      error: "errorGroupLastApproverPublicBooking",
    });
    expect(push).not.toHaveBeenCalled();
  });

  it("shows the generic deletion error for other failures", async () => {
    const { page, push } = makePage();
    page.entity = {
      delete: vi.fn().mockRejectedValue(new Error("failed")),
    } as unknown as Group;

    await page.onDeleteConfirmed();

    expect(page.setState).toHaveBeenLastCalledWith({ error: "errorDelete" });
    expect(push).not.toHaveBeenCalled();
  });

  it("navigates to the group list after successful deletion", async () => {
    const { page, push } = makePage();
    page.entity = {
      delete: vi.fn().mockResolvedValue(undefined),
    } as unknown as Group;

    await page.onDeleteConfirmed();

    expect(push).toHaveBeenCalledWith("/admin/groups");
    expect(page.setState).toHaveBeenCalledTimes(1);
  });
});
