import React from "react";
import {
  Form,
  Col,
  Row,
  Modal,
  Button,
  ListGroup,
  InputGroup,
  Nav,
  Alert,
  Badge,
} from "react-bootstrap";
import Loading from "../components/Loading";
import FullWidthModal from "../components/FullWidthModal";
import {
  IoFilter as FilterIcon,
  IoInformation as InfoIcon,
  IoLocation as LocationIcon,
  IoList as ListIcon,
  IoMap as MapIcon,
  IoCalendar as WeekIcon,
  IoScan as ScanIcon,
  IoAdd as AddIcon,
  IoRemove as RemoveIcon,
  IoTime as TimeIcon,
  IoTimerOutline as TimerIcon,
  IoCalendarOutline as CalendarIcon,
  IoPerson as NamesIcon,
} from "react-icons/io5";
import ErrorText from "../types/ErrorText";
import { NextRouter } from "next/router";
import NavBar from "@/components/NavBar";
import RuntimeConfig from "@/components/RuntimeConfig";
import withReadyRouter from "@/components/withReadyRouter";
import { Tooltip } from "react-tooltip";
import MarkdownRenderer from "../components/MarkdownRenderer";
import {
  Loader as IconLoad,
  Calendar as IconCalendar,
  RefreshCw as IconRefresh,
  Clock as IconPending,
  Clock as IconTime,
  MapPin as IconArea,
  ShieldOff as IconNoApproval,
  Shield as IconApproval,
  CheckCircle as IconSuccess,
  AlertTriangle as IconError,
  Info as IconInfo,
  UserPlus as IconAddBuddy,
  MessageSquare as IconSubject,
} from "react-feather";
import { Calendar, View } from "react-big-calendar";
import CustomToolbar from "@/components/calendar/CustomToolbar";
import {
  bookingToCalendarEvent,
  CalendarEvent,
} from "@/components/calendar/CustomEvent";
import { getCalendarComponents } from "@/components/calendar/CalendarComponents";
import "react-big-calendar/lib/css/react-big-calendar.css";
import { getIcal } from "@/components/Ical";
import {
  TransformWrapper,
  TransformComponent,
  MiniMap,
  ReactZoomPanPinchContentRef,
} from "react-zoom-pan-pinch";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import CalendarButton from "@/components/button/CalendarButton";
import SpaceAttributeValue from "@/types/SpaceAttributeValue";
import SearchAttribute from "@/types/SearchAttribute";
import Buddy from "@/types/Buddy";
import SpaceAttribute from "@/types/SpaceAttribute";
import Location from "@/types/Location";
import Space from "@/types/Space";
import Ajax from "@/util/Ajax";
import Booking from "@/types/Booking";
import Formatting from "@/util/Formatting";
import RecurringBooking, {
  RecurringBookingCreateResult,
} from "@/types/RecurringBooking";
import AjaxError from "@/util/AjaxError";
import UserPreference from "@/types/UserPreference";
import User from "@/types/User";
import DateTimePicker from "@/components/DateTimePicker";
import IconTextButton from "@/components/IconTextButton";
import IconButton from "@/components/IconButton";
import DateUtil from "@/util/DateUtil";
import CalendarUtil from "@/util/CalendarUtil";
import SearchUtil from "@/util/SearchUtil";
import BrowserUtil from "@/util/BrowserUtil";
import RendererUtils from "@/util/RendererUtils";
import SpaceTrapezoidOutline from "@/components/SpaceTrapezoidOutline";
import SpaceApprovalIcon from "@/components/SpaceApprovalIcon";
import SpacePhotoIcon from "@/components/SpacePhotoIcon";
import ConfirmModal from "@/components/ConfirmModal";
import AlertModal from "@/components/AlertModal";
import PluginEmbed from "@/components/PluginEmbed";
import SpaceImageViewer from "@/components/SpaceImageViewer";
import SpaceImageButton from "@/components/button/SpaceImageButton";

// Must match the mobile media query in Search.css (max-width: 991.98px)
const MOBILE_PANEL_BREAKPOINT = 992;

// Below these viewport widths the desktop top row cannot fit the
// date/time one-liner next to the location selector and the map/list
// switch, so it switches to the compact two-row layout: the date/time
// panel spans the full width and the other panels move below it.
// Multi-day mode shows two date pickers and needs more room, hence the
// higher threshold.
const COMPACT_DATETIME_BREAKPOINT = 1200;
const COMPACT_DATETIME_MULTIDAY_BREAKPOINT = 1400;

type AvailabilityCategory =
  "free" | "partial" | "booked" | "self" | "buddy" | "disallowed";

interface State {
  earliestEnterDate: Date;
  enter: Date;
  leave: Date;
  locationId: string;
  bookingCount: number;
  showBookingNames: boolean;
  showSpaceImage: boolean;
  spaceImageReturnTo: "showBookingNames" | "showConfirm";
  selectedSpace: Space | null;
  showConfirm: boolean;
  // IDs of the spaces offered in the confirm modal when opened via a direct
  // link (empty otherwise). More than one ID lets the user pick a space.
  directLinkSpaceIds: string[];
  showLocationDetails: boolean;
  showSearchModal: boolean;
  showSuccess: boolean;
  showError: boolean;
  errorText: string;
  loading: boolean;
  listView: boolean;
  // mobile bottom panel pulled down so only its handle stays visible
  mobileControlsCollapsed: boolean;
  showBookerNamesOnMap: boolean;
  prefEnterTime: number;
  prefWorkdayStart: string;
  prefWorkdayEnd: string;
  prefWorkdays: number[];
  prefLocationId: string;
  prefBookedColor: string;
  prefNotBookedColor: string;
  prefSelfBookedColor: string;
  prefPartiallyBookedColor: string;
  prefBuddyBookedColor: string;
  prefDisallowedColor: string;
  attributeValues: SpaceAttributeValue[];
  searchAttributesLocation: SearchAttribute[];
  searchAttributesSpace: SearchAttribute[];
  confirmingBooking: boolean;
  showCancelBookingConfirm: boolean;
  activeTabFilterModal: string;
  createdBookingId: string;
  subject: string;
  showRecurringOptions: boolean;
  cancelSeries: boolean;
  recurrence: {
    precheckResults: RecurringBookingCreateResult[];
    precheckLoading: boolean;
    precheckNumSuccess: number;
    precheckNumErrors: number;
    precheckErrorCodes: number[];
    active: boolean;
    finalNumBookings: number;
    cadence: number;
    cycle: number;
    weekdays: number[];
    end: Date;
  };

  selectionMultiDay: boolean;
  selectionAllDay: boolean;

  showSpaceCalendar: boolean;
  spaceCalendarDate: Date;
  spaceCalendarView: View;
  spaceCalendarBookings: Booking[];
  spaceCalendarLoading: boolean;
  spaceCalendarReturnTo: "showBookingNames" | "showConfirm";
  windowWidth: number;
  alertMessage: string | null;
  // announcement text per location ID the user has closed in this session
  dismissedAnnouncements: Record<string, string>;
  activeIntegrationId: string | null;
  // availability categories toggled off via the map legend
  hiddenCategories: AvailabilityCategory[];
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Search extends React.Component<Props, State> {
  data: Space[];
  locations: Location[];
  mapData: any;
  transformWrapperRef: React.RefObject<ReactZoomPanPinchContentRef | null>;
  mobilePanelRef: React.RefObject<HTMLDivElement | null>;
  // drag state of the mobile panel handle (null when not dragging)
  handleDrag: {
    startY: number;
    startTranslate: number;
    moved: boolean;
  } | null = null;
  buddies: Buddy[];
  availableAttributes: SpaceAttribute[];
  recurrenceMaxEndDate: Date;
  loadSpacesRequestId: number = 0;
  loadSpacesInFlight: number = 0;

  // time set *before* allDay option was selected
  resetEnterTime: Date | undefined;
  resetLeaveTime: Date | undefined;

  // whether to auto update the enter time (stopped after first manual time change)
  autoUpdateEnterTimeToPrefWorkdayStart: boolean = true;

  constructor(props: any) {
    super(props);
    this.data = [];
    this.locations = [];
    this.mapData = null;
    this.buddies = [];
    this.availableAttributes = [];
    this.transformWrapperRef = React.createRef();
    this.mobilePanelRef = React.createRef();
    this.recurrenceMaxEndDate = new Date(
      new Date().valueOf() +
        RuntimeConfig.INFOS.maxDaysInAdvance * 24 * 60 * 60 * 1000,
    );
    this.recurrenceMaxEndDate.setHours(23, 59, 59, 0);
    this.state = {
      earliestEnterDate: DateUtil.getTodayStart(),
      enter: new Date(),
      leave: new Date(),
      locationId: "",
      bookingCount: 0,
      showBookingNames: false,
      showSpaceImage: false,
      spaceImageReturnTo: "showConfirm",
      selectedSpace: null,
      showConfirm: false,
      directLinkSpaceIds: [],
      confirmingBooking: false,
      showCancelBookingConfirm: false,
      showLocationDetails: false,
      showSearchModal: false,
      showSuccess: false,
      showError: false,
      errorText: "",
      alertMessage: null,
      dismissedAnnouncements: {},
      loading: true,
      // A highlighted space is only visible on the map, so the map is shown
      // regardless of the saved view (which is left unchanged)
      listView: (() =>
        !this.getHighlightSpaceId() &&
        BrowserUtil.tryLocalStorageGetItem(
          BrowserUtil.LOCAL_STORAGE_KEY_SEARCH_VIEW,
          RuntimeConfig.INFOS.defaultBookingView === "list" ? "1" : "0",
        ) === "1")(),
      showBookerNamesOnMap: (() =>
        BrowserUtil.tryLocalStorageGetItem(
          BrowserUtil.LOCAL_STORAGE_KEY_SEARCH_BOOKER_NAMES,
          "0",
        ) === "1")(),
      prefEnterTime: 0,
      prefWorkdayStart: UserPreference.DEFAULT_WORKDAY_START,
      prefWorkdayEnd: UserPreference.DEFAULT_WORKDAY_END,
      prefWorkdays: [],
      prefLocationId: "",
      prefBookedColor: "#ff453a",
      prefNotBookedColor: "#30d158",
      prefSelfBookedColor: "#b825de",
      prefPartiallyBookedColor: "#ff9100",
      prefBuddyBookedColor: "#2415c5",
      prefDisallowedColor: "#eeeeee",
      attributeValues: [],
      searchAttributesLocation: [],
      searchAttributesSpace: [],
      activeTabFilterModal: "tab-filter-area",
      createdBookingId: "",
      subject: "",
      showRecurringOptions: false,
      cancelSeries: false,
      recurrence: {
        active: false,
        finalNumBookings: 0,
        cadence: RecurringBooking.CadenceNone,
        cycle: 1, // every x days/weeks/months
        weekdays: [], // only used if cadence is weekly
        end: new Date(this.recurrenceMaxEndDate.valueOf()),
        precheckResults: [],
        precheckLoading: false,
        precheckNumSuccess: 0,
        precheckNumErrors: 0,
        precheckErrorCodes: [],
      },

      selectionAllDay: false,
      selectionMultiDay: false,

      showSpaceCalendar: false,
      spaceCalendarDate: new Date(),
      spaceCalendarView: "week",
      spaceCalendarBookings: [],
      spaceCalendarLoading: false,
      spaceCalendarReturnTo: "showBookingNames",
      windowWidth: typeof window !== "undefined" ? window.innerWidth : 1024,
      activeIntegrationId: null,
      mobileControlsCollapsed: false,
      hiddenCategories: [],
    };
  }

  onWindowResize = () => {
    this.setState({ windowWidth: window.innerWidth }, () => this.centerMap());
  };

  toggleIntegration = (id: string) => {
    this.setState(
      (prevState) => ({
        activeIntegrationId: prevState.activeIntegrationId === id ? null : id,
      }),
      () => this.centerMap(),
    );
  };

  // Same as clicking the active nav item again, but driven by the plugin's
  // own close control (e.g. a chat assistant's close button) via
  // PluginEmbed's onClose.
  closeIntegration = () => {
    this.setState({ activeIntegrationId: null }, () => this.centerMap());
  };

  getActiveBookingUIIntegration = (): any | null => {
    if (!this.state.activeIntegrationId) {
      return null;
    }
    return (
      RuntimeConfig.INFOS.bookingUIIntegrations.find(
        (item) => item.id === this.state.activeIntegrationId,
      ) ?? null
    );
  };

  onKeyDown = (e: KeyboardEvent) => {
    if (e.altKey || e.ctrlKey || e.metaKey) {
      return;
    }
    if (
      e.key !== "ArrowLeft" &&
      e.key !== "ArrowRight" &&
      e.key !== "ArrowUp" &&
      e.key !== "ArrowDown"
    ) {
      return;
    }
    const target = e.target;
    if (
      target instanceof HTMLElement &&
      (["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName) ||
        target.isContentEditable)
    ) {
      return;
    }
    if (
      this.state.showConfirm ||
      this.state.showSearchModal ||
      this.state.showLocationDetails ||
      this.state.showSpaceCalendar ||
      this.state.showSpaceImage ||
      this.state.showBookingNames ||
      this.state.showRecurringOptions
    ) {
      return;
    }
    if (document.querySelector(".flatpickr-calendar.open")) {
      return;
    }

    if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
      if (!this.state.locationId) {
        return;
      }
      e.preventDefault();
      if (e.key === "ArrowLeft") {
        if (DateUtil.isSameDay(this.state.enter, DateUtil.getTodayStart())) {
          return;
        }
        this.updateEnterAndLeaveDate(
          DateUtil.prevDay(this.state.enter),
          DateUtil.prevDay(this.state.leave),
        );
      } else {
        this.updateEnterAndLeaveDate(
          DateUtil.nextDay(this.state.enter),
          DateUtil.nextDay(this.state.leave),
        );
      }
    } else {
      e.preventDefault();
      this.changeLocationRelative(e.key === "ArrowUp" ? -1 : 1);
    }
  };

  changeLocationRelative = (direction: 1 | -1) => {
    const enabledLocations = this.locations.filter((l) => l.enabled);
    if (enabledLocations.length === 0) {
      return;
    }
    const currentIndex = enabledLocations.findIndex(
      (l) => l.id === this.state.locationId,
    );
    const newIndex =
      currentIndex === -1
        ? 0
        : (currentIndex + direction + enabledLocations.length) %
          enabledLocations.length;
    const newLocation = enabledLocations[newIndex];
    if (newLocation && newLocation.id !== this.state.locationId) {
      this.changeLocation(newLocation.id);
    }
  };

  componentDidMount = () => {
    window.addEventListener("resize", this.onWindowResize);
    window.addEventListener("keydown", this.onKeyDown);
    if (!Ajax.hasAccessToken()) {
      this.props.router.push({
        pathname: "/login",
        query: { redir: this.props.router.asPath },
      });
      return;
    }
    this.loadItems();
    this.openIntegrationFromQuery();
  };

  // Lets NavBar's booking UI integration nav items work from any page: they
  // navigate to /search?openIntegration=<id>, and this opens the panel once
  // the page has mounted here, then strips the one-shot param from the URL.
  openIntegrationFromQuery = () => {
    const id = this.props.router.query["openIntegration"];
    if (typeof id !== "string" || !id) {
      return;
    }
    const integration = RuntimeConfig.INFOS.bookingUIIntegrations.find(
      (item) =>
        item.id === id && RuntimeConfig.canSeeBookingUIIntegration(item),
    );
    if (!integration) {
      return;
    }
    this.setState({ activeIntegrationId: id });
    const { openIntegration, ...query } = this.props.router.query;
    this.props.router.replace(
      { pathname: this.props.router.pathname, query },
      undefined,
      { shallow: true },
    );
  };

  componentWillUnmount = () => {
    window.removeEventListener("resize", this.onWindowResize);
    window.removeEventListener("keydown", this.onKeyDown);
  };

  loadItems = () => {
    const promises = [
      this.loadLocations(),
      this.loadPreferences(),
      this.initCurrentBookingCount(),
    ];
    if (!RuntimeConfig.INFOS.disableBuddies && RuntimeConfig.INFOS.showNames) {
      promises.push(this.loadBuddies());
    }
    promises.push(this.loadAvailableAttributes());
    Promise.all(promises).then(() => {
      this.initDates();
      if (this.state.locationId === "" && this.locations.length > 0) {
        const defaultLocationId = this.getPreferredLocationId(
          (this.props.router.query["lid"] as string) || "",
        );
        // A repeated parameter (?sid=A&sid=B) arrives as an array
        const sidQuery = this.props.router.query["sid"];
        const sidParam = Array.isArray(sidQuery)
          ? sidQuery.join(",")
          : sidQuery || "";
        const spaceIds = Array.from(
          new Set(
            sidParam
              .split(",")
              .map((id) => id.trim())
              .filter((id) => id),
          ),
        );
        this.setState({ locationId: defaultLocationId }, () => {
          if (!defaultLocationId) {
            this.setState({ loading: false }, () => this.updateUrlParams());
            return;
          }
          this.getLocation()
            ?.getAttributes(true)
            .then((attributes) => {
              this.loadMap(this.state.locationId).then(() => {
                this.setState(
                  {
                    attributeValues: attributes,
                    loading: false,
                  },
                  () => {
                    // v4 centerOnInit is unreliable because TransformComponent may mount
                    // before map data is loaded, causing centering with 0-size content.
                    // Instead, center explicitly after data is loaded and React has painted.
                    requestAnimationFrame(() => this.centerMap());
                    this.updateUrlParams();
                  },
                );
                this.openDirectLink(spaceIds);
              });
            });
        });
      } else {
        this.setState({ loading: false }, () => this.updateUrlParams());
      }
    });
  };

  loadPreferences = async (): Promise<void> => {
    const self = this;
    return new Promise<void>(function (resolve, reject) {
      UserPreference.list()
        .then((list) => {
          const state: any = {};
          list.forEach((s) => {
            if (typeof window !== "undefined") {
              if (s.name === UserPreference.PREF_ENTER_TIME)
                state.prefEnterTime = window.parseInt(s.value);
              if (s.name === UserPreference.PREF_WORKDAY_START)
                state.prefWorkdayStart =
                  DateUtil.parseTimeString(s.value) ??
                  UserPreference.DEFAULT_WORKDAY_START;
              if (s.name === UserPreference.PREF_WORKDAY_END)
                state.prefWorkdayEnd =
                  DateUtil.parseTimeString(s.value) ??
                  UserPreference.DEFAULT_WORKDAY_END;
              if (s.name === UserPreference.PREF_WORKDAYS)
                state.prefWorkdays = s.value
                  .split(",")
                  .map((val) => window.parseInt(val));
            }
            if (s.name === UserPreference.PREF_LOCATION_ID)
              state.prefLocationId = s.value;
            if (s.name === UserPreference.PREF_BOOKED_COLOR)
              state.prefBookedColor = s.value;
            if (s.name === UserPreference.PREF_NOT_BOOKED_COLOR)
              state.prefNotBookedColor = s.value;
            if (s.name === UserPreference.PREF_SELF_BOOKED_COLOR)
              state.prefSelfBookedColor = s.value;
            if (s.name === UserPreference.PREF_PARTIALLY_BOOKED_COLOR)
              state.prefPartiallyBookedColor = s.value;
            if (s.name === UserPreference.PREF_BUDDY_BOOKED_COLOR)
              state.prefBuddyBookedColor = s.value;
            if (s.name === UserPreference.PREF_DISALLOWED_COLOR)
              state.prefDisallowedColor = s.value;
          });
          if (RuntimeConfig.INFOS.dailyBasisBooking) {
            state.prefWorkdayStart = "00:00";
            state.prefWorkdayEnd = "23:59";
          }
          self.setState(
            {
              ...state,
            },
            () => resolve(),
          );
        })
        .catch((e) => reject(e));
    });
  };

  initCurrentBookingCount = (): Promise<void> => {
    return Booking.list().then((list) => {
      return new Promise<void>((resolve) => {
        this.setState({ bookingCount: list.length }, () => resolve());
      });
    });
  };

  getPreferredLocationId = (previousLocationId?: string) => {
    if (previousLocationId !== undefined) {
      if (
        this.locations.find((e) => e.id === previousLocationId && e.enabled) !==
        undefined
      ) {
        return previousLocationId;
      }
    }
    if (
      this.state.prefLocationId &&
      this.locations.find(
        (e) => e.id === this.state.prefLocationId && e.enabled,
      ) !== undefined
    ) {
      return this.state.prefLocationId;
    }
    const orgDefaultLocationId = RuntimeConfig.INFOS.defaultLocationId;
    if (
      orgDefaultLocationId &&
      this.locations.find((e) => e.id === orgDefaultLocationId && e.enabled) !==
        undefined
    ) {
      return orgDefaultLocationId;
    }
    for (let location of this.locations) {
      if (location.enabled) {
        return location.id;
      }
    }
    return "";
  };

  managedUrlParams = ["lid", "enter", "leave", "allDay", "multiDay"];

  updateUrlParams = () => {
    const currentQuery = this.props.router.query;
    const preserved: Record<string, string> = {};
    Object.entries(currentQuery).forEach(([key, value]) => {
      if (this.managedUrlParams.includes(key) || typeof value !== "string") {
        return;
      }
      preserved[key] = value;
    });
    const query: Record<string, string> = {
      ...preserved,
      ...(this.state.locationId && { lid: this.state.locationId }),
      enter: DateUtil.formatToDateTimeString(this.state.enter),
      leave: DateUtil.formatToDateTimeString(this.state.leave),
      ...(this.state.selectionAllDay && { allDay: "1" }),
      ...(this.state.selectionMultiDay && { multiDay: "1" }),
    };
    const sortedQueryString = (params: Record<string, string>) =>
      Object.keys(params)
        .sort()
        .map((key) => `${key}=${params[key]}`)
        .join("&");
    if (
      sortedQueryString(query) ===
      sortedQueryString(currentQuery as Record<string, string>)
    ) {
      return;
    }
    this.props.router.replace(
      { pathname: this.props.router.pathname, query },
      undefined,
      { shallow: true },
    );
  };

  isFullDaySelectionAllowed = (): boolean =>
    RuntimeConfig.INFOS.maxBookingDurationHours > 24;

  initDates = () => {
    const { enter, leave } = DateUtil.getNextPreferredEnterAndLeaveTime(
      this.state.prefEnterTime,
      this.state.prefWorkdayStart,
      this.state.prefWorkdayEnd,
      this.state.prefWorkdays,
      RuntimeConfig.INFOS.dailyBasisBooking,
    );

    const selectionAllDay =
      this.props.router.query["allDay"] === "1" &&
      !RuntimeConfig.INFOS.dailyBasisBooking &&
      this.isFullDaySelectionAllowed();
    const selectionMultiDay =
      this.props.router.query["multiDay"] === "1" &&
      this.isFullDaySelectionAllowed();
    const enterParam = this.props.router.query["enter"];
    const leaveParam = this.props.router.query["leave"];
    let { enter: queryEnter, leave: queryLeave } =
      DateUtil.resolveLinkEnterAndLeave(
        typeof enterParam === "string" ? enterParam : undefined,
        typeof leaveParam === "string" ? leaveParam : undefined,
        enter,
        leave,
        this.state.prefWorkdayEnd,
        RuntimeConfig.INFOS.dailyBasisBooking,
      );
    if (selectionAllDay) {
      queryEnter = DateUtil.setHoursToMin(queryEnter);
      queryLeave = DateUtil.setHoursToMax(queryLeave);
    }
    if (!selectionMultiDay && !DateUtil.isSameDay(queryEnter, queryLeave)) {
      queryLeave = DateUtil.setHoursToMax(new Date(queryEnter));
    }

    this.setState({
      earliestEnterDate: enter,
      enter: queryEnter,
      leave: queryLeave,
      selectionAllDay: selectionAllDay,
      selectionMultiDay: selectionMultiDay,
    });
  };

  loadLocations = async (): Promise<void> => {
    return Location.list(true).then((list) => {
      this.locations = list;
    });
  };

  loadAvailableAttributes = async (): Promise<void> => {
    return SpaceAttribute.list().then((attributes) => {
      const availableAttributes: SpaceAttribute[] = Object.assign(
        [],
        attributes,
      );
      if (this.buddies.length > 0) {
        const buddyOptions = new Map<string, string>();
        buddyOptions.set("*", this.props.t("any"));
        this.buddies.forEach((buddy) =>
          buddyOptions.set(buddy.id, buddy.buddy.email),
        );
        availableAttributes.unshift(
          new SpaceAttribute(
            "buddyOnSite",
            this.props.t("myBuddies"),
            4,
            false,
            true,
            buddyOptions,
          ),
        );
      }
      availableAttributes.unshift(
        new SpaceAttribute(
          "numFreeSpaces",
          this.props.t("numFreeSpaces"),
          1,
          false,
          true,
        ),
      );
      availableAttributes.unshift(
        new SpaceAttribute(
          "numSpaces",
          this.props.t("numSpaces"),
          1,
          false,
          true,
        ),
      );
      this.availableAttributes = availableAttributes;
    });
  };

  loadBuddies = async (): Promise<void> => {
    return Buddy.list().then((list) => {
      this.buddies = list;
    });
  };

  loadMap = async (locationId: string) => {
    this.setState({ loading: true });
    return Location.get(locationId, true).then((location) => {
      return this.loadSpaces(location.id).then(() => {
        return Ajax.get(location.getMapUrl(true)).then((mapData) => {
          this.mapData = mapData.json;
        });
      });
    });
  };

  loadSpaces = async (locationId: string) => {
    this.setState({ loading: true, hiddenCategories: [] });
    // Responses may complete out of order (e.g. rapid picker changes): only the
    // most recent request may update the data.
    const requestId = ++this.loadSpacesRequestId;
    this.loadSpacesInFlight++;
    try {
      const data = await Space.listAvailability(
        locationId,
        this.state.enter,
        this.state.leave,
        this.state.searchAttributesSpace,
        true,
      );
      if (requestId === this.loadSpacesRequestId) {
        this.data = data;
      }
    } finally {
      this.loadSpacesInFlight--;
    }
  };

  renderLocations = () => {
    return this.locations.map((location) => {
      return (
        <option
          value={location.id}
          key={location.id}
          disabled={!location.enabled}
        >
          {location.name}
          {location.id === this.state.prefLocationId &&
          location.id !== this.state.locationId
            ? " (♥)"
            : ""}
        </option>
      );
    });
  };

  setRecurrenceEndDate = (value: Date | [Date | null, Date | null]) => {
    const date = value instanceof Date ? value : value[0];
    if (date == null) {
      return;
    }
    date.setHours(23, 59, 59, 0);
    this.setState(
      {
        recurrence: {
          ...this.state.recurrence,
          end: date,
        },
      },
      () => this.onRecurrenceOptionsChanged(),
    );
  };

  /**
   * @param enter new enter time or null if enter time should remain unchanged
   * @param leave new leave time or null if enter time should remain unchanged
   */
  updateEnterAndLeaveDate = (enter: Date | null, leave: Date | null) => {
    const result = SearchUtil.calculateNewEnterAndLeave(
      this.state.enter,
      this.state.leave,
      this.state.selectionMultiDay,
      RuntimeConfig.INFOS.dailyBasisBooking,
      this.autoUpdateEnterTimeToPrefWorkdayStart,
      this.state.prefWorkdayStart,
      enter,
      leave,
    );
    if (result === null) return;

    const { newEnter, newLeave } = result;
    this.autoUpdateEnterTimeToPrefWorkdayStart =
      result.autoUpdateEnterTimeToPrefWorkdayStart;

    const stateEnter = newEnter ?? this.state.enter;
    const stateLeave = newLeave ?? this.state.leave;
    const state = {
      enter: stateEnter,
      leave: stateLeave,
    };

    const dateChangedCallback = () => {
      const promises = [
        this.initCurrentBookingCount(),
        this.loadSpaces(this.state.locationId),
      ];
      Promise.all(promises).then(() => {
        if (this.loadSpacesInFlight > 0) {
          // a newer request is still pending and will finish the update
          return;
        }
        this.setState({ loading: false }, () => {
          if (this.state.showConfirm) {
            this.refreshDirectLinkSelection();
          }
        });
      });
      this.updateUrlParams();
    };
    this.setState(state, () => dateChangedCallback());
  };

  changeLocation = (id: string) => {
    this.setState(
      {
        locationId: id,
        loading: true,
      },
      () => {
        this.updateUrlParams();
        this.getLocation()
          ?.getAttributes(true)
          .then((attributes) => {
            this.loadMap(id).then(() => {
              this.setState(
                {
                  attributeValues: attributes,
                  loading: false,
                },
                () => this.centerMap(),
              );
            });
          });
      },
    );
  };

  // Handles direct links (?sid=<id>[,<id>...]). A single bookable space opens
  // the confirm modal directly. Several spaces open it with a space dropdown.
  openDirectLink = (spaceIds: string[]) => {
    const spaces = spaceIds
      .map((id) => this.data.find((item) => item.id === id))
      .filter((s): s is Space => !!s && s.allowed && s.enabled);
    if (spaces.length === 0) {
      return;
    }
    if (spaces.length === 1) {
      this.onSpaceSelect(spaces[0], [spaces[0].id]);
      return;
    }
    this.setState(
      {
        showConfirm: true,
        selectedSpace: spaces.find((s) => s.available) ?? null,
        directLinkSpaceIds: spaces.map((s) => s.id),
        cancelSeries: false,
      },
      () => this.resetRecurrence(),
    );
  };

  // Re-resolves the spaces offered by a direct link after the availability
  // data was reloaded (e.g. because the user adjusted the times). Keeps the
  // current choice if it is still available, else picks the first available.
  refreshDirectLinkSelection = () => {
    const spaces = this.state.directLinkSpaceIds
      .map((id) => this.data.find((item) => item.id === id))
      .filter((s): s is Space => !!s);
    if (spaces.length === 0) {
      return;
    }
    const current = spaces.find((s) => s.id === this.state.selectedSpace?.id);
    let selected: Space | null = current ?? null;
    if (spaces.length > 1 && !current?.available) {
      selected = spaces.find((s) => s.available) ?? current ?? null;
    }
    this.setState({ selectedSpace: selected }, () => this.resetRecurrence());
  };

  openSpaceImage = (returnTo: "showBookingNames" | "showConfirm") => {
    this.setState({
      [returnTo]: false,
      showSpaceImage: true,
      spaceImageReturnTo: returnTo,
    } as any);
  };

  closeSpaceImage = () => {
    this.setState({
      showSpaceImage: false,
      [this.state.spaceImageReturnTo]: true,
    } as any);
  };

  onDirectLinkSpaceChange = (spaceId: string) => {
    const space = this.data.find((item) => item.id === spaceId);
    this.setState({ selectedSpace: space ?? null });
  };

  onSpaceSelect = (item: Space, directLinkSpaceIds: string[] = []) => {
    if (!item.allowed || !item.enabled) {
      return;
    }
    if (item.available) {
      this.setState(
        {
          showConfirm: true,
          selectedSpace: item,
          directLinkSpaceIds: directLinkSpaceIds,
          cancelSeries: false,
        },
        () => this.resetRecurrence(),
      );
    } else {
      const bookings = Booking.createFromRawArray(item.rawBookings);
      if (!item.available && bookings?.length > 0) {
        this.setState({
          showBookingNames: true,
          selectedSpace: item,
        });
      }
    }
  };

  getAvailabilityStyle = (item: Space, bookings: Booking[]) =>
    this.getAvailabilityColor(this.getAvailabilityCategory(item, bookings));

  getAvailabilityColor = (category: AvailabilityCategory) => {
    switch (category) {
      case "self":
        return this.state.prefSelfBookedColor;
      case "buddy":
        return this.state.prefBuddyBookedColor;
      case "disallowed":
        return this.state.prefDisallowedColor;
      case "partial":
        return this.state.prefPartiallyBookedColor;
      case "free":
        return this.state.prefNotBookedColor;
      default:
        return this.state.prefBookedColor;
    }
  };

  getAvailabilityCategory = (
    item: Space,
    bookings: Booking[],
  ): AvailabilityCategory => {
    const myDesk = bookings.find(
      (b) => b.user.email === RuntimeConfig.INFOS.username,
    );
    const buddiesEmails = this.buddies.map((i) => i.buddy.email);
    const myBuddyDesk = bookings.find((b) =>
      buddiesEmails.includes(b.user.email),
    );

    if (myDesk) {
      return "self";
    }

    if (myBuddyDesk) {
      return "buddy";
    }

    if (!item.allowed || !item.enabled) {
      return "disallowed";
    }

    if (
      RuntimeConfig.INFOS.maxHoursPartiallyBookedEnabled &&
      bookings.length > 0
    ) {
      let prefWorkdayStartDate = DateUtil.setTimeFromTimeString(
        this.state.enter,
        this.state.prefWorkdayStart,
      );
      prefWorkdayStartDate =
        DateUtil.convertToFakeUTCDate(prefWorkdayStartDate);
      let prefWorkdayEndDate = DateUtil.setTimeFromTimeString(
        this.state.leave,
        this.state.prefWorkdayEnd,
      );
      prefWorkdayEndDate = DateUtil.convertToFakeUTCDate(prefWorkdayEndDate);

      let leastEnter = bookings.reduce((a, b) =>
        a.enter < b.enter ? a : b,
      ).enter;
      if (leastEnter < prefWorkdayStartDate) {
        leastEnter = prefWorkdayStartDate;
      }

      let maxLeave = bookings.reduce((a, b) =>
        a.leave > b.leave ? a : b,
      ).leave;
      if (maxLeave > prefWorkdayEndDate) {
        maxLeave = prefWorkdayEndDate;
      }
      const hours =
        (maxLeave.getTime() - leastEnter.getTime()) / 1000 / 60 / 60;

      if (hours < RuntimeConfig.INFOS.maxHoursPartiallyBooked) {
        return "partial";
      }
    }

    return item.available ? "free" : "booked";
  };

  toggleLegendCategory = (category: AvailabilityCategory) => {
    this.setState((prev) => ({
      hiddenCategories: prev.hiddenCategories.includes(category)
        ? prev.hiddenCategories.filter((c) => c !== category)
        : [...prev.hiddenCategories, category],
    }));
  };

  renderMapLegend = () => {
    const counts = new Map<AvailabilityCategory, number>();
    this.data.forEach((item) => {
      const category = this.getAvailabilityCategory(
        item,
        Booking.createFromRawArray(item.rawBookings),
      );
      counts.set(category, (counts.get(category) ?? 0) + 1);
    });
    const entries: { category: AvailabilityCategory; label: string }[] = [
      { category: "free", label: "colorNotBooked" },
      { category: "partial", label: "colorPartiallyBooked" },
      { category: "booked", label: "colorAlreadyBooked" },
      { category: "self", label: "colorSelfBooked" },
      { category: "buddy", label: "colorBuddyBooked" },
      { category: "disallowed", label: "colorDisallowed" },
    ];
    return (
      <ul className="map-legend" aria-label={this.props.t("bookingcolors")}>
        {entries
          .filter(
            (e) =>
              e.category === "free" ||
              e.category === "booked" ||
              (counts.get(e.category) ?? 0) > 0 ||
              this.state.hiddenCategories.includes(e.category),
          )
          .map((e) => {
            const hidden = this.state.hiddenCategories.includes(e.category);
            return (
              <li key={e.category}>
                <button
                  type="button"
                  className={
                    "map-legend-toggle" + (hidden ? " map-legend-hidden" : "")
                  }
                  aria-pressed={!hidden}
                  onClick={() => this.toggleLegendCategory(e.category)}
                >
                  <span
                    className="map-legend-swatch"
                    style={
                      {
                        ["--space-color" as string]: this.getAvailabilityColor(
                          e.category,
                        ),
                      } as React.CSSProperties
                    }
                  ></span>
                  {this.props.t(e.label)}
                  <span className="map-legend-count">
                    {counts.get(e.category) ?? 0}
                  </span>
                </button>
              </li>
            );
          })}
        {this.state.windowWidth >= MOBILE_PANEL_BREAKPOINT &&
          RuntimeConfig.INFOS.showNames && (
            <li className="map-legend-names">
              {this.renderBookerNamesToggle()}
            </li>
          )}
      </ul>
    );
  };

  isApprovalPending = (bookings: Booking[]) =>
    bookings.length > 0 && bookings.every((b) => !b.approved);

  renderItem = (item: Space) => {
    const bookings = Booking.createFromRawArray(item.rawBookings);
    const boxStyle: React.CSSProperties = {
      position: "absolute",
      left: item.x,
      top: item.y,
      width: item.width,
      height: item.height,
      transform: `rotate(${item.rotation}deg)`,
      cursor:
        (item.enabled && item.allowed && item.available) ||
        (bookings && bookings.length > 0)
          ? "pointer"
          : "default",
      ["--space-color" as string]: this.getAvailabilityStyle(item, bookings),
      borderRadius: item.shape === "circle" ? "50%" : undefined,
      clipPath:
        item.shape === "trapezoid"
          ? "polygon(20% 0%, 80% 0%, 100% 100%, 0% 100%)"
          : undefined,
    } as React.CSSProperties;
    const textStyle: React.CSSProperties = {
      textAlign: "center",
      fontSize: RendererUtils.spaceFontSizePx(item.fontSize),
    };
    const innerStyle: React.CSSProperties = {
      transform: `rotate(${-item.rotation}deg)`,
      display: "flex",
      flexDirection: "column",
      alignItems: "center",
      justifyContent: "center",
      width: "100%",
      height: "100%",
    };
    const className =
      "space space-box space-tinted" +
      (item.shape === "trapezoid" ? " space-trapezoid" : "") +
      (RendererUtils.isSpaceVertical(item.width, item.height, item.rotation)
        ? " space-box-vertical"
        : "") +
      (this.isApprovalPending(bookings) ? " booking-pending" : "");
    const hasImage = RuntimeConfig.INFOS.featureSpaceImages && item.hasImage;
    const showBookerNames =
      this.state.showBookerNamesOnMap && RuntimeConfig.INFOS.showNames;
    const bookedEntry = item.rawBookings[0];
    const bookerName = bookedEntry
      ? (RuntimeConfig.INFOS.showNames
          ? RendererUtils.fullname(
              bookedEntry.userFirstname,
              bookedEntry.userLastname,
            )
          : "") || bookedEntry.userEmail
      : "";
    const freeFrom = bookedEntry
      ? this.props.t("freeFrom", {
          time: Formatting.getBookingDateFormatter().format(
            DateUtil.getNextFreeEnterTime(
              new Date(bookedEntry.leave),
              this.getLocation()?.bookableDays,
            ),
          ),
        })
      : "";
    let tooltipHtml: string;
    let labelText = item.name;
    if (showBookerNames && bookedEntry) {
      tooltipHtml = `<div class="text-center">${RendererUtils.escapeHtml(item.name)}<br/>${freeFrom}</div>`;
      labelText = bookerName || item.name;
    } else if (bookedEntry) {
      tooltipHtml = `<div class="text-center">${RendererUtils.suffixIfDefined(RendererUtils.escapeHtml(bookerName ?? ""), "<br/>")}${freeFrom}</div>`;
    } else if (!item.enabled || !item.allowed) {
      tooltipHtml = this.props.t("disallowed");
      if (item.blockedFrom || item.blockedUntil) {
        tooltipHtml = `<div class="text-center">${tooltipHtml}<br/>${this.props.t("blockedPeriod")}: ${this.formatBlockedPeriod(item.blockedFrom, item.blockedUntil)}</div>`;
      }
    } else {
      tooltipHtml = this.props.t("free");
    }
    return (
      <div
        key={item.id}
        style={boxStyle}
        className={className}
        data-tooltip-id="space-tooltip"
        data-tooltip-html-content={tooltipHtml}
        onClick={() => this.onSpaceSelect(item)}
      >
        {item.shape === "trapezoid" && (
          <SpaceTrapezoidOutline width={item.width} height={item.height} />
        )}
        <div style={innerStyle}>
          {(item.approvalRequired || hasImage) && (
            <div
              className="space-icons"
              style={{ display: "flex", gap: "4px" }}
            >
              {item.approvalRequired && <SpaceApprovalIcon />}
              {hasImage && <SpacePhotoIcon />}
            </div>
          )}
          <p style={textStyle}>{labelText}</p>
        </div>
      </div>
    );
  };

  getHighlightSpaceId = (): string => {
    const hl = this.props.router.query["hl"];
    return typeof hl === "string" ? hl : "";
  };

  renderHighlight = () => {
    const id = this.getHighlightSpaceId();
    const item = id ? this.data.find((s) => s.id === id) : undefined;
    if (!item) {
      return null;
    }
    const ringStyle = {
      ["--highlight-color" as string]: this.state.prefBuddyBookedColor,
      left: item.x,
      top: item.y,
      width: item.width,
      height: item.height,
      transform: `rotate(${item.rotation}deg)`,
      borderRadius: item.shape === "circle" ? "50%" : undefined,
    } as React.CSSProperties;
    return (
      <div
        className="space-highlight"
        style={ringStyle}
        data-testid="space-highlight"
      />
    );
  };

  renderListItem = (item: Space) => {
    const bookings = Booking.createFromRawArray(item.rawBookings);
    const bgColor = this.getAvailabilityStyle(item, bookings);
    let bookerCount = 0;
    if (bgColor === this.state.prefSelfBookedColor) {
      bookerCount = 1;
    } else if (
      bgColor === this.state.prefBookedColor ||
      bgColor === this.state.prefBuddyBookedColor
    ) {
      bookerCount = bookings.length > 0 ? bookings.length : 1;
    }
    return (
      <ListGroup.Item
        key={item.id}
        action={true}
        onClick={(e) => {
          e.preventDefault();
          this.onSpaceSelect(item);
        }}
        className="d-flex justify-content-between align-items-start space-list-item"
      >
        <div className="ms-2 me-auto space-list-item-div">
          <div className="fw-bold space-list-item-content">{item.name}</div>
          {RuntimeConfig.INFOS.showNames &&
            bookings.map((booking) => (
              <div
                key={booking.user.id}
                className="space-list-item-content space-list-item-text"
              >
                {RendererUtils.fullname(
                  booking.user.firstname,
                  booking.user.lastname,
                  booking.user.email,
                )}
              </div>
            ))}
        </div>
        <span
          className={
            "badge badge-pill" +
            (this.isApprovalPending(bookings) ? " booking-pending" : "")
          }
          style={{ backgroundColor: bgColor }}
        >
          {bookerCount}
        </span>
      </ListGroup.Item>
    );
  };

  renderBookingNameRow = (booking: Booking) => {
    const buddiesEmails = this.buddies.map((i) => i.buddy.email);
    const myBooking = booking.user.email === RuntimeConfig.INFOS.username;
    const name = RendererUtils.fullname(
      booking.user.firstname,
      booking.user.lastname,
      booking.user.email,
    );
    const canAddBuddy =
      RuntimeConfig.INFOS.showNames &&
      !RuntimeConfig.INFOS.disableBuddies &&
      !myBooking &&
      !buddiesEmails.includes(booking.user.email);
    return (
      <div
        key={booking.id}
        className={"booking-card" + (myBooking ? " booking-card-mine" : "")}
      >
        <div className="booking-card-body">
          {name && <div className="booking-card-name">{name}</div>}
          <div className="booking-card-meta">
            <IconTime className="feather" />
            <span>
              {Formatting.formatRange(
                new Date(booking.enter),
                new Date(booking.leave),
              )}
            </span>
          </div>
          {booking.subject && (
            <div className="booking-card-meta">
              <IconSubject className="feather" />
              <span>{booking.subject}</span>
            </div>
          )}
          {(booking.isRecurring() || booking.approved === false) && (
            <div className="booking-card-badges">
              {booking.isRecurring() && (
                <Badge bg="secondary-subtle" text="secondary-emphasis" pill>
                  <IconRefresh className="feather" />{" "}
                  {RendererUtils.capitalize(this.props.t("recurring"))}
                </Badge>
              )}
              {booking.approved === false && (
                <Badge bg="warning-subtle" text="warning-emphasis" pill>
                  <IconApproval className="feather" />{" "}
                  {this.props.t("approval")}: {this.props.t("pending")}
                </Badge>
              )}
            </div>
          )}
        </div>
        {canAddBuddy && (
          <Button
            size="sm"
            variant="outline-primary"
            className="booking-card-action"
            onClick={(e) => {
              e.preventDefault();
              this.onAddBuddy(booking.user);
            }}
          >
            <IconAddBuddy className="feather me-1" />
            {this.props.t("addBuddy")}
          </Button>
        )}
      </div>
    );
  };

  onConfirmBooking = async (e: any) => {
    if (e) {
      e.preventDefault();
    }
    if (this.state.selectedSpace == null) {
      return;
    }
    this.setState({
      confirmingBooking: true,
    });
    let booking: any;
    if (this.state.recurrence.active) {
      booking = new RecurringBooking();
      booking.subject = this.state.subject;
      booking.enter = new Date(this.state.enter);
      booking.leave = new Date(this.state.leave);
      booking.end = new Date(this.state.recurrence.end);
      booking.spaceId = this.state.selectedSpace.id;
      booking.cadence = this.state.recurrence.cadence;
      booking.cycle = this.state.recurrence.cycle;
      booking.weekdays = this.state.recurrence.weekdays;
    } else {
      booking = new Booking();
      booking.subject = this.state.subject;
      booking.enter = new Date(this.state.enter);
      booking.leave = new Date(this.state.leave);
      booking.space = this.state.selectedSpace;
    }
    try {
      await booking.save();
      this.setState({
        createdBookingId: booking.id,
        confirmingBooking: false,
        showConfirm: false,
        showSuccess: true,
        subject: "",
      });
    } catch (e: any) {
      const code = AjaxError.getAppErrorCode(e);
      this.setState({
        confirmingBooking: false,
        showConfirm: false,
        showError: true,
        errorText: ErrorText.getTextForAppCode(code, this.props.t),
      });
    }
  };

  onAddBuddy = (buddyUser: User) => {
    if (this.state.selectedSpace == null) {
      return;
    }
    this.setState({
      showBookingNames: false,
      loading: true,
    });
    const buddy: Buddy = new Buddy();
    buddy.buddy = buddyUser;
    buddy
      .save()
      .then(() => {
        this.loadBuddies().then(() => {
          this.setState({ loading: false });
        });
      })
      .catch((e) => {
        const code: number = AjaxError.getAppErrorCode(e);
        this.setState({
          loading: false,
          showError: true,
          errorText: ErrorText.getTextForAppCode(code, this.props.t),
        });
      });
  };

  getSpaceCalendarView = (): View =>
    this.state.windowWidth < RendererUtils.BREAKPOINT_SMALL
      ? "day"
      : this.state.spaceCalendarView;

  loadSpaceCalendarBookings = async (date: Date) => {
    const space = this.state.selectedSpace;
    if (!space) return;

    let weekStart = DateUtil.getWeekStart(date);
    let weekEnd = DateUtil.getWeekEnd(date);
    if (this.getSpaceCalendarView() === "month") {
      weekStart = new Date(date.getFullYear(), date.getMonth(), 1 - 7);
      weekEnd = new Date(date.getFullYear(), date.getMonth() + 1, 7);
      weekEnd.setHours(23, 59, 59, 999);
    }

    this.setState({ spaceCalendarLoading: true });
    try {
      const spaces = await Space.listSingleAvailability(
        space.locationId,
        space.id,
        weekStart,
        weekEnd,
        true,
      );
      const bookings = (
        spaces.length > 0
          ? Booking.createFromRawArray(spaces[0].rawBookings)
          : []
      ).map((e) => {
        // populate data for calender view
        e.space.name = space.name;
        e.space.location.name =
          this.locations.find((e) => e.id === this.state.locationId)?.name ??
          "";
        return e;
      });

      this.setState({
        spaceCalendarBookings: bookings,
        spaceCalendarLoading: false,
      });
    } catch {
      this.setState({ spaceCalendarLoading: false });
    }
  };

  openSpaceCalendar = (
    returnTo: "showBookingNames" | "showConfirm" = "showBookingNames",
  ) => {
    const date = this.state.enter ?? new Date();
    this.setState(
      {
        showSpaceCalendar: true,
        spaceCalendarDate: date,
        spaceCalendarView: "week",
        spaceCalendarReturnTo: returnTo,
      },
      () => {
        this.loadSpaceCalendarBookings(date);
      },
    );
  };

  getLocation = (): Location | undefined => {
    return this.locations.find((e) => e.id === this.state.locationId);
  };

  isAnnouncementDismissed = (location: Location): boolean => {
    if (
      this.state.dismissedAnnouncements[location.id] === location.announcement
    ) {
      return true;
    }
    return (
      BrowserUtil.tryLocalStorageGetItem(
        BrowserUtil.LOCAL_STORAGE_KEY_DISMISSED_ANNOUNCEMENT_PREFIX +
          location.id,
        null,
      ) === location.announcement
    );
  };

  dismissAnnouncement = (location: Location) => {
    // Remember the dismissed text, so the banner shows up again once the
    // announcement is changed.
    BrowserUtil.tryLocalStorageSetItem(
      BrowserUtil.LOCAL_STORAGE_KEY_DISMISSED_ANNOUNCEMENT_PREFIX + location.id,
      location.announcement,
    );
    this.setState({
      dismissedAnnouncements: {
        ...this.state.dismissedAnnouncements,
        [location.id]: location.announcement,
      },
    });
  };

  renderAnnouncement = (): React.JSX.Element => {
    const location = this.getLocation();
    if (
      !location ||
      !location.announcement.trim() ||
      this.isAnnouncementDismissed(location)
    ) {
      return <></>;
    }
    return (
      <Alert
        variant="info"
        className="location-announcement-banner"
        dismissible={true}
        closeLabel={this.props.t("close")}
        onClose={() => this.dismissAnnouncement(location)}
      >
        <MarkdownRenderer>{location.announcement}</MarkdownRenderer>
      </Alert>
    );
  };

  getLocationName = (): string => {
    let name: string = this.props.t("none");
    let location = this.getLocation();
    if (location) {
      name = location.name;
    }
    return name;
  };

  setListView = (listView: boolean) => {
    if (this.state.listView === listView) {
      return;
    }
    this.setState({ listView: listView }, () => {
      BrowserUtil.tryLocalStorageSetItem(
        BrowserUtil.LOCAL_STORAGE_KEY_SEARCH_VIEW,
        listView ? "1" : "0",
      );
      if (!listView) {
        requestAnimationFrame(() => this.centerMap());
      }
    });
  };

  toggleBookerNames = () => {
    this.setState(
      (prevState) => ({
        showBookerNamesOnMap: !prevState.showBookerNamesOnMap,
      }),
      () =>
        BrowserUtil.tryLocalStorageSetItem(
          BrowserUtil.LOCAL_STORAGE_KEY_SEARCH_BOOKER_NAMES,
          this.state.showBookerNamesOnMap ? "1" : "0",
        ),
    );
  };

  // Booker names toggle. Rendered inside the map legend on desktop and
  // next to the map/list buttons in the mobile bottom panel.
  renderBookerNamesToggle = () => (
    <>
      <span className="floating-view-separator" />
      <button
        type="button"
        className={
          "floating-view-btn" +
          (this.state.showBookerNamesOnMap ? " active" : "")
        }
        disabled={!this.state.locationId}
        onClick={this.toggleBookerNames}
        aria-pressed={this.state.showBookerNamesOnMap}
        title={this.props.t("names")}
        aria-label={this.props.t("names")}
      >
        <NamesIcon height="16px" width="16px" />
      </button>
    </>
  );

  // --- Mobile bottom panel handle (pull up/down) ---

  onHandlePointerDown = (e: React.PointerEvent<HTMLButtonElement>) => {
    const panel = this.mobilePanelRef.current;
    if (!panel) {
      return;
    }
    e.currentTarget.setPointerCapture(e.pointerId);
    const transform = getComputedStyle(panel).transform;
    this.handleDrag = {
      startY: e.clientY,
      startTranslate:
        !transform || transform === "none"
          ? 0
          : new DOMMatrixReadOnly(transform).m42,
      moved: false,
    };
    panel.style.transition = "none";
  };

  onHandlePointerMove = (e: React.PointerEvent<HTMLButtonElement>) => {
    const drag = this.handleDrag;
    const panel = this.mobilePanelRef.current;
    if (!drag || !panel) {
      return;
    }
    const delta = e.clientY - drag.startY;
    if (Math.abs(delta) > 4) {
      drag.moved = true;
    }
    const maxTranslate = Math.max(panel.offsetHeight - 36, 0);
    const translate = Math.min(
      Math.max(drag.startTranslate + delta, 0),
      maxTranslate,
    );
    panel.style.transform = `translateY(${translate}px)`;
  };

  onHandlePointerUp = (e: React.PointerEvent<HTMLButtonElement>) => {
    const drag = this.handleDrag;
    const panel = this.mobilePanelRef.current;
    this.handleDrag = null;
    if (!drag || !panel) {
      return;
    }
    const maxTranslate = Math.max(panel.offsetHeight - 36, 0);
    const current = drag.startTranslate + (e.clientY - drag.startY);
    // A tap toggles, a drag snaps to the nearer state
    const collapse = drag.moved
      ? current > maxTranslate / 2
      : !this.state.mobileControlsCollapsed;
    // Animate the snap, then hand over to the state-driven class
    panel.style.transition = "transform 0.25s ease";
    panel.style.transform = collapse
      ? `translateY(${maxTranslate}px)`
      : "translateY(0px)";
    this.setState({ mobileControlsCollapsed: collapse }, () => {
      panel.style.transition = "";
      panel.style.transform = "";
    });
  };

  onHandleKeyDown = (e: React.KeyboardEvent<HTMLButtonElement>) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      this.setState((prevState) => ({
        mobileControlsCollapsed: !prevState.mobileControlsCollapsed,
      }));
    }
  };

  formatBlockedPeriod = (from: string, until: string): string => {
    const formatter = Formatting.getFormatterDate();
    const format = (s: string) => formatter.format(new Date(s));
    if (!until) {
      return this.props.t("from") + " " + format(from);
    }
    if (!from) {
      return this.props.t("end") + " " + format(until);
    }
    return format(from) + " – " + format(until);
  };

  getLocationAttributeRows = () => {
    const location = this.getLocation();
    if (!location) {
      return null;
    }

    const createFormRow = (
      label: string,
      value: string,
      key: string | number,
    ) => (
      <Form.Group as={Row} key={key} style={{ marginBottom: "5px" }}>
        <Col sm="4">{label}:</Col>
        <Col sm="8">
          <MarkdownRenderer inline>{value}</MarkdownRenderer>
        </Col>
      </Form.Group>
    );

    // attributes
    const attributeRows = this.state.attributeValues.map((attributeValue) => {
      const attribute = this.availableAttributes.find(
        (attr) => attr.id === attributeValue.attributeId,
      );
      if (!attribute) {
        return null;
      }

      const displayValue =
        attribute.type === SpaceAttribute.TYPE_BOOL
          ? RendererUtils.capitalize(
              attributeValue.value === "1"
                ? this.props.t("yes")
                : this.props.t("no"),
            )
          : attributeValue.value;

      return createFormRow(attribute.label, displayValue, attribute.id);
    });

    // timezone
    const timezoneValue =
      location.timezone || RuntimeConfig.INFOS.defaultTimezone;
    attributeRows.push(
      createFormRow(this.props.t("timezone"), timezoneValue, "timezone"),
    );

    // max. concurrent bookings
    if (location.maxConcurrentBookings) {
      attributeRows.push(
        createFormRow(
          this.props.t("maxConcurrentBookings"),
          String(location.maxConcurrentBookings),
          "maxConcurrentBookings",
        ),
      );
    }

    // bookable weekdays
    if (location.bookableDays.length > 0) {
      const bookableDaysValue = [...location.bookableDays]
        .sort((a, b) => a - b)
        .map((d) => this.props.t("workday-short-" + d))
        .join(", ");
      attributeRows.push(
        createFormRow(
          this.props.t("bookableDays"),
          bookableDaysValue,
          "bookableDays",
        ),
      );
    }

    // blocked period
    if (location.blockedFrom || location.blockedUntil) {
      attributeRows.push(
        createFormRow(
          this.props.t("blockedPeriod"),
          this.formatBlockedPeriod(location.blockedFrom, location.blockedUntil),
          "blockedPeriod",
        ),
      );
    }

    return attributeRows;
  };

  getSearchFormComparator = (attribute: SpaceAttribute) => {
    const items = [];
    items.push(<option key="empty" value=""></option>);
    if (attribute.type !== SpaceAttribute.TYPE_SELECT) {
      items.push(
        <option key="eq" value="eq">
          =
        </option>,
      );
      items.push(
        <option key="neq" value="neq">
          ≠
        </option>,
      );
    }
    if (attribute.type === SpaceAttribute.TYPE_INT) {
      items.push(
        <option key="gt" value="gt">
          &gt;
        </option>,
      );
      items.push(
        <option key="lt" value="lt">
          &lt;
        </option>,
      );
    }
    if (
      attribute.type === SpaceAttribute.TYPE_STRING ||
      attribute.type === SpaceAttribute.TYPE_SELECT
    ) {
      items.push(
        <option key="contains" value="contains">
          ∋
        </option>,
      );
      items.push(
        <option key="ncontains" value="ncontains">
          ∌
        </option>,
      );
    }
    return items;
  };

  getSearchFormInput = (
    type: "space" | "location",
    attribute: SpaceAttribute,
  ) => {
    const searchAttributes =
      type === "location"
        ? this.state.searchAttributesLocation
        : this.state.searchAttributesSpace;
    if (attribute.type === SpaceAttribute.TYPE_INT) {
      return (
        <Form.Control
          type="number"
          min={0}
          value={
            searchAttributes.find((attr) => attr.attributeId === attribute.id)
              ?.value || ""
          }
          onChange={(e: any) =>
            this.setSearchAttributeValue(type, attribute.id, e.target.value)
          }
          disabled={
            searchAttributes.find(
              (attr) => attr.attributeId === attribute.id,
            ) === undefined
          }
        />
      );
    } else if (attribute.type === SpaceAttribute.TYPE_BOOL) {
      return (
        <Form.Check
          type="checkbox"
          style={{ paddingTop: "5px" }}
          label={RendererUtils.capitalize(this.props.t("yes"))}
          checked={
            searchAttributes.find((attr) => attr.attributeId === attribute.id)
              ?.value === "1" || false
          }
          onChange={(e: any) =>
            this.setSearchAttributeValue(
              type,
              attribute.id,
              e.target.checked ? "1" : "0",
            )
          }
          disabled={
            searchAttributes.find(
              (attr) => attr.attributeId === attribute.id,
            ) === undefined
          }
        />
      );
    } else if (attribute.type === SpaceAttribute.TYPE_STRING) {
      return (
        <Form.Control
          type="text"
          value={
            searchAttributes.find((attr) => attr.attributeId === attribute.id)
              ?.value || ""
          }
          onChange={(e: any) =>
            this.setSearchAttributeValue(type, attribute.id, e.target.value)
          }
          disabled={
            searchAttributes.find(
              (attr) => attr.attributeId === attribute.id,
            ) === undefined
          }
        />
      );
    } else if (attribute.type === SpaceAttribute.TYPE_SELECT) {
      let options: any[] = [];
      attribute.selectValues.forEach((v, k) => {
        options.push(
          <option value={k} key={k}>
            {v}
          </option>,
        );
      });
      return (
        <Form.Select
          value={
            searchAttributes.find((attr) => attr.attributeId === attribute.id)
              ?.value || ""
          }
          onChange={(e: any) =>
            this.setSearchAttributeValue(type, attribute.id, e.target.value)
          }
          disabled={
            searchAttributes.find((attr) => attr.attributeId === attribute.id)
              ?.comparator === ""
          }
        >
          {options}
        </Form.Select>
      );
    }
  };

  setSearchAttributeComparator = (
    type: "space" | "location",
    attributeId: string,
    comparator: string,
  ) => {
    let searchAttributes =
      type === "location"
        ? this.state.searchAttributesLocation
        : this.state.searchAttributesSpace;
    if (comparator === "") {
      searchAttributes = searchAttributes.filter(
        (attr) => attr.attributeId !== attributeId,
      );
      if (type === "space") {
        this.setState({ searchAttributesSpace: searchAttributes });
      } else {
        this.setState({ searchAttributesLocation: searchAttributes });
      }
      return;
    }
    let searchAttribute = searchAttributes.find(
      (attr) => attr.attributeId === attributeId,
    );
    if (!searchAttribute) {
      searchAttribute = new SearchAttribute();
      searchAttribute.attributeId = attributeId;
      searchAttributes.push(searchAttribute);
    }
    searchAttribute.comparator = comparator;
    let attr = this.availableAttributes.find((attr) => attr.id === attributeId);
    if (attr) {
      if (attr.type === 4 && !searchAttribute.value) {
        searchAttribute.value = attr.selectValues.keys().next().value || "";
      }
    }
    if (type === "space") {
      this.setState({ searchAttributesSpace: searchAttributes });
    } else {
      this.setState({ searchAttributesLocation: searchAttributes });
    }
  };

  setSearchAttributeValue = (
    type: "space" | "location",
    attributeId: string,
    value: string,
  ) => {
    let searchAttributes: SearchAttribute[];
    if (type === "space") {
      searchAttributes = this.state.searchAttributesSpace;
    } else {
      searchAttributes = this.state.searchAttributesLocation;
    }
    let searchAttribute = searchAttributes.find(
      (attr) => attr.attributeId === attributeId,
    );
    if (!searchAttribute) {
      searchAttribute = new SearchAttribute();
      searchAttribute.attributeId = attributeId;
      searchAttributes.push(searchAttribute);
    }
    searchAttribute.value = value;
    if (type === "space") {
      this.setState({ searchAttributesSpace: searchAttributes });
    } else {
      this.setState({ searchAttributesLocation: searchAttributes });
    }
  };

  getSearchFormRows = (type: "space" | "location") => {
    let searchAttributes: SearchAttribute[];
    if (type === "space") {
      searchAttributes = this.state.searchAttributesSpace;
    } else {
      searchAttributes = this.state.searchAttributesLocation;
    }
    let attributesApplicable = false;
    const searchFormRows = this.availableAttributes.map((attribute) => {
      if (type === "location" && !attribute.locationApplicable) {
        return null;
      }
      if (type === "space" && !attribute.spaceApplicable) {
        return null;
      }
      attributesApplicable = true;
      const key = `${type}-attribute-${attribute.id}`;
      const keySelect = `${key}-select`;
      return (
        <Form.Group as={Row} key={key}>
          <Form.Label column sm="4" htmlFor={keySelect}>
            {attribute.label}
          </Form.Label>
          <Col sm="3">
            <Form.Select
              id={keySelect}
              value={
                searchAttributes.find(
                  (attr) => attr.attributeId === attribute.id,
                )?.comparator || ""
              }
              onChange={(e: any) =>
                this.setSearchAttributeComparator(
                  type,
                  attribute.id,
                  e.target.value,
                )
              }
            >
              {this.getSearchFormComparator(attribute)}
            </Form.Select>
          </Col>
          <Col sm="5">{this.getSearchFormInput(type, attribute)}</Col>
        </Form.Group>
      );
    });

    return attributesApplicable ? (
      searchFormRows
    ) : (
      <i>{this.props.t("noFilters")}</i>
    );
  };

  getSearchFormRowsArea = () => {
    return (
      <div hidden={this.state.activeTabFilterModal !== "tab-filter-area"}>
        {this.getSearchFormRows("location")}
      </div>
    );
  };

  getSearchFormRowsSpace = () => {
    return (
      <div hidden={this.state.activeTabFilterModal !== "tab-filter-space"}>
        {this.getSearchFormRows("space")}
      </div>
    );
  };

  resetSearch = () => {
    this.setState(
      {
        searchAttributesLocation: [],
        searchAttributesSpace: [],
      },
      () => {
        this.applySearch();
      },
    );
  };

  applySearch = () => {
    this.setState({
      showSearchModal: false,
      loading: true,
    });
    SearchAttribute.search(
      this.state.enter,
      this.state.leave,
      this.state.searchAttributesLocation,
    ).then((locations) => {
      this.locations = locations;
      if (
        locations.length === 0 ||
        this.locations.find((e) => e.enabled) === undefined
      ) {
        this.setState({
          locationId: "",
          loading: false,
        });
        return;
      }
      let newLocationId = this.getPreferredLocationId(this.state.locationId);
      this.setState(
        {
          locationId: newLocationId,
        },
        () => {
          this.loadMap(this.state.locationId).then(() => {
            this.getLocation()
              ?.getAttributes(true)
              .then((_attributes) => {
                this.setState({ loading: false }, () => this.centerMap());
              });
          });
        },
      );
    });
  };

  cancelBooking = async (item: Booking | null) => {
    if (item == null) {
      return;
    }
    this.setState({
      confirmingBooking: true,
    });
    let deleteItem: any = item;
    if (this.state.cancelSeries && item.isRecurring()) {
      deleteItem = await RecurringBooking.get(item.recurringId);
    }
    const resetState = {
      selectedSpace: null,
      confirmingBooking: false,
      showBookingNames: false,
    };
    try {
      await deleteItem.delete();
      this.setState(resetState, this.refreshPage);
    } catch (reason: any) {
      if (reason instanceof AjaxError && reason.appErrorCode != 0) {
        this.setState(
          {
            ...resetState,
            alertMessage: ErrorText.getTextForAppCode(
              reason.appErrorCode,
              this.props.t,
            ),
          },
          this.refreshPage,
        );
        this.setState(resetState);
      }
    }
  };

  getRecurrenceObject = (): RecurringBooking => {
    const rb = new RecurringBooking();
    rb.spaceId = this.state.selectedSpace?.id || "";
    rb.subject = this.state.subject;
    rb.enter = new Date(this.state.enter);
    rb.leave = new Date(this.state.leave);
    rb.end = new Date(this.state.recurrence.end);
    rb.cadence = this.state.recurrence.cadence;
    rb.cycle = this.state.recurrence.cycle;
    if (this.state.recurrence.cadence === RecurringBooking.CadenceWeekly) {
      rb.weekdays = this.state.recurrence.weekdays;
    }
    return rb;
  };

  onRecurrenceOptionsChanged = () => {
    this.setState({
      recurrence: {
        ...this.state.recurrence,
        precheckResults: [],
        precheckNumErrors: 0,
        precheckNumSuccess: 0,
      },
    });
  };

  resetRecurrence = () => {
    this.setState({
      recurrence: {
        active: false,
        finalNumBookings: 0,
        cadence: RecurringBooking.CadenceNone,
        cycle: 1,
        weekdays: [this.state.enter.getDay()],
        end: new Date(this.recurrenceMaxEndDate.valueOf()),
        precheckLoading: false,
        precheckResults: [],
        precheckNumErrors: 0,
        precheckNumSuccess: 0,
        precheckErrorCodes: [],
      },
      showRecurringOptions: false,
    });
  };

  applyRecurrence = () => {
    const precheckRequired =
      this.state.recurrence.active &&
      this.state.recurrence.precheckResults.length === 0;
    this.setState({
      recurrence: {
        ...this.state.recurrence,
        precheckLoading: precheckRequired,
        precheckResults: [],
        precheckNumErrors: 0,
        precheckNumSuccess: 0,
      },
    });
    if (!precheckRequired) {
      this.setState({ showRecurringOptions: false });
      return;
    }
    const rb = this.getRecurrenceObject();
    rb.precheck().then((res) => {
      const errorCodes: number[] = [];
      let numErrors = 0;
      res.forEach((r) => {
        if (!r.success) {
          numErrors++;
          if (errorCodes.indexOf(r.errorCode) === -1) {
            errorCodes.push(r.errorCode);
          }
        }
      });
      let numSuccess = res.length - numErrors;
      this.setState({
        showRecurringOptions: numErrors > 0,
        recurrence: {
          ...this.state.recurrence,
          precheckLoading: false,
          finalNumBookings: numSuccess,
          precheckResults: res,
          precheckNumErrors: numErrors,
          precheckNumSuccess: numSuccess,
          precheckErrorCodes: errorCodes,
        },
      });
    });
  };

  renderWeekdayButtons = () => {
    const weekStartDay = RuntimeConfig.INFOS.weekStartDay;
    return [0, 1, 2, 3, 4, 5, 6].map((offset) => {
      const index = (weekStartDay + offset) % 7;
      const day = this.props.t("workday-short-" + index);
      const isActive = this.state.recurrence.weekdays.includes(index);
      return (
        <Button
          key={index}
          variant={isActive ? "primary" : "secondary"}
          disabled={this.state.enter.getDay() === index}
          size="sm"
          onClick={() => {
            const newWorkdays = isActive
              ? this.state.recurrence.weekdays.filter((d) => d !== index)
              : [...this.state.recurrence.weekdays, index].sort(
                  (a, b) => a - b,
                );
            this.setState(
              {
                recurrence: { ...this.state.recurrence, weekdays: newWorkdays },
              },
              () => this.onRecurrenceOptionsChanged(),
            );
          }}
          style={{ marginRight: "5px" }}
        >
          {day}
        </Button>
      );
    });
  };

  render() {
    const earliestEnterDate = DateUtil.getTodayStart();
    const searchHints = SearchUtil.getSearchHints(
      this.state.enter,
      this.state.leave,
      this.props.t,
      this.state.bookingCount,
      this.state.locationId,
    );

    let hint = <></>;
    if (searchHints.length > 0 && !this.state.loading) {
      hint = (
        <div className="search-hint-banner">
          <ul className="invalid-search-config-list">
            {searchHints.map((searchHint, index) => (
              <li key={index} className="invalid-search-config">
                {searchHint}
              </li>
            ))}
          </ul>
        </div>
      );
    }

    const dateEnterPicker = (
      <div aria-label="Reservation start date">
        <DateTimePicker
          enableTime={false}
          showWeekday={!this.state.selectionMultiDay}
          disabled={!this.state.locationId}
          value={this.state.enter}
          required={true}
          minDate={earliestEnterDate}
          onChange={(value: Date) => {
            if (value != null && value instanceof Date) {
              this.updateEnterAndLeaveDate(
                DateUtil.copyDate(value, this.state.enter),
                null,
              );
            }
          }}
        />
      </div>
    );
    const dateLeavePicker = (
      <div aria-label="Reservation start date">
        <DateTimePicker
          enableTime={false}
          showWeekday={!this.state.selectionMultiDay}
          disabled={!this.state.locationId}
          value={this.state.leave}
          required={true}
          minDate={earliestEnterDate}
          onChange={(value: Date) => {
            if (value != null && value instanceof Date) {
              this.updateEnterAndLeaveDate(
                null,
                DateUtil.copyDate(value, this.state.leave),
              );
            }
          }}
        />
      </div>
    );

    const timeEnterPicker = (
      <div aria-label="Reservation start date">
        <DateTimePicker
          noCalendar={true}
          enableTime={true}
          disabled={!this.state.locationId || this.state.selectionAllDay}
          value={this.state.enter}
          required={true}
          minDate={earliestEnterDate}
          onChange={(value: Date) => {
            if (value != null && value instanceof Date) {
              this.updateEnterAndLeaveDate(
                DateUtil.copyTime(value, this.state.enter),
                null,
              );
            }
          }}
        />
      </div>
    );
    const timeLeavePicker = (
      <div aria-label="Reservation start date">
        <DateTimePicker
          noCalendar={true}
          enableTime={true}
          disabled={!this.state.locationId || this.state.selectionAllDay}
          value={this.state.leave}
          required={true}
          minDate={earliestEnterDate}
          onChange={(value: Date) => {
            if (value != null && value instanceof Date) {
              this.updateEnterAndLeaveDate(
                null,
                DateUtil.copyTime(value, this.state.leave),
              );
            }
          }}
        />
      </div>
    );

    // Next-day button and full-day toggles, shared by the floating controls
    // and the booking dialog. The floating controls render them after the
    // time pickers (see floatingControls), the dialog renders them inline.
    const prevDayButton = (
      <IconTextButton
        text="❮"
        title={this.props.t("previousDay")}
        disabled={
          DateUtil.isSameDay(this.state.enter, earliestEnterDate) ||
          !this.state.locationId
        }
        onClick={() => {
          this.updateEnterAndLeaveDate(
            DateUtil.prevDay(this.state.enter),
            DateUtil.prevDay(this.state.leave),
          );
        }}
      />
    );
    const nextDayButton = (
      <IconTextButton
        text="❯"
        title={this.props.t("nextDay")}
        disabled={!this.state.locationId}
        onClick={() => {
          this.updateEnterAndLeaveDate(
            DateUtil.nextDay(this.state.enter),
            DateUtil.nextDay(this.state.leave),
          );
        }}
      />
    );
    const multiDayToggleButton = this.isFullDaySelectionAllowed() ? (
      <IconButton
        icon={CalendarIcon}
        active={this.state.selectionMultiDay}
        disabled={!this.state.locationId}
        title={this.props.t("multiDay")}
        onClick={() => {
          if (this.state.selectionMultiDay) {
            let newLeave = DateUtil.copyDate(
              this.state.enter,
              this.state.leave,
            );
            if (newLeave.getTime() < this.state.enter.getTime()) {
              newLeave = DateUtil.setHoursToMax(newLeave);
            }
            this.updateEnterAndLeaveDate(null, newLeave);
          }
          this.setState(
            {
              selectionMultiDay: !this.state.selectionMultiDay,
            },
            () => this.updateUrlParams(),
          );
        }}
      />
    ) : null;
    const allDayToggleButton = this.isFullDaySelectionAllowed() ? (
      <IconButton
        icon={TimerIcon}
        active={this.state.selectionAllDay}
        disabled={!this.state.locationId}
        title={this.props.t("allDay")}
        onClick={() => {
          if (!this.state.selectionAllDay) {
            this.resetEnterTime = new Date(this.state.enter);
            this.resetLeaveTime = new Date(this.state.leave);
            this.updateEnterAndLeaveDate(
              DateUtil.setHoursToMin(this.state.enter),
              DateUtil.setHoursToMax(this.state.leave),
            );
          } else {
            this.updateEnterAndLeaveDate(
              this.resetEnterTime ?? null,
              this.resetLeaveTime ?? null,
            );
          }
          this.setState(
            {
              selectionAllDay: !this.state.selectionAllDay,
            },
            () => this.updateUrlParams(),
          );
        }}
      />
    ) : null;

    // Shared by the floating search controls and the booking dialog.
    // "modal" aligns to the dialog's label/field grid, "desktop" renders the
    // one-liner without the next-day button and toggles (the caller appends
    // them after the time pickers), "mobile" renders them inline in their
    // own rows with all buttons grouped on the right.
    const renderDateSelection = (layout: "modal" | "desktop" | "mobile") => (
      <Form.Group className="d-flex floating-selection-row">
        {layout !== "modal" && (
          <div className="me-2 d-flex align-items-center">
            <WeekIcon
              title={this.props.t("date")}
              color={"var(--bs-secondary-color)"}
              height="20px"
              width="20px"
            />
          </div>
        )}

        {layout === "mobile" ? (
          <>
            {/* Mobile sheet: date pickers on the left, all buttons
                grouped on the right like the location selector row. */}
            <div className="ms-2">{dateEnterPicker}</div>
            {this.state.selectionMultiDay && (
              <>
                <span className="picker-dash">–</span>
                <div className="ms-2">{dateLeavePicker}</div>
              </>
            )}
            <div className="ms-auto d-flex align-items-center">
              {prevDayButton}
              {nextDayButton}
              {multiDayToggleButton}
            </div>
          </>
        ) : (
          <>
            {prevDayButton}

            <div
              className={
                layout === "modal"
                  ? `ms-2 ${this.state.selectionMultiDay ? "w-50" : "w-100"}`
                  : "ms-2"
              }
            >
              {dateEnterPicker}
            </div>

            {this.state.selectionMultiDay && (
              <>
                <span className="picker-dash">–</span>
                <div className={layout === "modal" ? "ms-2 w-50" : "ms-2"}>
                  {dateLeavePicker}
                </div>
              </>
            )}

            {layout !== "desktop" && nextDayButton}
            {layout !== "desktop" && multiDayToggleButton}
          </>
        )}
      </Form.Group>
    );
    const renderTimeSelection = (layout: "modal" | "desktop" | "mobile") =>
      !RuntimeConfig.INFOS.dailyBasisBooking && (
        <Form.Group className="d-flex floating-selection-row">
          {layout === "mobile" && (
            <div className="me-2 d-flex align-items-center">
              <TimeIcon
                title={this.props.t("time")}
                color={"var(--bs-secondary-color)"}
                height="20px"
                width="20px"
              />
            </div>
          )}
          <div className={layout === "modal" ? "ms-2 w-50" : "ms-2"}>
            {timeEnterPicker}
          </div>
          <span className="picker-dash">–</span>
          <div className={layout === "modal" ? "ms-2 w-50" : "ms-2"}>
            {timeLeavePicker}
          </div>
          {layout !== "desktop" &&
            allDayToggleButton &&
            (layout === "mobile" ? (
              // Mobile sheet: push the all-day toggle to the right edge
              // like the location selector buttons.
              <div className="ms-auto d-flex align-items-center">
                {allDayToggleButton}
              </div>
            ) : (
              allDayToggleButton
            ))}
        </Form.Group>
      );

    const activeIntegration = this.getActiveBookingUIIntegration();
    const integrationPanelWidth = activeIntegration
      ? activeIntegration.width || 200
      : 0;
    const contentAreaStyle: React.CSSProperties = activeIntegration
      ? {
          width:
            this.state.windowWidth < RendererUtils.BREAKPOINT_SMALL
              ? 0
              : `calc(100% - ${integrationPanelWidth}px)`,
        }
      : { width: "100%" };

    let listOrMap: React.JSX.Element;
    if (this.locations.length === 0 || !this.state.locationId) {
      listOrMap = (
        <div className="container-signin" style={contentAreaStyle}>
          <Form className="form-signin">
            <div
              style={{ paddingBottom: "100px" }}
              dangerouslySetInnerHTML={{
                __html: this.props.t("noAreasFounds").replace(".", ".<br />"),
              }}
            ></div>
          </Form>
        </div>
      );
    } else if (this.state.listView) {
      listOrMap = (
        <div className="container-signin" style={contentAreaStyle}>
          <Form className="form-signin">
            {this.data.length === 0 ? (
              <div style={{ paddingBottom: "100px" }}>
                {this.props.t("noSpacesAvailable")}
              </div>
            ) : (
              <ListGroup className="space-list">
                {this.data.map((item) => this.renderListItem(item))}
              </ListGroup>
            )}
          </Form>
        </div>
      );
    } else {
      const floorPlanStyle: React.CSSProperties = {
        position: "relative",
        width:
          (this.mapData ? this.mapData.width * this.mapData.scale : 0) + "px",
        height:
          (this.mapData ? this.mapData.height * this.mapData.scale : 0) + "px",
      };
      const floorPlanBgClass =
        this.getLocation()?.getFloorPlanBgClass() ?? "floor-plan-bg";
      const floorPlanImageStyle: React.CSSProperties = {
        position: "absolute",
        inset: 0,
        backgroundSize: "contain",
        backgroundImage: this.mapData
          ? "url(data:image/" +
            this.mapData.mimeType +
            ";base64," +
            this.mapData.data +
            ")"
          : "",
      };
      const spaces = this.data
        .filter(
          (item) =>
            this.state.windowWidth < 768 ||
            !this.state.hiddenCategories.includes(
              this.getAvailabilityCategory(
                item,
                Booking.createFromRawArray(item.rawBookings),
              ),
            ),
        )
        .map((item) => {
          return this.renderItem(item);
        });
      listOrMap = (
        <div
          className="h-100 position-absolute bg-body-secondary"
          style={{ position: "relative", ...contentAreaStyle }}
        >
          <TransformWrapper
            ref={this.transformWrapperRef}
            initialScale={0.8}
            minScale={0.1}
            maxScale={4}
            wheel={{ step: 0.003 }}
          >
            {({ zoomIn, zoomOut }) => (
              <>
                {window.innerWidth >= 768 && (
                  <div
                    className="map-minimap"
                    style={{
                      position: "absolute",
                      // Lower right on desktop (the top row holds the
                      // map/list switch there), upper right on smaller
                      // screens where the bottom panel covers the map.
                      ...(this.state.windowWidth >= MOBILE_PANEL_BREAKPOINT
                        ? { bottom: 10 }
                        : { top: 70 }),
                      right: 10,
                      zIndex: 10,
                    }}
                  >
                    <MiniMap>
                      <div style={floorPlanStyle}>
                        <div
                          className={floorPlanBgClass}
                          style={floorPlanImageStyle}
                        ></div>
                      </div>
                    </MiniMap>
                  </div>
                )}
                <div
                  className="bg-body border rounded map-zoom-controls"
                  style={{
                    position: "absolute",
                    // Bottom left on desktop (the top row holds the
                    // location and date/time selectors there), top left
                    // on mobile where the bottom panel covers the map.
                    ...(this.state.windowWidth >= MOBILE_PANEL_BREAKPOINT
                      ? { bottom: 10 }
                      : { top: 70 }),
                    left: 10,
                    zIndex: 10,
                  }}
                >
                  <button
                    onClick={() => zoomIn()}
                    aria-label="Zoom in"
                    className="btn btn-outline-secondary btn-sm m-1 d-flex align-items-center justify-content-center"
                  >
                    <AddIcon />
                  </button>
                  <button
                    onClick={() => zoomOut()}
                    aria-label="Zoom out"
                    className="btn btn-outline-secondary btn-sm m-1 d-flex align-items-center justify-content-center"
                  >
                    <RemoveIcon />
                  </button>
                  <button
                    onClick={() => this.centerMap()}
                    aria-label="Reset zoom"
                    className="btn btn-outline-secondary btn-sm m-1 d-flex align-items-center justify-content-center"
                  >
                    <ScanIcon />
                  </button>
                </div>
                <TransformComponent contentClass="border border-3">
                  <div style={floorPlanStyle}>
                    <div
                      className={floorPlanBgClass}
                      style={floorPlanImageStyle}
                    ></div>
                    {spaces}
                    {this.renderHighlight()}
                  </div>
                  <Tooltip
                    id="space-tooltip"
                    float={true}
                    render={({ activeAnchor }) => (
                      <span
                        dangerouslySetInnerHTML={{
                          __html:
                            activeAnchor?.getAttribute(
                              "data-tooltip-html-content",
                            ) ?? "",
                        }}
                      />
                    )}
                  />
                </TransformComponent>
              </>
            )}
          </TransformWrapper>
        </div>
      );
    }

    let bookingUIIntegrationPanel: React.JSX.Element | null = null;
    if (activeIntegration && activeIntegration.src) {
      const src = activeIntegration.src as string;
      const isAbsolute =
        src.startsWith("http://") ||
        src.startsWith("https://") ||
        src.startsWith("//");
      if (isAbsolute) {
        console.error(
          "Booking UI integration URL must be relative, absolute URLs are not allowed:",
          src,
        );
      } else {
        bookingUIIntegrationPanel = (
          <div
            className="booking-ui-integration-panel"
            style={{
              width:
                this.state.windowWidth < RendererUtils.BREAKPOINT_SMALL
                  ? "100%"
                  : integrationPanelWidth,
            }}
          >
            <PluginEmbed
              id={"booking-ui-integration-" + activeIntegration.id}
              src={Ajax.getBackendUrl() + src}
              tagName={activeIntegration.tagName}
              style={{ width: "100%", height: "100%" }}
              onDataChanged={this.refreshPage}
              onClose={this.closeIntegration}
            />
          </div>
        );
      }
    }

    // Floating glass-style controls overlaid on the map/list. On desktop
    // (windowWidth >= MOBILE_PANEL_BREAKPOINT) the location selector, the
    // date/time selector and the map/list switch sit in a top row below
    // the navbar, while the bottom row holds the map legend (lower
    // middle, with the booker names toggle integrated). On narrower
    // desktop widths the top area switches to a compact two-row layout
    // (see isCompactTopRow). The map's zoom controls overlay the lower
    // left corner and the mini map the lower right corner. On smaller
    // screens everything merges into a single collapsible bottom panel
    // with a pull handle, as before. While a plugin integration panel is
    // open, the controls shift left to stay visible next to it.
    const isMobilePanel = this.state.windowWidth < MOBILE_PANEL_BREAKPOINT;
    const controlsRightOffset =
      this.state.windowWidth < RendererUtils.BREAKPOINT_SMALL
        ? 0
        : integrationPanelWidth;
    const legend =
      !this.state.listView && !!this.state.locationId
        ? this.renderMapLegend()
        : null;

    const locationSelector = (
      <Form.Group className="d-flex">
        <div className="pt-1 me-2">
          <LocationIcon
            title={this.props.t("area")}
            color={"var(--bs-secondary-color)"}
            height="20px"
            width="20px"
          />
        </div>
        <div className="ms-2 w-100">
          <InputGroup>
            <Form.Select
              required={true}
              value={this.state.locationId}
              onChange={(e) => this.changeLocation(e.target.value)}
              disabled={this.locations.length === 0}
              aria-label="Select location"
            >
              {this.renderLocations()}
            </Form.Select>
            <Button
              variant="outline-secondary"
              className="addon-button"
              disabled={!this.state.locationId}
              onClick={() => this.setState({ showLocationDetails: true })}
              aria-label="Show location details"
            >
              <InfoIcon />
            </Button>
            <Button
              variant={
                this.state.searchAttributesLocation.length === 0 &&
                this.state.searchAttributesSpace.length === 0
                  ? "outline-secondary"
                  : "primary"
              }
              className="addon-button"
              onClick={() => this.setState({ showSearchModal: true })}
              aria-label="Show location filters"
            >
              <FilterIcon
                color={
                  this.state.searchAttributesLocation.length === 0 &&
                  this.state.searchAttributesSpace.length === 0
                    ? undefined
                    : "white"
                }
              />
            </Button>
          </InputGroup>
        </div>
      </Form.Group>
    );

    // One line on desktop (next-day button and full-day toggles follow
    // the time pickers), separate date/time rows on mobile.
    // One line on wide desktop screens (next-day button and full-day
    // toggles follow the time pickers). Where the one-liner does not fit
    // next to the other top-row panels - or always on mobile - the date
    // and time rows stack deliberately instead of wrapping mid-panel.
    // Where the one-liner does not fit next to the location selector and
    // the map/list switch, the top row switches to a compact two-row
    // layout: the date/time panel spans the full width and the other two
    // panels move below it (see topControls).
    const isCompactTopRow =
      !isMobilePanel &&
      this.state.windowWidth <
        (this.state.selectionMultiDay
          ? COMPACT_DATETIME_MULTIDAY_BREAKPOINT
          : COMPACT_DATETIME_BREAKPOINT);
    const dateTimeSelector = (
      <div
        className={
          "floating-control-datetime-row" + (isCompactTopRow ? " compact" : "")
        }
      >
        {isMobilePanel ? (
          <>
            {renderDateSelection("mobile")}
            {renderTimeSelection("mobile")}
          </>
        ) : (
          <>
            {renderDateSelection("desktop")}
            {renderTimeSelection("desktop")}
            {nextDayButton}
            {multiDayToggleButton}
            {allDayToggleButton}
          </>
        )}
      </div>
    );

    const mapListButtons = (
      <>
        <button
          type="button"
          className={
            "floating-view-btn" + (this.state.listView ? "" : " active")
          }
          disabled={!this.state.locationId}
          onClick={() => this.setListView(false)}
          aria-pressed={!this.state.listView}
          title={this.props.t("map")}
          aria-label={this.props.t("map")}
        >
          <MapIcon height="16px" width="16px" />
        </button>
        <button
          type="button"
          className={
            "floating-view-btn" + (this.state.listView ? " active" : "")
          }
          disabled={!this.state.locationId}
          onClick={() => this.setListView(true)}
          aria-pressed={this.state.listView}
          title={this.props.t("list")}
          aria-label={this.props.t("list")}
        >
          <ListIcon height="16px" width="16px" />
        </button>
      </>
    );

    // Map/list switch. The booker names toggle lives in the map legend on
    // desktop and next to these buttons in the mobile bottom panel.
    const viewButtonGroup = (withNames: boolean) => (
      <div className="floating-control-group floating-control-view">
        <div className="floating-control-rows">
          <div className="d-flex gap-1 floating-view-buttons">
            {mapListButtons}
            {withNames &&
              RuntimeConfig.INFOS.showNames &&
              !this.state.listView &&
              this.renderBookerNamesToggle()}
          </div>
        </div>
      </div>
    );

    // Desktop only: location selector (top left), date/time selector
    // (top middle) and the map/list switch (top right) in a row below the
    // navbar. Shares the .search-floating-controls class so the
    // borderless input styling applies; .search-floating-controls-top
    // re-anchors it to the top.
    const topControls = !isMobilePanel && (
      <div
        className="search-floating-controls search-floating-controls-top"
        style={{ right: controlsRightOffset }}
      >
        {isCompactTopRow ? (
          <>
            {/* Compact layout: the date/time panel spans the full width so
              the one-liner always fits ... */}
            <div className="floating-control-group floating-control-datetime">
              {dateTimeSelector}
            </div>
            {/* ... and the location selector and map/list switch move to a
              row below it */}
            <div className="search-floating-controls-top-row">
              <div className="floating-control-group floating-control-location">
                {locationSelector}
              </div>
              {viewButtonGroup(false)}
            </div>
          </>
        ) : (
          <div className="search-floating-controls-top-row">
            <div className="floating-control-group floating-control-location">
              {locationSelector}
            </div>
            <div className="floating-control-group floating-control-datetime">
              {dateTimeSelector}
            </div>
            {/* Map/list buttons, top right */}
            {viewButtonGroup(false)}
          </div>
        )}
      </div>
    );

    const floatingControls = (
      <div
        className="search-floating-controls"
        style={{ right: controlsRightOffset }}
      >
        {hint}
        {isMobilePanel && legend}
        <div
          className={
            "search-floating-controls-row" +
            (isMobilePanel ? "" : " search-floating-controls-row-desktop") +
            (isMobilePanel && this.state.mobileControlsCollapsed
              ? " collapsed"
              : "")
          }
          ref={this.mobilePanelRef}
        >
          {isMobilePanel ? (
            <>
              {/* Pull handle of the mobile bottom panel - hidden on desktop
                via CSS */}
              <button
                type="button"
                className="floating-panel-handle"
                aria-label={this.props.t("toggleControls")}
                aria-expanded={!this.state.mobileControlsCollapsed}
                onPointerDown={this.onHandlePointerDown}
                onPointerMove={this.onHandlePointerMove}
                onPointerUp={this.onHandlePointerUp}
                onPointerCancel={this.onHandlePointerUp}
                onKeyDown={this.onHandleKeyDown}
              >
                <span className="floating-panel-handle-line" />
              </button>
              {/* Location selector */}
              <div className="floating-control-group floating-control-location">
                {locationSelector}
              </div>
              {/* Date and time selector */}
              <div className="floating-control-group floating-control-datetime">
                {dateTimeSelector}
              </div>
              {/* Map/list buttons (and booker names) */}
              {viewButtonGroup(true)}
            </>
          ) : (
            <>
              {/* Map legend, lower middle (includes the booker names
                toggle). The lower left and right corners are overlaid by
                the map's zoom controls and mini map. */}
              {legend}
            </>
          )}
        </div>
      </div>
    );

    const formatter = Formatting.getBookingDateFormatter();
    const locationInfoModal = (
      <Modal
        show={this.state.showLocationDetails}
        onHide={() => this.setState({ showLocationDetails: false })}
      >
        <Modal.Header closeButton>
          <Modal.Title>{this.getLocation()?.name}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {this.getLocation()?.description && (
            <MarkdownRenderer>
              {this.getLocation()?.description ?? ""}
            </MarkdownRenderer>
          )}
          {this.getLocationAttributeRows()}
        </Modal.Body>
      </Modal>
    );
    const searchModal = (
      <Modal
        show={this.state.showSearchModal}
        onHide={() => this.setState({ showSearchModal: false })}
      >
        <Modal.Header closeButton={true}>
          <Modal.Title>{this.props.t("filter")}</Modal.Title>
        </Modal.Header>
        <Form id="filter-locations-form">
          <Modal.Body>
            <Nav
              variant="underline"
              activeKey={this.state.activeTabFilterModal}
              onSelect={(key) => {
                if (key) this.setState({ activeTabFilterModal: key });
              }}
              style={{ marginBottom: "25px" }}
            >
              <Nav.Item>
                <Nav.Link eventKey="tab-filter-area">
                  {this.props.t("area")}
                </Nav.Link>
              </Nav.Item>
              <Nav.Item>
                <Nav.Link eventKey="tab-filter-space">
                  {this.props.t("space")}
                </Nav.Link>
              </Nav.Item>
            </Nav>
            {this.getSearchFormRowsArea()}
            {this.getSearchFormRowsSpace()}
          </Modal.Body>
          <Modal.Footer>
            <Button variant="secondary" onClick={() => this.resetSearch()}>
              {this.props.t("reset")}
            </Button>
            <Button
              type="submit"
              variant="primary"
              onClick={(e) => {
                e.preventDefault();
                this.applySearch();
              }}
            >
              {this.props.t("apply")}
            </Button>
          </Modal.Footer>
        </Form>
      </Modal>
    );
    const directLink = this.state.directLinkSpaceIds.length > 0;
    const directLinkSpaces = this.state.directLinkSpaceIds
      .map((id) => this.data.find((item) => item.id === id))
      .filter((s): s is Space => !!s);
    const directLinkChooseSpace = this.state.directLinkSpaceIds.length > 1;
    const selectedSpaceUnavailable =
      directLink && !this.state.selectedSpace?.available;
    const summaryRows: {
      icon: React.ReactNode;
      label: string;
      value: React.ReactNode;
    }[] = [];
    summaryRows.push({
      icon: <IconArea className="feather" />,
      label: this.props.t("area"),
      value: this.getLocationName(),
    });
    if (!directLink) {
      summaryRows.push({
        icon: <IconTime className="feather" />,
        label: this.props.t("time"),
        value: Formatting.formatRange(
          DateUtil.convertToFakeUTCDate(new Date(this.state.enter)),
          DateUtil.convertToFakeUTCDate(new Date(this.state.leave)),
          true,
        ),
      });
    }
    summaryRows.push({
      icon: this.state.selectedSpace?.approvalRequired ? (
        <IconApproval className="feather" />
      ) : (
        <IconNoApproval className="feather" />
      ),
      label: this.props.t("approval"),
      value: RendererUtils.capitalize(
        this.state.selectedSpace?.approvalRequired
          ? this.props.t("yes")
          : this.props.t("no"),
      ),
    });
    const attributeRows: { label?: string; value: string }[] = [];
    this.state.selectedSpace?.attributes.forEach((attribute) => {
      const attr = this.availableAttributes.find(
        (a) => a.id === attribute.attributeId,
      );
      attributeRows.push({
        label: attr?.label,
        value:
          attr?.type === SpaceAttribute.TYPE_BOOL
            ? RendererUtils.capitalize(
                attribute.value === "1"
                  ? this.props.t("yes")
                  : this.props.t("no"),
              )
            : attribute.value,
      });
    });
    const confirmModal = (
      <Modal
        show={this.state.showConfirm}
        onHide={() =>
          this.setState({ showConfirm: false, showRecurringOptions: false })
        }
        centered={true}
        className="booking-modal"
      >
        <Form onSubmit={this.onConfirmBooking}>
          <Modal.Header closeButton={true}>
            <div className="booking-modal-heading">
              <div className="booking-modal-eyebrow">
                {this.props.t("bookSeat")}
              </div>
              <Modal.Title>
                {directLinkChooseSpace
                  ? this.getLocationName()
                  : this.state.selectedSpace?.name}
              </Modal.Title>
            </div>
          </Modal.Header>
          <Modal.Body hidden={this.state.showRecurringOptions}>
            {directLinkChooseSpace && (
              <Form.Group className="mb-3">
                <Form.Label htmlFor="direct-link-space">
                  {this.props.t("space")}
                </Form.Label>
                <Form.Select
                  id="direct-link-space"
                  value={this.state.selectedSpace?.id ?? ""}
                  onChange={(e: any) =>
                    this.onDirectLinkSpaceChange(e.target.value)
                  }
                  disabled={this.state.confirmingBooking}
                >
                  <option value="" disabled={true}>
                    {this.props.t("pleaseSelect")}
                  </option>
                  {directLinkSpaces.map((s) => (
                    <option key={s.id} value={s.id} disabled={!s.available}>
                      {s.name}
                      {!s.available &&
                        " (" + this.props.t("notAvailable") + ")"}
                    </option>
                  ))}
                </Form.Select>
              </Form.Group>
            )}
            {directLink && (
              <>
                <Form.Group className="mb-3">
                  <Form.Label>{this.props.t("date")}</Form.Label>
                  <div className="direct-link-selection">
                    {renderDateSelection("modal")}
                  </div>
                </Form.Group>
                {!RuntimeConfig.INFOS.dailyBasisBooking && (
                  <Form.Group className="mb-3">
                    <Form.Label>{this.props.t("time")}</Form.Label>
                    <div className="direct-link-selection">
                      {renderTimeSelection("modal")}
                    </div>
                  </Form.Group>
                )}
                {selectedSpaceUnavailable && (
                  <div className="invalid-search-config mb-3">
                    {this.props.t("directLinkNoSpaceAvailable")}
                  </div>
                )}
              </>
            )}
            <dl className="booking-summary">
              {summaryRows.map((row, index) => (
                <div
                  key={
                    "confirm-summary-" +
                    this.state.selectedSpace?.id +
                    "-" +
                    index
                  }
                  className="booking-summary-row"
                >
                  <dt>
                    {row.icon}
                    {row.label}
                  </dt>
                  <dd>{row.value}</dd>
                </div>
              ))}
            </dl>
            {attributeRows.length > 0 && (
              <>
                <div className="booking-section-title">
                  {this.props.t("details")}
                </div>
                <dl className="booking-attributes">
                  {attributeRows.map((row, index) => (
                    <div
                      key={
                        "confirm-attr-" +
                        this.state.selectedSpace?.id +
                        "-" +
                        index
                      }
                      className="booking-attributes-row"
                    >
                      <dt>{row.label}</dt>
                      <dd>
                        <MarkdownRenderer inline>
                          {row.value ?? ""}
                        </MarkdownRenderer>
                      </dd>
                    </div>
                  ))}
                </dl>
              </>
            )}
            <Form.Group
              className="mt-3"
              hidden={RuntimeConfig.INFOS.subjectDefault === 1}
            >
              <Form.Control
                type="text"
                id="subject"
                aria-label={this.props.t("subject")}
                autoFocus={true}
                placeholder={this.props.t(
                  this.state.selectedSpace?.requireSubject
                    ? "subject"
                    : "subjectOptional",
                )}
                value={this.state.subject}
                onChange={(e: any) =>
                  this.setState({ subject: e.target.value })
                }
                minLength={this.state.selectedSpace?.requireSubject ? 3 : 0}
                required={
                  RuntimeConfig.INFOS.subjectDefault !== 1 &&
                  this.state.selectedSpace?.requireSubject
                }
              />
            </Form.Group>
          </Modal.Body>
          <Modal.Body
            hidden={
              !this.state.showRecurringOptions ||
              !RuntimeConfig.INFOS.featureRecurringBookings
            }
          >
            <Form.Group as={Row} className="d-flex margin-top-10">
              <Form.Label column sm="4" htmlFor="repeat">
                {this.props.t("repeat")}:
              </Form.Label>
              <Col sm="8">
                <Form.Select
                  id="repeat"
                  value={this.state.recurrence.cadence}
                  onChange={(e: any) => {
                    this.setState(
                      {
                        recurrence: {
                          ...this.state.recurrence,
                          cadence: window.parseInt(e.target.value),
                          active:
                            window.parseInt(e.target.value) !==
                            RecurringBooking.CadenceNone,
                        },
                      },
                      () => this.onRecurrenceOptionsChanged(),
                    );
                  }}
                >
                  <option value={RecurringBooking.CadenceNone}>
                    {this.props.t("never")}
                  </option>
                  <option value={RecurringBooking.CadenceDaily}>
                    {this.props.t("daily")}
                  </option>
                  <option value={RecurringBooking.CadenceWeekly}>
                    {this.props.t("weekly")}
                  </option>
                </Form.Select>
              </Col>
            </Form.Group>
            <Form.Group
              as={Row}
              className={
                this.state.recurrence.active ? "d-flex margin-top-10" : ""
              }
              hidden={!this.state.recurrence.active}
            >
              <Form.Label column sm="4" htmlFor="every">
                {this.props.t("every")}:
              </Form.Label>
              <Col sm="8">
                <InputGroup>
                  <Form.Control
                    id="every"
                    type="number"
                    min={1}
                    max={30}
                    value={this.state.recurrence.cycle}
                    onChange={(e: any) => {
                      this.setState(
                        {
                          recurrence: {
                            ...this.state.recurrence,
                            cycle: window.parseInt(e.target.value),
                          },
                        },
                        () => this.onRecurrenceOptionsChanged(),
                      );
                    }}
                  />
                  <InputGroup.Text>
                    {this.state.recurrence.cadence ===
                    RecurringBooking.CadenceDaily
                      ? this.props.t("days")
                      : this.props.t("weeks")}
                  </InputGroup.Text>
                </InputGroup>
              </Col>
            </Form.Group>
            <Form.Group
              as={Row}
              className={
                this.state.recurrence.cadence === RecurringBooking.CadenceWeekly
                  ? "d-flex margin-top-10"
                  : ""
              }
              hidden={
                this.state.recurrence.cadence !== RecurringBooking.CadenceWeekly
              }
            >
              <Form.Label column sm="4">
                {this.props.t("on")}:
              </Form.Label>
              <Col sm="8">{this.renderWeekdayButtons()}</Col>
            </Form.Group>
            <Form.Group
              as={Row}
              className={
                this.state.recurrence.active ? "d-flex margin-top-10" : ""
              }
              hidden={!this.state.recurrence.active}
            >
              <Form.Label column sm="4" htmlFor="end">
                {this.props.t("end")}:
              </Form.Label>
              <Col sm="8">
                <DateTimePicker
                  id="end"
                  value={this.state.recurrence.end}
                  onChange={(
                    value: Date | null | [Date | null, Date | null],
                  ) => {
                    if (value != null) this.setRecurrenceEndDate(value);
                  }}
                  format={Formatting.getDateTimePickerFormatDailyString()}
                  enableTime={false}
                  required={this.state.recurrence.active}
                />
              </Col>
            </Form.Group>
            <Form.Group
              as={Row}
              className="margin-top-10"
              hidden={
                !this.state.recurrence.active ||
                this.state.recurrence.end.getTime() <=
                  this.recurrenceMaxEndDate.getTime()
              }
            >
              <Col sm="4"></Col>
              <Col sm="8">
                <div className="invalid-recurrence-config">
                  {this.props.t("errorDaysAdvance", {
                    num: RuntimeConfig.INFOS.maxDaysInAdvance,
                  })}
                </div>
              </Col>
            </Form.Group>
          </Modal.Body>
          <Modal.Footer
            hidden={this.state.showRecurringOptions}
            className="booking-modal-footer"
          >
            <div className="booking-modal-tools">
              <Button
                variant={
                  this.state.recurrence.active ? "primary" : "outline-secondary"
                }
                onClick={() => this.setState({ showRecurringOptions: true })}
                hidden={
                  !RuntimeConfig.INFOS.featureRecurringBookings ||
                  !RuntimeConfig.INFOS.allowRecurringBookings
                }
                disabled={this.state.confirmingBooking}
                title={this.props.t("repeat")}
                aria-label={this.props.t("repeat")}
              >
                <IconRefresh className="feather" />
              </Button>
              <CalendarButton
                iconOnly={true}
                onClick={() => {
                  this.setState({ showConfirm: false });
                  this.openSpaceCalendar("showConfirm");
                }}
                disabled={
                  this.state.confirmingBooking ||
                  this.state.loading ||
                  !this.state.selectedSpace
                }
              />
              {RuntimeConfig.INFOS.featureSpaceImages &&
                this.state.selectedSpace?.hasImage && (
                  <SpaceImageButton
                    iconOnly={true}
                    onClick={() => this.openSpaceImage("showConfirm")}
                    disabled={
                      this.state.confirmingBooking || this.state.loading
                    }
                  />
                )}
            </div>
            <Button
              type="submit"
              variant="primary"
              disabled={
                this.state.confirmingBooking ||
                this.state.loading ||
                selectedSpaceUnavailable ||
                (this.state.recurrence.active &&
                  this.state.recurrence.finalNumBookings === 0)
              }
            >
              {this.state.recurrence.active
                ? this.props.t("confirmMultipleBookings", {
                    num: this.state.recurrence.finalNumBookings,
                  })
                : this.props.t("confirmBooking")}
              {this.state.confirmingBooking ? (
                <IconLoad
                  className="feather loader"
                  style={{ marginLeft: "5px" }}
                />
              ) : (
                <></>
              )}
            </Button>
          </Modal.Footer>
          <Modal.Footer hidden={!this.state.showRecurringOptions}>
            <Alert
              variant="warning"
              className="margin-bottom-10"
              hidden={this.state.recurrence.precheckNumErrors === 0}
            >
              {this.props.t("recurrenceAvailabilityError", {
                numErr: this.state.recurrence.precheckNumErrors,
                numTotal: this.state.recurrence.precheckResults.length,
              })}
              <ul
                hidden={this.state.recurrence.precheckErrorCodes.length === 0}
              >
                {this.state.recurrence.precheckErrorCodes.map((code) => {
                  return (
                    <li key={"recurrence-error-" + code}>
                      {ErrorText.getTextForAppCode(code, this.props.t)}
                    </li>
                  );
                })}
              </ul>
              {this.props.t("askApplyRecurrenceAnyway")}
            </Alert>
            <Button
              variant="secondary"
              onClick={() => this.resetRecurrence()}
              disabled={this.state.recurrence.precheckLoading}
            >
              {this.props.t("reset")}
            </Button>
            <Button
              variant="primary"
              onClick={() => this.applyRecurrence()}
              disabled={this.state.recurrence.precheckLoading}
            >
              {this.props.t("apply")}
              {this.state.recurrence.precheckLoading ? (
                <IconLoad
                  className="feather loader"
                  style={{ marginLeft: "5px" }}
                />
              ) : (
                <></>
              )}
            </Button>
          </Modal.Footer>
        </Form>
      </Modal>
    );
    let bookings: Booking[] = [];
    if (this.state.selectedSpace) {
      bookings = Booking.createFromRawArray(
        this.state.selectedSpace.rawBookings,
      );
    }
    const myBooking = bookings.find(
      (b) => b.user.email === RuntimeConfig.INFOS.username,
    );
    let gotoBooking;
    let cancelBookingConfirmModal;
    if (myBooking) {
      const confirmMessage = this.props.t("confirmCancelBooking", {
        enter: formatter.format(myBooking.enter),
      });
      gotoBooking = (
        <>
          <Button
            variant="outline-secondary"
            onClick={() => {
              if (myBooking.isRecurring()) {
                getIcal(myBooking.recurringId, true);
              } else {
                getIcal(myBooking.id);
              }
            }}
          >
            <IconCalendar className="feather" style={{ marginRight: "5px" }} />{" "}
            {this.props.t("event")}
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              this.setState({ showCancelBookingConfirm: true });
            }}
            disabled={this.state.confirmingBooking}
          >
            {this.props.t("cancelBooking")}
            {this.state.confirmingBooking ? (
              <IconLoad
                className="feather loader"
                style={{ marginLeft: "5px" }}
              />
            ) : (
              <></>
            )}
          </Button>
        </>
      );
      cancelBookingConfirmModal = (
        <ConfirmModal
          show={this.state.showCancelBookingConfirm}
          title={this.props.t("cancelBooking")}
          message={RendererUtils.decodeHtmlEntities(confirmMessage)}
          confirmLabel={this.props.t("cancelBooking")}
          onCancel={() => this.setState({ showCancelBookingConfirm: false })}
          onConfirm={() => {
            this.setState({ showCancelBookingConfirm: false });
            this.cancelBooking(myBooking);
          }}
        />
      );
    }
    const spaceImageModal = (
      <Modal
        show={this.state.showSpaceImage}
        onHide={this.closeSpaceImage}
        size="lg"
        centered={true}
        className="space-image-modal booking-modal"
      >
        <Modal.Header closeButton={true}>
          <div className="booking-modal-heading">
            <div className="booking-modal-eyebrow">
              {this.getLocationName()}
            </div>
            <Modal.Title>{this.state.selectedSpace?.name}</Modal.Title>
          </div>
        </Modal.Header>
        <Modal.Body>
          {this.state.selectedSpace && (
            <SpaceImageViewer space={this.state.selectedSpace} />
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" onClick={this.closeSpaceImage}>
            {this.props.t("back")}
          </Button>
        </Modal.Footer>
      </Modal>
    );
    const isRecurring = bookings.some((b) => b.isRecurring());
    const bookingNamesModal = (
      <Modal
        show={
          this.state.showBookingNames && !this.state.showCancelBookingConfirm
        }
        onHide={() => this.setState({ showBookingNames: false })}
        centered={true}
        className="booking-modal"
      >
        <Modal.Header closeButton>
          <div className="booking-modal-heading">
            <div className="booking-modal-eyebrow">
              {this.getLocationName()}
            </div>
            <Modal.Title>{this.state.selectedSpace?.name}</Modal.Title>
          </div>
        </Modal.Header>
        <Modal.Body>
          <div className="booking-modal-notice">
            <IconInfo className="feather" />
            <span>
              {this.props.t(
                myBooking ? "spaceBookedInfoMyBooking" : "spaceBookedInfo",
              )}
            </span>
          </div>
          <div className="booking-card-list">
            {bookings.map((item) => this.renderBookingNameRow(item))}
          </div>
          <div hidden={!myBooking || !isRecurring} className="mt-3">
            <Form.Check
              type="checkbox"
              id="cancelAllUpcomingBookings"
              onChange={(e) =>
                this.setState({ cancelSeries: e.target.checked })
              }
              checked={this.state.cancelSeries}
              label={this.props.t("cancelAllUpcomingBookings")}
            />
          </div>
        </Modal.Body>
        <Modal.Footer className="booking-modal-footer">
          <div className="booking-modal-tools">
            <CalendarButton
              iconOnly={true}
              onClick={() => {
                this.setState({ showBookingNames: false });
                this.openSpaceCalendar();
              }}
            />
            {RuntimeConfig.INFOS.featureSpaceImages &&
              this.state.selectedSpace?.hasImage && (
                <SpaceImageButton
                  iconOnly={true}
                  onClick={() => this.openSpaceImage("showBookingNames")}
                />
              )}
          </div>
          {gotoBooking && (
            <div className="booking-modal-tools">{gotoBooking}</div>
          )}
        </Modal.Footer>
      </Modal>
    );

    const spaceCalendarEvents: CalendarEvent[] =
      this.state.spaceCalendarBookings.map((b) =>
        bookingToCalendarEvent(b, "space", this.props.t),
      );

    const spaceCalToolbar = (props: object) => (
      <CustomToolbar
        toolbar={props as any}
        t={this.props.t}
        timezone={
          this.getLocation()?.timezone || RuntimeConfig.INFOS.defaultTimezone
        }
      />
    );

    const spaceCalLocalizer = CalendarUtil.getLocalizer();

    const spaceCalendarModal = (
      <FullWidthModal
        show={this.state.showSpaceCalendar}
        onHide={() =>
          this.setState({
            showSpaceCalendar: false,
            [this.state.spaceCalendarReturnTo]: true,
          } as any)
        }
        maxWidth={1400}
        className="booking-modal"
      >
        <Modal.Header closeButton>
          <div className="booking-modal-heading">
            <div className="booking-modal-eyebrow">
              {this.getLocationName()}
            </div>
            <Modal.Title>
              {this.state.selectedSpace?.name} – {this.props.t("calendar")}
            </Modal.Title>
          </div>
        </Modal.Header>
        <Modal.Body
          style={{
            height: "calc(100vh - 210px)",
            display: "flex",
            flexDirection: "column",
            overflow: "hidden",
          }}
        >
          {this.state.spaceCalendarLoading ? (
            <Loading visible={true} />
          ) : (
            <div style={{ flex: 1, minHeight: 0 }}>
              <Calendar
                showMultiDayTimes={true}
                getNow={CalendarUtil.getNow}
                localizer={spaceCalLocalizer}
                formats={CalendarUtil.getFormats()}
                events={spaceCalendarEvents}
                startAccessor={CalendarUtil.startAccessor}
                endAccessor={CalendarUtil.endAccessor}
                style={{ height: "100%", width: "100%" }}
                view={this.getSpaceCalendarView()}
                onView={(view: View) => {
                  this.setState({ spaceCalendarView: view }, () => {
                    this.loadSpaceCalendarBookings(
                      this.state.spaceCalendarDate,
                    );
                  });
                }}
                views={
                  this.state.windowWidth < RendererUtils.BREAKPOINT_SMALL
                    ? ["day"]
                    : ["week", "month"]
                }
                drilldownView="week"
                eventPropGetter={CalendarUtil.eventPropGetter}
                date={this.state.spaceCalendarDate}
                onNavigate={(newDate: Date) => {
                  this.setState({ spaceCalendarDate: newDate }, () => {
                    this.loadSpaceCalendarBookings(newDate);
                  });
                }}
                culture={Formatting.Language}
                components={getCalendarComponents(spaceCalToolbar)}
                step={180}
                timeslots={1}
                dayPropGetter={CalendarUtil.getDayPropGetter(
                  this.getLocation()?.bookableDays ?? [],
                )}
              />
            </div>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="secondary"
            onClick={() =>
              this.setState({
                showSpaceCalendar: false,
                [this.state.spaceCalendarReturnTo]: true,
              } as any)
            }
          >
            {this.props.t("back")}
          </Button>
        </Modal.Footer>
      </FullWidthModal>
    );

    const bookingPending = !!this.state.selectedSpace?.approvalRequired;
    const successModal = (
      <Modal
        show={this.state.showSuccess}
        onHide={() => this.setState({ showSuccess: false })}
        backdrop="static"
        keyboard={false}
        centered={true}
        className="booking-modal booking-status-modal"
        aria-labelledby="booking-success-title"
      >
        <Modal.Body>
          <div
            className={
              "booking-status-icon " +
              (bookingPending ? "is-pending" : "is-success")
            }
            aria-hidden="true"
          >
            {bookingPending ? <IconPending /> : <IconSuccess />}
          </div>
          <h5 id="booking-success-title" className="booking-status-title">
            {bookingPending
              ? this.props.t("bookingPending")
              : this.props.t("bookingConfirmed")}
          </h5>
          {this.state.selectedSpace && (
            <p className="booking-status-text">
              {this.state.selectedSpace.name} · {this.getLocationName()}
            </p>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="outline-secondary"
            onClick={() => {
              if (this.state.recurrence.active) {
                getIcal(this.state.createdBookingId, true);
              } else {
                getIcal(this.state.createdBookingId);
              }
            }}
          >
            <IconCalendar className="feather me-1" />
            {this.props.t("event")}
          </Button>
          <Button
            variant="outline-primary"
            onClick={() => this.props.router.push("/bookings")}
          >
            {this.props.t("myBookings").toString()}
          </Button>
          <Button
            variant="primary"
            onClick={() => {
              this.setState({ showSuccess: false });
              this.refreshPage();
            }}
          >
            {this.props.t("ok").toString()}
          </Button>
        </Modal.Footer>
      </Modal>
    );
    const errorModal = (
      <Modal
        show={this.state.showError}
        onHide={() => this.setState({ showError: false })}
        backdrop="static"
        keyboard={false}
        centered={true}
        className="booking-modal booking-status-modal"
        aria-labelledby="booking-error-title"
      >
        <Modal.Body>
          <div className="booking-status-icon is-error" aria-hidden="true">
            <IconError />
          </div>
          <h5 id="booking-error-title" className="booking-status-title">
            {this.props.t("bookSeat")}
          </h5>
          <p className="booking-status-text">{this.state.errorText}</p>
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="primary"
            onClick={() => this.setState({ showError: false, errorText: "" })}
          >
            {this.props.t("ok").toString()}
          </Button>
        </Modal.Footer>
      </Modal>
    );

    return (
      <>
        <NavBar
          activeIntegrationId={this.state.activeIntegrationId}
          onToggleIntegration={this.toggleIntegration}
        />
        {locationInfoModal}
        {searchModal}
        {confirmModal}
        {bookingNamesModal}
        {spaceImageModal}
        {cancelBookingConfirmModal}
        {spaceCalendarModal}
        {successModal}
        {errorModal}
        {listOrMap}
        {this.renderAnnouncement()}
        {bookingUIIntegrationPanel}
        <Loading visible={this.state.loading} />
        {topControls}
        {floatingControls}
        <AlertModal
          show={this.state.alertMessage !== null}
          message={this.state.alertMessage || ""}
          onConfirm={() => this.setState({ alertMessage: null })}
        />
      </>
    );
  }

  refreshPage = async () => {
    this.setState({ loading: true });
    await Promise.all([
      this.loadMap(this.state.locationId),
      this.initCurrentBookingCount(),
    ]);
    this.setState({ loading: false });
  };

  centerMap = () => {
    const ref = this.transformWrapperRef.current;
    if (!ref) return;
    const wrapper = ref.instance.wrapperComponent;
    const content = ref.instance.contentComponent;
    if (wrapper && content) {
      const scale = Math.min(
        wrapper.offsetWidth / content.offsetWidth,
        wrapper.offsetHeight / content.offsetHeight,
      );
      ref.centerView(scale, 0);
    }
  };
}

export default withTranslation(withReadyRouter(Search as any));
