import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import React from "react";
import { createRoot, Root } from "react-dom/client";
import { act } from "react";

// ---------------------------------------------------------------------------
// Mocks
// ---------------------------------------------------------------------------

vi.mock("next-export-i18n", () => ({
  useTranslation: () => ({ t: (key: string) => key }),
  useSelectedLanguage: () => ({ lang: "en" }),
}));

// Render react-bootstrap components as plain containers, except form controls
// which render as inputs so their values can be inspected.
vi.mock("react-bootstrap", () => {
  const stub = ({ children }: any) =>
    React.createElement("div", null, children);
  const Form = Object.assign(
    ({ hidden, children }: any) =>
      React.createElement("form", { hidden }, children),
    {
      Check: () => null,
      Control: ({ id, value, onChange, disabled }: any) =>
        React.createElement("input", {
          id,
          value: value ?? "",
          disabled,
          onChange: onChange ?? (() => {}),
        }),
      Group: stub,
      Label: stub,
      Select: ({ id, value, onChange, disabled, children }: any) =>
        React.createElement(
          "select",
          {
            id,
            value: value ?? "",
            disabled,
            onChange: onChange ?? (() => {}),
          },
          children,
        ),
      Text: stub,
    },
  );
  const Modal = Object.assign(
    ({ show, onHide, children }: any) =>
      show
        ? React.createElement(
            "div",
            { "data-testid": "modal" },
            React.createElement("button", {
              "data-testid": "modal-close",
              onClick: onHide,
            }),
            children,
          )
        : null,
    { Body: stub, Footer: stub, Header: stub, Title: stub },
  );
  let selectTab: (key: string) => void = () => {};
  const Nav = Object.assign(
    ({ onSelect, children }: any) => {
      selectTab = onSelect;
      return React.createElement("div", null, children);
    },
    {
      Item: ({ hidden, children }: any) =>
        React.createElement("div", { hidden }, children),
      Link: ({ eventKey }: any) =>
        React.createElement("button", {
          "data-testid": "tab-" + eventKey,
          onClick: () => selectTab(eventKey),
        }),
    },
  );
  return {
    Alert: stub,
    Button: ({ children, onClick, disabled, ...rest }: any) =>
      React.createElement(
        "button",
        { onClick, disabled, "aria-label": rest["aria-label"] },
        children,
      ),
    ButtonGroup: stub,
    Card: Object.assign(stub, { Body: stub, Footer: stub }),
    InputGroup: stub,
    Form,
    Modal,
    Nav,
    OverlayTrigger: stub,
    Tooltip: stub,
  };
});

vi.mock("@/components/DateTimePicker", () => ({ default: () => null }));
vi.mock("@/components/TotpSettings", () => ({ default: () => null }));
vi.mock("@/components/PasskeySettings", () => ({ default: () => null }));
vi.mock("@/components/SaveButton", () => ({
  default: ({ onClick, disabled }: any) =>
    React.createElement("button", { onClick, disabled }, "save"),
}));
vi.mock("@/components/form/UrlInput", () => ({
  default: ({ id, value, onChange, disabled }: any) =>
    React.createElement("input", {
      id,
      value: value ?? "",
      onChange,
      disabled,
    }),
}));
vi.mock("@/components/ReloadModal", () => ({ default: () => null }));
vi.mock("@/components/WeekdaySelection", () => ({ default: () => null }));

import PreferencesModal from "../PreferencesModal";
import UserPreference from "@/types/UserPreference";
import Location from "@/types/Location";
import Session from "@/types/Session";
import Ajax from "@/util/Ajax";
import RuntimeConfig from "@/components/RuntimeConfig";
import JwtDecoder from "@/util/JwtDecoder";

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function deferred<T>() {
  let resolve!: (v: T) => void;
  const promise = new Promise<T>((r) => (resolve = r));
  return { promise, resolve };
}

function prefs(enterTime: string): UserPreference[] {
  return [new UserPreference(UserPreference.PREF_ENTER_TIME, enterTime)];
}

describe("PreferencesModal", () => {
  let container: HTMLDivElement;
  let root: Root;
  let prefLoads: ReturnType<typeof deferred<UserPreference[]>>[];
  let locationLoads: ReturnType<typeof deferred<Location[]>>[];
  let sessionLoads: ReturnType<typeof deferred<Session[]>>[];

  let onHide: ReturnType<typeof vi.fn>;

  const render = (show: boolean, initialTab?: string) =>
    act(() => {
      root.render(
        React.createElement(PreferencesModal as any, {
          show,
          onHide,
          initialTab,
        }),
      );
    });

  const click = (testId: string) =>
    act(() => {
      (
        container.querySelector(`[data-testid="${testId}"]`) as HTMLElement
      ).click();
    });

  const isShown = (testId: string) =>
    container.querySelector(`[data-testid="${testId}"]`) !== null;

  const findButton = (label: string) =>
    Array.from(container.querySelectorAll("button")).find(
      (b) => (b.getAttribute("aria-label") ?? b.textContent) === label,
    );

  const clickButton = (label: string) =>
    act(() => {
      findButton(label)!.click();
    });

  const changeEnterTime = (value: string) =>
    act(() => {
      const select = container.querySelector("#enterTime") as HTMLSelectElement;
      select.value = value;
      select.dispatchEvent(new Event("change", { bubbles: true }));
    });

  const typeInto = (id: string, value: string) =>
    act(() => {
      const input = container.querySelector("#" + id) as HTMLInputElement;
      Object.getOwnPropertyDescriptor(
        HTMLInputElement.prototype,
        "value",
      )!.set!.call(input, value);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });

  const resolveCaldavLoad = async () => {
    await act(async () => {
      prefLoads[0].resolve([
        new UserPreference(UserPreference.PREF_CALDAV_URL, "https://dav"),
        new UserPreference(UserPreference.PREF_CALDAV_USER, "u"),
        new UserPreference(UserPreference.PREF_CALDAV_PATH, "/cal/old"),
      ]);
      locationLoads[0].resolve([]);
      sessionLoads[0].resolve([]);
    });
  };

  const fillNewCaldavConnection = () => {
    clickButton("change");
    typeInto("caldavUrl", "https://dav2");
    typeInto("caldavUser", "u2");
    typeInto("caldavPass", "secret");
  };

  const enterTimeValue = () =>
    (container.querySelector("#enterTime") as HTMLInputElement | null)?.value;

  const isLoading = () =>
    container.querySelector('[aria-label="loading"]') !== null;

  beforeEach(() => {
    onHide = vi.fn();
    prefLoads = [];
    locationLoads = [];
    sessionLoads = [];
    vi.spyOn(UserPreference, "list").mockImplementation(() => {
      const d = deferred<UserPreference[]>();
      prefLoads.push(d);
      return d.promise;
    });
    vi.spyOn(Location, "list").mockImplementation(() => {
      const d = deferred<Location[]>();
      locationLoads.push(d);
      return d.promise;
    });
    vi.spyOn(Session, "list").mockImplementation(() => {
      const d = deferred<Session[]>();
      sessionLoads.push(d);
      return d.promise;
    });
    vi.spyOn(Ajax.PERSISTER, "readCredentialsFromLocalStorage").mockReturnValue(
      { accessToken: "x" } as any,
    );
    vi.spyOn(JwtDecoder, "getPayload").mockReturnValue({ sid: "s1" } as any);

    container = document.createElement("div");
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(() => {
    act(() => root.unmount());
    document.body.removeChild(container);
    vi.restoreAllMocks();
    RuntimeConfig.EMBEDDED = false;
    RuntimeConfig.INFOS.idpLogin = false;
  });

  const isTabHidden = (tab: string) =>
    container
      .querySelector(`[data-testid="tab-${tab}"]`)!
      .closest("[hidden]") !== null;

  const resolveLoad = async (i: number, enterTime: string) => {
    await act(async () => {
      prefLoads[i].resolve(prefs(enterTime));
      locationLoads[i].resolve([]);
      sessionLoads[i].resolve([]);
    });
  };

  it("shows the security tab when not embedded", async () => {
    render(true, "security");
    await resolveLoad(0, "2");
    expect(isTabHidden("security")).toBe(false);
    expect(
      container.querySelector("#enterTime")!.closest("[hidden]"),
    ).not.toBeNull();
  });

  it.each([false, true])(
    "hides the security tabs when embedded (idpLogin: %s)",
    async (idpLogin) => {
      RuntimeConfig.EMBEDDED = true;
      RuntimeConfig.INFOS.idpLogin = idpLogin;
      vi.spyOn(
        Ajax.PERSISTER,
        "readCredentialsFromLocalStorage",
      ).mockReturnValue({
        accessToken: "x",
        profilePageUrl: "https://idp.example.com",
      } as any);
      render(true, "security");
      await resolveLoad(0, "2");
      expect(isTabHidden("security")).toBe(true);
      expect(isTabHidden("idp")).toBe(true);
      expect(isTabHidden("booking")).toBe(false);
      expect(
        container.querySelector("#enterTime")!.closest("[hidden]"),
      ).toBeNull();
    },
  );

  it("shows loaded preferences", async () => {
    render(true);
    expect(isLoading()).toBe(true);
    await resolveLoad(0, "2");
    expect(isLoading()).toBe(false);
    expect(enterTimeValue()).toBe("2");
  });

  it("ignores a stale load that completes after the modal was reopened", async () => {
    render(true);
    render(false);
    render(true);
    expect(prefLoads.length).toBe(2);

    // The first (stale) load finishes first: it must neither apply its
    // values nor clear the loading state of the current opening.
    await resolveLoad(0, "1");
    expect(isLoading()).toBe(true);

    await resolveLoad(1, "3");
    expect(isLoading()).toBe(false);
    expect(enterTimeValue()).toBe("3");
  });

  it("does not let a stale load overwrite the current load's values", async () => {
    render(true);
    render(false);
    render(true);

    await resolveLoad(1, "3");
    expect(enterTimeValue()).toBe("3");

    await resolveLoad(0, "1");
    expect(isLoading()).toBe(false);
    expect(enterTimeValue()).toBe("3");
  });

  it("closes without asking when nothing was changed", async () => {
    render(true);
    await resolveLoad(0, "2");
    click("modal-close");
    expect(findButton("discard")).toBeUndefined();
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("asks before discarding unsaved changes", async () => {
    render(true);
    await resolveLoad(0, "2");
    changeEnterTime("3");

    click("modal-close");
    expect(findButton("discard")).toBeDefined();
    expect(isShown("modal")).toBe(true);
    expect(onHide).not.toHaveBeenCalled();

    clickButton("cancel");
    expect(findButton("discard")).toBeUndefined();
    expect(enterTimeValue()).toBe("3");
    expect(onHide).not.toHaveBeenCalled();

    click("modal-close");
    clickButton("discard");
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("saves only changed groups with the footer save button", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    vi.spyOn(RuntimeConfig, "loadUserPreferences").mockResolvedValue();
    render(true);
    await resolveLoad(0, "2");

    changeEnterTime("3");
    await act(async () => {
      findButton("save")!.click();
    });

    expect(setAll).toHaveBeenCalledTimes(1);
    const keys = setAll.mock.calls[0][0].map((p: UserPreference) => p.name);
    expect(keys).toContain(UserPreference.PREF_ENTER_TIME);
    expect(keys).not.toContain(UserPreference.PREF_BOOKED_COLOR);
    expect(keys).not.toContain(UserPreference.PREF_CALDAV_URL);
    expect(isShown("modal")).toBe(false);
  });

  it("removes the CalDAV connection when URL and user are cleared", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    render(true);
    await resolveCaldavLoad();

    clickButton("change");
    typeInto("caldavUrl", "");
    typeInto("caldavUser", "");
    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).toHaveBeenCalledTimes(1);
    const values = Object.fromEntries(
      setAll.mock.calls[0][0].map((p: UserPreference) => [p.name, p.value]),
    );
    expect(values[UserPreference.PREF_CALDAV_URL]).toBe("");
    expect(values[UserPreference.PREF_CALDAV_PATH]).toBe("");
  });

  it("shows an existing CalDAV connection read-only without password", async () => {
    render(true);
    await resolveCaldavLoad();
    expect(container.querySelector("#caldavUrlInfo")!.textContent).toBe(
      "https://dav",
    );
    expect(container.querySelector("#caldavPass")).toBeNull();
    expect(findButton("connect")).toBeUndefined();

    clickButton("change");
    const field = (id: string) =>
      container.querySelector("#" + id) as HTMLInputElement;
    expect(field("caldavUrl").value).toBe("https://dav");
    expect(field("caldavUser").value).toBe("u");
    expect(field("caldavPass").value).toBe("");

    click("tab-booking");
    click("tab-integration");
    expect(container.querySelector("#caldavPass")).toBeNull();
    expect(container.querySelector("#caldavUrlInfo")!.textContent).toBe(
      "https://dav",
    );
    click("modal-close");
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("ignores incomplete CalDAV input without a connection", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    render(true);
    await resolveLoad(0, "2");

    typeInto("caldavUrl", "https://dav2");
    typeInto("caldavUser", "u2");
    typeInto("caldavPass", "secret");
    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).not.toHaveBeenCalled();
    expect(findButton("discard")).toBeUndefined();
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("removes the CalDAV connection with disconnect when saving", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    render(true);
    await resolveCaldavLoad();

    clickButton("disconnect");
    expect(
      (container.querySelector("#caldavUrl") as HTMLInputElement).value,
    ).toBe("");
    expect(setAll).not.toHaveBeenCalled();

    click("tab-booking");
    click("tab-integration");
    expect(container.querySelector("#caldavUrlInfo")).toBeNull();

    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).toHaveBeenCalledTimes(1);
    const values = Object.fromEntries(
      setAll.mock.calls[0][0].map((p: UserPreference) => [p.name, p.value]),
    );
    expect(values[UserPreference.PREF_CALDAV_URL]).toBe("");
  });

  it("ignores an incomplete change of an existing CalDAV connection", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    render(true);
    await resolveCaldavLoad();

    clickButton("change");
    typeInto("caldavPass", "secret");
    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).not.toHaveBeenCalled();
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("saves a new CalDAV connection including the password once", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    vi.spyOn(Ajax, "postData").mockResolvedValue({
      json: [{ path: "/cal/new", name: "New" }],
    } as any);
    render(true);
    await resolveCaldavLoad();

    fillNewCaldavConnection();
    await act(async () => {
      findButton("connect")!.click();
    });
    await act(async () => {
      findButton("save")!.click();
    });

    expect(setAll).toHaveBeenCalledTimes(1);
    const values = Object.fromEntries(
      setAll.mock.calls[0][0].map((p: UserPreference) => [p.name, p.value]),
    );
    expect(values[UserPreference.PREF_CALDAV_URL]).toBe("https://dav2");
    expect(values[UserPreference.PREF_CALDAV_PASS]).toBe("secret");
    expect(values[UserPreference.PREF_CALDAV_PATH]).toBe("/cal/new");
    expect(isShown("modal")).toBe(false);
  });

  it("enables the calendar selection only while connected", async () => {
    vi.spyOn(Ajax, "postData").mockResolvedValue({
      json: [{ path: "/cal/new", name: "New" }],
    } as any);
    render(true);
    await resolveLoad(0, "2");
    const field = (id: string) =>
      container.querySelector("#" + id) as HTMLInputElement | null;

    typeInto("caldavUrl", "https://dav2");
    typeInto("caldavUser", "u2");
    typeInto("caldavPass", "secret");
    expect(field("caldavCalendar")!.disabled).toBe(true);
    expect(field("caldavCalendar")!.textContent).toBe(
      "caldavCalendarPlaceholder",
    );
    expect(findButton("disconnect")).toBeUndefined();

    await act(async () => {
      findButton("connect")!.click();
    });
    expect(field("caldavCalendar")!.value).toBe("/cal/new");
    expect(field("caldavCalendar")!.disabled).toBe(false);
    expect(field("caldavUrl")!.disabled).toBe(true);
    expect(findButton("connect")).toBeUndefined();

    clickButton("disconnect");
    expect(field("caldavCalendar")!.disabled).toBe(true);
    expect(field("caldavUrl")!.disabled).toBe(false);
    expect(field("caldavPass")!.value).toBe("secret");
    expect(findButton("connect")).toBeDefined();
  });

  it("ignores a pending CalDAV connection after switching tabs", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    const connect = deferred<any>();
    vi.spyOn(Ajax, "postData").mockReturnValue(connect.promise);
    render(true);
    await resolveCaldavLoad();

    clickButton("change");
    typeInto("caldavPass", "secret");
    clickButton("connect");
    click("tab-booking");
    click("tab-integration");
    await act(async () => {
      connect.resolve({ json: [{ path: "/cal/new", name: "New" }] });
    });

    expect(container.querySelector("#caldavCalendarInfo")!.textContent).toBe(
      "/cal/old",
    );
    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).not.toHaveBeenCalled();
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("shows the CalDAV error inline instead of the global 404 dialog", async () => {
    const postData = vi.spyOn(Ajax, "postData");
    postData.mockImplementation(async (_url, _data, handleError) => {
      expect(handleError!(404)).toBe(true);
      throw new Error("not found");
    });
    render(true);
    await resolveCaldavLoad();

    fillNewCaldavConnection();
    await act(async () => {
      findButton("connect")!.click();
    });
    expect(container.textContent).toContain("errorCaldav");
  });

  it("closes without saving when the footer save button is clicked without changes", async () => {
    const setAll = vi.spyOn(UserPreference, "setAll").mockResolvedValue();
    render(true);
    await resolveLoad(0, "2");

    await act(async () => {
      findButton("save")!.click();
    });
    expect(setAll).not.toHaveBeenCalled();
    expect(onHide).toHaveBeenCalledTimes(1);
  });

  it("does not ask when a change was reverted", async () => {
    render(true);
    await resolveLoad(0, "2");
    changeEnterTime("3");
    changeEnterTime("2");
    click("modal-close");
    expect(findButton("discard")).toBeUndefined();
    expect(onHide).toHaveBeenCalledTimes(1);
  });
});
