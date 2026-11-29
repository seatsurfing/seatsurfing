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
    ({ children }: any) => React.createElement("form", null, children),
    {
      Check: () => null,
      Control: ({ id, value }: any) =>
        React.createElement("input", {
          id,
          value: value ?? "",
          readOnly: true,
        }),
      Group: stub,
      Label: stub,
      Select: ({ id, value, children }: any) =>
        React.createElement(
          "select",
          { id, value: value ?? "", onChange: () => {} },
          children,
        ),
      Text: stub,
    },
  );
  const Modal = Object.assign(
    ({ show, children }: any) =>
      show
        ? React.createElement("div", { "data-testid": "modal" }, children)
        : null,
    { Body: stub, Footer: stub, Header: stub, Title: stub },
  );
  const Nav = Object.assign(stub, { Item: stub, Link: stub });
  return {
    Alert: stub,
    Button: stub,
    ButtonGroup: stub,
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
vi.mock("@/components/SaveButton", () => ({ default: () => null }));
vi.mock("@/components/form/UrlInput", () => ({ default: () => null }));
vi.mock("@/components/ReloadModal", () => ({ default: () => null }));
vi.mock("@/components/WeekdaySelection", () => ({ default: () => null }));

import PreferencesModal from "../PreferencesModal";
import UserPreference from "@/types/UserPreference";
import Location from "@/types/Location";
import Session from "@/types/Session";
import Ajax from "@/util/Ajax";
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

  const render = (show: boolean) =>
    act(() => {
      root.render(
        React.createElement(PreferencesModal as any, {
          show,
          onHide: () => {},
        }),
      );
    });

  const enterTimeValue = () =>
    (container.querySelector("#enterTime") as HTMLInputElement | null)?.value;

  const isLoading = () =>
    container.querySelector('[aria-label="loading"]') !== null;

  beforeEach(() => {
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
  });

  const resolveLoad = async (i: number, enterTime: string) => {
    await act(async () => {
      prefLoads[i].resolve(prefs(enterTime));
      locationLoads[i].resolve([]);
      sessionLoads[i].resolve([]);
    });
  };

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
});
