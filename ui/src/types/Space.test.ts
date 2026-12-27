import { describe, expect, it } from "vitest";
import Space from "./Space";

describe("space approvers", () => {
  it("round-trips mixed assignments without submitting read-only user details", () => {
    const space = new Space();
    const user = {
      id: "user-1",
      email: "approver@example.com",
      firstname: "Alex",
      lastname: "Example",
    };
    space.deserialize({
      approverGroupIds: ["group-1"],
      approverUserIds: [user.id],
      approverUsers: [user],
    });

    expect(space.approverUsers).toEqual([user]);
    expect(space.serialize()).toMatchObject({
      approverGroupIds: ["group-1"],
      approverUserIds: [user.id],
    });
    expect(space.serialize()).not.toHaveProperty("approverUsers");
  });

  it("preserves assignments in partial responses and accepts an explicit clear", () => {
    const space = new Space();
    space.approverUserIds = ["user-1", "user-2"];

    space.deserialize({ approvalRequired: true });
    expect(space.approverUserIds).toEqual(["user-1", "user-2"]);
    space.deserialize({ approverUserIds: null });
    expect(space.approverUserIds).toEqual(["user-1", "user-2"]);
    space.deserialize({ approverUserIds: [], approverUsers: [] });
    expect(space.serialize()).toHaveProperty("approverUserIds", []);
    expect(space.approverUsers).toEqual([]);
  });
});
