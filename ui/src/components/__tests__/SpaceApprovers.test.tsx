import { beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("@/components/withTranslation", () => ({
  withTranslation: (component: any) => component,
}));
vi.mock("@/components/withReadyRouter", () => ({
  default: (component: any) => component,
}));
vi.mock("@/components/withPermission", () => ({
  default: (component: any) => component,
}));
vi.mock("@/components/RuntimeConfig", () => ({
  default: {
    INFOS: { featureGroups: true },
    getLanguage: () => "en-GB",
  },
}));
vi.mock("@/components/FullLayout", () => ({ default: () => null }));
vi.mock("@/components/FloorPlanDesigner", () => ({
  default: () => null,
  EMPTY_FLOOR_PLAN_DESIGN: "",
}));

import EditLocation from "@/pages/admin/locations/[id]";
import RuntimeConfig from "@/components/RuntimeConfig";
import Space from "@/types/Space";

const user = {
  id: "user-1",
  email: "approver@example.com",
  firstname: "Alex",
  lastname: "Example",
};

describe("individual approvers in the space editor", () => {
  let editor: any;

  beforeEach(() => {
    vi.restoreAllMocks();
    RuntimeConfig.INFOS.featureGroups = true;
    editor = new (EditLocation as any)({
      t: (key: string) => key,
      router: { query: {} },
    });
    editor.setState = (patch: any) => {
      editor.state = { ...editor.state, ...patch };
    };
    editor.entity.id = "location-1";
  });

  function loadSpace() {
    const space = new Space();
    space.id = "space-1";
    space.approverUserIds = [user.id];
    space.approverUsers = [user];
    const state = editor.newSpaceState(space);
    editor.state.spaces = [state];
    editor.state.selectedSpace = 0;
    return state;
  }

  it("hydrates selected users from space details without a user-management request", () => {
    expect(loadSpace().userApprovers).toEqual([user]);
  });

  it("preserves direct assignments when the feature controls are disabled", async () => {
    loadSpace();
    RuntimeConfig.INFOS.featureGroups = false;
    const save = vi.spyOn(Space, "bulkUpdate").mockResolvedValue({
      creates: [],
      updates: [{ id: "space-1", success: true }],
      deletes: [],
    } as any);

    await editor.saveSpaces();

    expect(save.mock.calls[0][2][0].serialize()).toHaveProperty(
      "approverUserIds",
      [user.id],
    );
  });

  it("submits an explicit empty selection when removing the last individual", async () => {
    loadSpace();
    editor.onUserApproversSearchSelected([]);
    const save = vi.spyOn(Space, "bulkUpdate").mockResolvedValue({
      creates: [],
      updates: [{ id: "space-1", success: true }],
      deletes: [],
    } as any);

    await editor.saveSpaces();

    expect(save.mock.calls[0][2][0].serialize()).toHaveProperty(
      "approverUserIds",
      [],
    );
  });

  it("keeps rejected changes pending and does not report a failed configuration as saved", async () => {
    const state = loadSpace();
    const created = editor.newSpaceState();
    editor.state.spaces.push(created);
    vi.spyOn(Space, "bulkUpdate").mockResolvedValue({
      creates: [{ id: "new-space", success: true }],
      updates: [{ id: "space-1", success: false }],
      deletes: [],
    } as any);

    await expect(editor.saveSpaces()).rejects.toThrow();

    expect(state.changed).toBe(true);
    expect(state.userApprovers).toEqual([user]);
    expect(created.id).toBe("new-space");
    expect(created.changed).toBe(false);
  });
});
