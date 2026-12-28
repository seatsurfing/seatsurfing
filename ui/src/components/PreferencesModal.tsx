import React from "react";
import {
  Alert,
  Button,
  Card,
  Form,
  InputGroup,
  Modal,
  Nav,
  OverlayTrigger,
  Tooltip,
} from "react-bootstrap";
import { IoLinkOutline } from "react-icons/io5";
import {
  Settings as IconSettings,
  Calendar as IconBookings,
  Droplet as IconStyle,
  Lock as IconSecurity,
  Link as IconIntegrations,
  MapPin as IconCurrentSession,
} from "react-feather";
import RuntimeConfig from "@/components/RuntimeConfig";
import DateTimePicker from "@/components/DateTimePicker";
import DateUtil from "@/util/DateUtil";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Ajax from "@/util/Ajax";
import UserPreference from "@/types/UserPreference";
import Location from "@/types/Location";
import Session from "@/types/Session";
import JwtDecoder from "@/util/JwtDecoder";
import Formatting from "@/util/Formatting";
import Validation from "@/util/Validation";
import TotpSettings from "@/components/TotpSettings";
import PasskeySettings from "@/components/PasskeySettings";
import SaveButton from "@/components/SaveButton";
import UrlInput from "@/components/form/UrlInput";
import Passkey from "@/types/Passkey";
import RendererUtils from "@/util/RendererUtils";
import ReloadModal from "@/components/ReloadModal";
import { PreferencesTab } from "@/util/Navigation";
import CONSTANT from "@/util/Constant";
import WeekdaySelection from "@/components/WeekdaySelection";

type ActiveTab = PreferencesTab | "idp";

interface CaldavConnection {
  url: string;
  user: string;
  calendar: string;
}

interface State {
  loading: boolean;
  submitting: boolean;
  error: boolean;
  enterTime: number;
  workdayStart: string;
  workdayEnd: string;
  workdays: number[];
  booked: string;
  notBooked: string;
  selfBooked: string;
  partiallyBooked: string;
  buddyBooked: string;
  disallowed: string;
  locationId: string;
  changePassword: boolean;
  password: string;
  activeTab: ActiveTab;
  caldavUrl: string;
  caldavUser: string;
  caldavPass: string;
  caldavCalendar: string;
  caldavCalendars: any[];
  caldavCalendarsLoaded: boolean;
  caldavConnecting: boolean;
  caldavEditing: boolean;
  caldavSaved: CaldavConnection;
  caldavError: boolean;
  invalidHint: string;
  mailNotifications: boolean;
  mailReminder: boolean;
  mailLanguage: string;
  use24HourTime: boolean;
  dateFormat: string;
  weekStartDay: number;
  activeSessions: Session[];
  currentSessionId: string;
  showPasswordChangedModal: boolean;
  showReloadModal: boolean;
  showDiscardConfirm: boolean;
  pickerContainer: HTMLDivElement | null;
}

interface Props {
  show: boolean;
  initialTab?: PreferencesTab | null;
  onHide: () => void;
  t: TranslationFunc;
}

const COLOR_BOOKED: string = "#ff453a";
const COLOR_NOT_BOOKED: string = "#30d158";
const COLOR_SELF_BOOKED: string = "#b825de";
const COLOR_PARTIALLY_BOOKED: string = "#ff9100";
const COLOR_BUDDY_BOOKED: string = "#2415c5";
const COLOR_DISALLOWED: string = "#eeeeee";

class PreferencesModal extends React.Component<Props, State> {
  locations: Location[];
  // Incremented whenever the modal is opened or closed so responses from a
  // previous opening can be recognized and discarded.
  loadGeneration: number = 0;
  caldavConnectGeneration: number = 0;
  savedSnapshot: Record<string, string> | null = null;

  constructor(props: any) {
    super(props);
    this.locations = [];
    this.state = this.getInitialState();
  }

  getInitialState = (): State => {
    return {
      loading: true,
      submitting: false,
      error: false,
      enterTime: 0,
      workdayStart: UserPreference.DEFAULT_WORKDAY_START,
      workdayEnd: UserPreference.DEFAULT_WORKDAY_END,
      workdays: [],
      booked: COLOR_BOOKED,
      notBooked: COLOR_NOT_BOOKED,
      selfBooked: COLOR_SELF_BOOKED,
      partiallyBooked: COLOR_PARTIALLY_BOOKED,
      buddyBooked: COLOR_BUDDY_BOOKED,
      disallowed: COLOR_DISALLOWED,
      locationId: "",
      changePassword: false,
      password: "",
      activeTab: this.resolveTab(this.props.initialTab),
      caldavUrl: "",
      caldavUser: "",
      caldavPass: "",
      caldavCalendar: "",
      caldavCalendars: [],
      caldavCalendarsLoaded: false,
      caldavConnecting: false,
      caldavEditing: false,
      caldavSaved: { url: "", user: "", calendar: "" },
      caldavError: false,
      invalidHint: "",
      mailNotifications: false,
      mailReminder: false,
      mailLanguage: "",
      use24HourTime: true,
      dateFormat: "Y-m-d",
      weekStartDay: 1,
      activeSessions: [],
      currentSessionId: "",
      showPasswordChangedModal: false,
      showReloadModal: false,
      showDiscardConfirm: false,
      pickerContainer: null,
    };
  };

  resolveTab = (tab: PreferencesTab | null | undefined): ActiveTab => {
    if (tab === "security" && RuntimeConfig.EMBEDDED) {
      return "booking";
    }
    if (tab === "security" && RuntimeConfig.INFOS.idpLogin) {
      return "idp";
    }
    if (
      tab === "booking" ||
      tab === "style" ||
      tab === "security" ||
      tab === "integration"
    ) {
      return tab;
    }
    return "booking";
  };

  componentDidMount = () => {
    if (this.props.show) {
      this.loadData();
    }
  };

  componentWillUnmount = () => {
    this.loadGeneration++;
  };

  componentDidUpdate = (prevProps: Props) => {
    if (!this.props.show && prevProps.show) {
      this.loadGeneration++;
    }
    if (this.props.show && !prevProps.show) {
      this.loadGeneration++;
      this.savedSnapshot = null;
      // Keep the picker container: its callback ref may already have queued
      // an update in this commit and won't be called again for the same node.
      this.setState(
        (prevState) => ({
          ...this.getInitialState(),
          pickerContainer: prevState.pickerContainer,
        }),
        () => this.loadData(),
      );
    } else if (
      this.props.show &&
      this.props.initialTab !== prevProps.initialTab &&
      this.props.initialTab
    ) {
      this.setState({ activeTab: this.resolveTab(this.props.initialTab) });
    }
  };

  isCurrentLoad = (generation: number): boolean => {
    return generation === this.loadGeneration;
  };

  loadData = async () => {
    const generation = this.loadGeneration;
    await Promise.all([
      this.loadPreferences(generation),
      this.loadLocations(generation),
      this.loadActiveSessions(generation),
    ]);
    if (!this.isCurrentLoad(generation)) {
      return;
    }
    this.setState(
      (prev) => ({
        loading: false,
        caldavSaved: {
          url: prev.caldavUrl,
          user: prev.caldavUser,
          calendar: prev.caldavCalendar,
        },
      }),
      () => this.updateSavedSnapshot(),
    );
  };

  static readonly SNAPSHOT_GROUP_GENERAL = [
    "enterTime",
    "workdayStart",
    "workdayEnd",
    "workdays",
    "weekStartDay",
    "mailNotifications",
    "mailReminder",
    "mailLanguage",
    "use24HourTime",
    "dateFormat",
    "locationId",
  ];
  static readonly SNAPSHOT_GROUP_COLORS = [
    "booked",
    "notBooked",
    "selfBooked",
    "partiallyBooked",
    "buddyBooked",
    "disallowed",
  ];

  getSnapshot = (source: any = this.state): Record<string, string> => {
    const keys = [
      ...PreferencesModal.SNAPSHOT_GROUP_GENERAL,
      ...PreferencesModal.SNAPSHOT_GROUP_COLORS,
    ];
    const snapshot: Record<string, string> = {};
    keys.forEach((key) => {
      snapshot[key] = JSON.stringify(
        key === "enterTime" ? String(source[key]) : source[key],
      );
    });
    return snapshot;
  };

  // Without arguments, the whole baseline is replaced with the current state.
  // After a save, only the persisted fields are updated, using the values that
  // were submitted (not the state at response time).
  updateSavedSnapshot = (keys?: string[], source: any = this.state) => {
    const snapshot = this.getSnapshot(source);
    if (!keys || this.savedSnapshot === null) {
      this.savedSnapshot = snapshot;
      return;
    }
    keys.forEach((key) => {
      this.savedSnapshot![key] = snapshot[key];
    });
  };

  static readonly SNAPSHOT_GROUPS_BY_TAB: Partial<Record<ActiveTab, string[]>> =
    {
      booking: PreferencesModal.SNAPSHOT_GROUP_GENERAL,
      style: PreferencesModal.SNAPSHOT_GROUP_COLORS,
    };

  // Only a removed connection or a newly connected calendar counts as a change.
  getCaldavChange = (): CaldavConnection | null => {
    if (this.state.caldavCalendarsLoaded && this.state.caldavCalendar !== "") {
      return {
        url: this.state.caldavUrl,
        user: this.state.caldavUser,
        calendar: this.state.caldavCalendar,
      };
    }
    if (
      this.state.caldavEditing &&
      this.state.caldavSaved.url !== "" &&
      this.state.caldavUrl === "" &&
      this.state.caldavUser === "" &&
      this.state.caldavPass === ""
    ) {
      return { url: "", user: "", calendar: "" };
    }
    return null;
  };

  hasUnsavedChanges = (tab?: ActiveTab): boolean => {
    if (this.state.loading || this.savedSnapshot === null) {
      return false;
    }
    if (
      (!tab || tab === "security") &&
      this.state.changePassword &&
      this.state.password !== ""
    ) {
      return true;
    }
    if ((!tab || tab === "integration") && this.getCaldavChange() !== null) {
      return true;
    }
    const current = this.getSnapshot();
    const keys = tab
      ? (PreferencesModal.SNAPSHOT_GROUPS_BY_TAB[tab] ?? [])
      : Object.keys(current);
    return keys.some((key) => current[key] !== this.savedSnapshot![key]);
  };

  requestHide = () => {
    if (this.hasUnsavedChanges()) {
      this.setState({ showDiscardConfirm: true });
      return;
    }
    this.props.onHide();
  };

  loadActiveSessions = async (
    generation: number = this.loadGeneration,
  ): Promise<void> => {
    const accessTokenPayload = JwtDecoder.getPayload(
      Ajax.PERSISTER.readCredentialsFromLocalStorage().accessToken,
    );
    const sessions = await Session.list();
    if (!this.isCurrentLoad(generation)) {
      return;
    }
    this.setState({
      activeSessions: sessions,
      currentSessionId: accessTokenPayload.sid,
    });
  };

  loadPreferences = async (
    generation: number = this.loadGeneration,
  ): Promise<void> => {
    const list = await UserPreference.list();
    if (!this.isCurrentLoad(generation)) {
      return;
    }
    const state: Partial<State> = {};
    list.forEach((s) => {
      if (typeof window !== "undefined") {
        if (s.name === UserPreference.PREF_ENTER_TIME)
          state.enterTime = window.parseInt(s.value);
      }
      if (s.name === UserPreference.PREF_WORKDAY_START)
        state.workdayStart =
          DateUtil.parseTimeString(s.value) ??
          UserPreference.DEFAULT_WORKDAY_START;
      if (s.name === UserPreference.PREF_WORKDAY_END)
        state.workdayEnd =
          DateUtil.parseTimeString(s.value) ??
          UserPreference.DEFAULT_WORKDAY_END;
      if (s.name === UserPreference.PREF_WORKDAYS) {
        state.workdays = s.value
          .split(",")
          .map((val) => parseInt(val))
          .filter((val) => !isNaN(val));
      }
      if (s.name === UserPreference.PREF_BOOKED_COLOR) state.booked = s.value;
      if (s.name === UserPreference.PREF_NOT_BOOKED_COLOR)
        state.notBooked = s.value;
      if (s.name === UserPreference.PREF_SELF_BOOKED_COLOR)
        state.selfBooked = s.value;
      if (s.name === UserPreference.PREF_PARTIALLY_BOOKED_COLOR)
        state.partiallyBooked = s.value;
      if (s.name === UserPreference.PREF_BUDDY_BOOKED_COLOR)
        state.buddyBooked = s.value;
      if (s.name === UserPreference.PREF_DISALLOWED_COLOR)
        state.disallowed = s.value;
      if (s.name === UserPreference.PREF_LOCATION_ID)
        state.locationId = s.value;
      if (s.name === UserPreference.PREF_CALDAV_URL) state.caldavUrl = s.value;
      if (s.name === UserPreference.PREF_CALDAV_USER)
        state.caldavUser = s.value;
      if (s.name === UserPreference.PREF_CALDAV_PATH)
        state.caldavCalendar = s.value;
      if (s.name === UserPreference.PREF_MAIL_NOTIFICATIONS)
        state.mailNotifications = s.value === "1";
      if (s.name === UserPreference.PREF_MAIL_REMINDER)
        state.mailReminder = s.value === "1";
      if (s.name === UserPreference.PREF_MAIL_LANGUAGE)
        state.mailLanguage = s.value;
      if (s.name === UserPreference.PREF_USE_24_HOUR_TIME)
        state.use24HourTime = s.value === "1";
      if (s.name === UserPreference.PREF_DATE_FORMAT)
        state.dateFormat = s.value;
      if (s.name === UserPreference.PREF_WEEK_START_DAY) {
        const v = parseInt(s.value);
        state.weekStartDay = CONSTANT.WEEK_START_DAYS.includes(v) ? v : 1;
      }
    });
    await new Promise<void>((resolve) =>
      this.setState(state as State, resolve),
    );
  };

  loadLocations = async (
    generation: number = this.loadGeneration,
  ): Promise<void> => {
    const locations = await Location.list(true);
    if (!this.isCurrentLoad(generation)) {
      return;
    }
    this.locations = locations;
  };

  getGeneralPayload = (source: State): UserPreference[] => [
    new UserPreference(
      UserPreference.PREF_ENTER_TIME,
      source.enterTime.toString(),
    ),
    new UserPreference(UserPreference.PREF_WORKDAY_START, source.workdayStart),
    new UserPreference(UserPreference.PREF_WORKDAY_END, source.workdayEnd),
    new UserPreference(
      UserPreference.PREF_WORKDAYS,
      [...source.workdays].sort((a, b) => a - b).join(","),
    ),
    new UserPreference(
      UserPreference.PREF_MAIL_NOTIFICATIONS,
      source.mailNotifications ? "1" : "0",
    ),
    new UserPreference(
      UserPreference.PREF_MAIL_REMINDER,
      source.mailReminder ? "1" : "0",
    ),
    new UserPreference(UserPreference.PREF_MAIL_LANGUAGE, source.mailLanguage),
    new UserPreference(
      UserPreference.PREF_USE_24_HOUR_TIME,
      source.use24HourTime ? "1" : "0",
    ),
    new UserPreference(UserPreference.PREF_LOCATION_ID, source.locationId),
    new UserPreference(UserPreference.PREF_DATE_FORMAT, source.dateFormat),
    new UserPreference(
      UserPreference.PREF_WEEK_START_DAY,
      source.weekStartDay.toString(),
    ),
  ];

  getColorsPayload = (source: State): UserPreference[] => [
    new UserPreference(UserPreference.PREF_BOOKED_COLOR, source.booked),
    new UserPreference(UserPreference.PREF_NOT_BOOKED_COLOR, source.notBooked),
    new UserPreference(
      UserPreference.PREF_SELF_BOOKED_COLOR,
      source.selfBooked,
    ),
    new UserPreference(
      UserPreference.PREF_PARTIALLY_BOOKED_COLOR,
      source.partiallyBooked,
    ),
    new UserPreference(
      UserPreference.PREF_BUDDY_BOOKED_COLOR,
      source.buddyBooked,
    ),
    new UserPreference(UserPreference.PREF_DISALLOWED_COLOR, source.disallowed),
  ];

  resetColors = () => {
    this.setState({
      booked: COLOR_BOOKED,
      notBooked: COLOR_NOT_BOOKED,
      selfBooked: COLOR_SELF_BOOKED,
      partiallyBooked: COLOR_PARTIALLY_BOOKED,
      buddyBooked: COLOR_BUDDY_BOOKED,
      disallowed: COLOR_DISALLOWED,
    });
  };

  onWorkdaysChange = (workdays: number[]) => {
    this.setState({ workdays: [...workdays].sort((a, b) => a - b) });
  };

  connectCalDav = async () => {
    const loadGeneration = this.loadGeneration;
    const connectGeneration = ++this.caldavConnectGeneration;
    const isCurrent = () =>
      this.isCurrentLoad(loadGeneration) &&
      connectGeneration === this.caldavConnectGeneration;
    this.setState({
      caldavConnecting: true,
      error: false,
      caldavError: false,
      invalidHint: "",
      caldavCalendarsLoaded: false,
    });
    const payload = {
      url: this.state.caldavUrl,
      username: this.state.caldavUser,
      password: this.state.caldavPass,
    };
    try {
      const res = await Ajax.postData(
        "/preference/caldav/listCalendars",
        payload,
        (status) => status === 400 || status === 404,
      );
      if (!isCurrent()) {
        return;
      }
      this.setState({
        caldavCalendarsLoaded: true,
        caldavCalendars: res.json,
        caldavCalendar: res.json && res.json.length > 0 ? res.json[0].path : "",
        caldavConnecting: false,
      });
    } catch {
      if (isCurrent()) {
        this.setState({ caldavConnecting: false, caldavError: true });
      }
    }
  };

  editCaldav = (clear: boolean = false) => {
    this.caldavConnectGeneration++;
    this.setState({
      caldavConnecting: false,
      error: false,
      caldavError: false,
      invalidHint: "",
      caldavEditing: true,
      caldavUrl: clear ? "" : this.state.caldavSaved.url,
      caldavUser: clear ? "" : this.state.caldavSaved.user,
      caldavPass: "",
      caldavCalendar: "",
      caldavCalendars: [],
      caldavCalendarsLoaded: false,
    });
  };

  resetCaldavCalendars = () => {
    this.caldavConnectGeneration++;
    this.setState({
      caldavConnecting: false,
      caldavCalendar: "",
      caldavCalendars: [],
      caldavCalendarsLoaded: false,
    });
  };

  restoreCaldav = () => {
    const saved = this.state.caldavSaved;
    this.caldavConnectGeneration++;
    this.setState({
      caldavConnecting: false,
      caldavError: false,
      invalidHint: "",
      caldavEditing: false,
      caldavUrl: saved.url,
      caldavUser: saved.user,
      caldavPass: "",
      caldavCalendar: saved.calendar,
      caldavCalendars: [],
      caldavCalendarsLoaded: false,
    });
  };

  getCaldavPayload = (
    connection: CaldavConnection,
    password: string,
  ): UserPreference[] => [
    new UserPreference(UserPreference.PREF_CALDAV_URL, connection.url),
    new UserPreference(UserPreference.PREF_CALDAV_USER, connection.user),
    new UserPreference(UserPreference.PREF_CALDAV_PASS, password),
    new UserPreference(UserPreference.PREF_CALDAV_PATH, connection.calendar),
  ];

  isValidPassword = (password: string): boolean =>
    password.length >= Validation.PASSWORD_MIN_LENGTH &&
    password.length <= Validation.PASSWORD_MAX_LENGTH &&
    new RegExp(Validation.PASSWORD_PATTERN).test(password);

  onSave = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (this.state.submitting) {
      return;
    }
    const generalChanged = this.hasUnsavedChanges("booking");
    const colorsChanged = this.hasUnsavedChanges("style");
    const caldavChange = this.getCaldavChange();
    const passwordChanged = this.hasUnsavedChanges("security");
    const resetHints = { error: false, caldavError: false };
    if (passwordChanged && !this.isValidPassword(this.state.password)) {
      this.setState({
        ...resetHints,
        activeTab: "security",
        invalidHint: "passwordRequirements",
      });
      return;
    }
    this.setState({ ...resetHints, submitting: true, invalidHint: "" });
    const submitted = { ...this.state };
    const payload = [
      ...(generalChanged ? this.getGeneralPayload(submitted) : []),
      ...(colorsChanged ? this.getColorsPayload(submitted) : []),
      ...(caldavChange
        ? this.getCaldavPayload(
            caldavChange,
            caldavChange.url === "" ? "" : submitted.caldavPass,
          )
        : []),
    ];
    try {
      if (payload.length > 0) {
        await UserPreference.setAll(payload);
      }
      if (generalChanged) {
        await RuntimeConfig.loadUserPreferences();
      }
      this.updateSavedSnapshot(
        [
          ...(generalChanged ? PreferencesModal.SNAPSHOT_GROUP_GENERAL : []),
          ...(colorsChanged ? PreferencesModal.SNAPSHOT_GROUP_COLORS : []),
        ],
        submitted,
      );
      if (caldavChange) {
        this.setState({
          caldavSaved: caldavChange,
          caldavPass: "",
          caldavEditing: false,
          caldavCalendars: [],
          caldavCalendarsLoaded: false,
        });
      }
      if (passwordChanged) {
        await Ajax.putData("/user/me/password", {
          password: submitted.password,
        });
        this.setState({ submitting: false, showPasswordChangedModal: true });
        return;
      }
      if (payload.length > 0) {
        this.setState({ submitting: false, showReloadModal: true });
      } else {
        this.setState({ submitting: false });
        this.props.onHide();
      }
    } catch {
      this.setState({ submitting: false, error: true });
    }
  };

  getNoPreferredLocationLabel = (): string => {
    const orgDefault = this.locations.find(
      (l) => l.id === RuntimeConfig.INFOS.defaultLocationId && l.enabled,
    );
    if (orgDefault) {
      return this.props.t("orgDefaultLocation", { name: orgDefault.name });
    }
    return this.props.t("none");
  };

  renderBookingColor(
    stateKey: keyof Pick<
      State,
      | "notBooked"
      | "selfBooked"
      | "booked"
      | "partiallyBooked"
      | "buddyBooked"
      | "disallowed"
    >,
    labelKey: string,
  ) {
    const id = `color${RendererUtils.capitalize(stateKey)}`;
    return (
      <Form.Group className="margin-top-15 d-flex align-items-center">
        <Form.Control
          type="color"
          key={id}
          id={id}
          value={this.state[stateKey]}
          onChange={(e: any) =>
            this.setState({ [stateKey]: e.target.value } as any)
          }
        />
        <Form.Label htmlFor={id} className="mb-0">
          {this.props.t(labelKey)}
        </Form.Label>
      </Form.Group>
    );
  }

  renderNavItem(
    tab: ActiveTab,
    Icon: React.ElementType,
    labelKey: string,
    hidden: boolean = false,
  ) {
    return (
      <Nav.Item hidden={hidden}>
        <Nav.Link eventKey={tab} className="d-flex align-items-center gap-2">
          <Icon className="feather" />
          {this.props.t(labelKey)}
        </Nav.Link>
      </Nav.Item>
    );
  }

  renderCaldavConnection() {
    const saved = this.state.caldavSaved;
    const fields: [string, string, string][] = [
      ["caldavUrlInfo", "caldavUrl", saved.url],
      ["caldavUserInfo", "username", saved.user],
      ["caldavCalendarInfo", "calendar", saved.calendar],
    ];
    return (
      <Card className="margin-top-15">
        <Card.Body>
          <dl className="row mb-0">
            {fields.map(([id, labelKey, value]) => (
              <React.Fragment key={id}>
                <dt className="col-sm-4">{this.props.t(labelKey)}</dt>
                <dd id={id} className="col-sm-8 text-break">
                  {value}
                </dd>
              </React.Fragment>
            ))}
          </dl>
        </Card.Body>
        <Card.Footer className="d-flex gap-2">
          <Button
            type="button"
            variant="secondary"
            onClick={() => this.editCaldav()}
          >
            {this.props.t("change")}
          </Button>
          <Button
            type="button"
            variant="secondary"
            onClick={() => this.editCaldav(true)}
          >
            {this.props.t("disconnect")}
          </Button>
        </Card.Footer>
      </Card>
    );
  }

  renderCaldav() {
    const connected = this.state.caldavSaved.url !== "";
    if (connected && !this.state.caldavEditing) {
      return this.renderCaldavConnection();
    }
    const loaded = this.state.caldavCalendarsLoaded;
    const locked = loaded || this.state.caldavConnecting;
    return (
      <>
        <Form.Group className="margin-top-15">
          <Form.Label htmlFor="caldavUrl">
            {this.props.t("caldavUrl")}
          </Form.Label>
          <UrlInput
            id="caldavUrl"
            placeholder="https://…"
            disabled={locked}
            value={this.state.caldavUrl}
            onChange={(e: any) =>
              this.setState({
                caldavUrl: e.target.value,
                caldavCalendarsLoaded: false,
              })
            }
          />
        </Form.Group>
        <Form.Group className="margin-top-15">
          <Form.Label htmlFor="caldavUser">
            {this.props.t("username")}
          </Form.Label>
          <Form.Control
            id="caldavUser"
            type="text"
            autoComplete="off"
            disabled={locked}
            value={this.state.caldavUser}
            onChange={(e: any) =>
              this.setState({
                caldavUser: e.target.value,
                caldavCalendarsLoaded: false,
              })
            }
          />
        </Form.Group>
        <Form.Group className="margin-top-15">
          <Form.Label htmlFor="caldavPass">
            {this.props.t("password")}
          </Form.Label>
          <Form.Control
            id="caldavPass"
            type="password"
            autoComplete="new-password"
            disabled={locked}
            value={this.state.caldavPass}
            onChange={(e: any) =>
              this.setState({
                caldavPass: e.target.value,
                caldavCalendarsLoaded: false,
              })
            }
          />
        </Form.Group>
        <Form.Group className="margin-top-15">
          <Form.Label htmlFor="caldavCalendar">
            {this.props.t("calendar")}
          </Form.Label>
          <InputGroup>
            <Button
              type="button"
              variant="secondary"
              className="caldav-connect-button"
              aria-label={this.props.t(loaded ? "disconnect" : "connect")}
              disabled={
                !loaded &&
                (this.state.submitting ||
                  this.state.caldavConnecting ||
                  this.state.caldavUrl === "" ||
                  this.state.caldavUser === "" ||
                  this.state.caldavPass === "")
              }
              onClick={() =>
                loaded ? this.resetCaldavCalendars() : this.connectCalDav()
              }
            >
              <span
                className={
                  loaded || this.state.caldavConnecting ? "invisible" : ""
                }
              >
                {this.props.t("connect")}
              </span>
              <span className={loaded ? "" : "invisible"}>
                {this.props.t("disconnect")}
              </span>
              {this.state.caldavConnecting && (
                <span
                  className="spinner-border spinner-border-sm"
                  role="status"
                  aria-hidden="true"
                />
              )}
            </Button>
            <Form.Select
              id="caldavCalendar"
              className={loaded ? undefined : "fst-italic"}
              value={this.state.caldavCalendar}
              disabled={!loaded}
              onChange={(e: any) =>
                this.setState({ caldavCalendar: e.target.value })
              }
            >
              {loaded ? (
                this.state.caldavCalendars.map((cal) => (
                  <option key={cal.path} value={cal.path}>
                    {cal.name}
                  </option>
                ))
              ) : (
                <option value="">
                  {this.props.t("caldavCalendarPlaceholder")}
                </option>
              )}
            </Form.Select>
          </InputGroup>
        </Form.Group>
        {this.state.caldavError && (
          <Alert variant="danger" className="margin-top-15">
            {this.props.t("errorCaldav")}
          </Alert>
        )}
      </>
    );
  }

  renderContent() {
    if (this.state.loading) {
      return (
        <div className="d-flex justify-content-center py-5">
          <span
            className="spinner-border text-secondary"
            role="status"
            aria-label={this.props.t("loading")}
          />
        </div>
      );
    }

    let hint = <></>;
    if (this.state.error) {
      hint = (
        <Alert variant="danger" className="margin-top-15">
          {this.props.t("errorSave")}
        </Alert>
      );
    } else if (this.state.invalidHint) {
      hint = (
        <Alert variant="danger" className="margin-top-15">
          {this.props.t(this.state.invalidHint)}
        </Alert>
      );
    }

    const credentials = Ajax.PERSISTER.readCredentialsFromLocalStorage();
    const profilePageUrl = Validation.isHttpsUrl(credentials.profilePageUrl)
      ? credentials.profilePageUrl
      : "";

    return (
      <>
        {hint}

        {/* -------- */}
        {/* BOOKINGS */}
        {/* -------- */}

        <Form
          onSubmit={this.onSave}
          hidden={this.state.activeTab !== "booking"}
        >
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="enterTime">
              {this.props.t("notice")}
            </Form.Label>
            <Form.Select
              id="enterTime"
              value={this.state.enterTime}
              onChange={(e: any) =>
                this.setState({ enterTime: e.target.value })
              }
            >
              <option value="1">{this.props.t("earliestPossible")}</option>
              <option value="2">{this.props.t("nextDay")}</option>
              <option value="3">{this.props.t("nextWorkday")}</option>
            </Form.Select>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="workdayStart">
              {this.props.t("workingHours")}
            </Form.Label>
            <div className="d-flex align-items-center">
              <div style={{ width: "40%" }}>
                <DateTimePicker
                  id="workdayStart"
                  appendTo={this.state.pickerContainer}
                  noCalendar={true}
                  enableTime={true}
                  value={DateUtil.getTodayTimeFromTimeString(
                    this.state.workdayStart,
                  )}
                  maxDate={DateUtil.getTodayTimeFromMinutes(23 * 60 - 1)}
                  onChange={(value: Date) => {
                    const workdayStart = DateUtil.formatTimeString(value);
                    const startMinutes =
                      DateUtil.timeStringToMinutes(workdayStart);
                    const endMinutes = DateUtil.timeStringToMinutes(
                      this.state.workdayEnd,
                    );
                    this.setState({
                      workdayStart: workdayStart,
                      workdayEnd:
                        endMinutes >= startMinutes + 60
                          ? this.state.workdayEnd
                          : DateUtil.formatTimeString(
                              DateUtil.getTodayTimeFromMinutes(
                                startMinutes + 60,
                              ),
                            ),
                    });
                  }}
                />
              </div>
              <span
                style={{
                  width: "20%",
                  display: "inline-block",
                  textAlign: "center",
                }}
              >
                <Form.Label htmlFor="workdayEnd">
                  {this.props.t("to").toString()}
                </Form.Label>
              </span>
              <div style={{ width: "40%" }}>
                <DateTimePicker
                  id="workdayEnd"
                  appendTo={this.state.pickerContainer}
                  noCalendar={true}
                  enableTime={true}
                  value={DateUtil.getTodayTimeFromTimeString(
                    this.state.workdayEnd,
                  )}
                  minDate={DateUtil.getTodayTimeFromMinutes(
                    DateUtil.timeStringToMinutes(this.state.workdayStart) + 60,
                  )}
                  onChange={(value: Date) => {
                    const workdayEnd = DateUtil.formatTimeString(value);
                    const endMinutes = DateUtil.timeStringToMinutes(workdayEnd);
                    const startMinutes = DateUtil.timeStringToMinutes(
                      this.state.workdayStart,
                    );
                    this.setState({
                      workdayEnd: workdayEnd,
                      workdayStart:
                        startMinutes <= endMinutes - 60
                          ? this.state.workdayStart
                          : DateUtil.formatTimeString(
                              DateUtil.getTodayTimeFromMinutes(endMinutes - 60),
                            ),
                    });
                  }}
                />
              </div>
            </div>
            {!RuntimeConfig.INFOS.dailyBasisBooking &&
              (DateUtil.timeStringToMinutes(this.state.workdayEnd) -
                DateUtil.timeStringToMinutes(this.state.workdayStart)) /
                60 >
                RuntimeConfig.INFOS.maxBookingDurationHours && (
                <Form.Text muted>
                  {this.props.t("workingHoursHintExceedsMaxDuration", {
                    num: RuntimeConfig.INFOS.maxBookingDurationHours,
                  })}
                </Form.Text>
              )}
            {RuntimeConfig.INFOS.dailyBasisBooking && (
              <Form.Text muted>
                {this.props.t("workingHoursHintOnlyDaily")}
              </Form.Text>
            )}
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label>{this.props.t("workdays")}</Form.Label>
            <div className="text-left">
              <WeekdaySelection
                id="workdays"
                value={this.state.workdays}
                weekStartDay={this.state.weekStartDay}
                onChange={this.onWorkdaysChange}
                preventEmpty={true}
              />
            </div>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="weekStartDay">
              {this.props.t("weekStartDay")}
            </Form.Label>
            <Form.Select
              id="weekStartDay"
              value={this.state.weekStartDay}
              onChange={(e: any) =>
                this.setState({
                  weekStartDay: window.parseInt(e.target.value),
                })
              }
            >
              {CONSTANT.WEEK_START_DAYS.map((day) => (
                <option key={"week-start-" + day} value={day}>
                  {this.props.t("workday-" + day)}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="mailNotifications">
              {this.props.t("mailNotifications")}
            </Form.Label>
            <div className="text-left">
              <Form.Check
                type="switch"
                id="mailNotifications"
                label={this.props.t("mailNotificationsBookingInfo")}
                checked={this.state.mailNotifications}
                onChange={(e: any) =>
                  this.setState({ mailNotifications: e.target.checked })
                }
              />
              <Form.Check
                type="switch"
                id="mailReminder"
                label={this.props.t("mailReminderBookingInfo")}
                checked={this.state.mailReminder}
                onChange={(e: any) =>
                  this.setState({ mailReminder: e.target.checked })
                }
              />
            </div>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="mailLanguage">
              {this.props.t("mailLanguage")}
            </Form.Label>
            <Form.Select
              id="mailLanguage"
              value={this.state.mailLanguage}
              onChange={(e: any) =>
                this.setState({ mailLanguage: e.target.value })
              }
            >
              <option value="">{this.props.t("mailLanguageFollowUI")}</option>
              {RuntimeConfig.getMailLanguages().map((lc) => (
                <option key={lc} value={lc}>
                  {this.props.t("language-" + lc)}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="use24HourTime">
              {this.props.t("timeFormat")}
            </Form.Label>
            <div className="text-left">
              <Form.Check
                type="switch"
                id="use24HourTime"
                label={this.props.t("use24HourTime")}
                checked={this.state.use24HourTime}
                onChange={(e: any) =>
                  this.setState({ use24HourTime: e.target.checked })
                }
              />
            </div>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="dateFormat">
              {this.props.t("dateFormat")}
            </Form.Label>
            <Form.Select
              id="dateFormat"
              value={this.state.dateFormat}
              onChange={(e: any) =>
                this.setState({ dateFormat: e.target.value })
              }
            >
              <option value="Y-m-d">Y-m-d</option>
              <option value="d.m.Y">d.m.Y</option>
              <option value="m/d/Y">m/d/Y</option>
              <option value="d/m/Y">d/m/Y</option>
            </Form.Select>
          </Form.Group>
          <Form.Group className="margin-top-15">
            <Form.Label htmlFor="preferredLocation">
              {this.props.t("preferredLocation")}
            </Form.Label>
            <Form.Select
              id="preferredLocation"
              value={this.state.locationId}
              onChange={(e: any) =>
                this.setState({ locationId: e.target.value })
              }
            >
              <option value="">({this.getNoPreferredLocationLabel()})</option>
              {this.locations.map((location) => (
                <option key={"location-" + location.id} value={location.id}>
                  {location.name}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
        </Form>

        {/* ----- */}
        {/* STYLE */}
        {/* ----- */}

        <Form
          onSubmit={this.onSave}
          hidden={this.state.activeTab !== "style"}
          className="form-colors"
        >
          <h5 className="margin-top-15">{this.props.t("bookingcolors")}</h5>
          {this.renderBookingColor("booked", "colorAlreadyBooked")}
          {this.renderBookingColor("notBooked", "colorNotBooked")}
          {this.renderBookingColor("selfBooked", "colorSelfBooked")}
          {RuntimeConfig.INFOS.maxHoursPartiallyBookedEnabled &&
            this.renderBookingColor("partiallyBooked", "colorPartiallyBooked")}
          {!RuntimeConfig.INFOS.disableBuddies &&
            this.renderBookingColor("buddyBooked", "colorBuddyBooked")}
          {this.renderBookingColor("disallowed", "colorDisallowed")}
          <Button
            type="button"
            variant="secondary"
            className="margin-top-15"
            onClick={() => this.resetColors()}
          >
            {this.props.t("reset")}
          </Button>
        </Form>

        {/* -------- */}
        {/* SECURITY */}
        {/* -------- */}

        <Form
          onSubmit={this.onSave}
          hidden={this.state.activeTab !== "security"}
        >
          <h5 className="margin-top-15">{this.props.t("password")}</h5>
          <Form.Group className="margin-top-15">
            <Form.Check
              type="checkbox"
              inline={true}
              id="check-changePassword"
              label={this.props.t("passwordChange")}
              checked={this.state.changePassword}
              onChange={(e: any) =>
                this.setState({ changePassword: e.target.checked })
              }
            />
            <Form.Control
              type="password"
              autoComplete="new-password"
              value={this.state.password}
              onChange={(e: any) => this.setState({ password: e.target.value })}
              disabled={!this.state.changePassword}
              minLength={Validation.PASSWORD_MIN_LENGTH}
              maxLength={Validation.PASSWORD_MAX_LENGTH}
              pattern={Validation.PASSWORD_PATTERN}
              title={this.props.t("passwordRequirements")}
            />
          </Form.Group>
        </Form>
        <TotpSettings
          hidden={
            this.state.activeTab !== "security" || RuntimeConfig.INFOS.idpLogin
          }
          t={this.props.t}
        />
        <PasskeySettings
          hidden={
            this.state.activeTab !== "security" || RuntimeConfig.INFOS.idpLogin
          }
          t={this.props.t}
          onPasskeyAdded={() => {
            RuntimeConfig.INFOS.hasPasskeys = true;
          }}
          onPasskeyDeleted={async () => {
            const passkeys = await Passkey.list();
            RuntimeConfig.INFOS.hasPasskeys = passkeys.length > 0;
          }}
        />
        <div hidden={this.state.activeTab !== "security"}>
          <h5 className="mt-5">{this.props.t("activeSessions")}</h5>
          {this.state.activeSessions.length === 0 ? (
            <p>{this.props.t("noActiveSessions")}</p>
          ) : (
            <div className="table-responsive">
              <table className="table">
                <thead>
                  <tr>
                    <th>{this.props.t("device")}</th>
                    <th>{this.props.t("created")} (UTC)</th>
                    <th></th>
                  </tr>
                </thead>
                <tbody>
                  {this.state.activeSessions.map((session) => (
                    <tr key={"session-" + session.id}>
                      <td>
                        {session.device}
                        {session.id === this.state.currentSessionId && (
                          <OverlayTrigger
                            placement="top"
                            overlay={
                              <Tooltip>{this.props.t("thisSession")}</Tooltip>
                            }
                          >
                            <span className="preferences-session-icon">
                              <IconCurrentSession size={16} />
                              <span className="visually-hidden">
                                {this.props.t("thisSession")}
                              </span>
                            </span>
                          </OverlayTrigger>
                        )}
                      </td>
                      <td className="text-nowrap">
                        {Formatting.getFormatterShort(false).format(
                          new Date(session.created),
                        )}
                      </td>
                      <td className="text-nowrap">
                        <a
                          href="#"
                          onClick={async (e) => {
                            e.preventDefault();
                            try {
                              await session.delete();
                              await this.loadActiveSessions();
                            } catch {
                              RuntimeConfig.logOut();
                            }
                          }}
                        >
                          {this.props.t("logout")}
                        </a>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <Button
                hidden={this.state.activeSessions?.length <= 1}
                type="button"
                variant="secondary"
                onClick={async () => {
                  const others = this.state.activeSessions.filter(
                    (s) => s.id !== this.state.currentSessionId,
                  );
                  try {
                    await Promise.all(others.map((s) => s.delete()));
                    await this.loadActiveSessions();
                  } catch {
                    RuntimeConfig.logOut();
                  }
                }}
              >
                {this.props.t("logoutOthers")}
              </Button>
            </div>
          )}
        </div>

        {/* --- */}
        {/* IDP */}
        {/* --- */}

        <div hidden={this.state.activeTab !== "idp"}>
          <div className="text-end">
            <a
              href={profilePageUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn-secondary btn-sm mb-2"
            >
              <IoLinkOutline className="feather me-1" />
              {this.props.t("manageProfile")}
            </a>
          </div>
          <iframe
            src={profilePageUrl}
            style={{ width: "100%", height: "65vh", borderWidth: 0 }}
            id="idp-profilepage-iframe"
            sandbox="allow-scripts allow-same-origin allow-forms"
          ></iframe>
        </div>

        {/* ------------ */}
        {/* INTEGRATIONS */}
        {/* ------------ */}

        <Form
          onSubmit={this.onSave}
          hidden={this.state.activeTab !== "integration"}
        >
          <h5 className="margin-top-15">{this.props.t("caldavCalendar")}</h5>
          {this.renderCaldav()}
        </Form>
      </>
    );
  }

  // The search page listens for arrow keys on window to change the booking
  // date and area. React-Bootstrap renders this dialog in a portal, but its
  // synthetic events still bubble through the React tree, so stopping them
  // here keeps them from reaching that window listener. Handlers inside the
  // dialog (e.g. arrow key navigation in Nav) still run, since they fire first.
  // Container inside the modal for date/time picker popups, so they stay
  // within the modal's focus trap. Must be a stable callback ref.
  setPickerContainer = (el: HTMLDivElement | null) => {
    if (el !== this.state.pickerContainer) {
      this.setState({ pickerContainer: el });
    }
  };

  onKeyDown = (e: React.KeyboardEvent) => {
    if (
      e.key === "ArrowLeft" ||
      e.key === "ArrowRight" ||
      e.key === "ArrowUp" ||
      e.key === "ArrowDown"
    ) {
      e.stopPropagation();
    }
  };

  render() {
    const credentials = Ajax.PERSISTER.readCredentialsFromLocalStorage();
    const profilePageUrl = Validation.isHttpsUrl(credentials.profilePageUrl)
      ? credentials.profilePageUrl
      : "";
    const showDialog =
      this.props.show &&
      !this.state.showReloadModal &&
      !this.state.showPasswordChangedModal;

    return (
      <div
        className="preferences-modal-keyboard-scope"
        onKeyDown={this.onKeyDown}
      >
        <Modal
          show={showDialog}
          onHide={this.requestHide}
          size="lg"
          fullscreen="md-down"
          scrollable={true}
          className="preferences-modal"
          aria-labelledby="preferences-modal-title"
        >
          <Modal.Header closeButton={true}>
            <Modal.Title
              id="preferences-modal-title"
              className="d-flex align-items-center gap-2"
            >
              <IconSettings className="feather" />
              {this.props.t("preferences")}
            </Modal.Title>
          </Modal.Header>
          <Modal.Body className="p-0">
            <div className="preferences-layout">
              <Nav
                variant="pills"
                className="preferences-nav"
                activeKey={this.state.activeTab}
                onSelect={(key) => {
                  if (key) {
                    if (
                      key !== this.state.activeTab &&
                      this.state.caldavEditing &&
                      this.getCaldavChange() === null
                    ) {
                      this.restoreCaldav();
                    }
                    this.setState({
                      activeTab: key as ActiveTab,
                      error: false,
                      caldavError: false,
                      invalidHint: "",
                    });
                  }
                }}
              >
                {this.renderNavItem("booking", IconBookings, "bookings")}
                {this.renderNavItem("style", IconStyle, "style")}
                {this.renderNavItem(
                  "security",
                  IconSecurity,
                  "security",
                  RuntimeConfig.EMBEDDED || RuntimeConfig.INFOS.idpLogin,
                )}
                {this.renderNavItem(
                  "idp",
                  IconSecurity,
                  "security",
                  RuntimeConfig.EMBEDDED ||
                    !RuntimeConfig.INFOS.idpLogin ||
                    !profilePageUrl,
                )}
                {this.renderNavItem(
                  "integration",
                  IconIntegrations,
                  "integrations",
                )}
              </Nav>
              <div className="preferences-content">{this.renderContent()}</div>
            </div>
          </Modal.Body>
          {this.state.showDiscardConfirm ? (
            <Modal.Footer className="preferences-discard" role="alert">
              <span className="preferences-discard-message">
                {this.props.t("confirmDiscard")}
              </span>
              <Button
                variant="secondary"
                onClick={() => this.setState({ showDiscardConfirm: false })}
              >
                {this.props.t("cancel")}
              </Button>
              <Button
                variant="danger"
                autoFocus={true}
                onClick={() => {
                  this.setState({ showDiscardConfirm: false });
                  this.props.onHide();
                }}
              >
                {this.props.t("discard")}
              </Button>
            </Modal.Footer>
          ) : (
            <Modal.Footer>
              <SaveButton
                submitting={this.state.submitting}
                onClick={() => this.onSave()}
              />
            </Modal.Footer>
          )}
          <div ref={this.setPickerContainer} />
        </Modal>
        <Modal
          show={this.state.showPasswordChangedModal}
          onHide={() => {}}
          backdrop="static"
          keyboard={false}
        >
          <Modal.Body>
            <p>{this.props.t("passwordChangedLoginAgain")}</p>
          </Modal.Body>
          <Modal.Footer>
            <Button variant="primary" onClick={() => window.location.reload()}>
              {this.props.t("ok")}
            </Button>
          </Modal.Footer>
        </Modal>
        <ReloadModal
          show={this.state.showReloadModal}
          title={this.props.t(
            this.state.activeTab === "style" ? "style" : "bookings",
          )}
        />
      </div>
    );
  }
}

export default withTranslation(PreferencesModal as any);
