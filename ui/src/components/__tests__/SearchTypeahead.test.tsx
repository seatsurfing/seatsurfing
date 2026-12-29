import React, { act } from "react";
import { createRoot, Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import GroupSearchTypeahead from "../GroupSearchTypeahead";
import UserSearchTypeahead from "../UserSearchTypeahead";
import Search from "@/types/Search";

vi.mock("@/components/ProfilePicture", () => ({ default: () => null }));

const user = {
  id: "user-1",
  email: "alex@example.com",
  firstname: "Alex",
  lastname: "Example",
};
const group = { id: "group-1", name: "Approvers", userCount: 2 };

describe("search selection identity", () => {
  let container: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    vi.useFakeTimers();
    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.useRealTimers();
  });

  async function search(query = "server-side match") {
    const input = container.querySelector<HTMLInputElement>(
      'input[role="combobox"]',
    )!;
    await act(async () => {
      input.focus();
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        "value",
      )!.set!.call(input, query);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(250);
    });
  }

  function options() {
    return Array.from(
      container.querySelectorAll<HTMLElement>('[role="option"]'),
    );
  }

  for (const kind of ["users", "groups"] as const) {
    const Component =
      kind === "users" ? UserSearchTypeahead : GroupSearchTypeahead;
    const selected = kind === "users" ? user : group;
    // Search results can have updated display fields or fewer fields than the
    // selected entity. Identity must not depend on object equality or labels.
    const repeated =
      kind === "users"
        ? { ...user, firstname: "Updated" }
        : { id: group.id, name: "Renamed approvers" };
    const other =
      kind === "users"
        ? { ...user, id: "user-2", email: "other@example.com" }
        : { ...group, id: "group-2" };
    const label = kind === "users" ? "other@example.com" : group.name;

    it(`hides selected ${kind} by ID while retaining other server matches`, async () => {
      vi.spyOn(Search, "search").mockResolvedValue({
        [kind]: [repeated, other],
      } as unknown as Search);
      await act(async () => {
        root.render(
          <Component
            t={(key) => key}
            id="picker"
            multiple
            defaultSelected={[selected]}
            onChange={vi.fn()}
          />,
        );
      });

      await search();

      expect(options()).toHaveLength(1);
      expect(options()[0].textContent).toContain(label);
    });

    it(`allows removed ${kind} to be selected again`, async () => {
      vi.spyOn(Search, "search").mockResolvedValue({
        [kind]: [selected],
      } as unknown as Search);
      const onChange = vi.fn();
      await act(async () => {
        root.render(
          <Component
            t={(key) => key}
            id="picker"
            multiple
            onChange={onChange}
          />,
        );
      });
      await search();
      await act(async () => options()[0].click());
      expect(onChange).toHaveBeenLastCalledWith([selected]);

      await search("another search");
      expect(options().map((option) => option.textContent)).toEqual([
        "No matches found.",
      ]);

      await act(async () => {
        container
          .querySelector<HTMLButtonElement>('button[aria-label="Remove"]')!
          .click();
      });
      expect(onChange).toHaveBeenLastCalledWith([]);
      await search("search after removal");
      expect(options()).toHaveLength(1);
      await act(async () => options()[0].click());
      expect(onChange).toHaveBeenLastCalledWith([selected]);
    });
  }

  it("supports email-only controlled user selections without hiding other users", async () => {
    const other = { ...user, id: "user-2", email: "other@example.com" };
    vi.spyOn(Search, "search").mockResolvedValue({
      users: [user, other],
    } as unknown as Search);
    await act(async () => {
      root.render(
        <UserSearchTypeahead
          t={(key) => key}
          id="picker"
          multiple
          selected={[{ email: "ALEX@example.com" }]}
          onChange={vi.fn()}
        />,
      );
    });

    await search();

    expect(options()).toHaveLength(1);
    expect(options()[0].textContent).toContain(other.email);
  });

  it("preserves single-user replacement and clearing with a custom search", async () => {
    const other = { ...user, id: "user-2", email: "other@example.com" };
    const picker = React.createRef<UserSearchTypeahead>();
    const onChange = vi.fn();
    const searchFn = vi.fn().mockResolvedValue([user, other]);
    await act(async () => {
      root.render(
        <UserSearchTypeahead
          ref={picker}
          t={(key) => key}
          id="picker"
          multiple={false}
          defaultSelected={[user]}
          onChange={onChange}
          searchFn={searchFn}
        />,
      );
    });

    await search();
    expect(searchFn).toHaveBeenCalledWith("server-side match");
    expect(options()).toHaveLength(2);
    await act(async () => options()[1].click());
    expect(onChange).toHaveBeenLastCalledWith([other]);
    await act(async () => picker.current!.clear());
    expect(
      container.querySelector<HTMLInputElement>('input[role="combobox"]')!
        .value,
    ).toBe("");
  });
});
