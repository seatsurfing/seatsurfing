import React from "react";
import { Form, Button, Nav, Badge, InputGroup } from "react-bootstrap";
import {
  Plus as IconPlus,
  Search as IconSearch,
  Download as IconDownload,
  X as IconX,
  RefreshCw as IconRecurring,
  RotateCcw as IconReset,
  Inbox as IconEmpty,
  Globe as IconPublic,
  Clock as IconPending,
  ChevronUp as IconSortAsc,
  ChevronDown as IconSortDesc,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import { NextRouter } from "next/router";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Booking from "@/types/Booking";
import DateUtil from "@/util/DateUtil";
import Formatting from "@/util/Formatting";
import OrgSettings from "@/types/Settings";
import Organization from "@/types/Organization";
import AjaxError from "@/util/AjaxError";

import DateTimePicker from "@/components/DateTimePicker";
import UserSearchTypeahead from "@/components/UserSearchTypeahead";
import RendererUtils from "@/util/RendererUtils";
import Location from "@/types/Location";
import ConfirmModal from "@/components/ConfirmModal";
import AlertModal from "@/components/AlertModal";
import RuntimeConfig from "@/components/RuntimeConfig";
import UserBookingCalendar from "@/components/calendar/UserBookingCalendar";

const FILTER_OPTIONS = [
  "yesterday",
  "today",
  "tomorrow",
  "this_week",
  "next_week",
  "next_7_days",
  "enter_leave",
] as const;
type FilterOption = (typeof FILTER_OPTIONS)[number];

// Options shown as chips; "enter_leave" is the implicit custom range that is
// selected as soon as the enter or leave date is edited manually. "current"
// (bookings active right now) is a separate switch, see State.onlyCurrent.
const PERIOD_CHIPS: FilterOption[] = FILTER_OPTIONS.filter(
  (o) => o !== "enter_leave",
);
const FILTER_LABELS: Record<FilterOption, string> = {
  yesterday: "yesterday",
  today: "today",
  tomorrow: "tomorrow",
  this_week: "thisWeek",
  next_week: "nextWeek",
  next_7_days: "next7Days",
  enter_leave: "filterBookingEnterLeave",
};

type BookingsTab = "all" | "user";
type SortKey = "user" | "space" | "enter";

interface State {
  activeTab: BookingsTab;
  calendarUser: string;
  calendarUserInput: string;
  loading: boolean;
  start: Date;
  end: Date;
  filterUsers: string[];
  // Show only bookings active right now; the date range is ignored then
  onlyCurrent: boolean;
  filterOption: FilterOption;
  filterLocation: string;
  filterSubject: string;
  quickFilter: string;
  sortKey: SortKey;
  sortAsc: boolean;
  cancelBookingItem: Booking | null;
  alertMessage: string | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Bookings extends React.Component<Props, State> {
  data: Booking[];
  locations: Location[];
  ExcellentExport: any;
  maxHoursBeforeDelete: number = 0;
  loadItemsSeq: number = 0;

  constructor(props: any) {
    super(props);
    this.data = [];
    this.locations = [];

    const getDateFromQuery = (
      paramName: string,
      defaultOffsetDays: number,
    ): Date => {
      const queryValue = this.props.router.query[paramName] as string;
      if (queryValue) {
        if (DateUtil.isValidDateTime(queryValue)) {
          return new Date(queryValue);
        } else if (DateUtil.isValidDate(queryValue)) {
          const date = new Date(queryValue);
          return defaultOffsetDays < 0
            ? DateUtil.setHoursToMin(date)
            : DateUtil.setHoursToMax(date);
        }
      }
      return Bookings.getDefaultDate(defaultOffsetDays);
    };

    const activeTab: BookingsTab =
      this.props.router.query["tab"] === "user" && this.canSearchUsers()
        ? "user"
        : "all";
    const queryUser = this.props.router.query["user"] as string;
    const queryFilter = this.props.router.query["filter"] as string;
    const onlyCurrent = !FILTER_OPTIONS.includes(queryFilter as FilterOption);
    const filterOption: FilterOption = onlyCurrent
      ? "today"
      : (queryFilter as FilterOption);
    const [start, end] =
      filterOption === "enter_leave"
        ? [getDateFromQuery("enter", -7), getDateFromQuery("leave", +7)]
        : Bookings.getPeriodRange(filterOption);

    this.state = {
      activeTab,
      calendarUser: activeTab === "user" ? (queryUser ?? "") : "",
      calendarUserInput: activeTab === "user" ? (queryUser ?? "") : "",
      loading: true,
      start,
      end,
      filterUsers:
        activeTab === "all" && this.canSearchUsers()
          ? ([] as string[]).concat(this.props.router.query["user"] ?? [])
          : [],
      onlyCurrent,
      filterOption,
      filterLocation: (this.props.router.query["location"] as string) ?? "",
      filterSubject: (this.props.router.query["subject"] as string) ?? "",
      quickFilter: "",
      sortKey: "enter",
      sortAsc: true,
      cancelBookingItem: null,
      alertMessage: null,
    };
  }

  static getDefaultDate = (offsetDays: number): Date => {
    const date = new Date();
    date.setDate(date.getDate() + offsetDays);
    return offsetDays < 0
      ? DateUtil.setHoursToMin(date)
      : DateUtil.setHoursToMax(date);
  };

  componentDidMount = () => {
    this.loadExport();
    this.loadSettings();
    this.loadLocations();
    this.loadItems();
  };

  loadExport = async () => {
    this.ExcellentExport = (await import("excellentexport")).default;
  };

  loadLocations = async () => {
    this.locations = await Location.list();
    this.forceUpdate();
  };

  canSearchUsers = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Users, PermissionLevel.Read) ||
    RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Write);

  updateUrlParams = () => {
    const custom =
      !this.state.onlyCurrent && this.state.filterOption === "enter_leave";
    const subject = this.state.filterSubject.trim();
    this.props.router.replace(
      {
        pathname: this.props.router.pathname,
        query: {
          ...(custom && {
            enter: DateUtil.formatToDateTimeString(this.state.start),
            leave: DateUtil.formatToDateTimeString(this.state.end),
          }),
          filter: this.state.onlyCurrent ? "current" : this.state.filterOption,
          ...(this.state.filterUsers.length > 0 && {
            user: this.state.filterUsers,
          }),
          ...(this.state.filterLocation && {
            location: this.state.filterLocation,
          }),
          ...(subject && { subject }),
        },
      },
      undefined,
      { shallow: true },
    );
  };

  updateUserTabUrlParams = () => {
    this.props.router.replace(
      {
        pathname: this.props.router.pathname,
        query: {
          tab: "user",
          ...(this.state.calendarUser && { user: this.state.calendarUser }),
        },
      },
      undefined,
      { shallow: true },
    );
  };

  onTabSelect = (key: string | null) => {
    if (key === "user") {
      this.setState({ activeTab: "user" }, this.updateUserTabUrlParams);
    } else if (key === "all") {
      this.setState({ activeTab: "all" }, this.updateUrlParams);
    }
  };

  onCalendarUserSelected = (selected: any) => {
    this.setState({ calendarUserInput: selected[0]?.email ?? "" });
  };

  onCalendarUserSubmit = (e: any) => {
    e.preventDefault();
    this.setState(
      { calendarUser: this.state.calendarUserInput },
      this.updateUserTabUrlParams,
    );
  };

  // Returns the date range a period chip stands for.
  static getPeriodRange = (option: FilterOption): [Date, Date] => {
    switch (option) {
      case "yesterday": {
        const d = new Date();
        d.setDate(d.getDate() - 1);
        return [DateUtil.setHoursToMin(d), DateUtil.setHoursToMax(d)];
      }
      case "today":
        return [DateUtil.getTodayStart(), DateUtil.getTodayEnd()];
      case "tomorrow": {
        const d = new Date();
        d.setDate(d.getDate() + 1);
        return [DateUtil.setHoursToMin(d), DateUtil.setHoursToMax(d)];
      }
      case "this_week":
        return [DateUtil.getThisWeekMonday(), DateUtil.getThisWeekSunday()];
      case "next_week":
        return [DateUtil.getNextWeekMonday(), DateUtil.getNextWeekSunday()];
      case "next_7_days": {
        const end = new Date();
        end.setDate(end.getDate() + 6);
        return [DateUtil.getTodayStart(), DateUtil.setHoursToMax(end)];
      }
      default:
        return [Bookings.getDefaultDate(-7), Bookings.getDefaultDate(+7)];
    }
  };

  loadItems = async () => {
    // Ignore responses of requests superseded by a newer one (e.g. quick
    // period chip changes), so stale results cannot overwrite newer ones.
    const requestSeq = ++this.loadItemsSeq;
    const subject = this.state.filterSubject.trim();
    const data = await (this.state.onlyCurrent
      ? Booking.listCurrent(
          this.state.filterUsers,
          this.state.filterLocation,
          subject,
        )
      : Booking.listFiltered(
          this.state.start,
          DateUtil.setSecondsToMax(this.state.end),
          this.state.filterUsers,
          this.state.filterLocation,
          subject,
        ));
    if (requestSeq !== this.loadItemsSeq) {
      return;
    }
    this.data = data;
    this.setState({ loading: false });
    if (this.state.activeTab === "all") {
      this.updateUrlParams();
    }
  };

  reload = () => {
    this.setState({ loading: true }, this.loadItems);
  };

  onFilterSubmit = (e: any) => {
    e.preventDefault();
    this.reload();
  };

  onPeriodSelect = (option: FilterOption) => {
    const [start, end] = Bookings.getPeriodRange(option);
    this.setState(
      { onlyCurrent: false, filterOption: option, start, end, loading: true },
      this.loadItems,
    );
  };

  onOnlyCurrentChange = (onlyCurrent: boolean) => {
    this.setState({ onlyCurrent, loading: true }, this.loadItems);
  };

  onStartChange = (value: Date | null) => {
    if (value == null) return;
    this.setState({ start: value, filterOption: "enter_leave" });
  };

  onEndChange = (value: Date | null) => {
    if (value == null) return;
    this.setState({ end: value, filterOption: "enter_leave" });
  };

  onFilterReset = () => {
    const [start, end] = Bookings.getPeriodRange("today");
    this.setState(
      {
        onlyCurrent: true,
        filterOption: "today",
        filterLocation: "",
        filterSubject: "",
        filterUsers: [],
        quickFilter: "",
        start,
        end,
        loading: true,
      },
      this.loadItems,
    );
  };

  performCancelBooking = async (booking: Booking) => {
    this.setState({ loading: true });
    try {
      await booking.delete();
    } catch (reason) {
      if (
        reason instanceof AjaxError &&
        reason.httpStatusCode === 403 &&
        reason.appErrorCode === 1007
      ) {
        this.setState({
          alertMessage: this.props.t("errorDeleteBookingBeforeMaxCancel", {
            num: this.maxHoursBeforeDelete,
          }),
        });
      } else {
        this.setState({ alertMessage: this.props.t("errorDeleteBooking") });
      }
    }
    this.loadItems();
  };

  loadSettings = async (): Promise<void> => {
    const settings = await OrgSettings.list();
    settings.forEach((s) => {
      if (s.name === Organization.PREF_MAX_HOURS_BEFORE_DELETE) {
        this.maxHoursBeforeDelete = window.parseInt(s.value);
      }
    });
  };

  openBooking = (id: string) => {
    this.props.router.push(`/admin/bookings/${id}`);
  };

  canCancel = (booking: Booking) => {
    if (
      !RuntimeConfig.hasPermission(Permission.Bookings, PermissionLevel.Admin)
    ) {
      return false;
    }
    return !DateUtil.isInPast(booking.leave);
  };

  getUserName = (booking: Booking): string => {
    return (
      RendererUtils.fullname(booking.user.firstname, booking.user.lastname) ||
      booking.user.email
    );
  };

  getVisibleItems = (): Booking[] => {
    const filter = this.state.quickFilter.trim().toLowerCase();
    const items = filter
      ? this.data.filter((b) =>
          [
            this.getUserName(b),
            b.user.email,
            b.space.name,
            b.space.location.name,
            b.subject,
          ].some((v) => (v || "").toLowerCase().includes(filter)),
        )
      : [...this.data];
    const dir = this.state.sortAsc ? 1 : -1;
    const byEnter = (a: Booking, b: Booking) =>
      a.enter.getTime() - b.enter.getTime();
    items.sort((a, b) => {
      let res = 0;
      if (this.state.sortKey === "user") {
        res = this.getUserName(a).localeCompare(this.getUserName(b));
      } else if (this.state.sortKey === "space") {
        res =
          a.space.location.name.localeCompare(b.space.location.name) ||
          a.space.name.localeCompare(b.space.name);
      }
      return (res || byEnter(a, b)) * dir;
    });
    return items;
  };

  onSort = (key: SortKey) => {
    this.setState({
      sortKey: key,
      sortAsc: this.state.sortKey === key ? !this.state.sortAsc : true,
    });
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const headers = [
      t("name"),
      t("emailAddress"),
      t("area"),
      t("space"),
      t("enter"),
      t("leave"),
      t("subject"),
      t("approval"),
      t("recurringBooking"),
      ...(RuntimeConfig.INFOS.publicBookingEnabled ? [t("public")] : []),
    ];
    const rows = this.getVisibleItems().map((b) => [
      RendererUtils.fullname(b.user.firstname, b.user.lastname),
      b.user.email,
      b.space.location.name,
      b.space.name,
      Formatting.getFormatterShort().format(b.enter),
      Formatting.getFormatterShort().format(b.leave),
      b.subject,
      RendererUtils.stateXls(b.approved, t),
      RendererUtils.stateXls(b.isRecurring(), t),
      ...(RuntimeConfig.INFOS.publicBookingEnabled
        ? [RendererUtils.stateXls(b.public, t)]
        : []),
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-bookings", format: "xlsx" },
      [{ name: "Seatsurfing Bookings", from: { array: [headers, ...rows] } }],
    );
  };

  // Date(s) in the first line, time range below, like the other two-line
  // columns. Bookings on a daily basis have no time line.
  renderPeriod = (booking: Booking) => {
    const dateFormatter = Formatting.getFormatterNoTime();
    const enterDate = dateFormatter.format(booking.enter);
    const leaveDate = dateFormatter.format(booking.leave);
    const timeFormatter = Formatting.getFormatterTime();
    return (
      <>
        <div className="admin-bookings-primary">
          {enterDate === leaveDate ? enterDate : `${enterDate} – ${leaveDate}`}
        </div>
        {!RuntimeConfig.INFOS.dailyBasisBooking && (
          <div className="admin-bookings-secondary">
            {timeFormatter.format(booking.enter)} –{" "}
            {timeFormatter.format(booking.leave)}
          </div>
        )}
      </>
    );
  };

  renderBadges = (booking: Booking, active: boolean) => {
    const t = this.props.t;
    return (
      <div className="admin-bookings-badges">
        {active && (
          <Badge bg="success-subtle" text="success-emphasis">
            {t("activeNow")}
          </Badge>
        )}
        {!booking.approved && (
          <Badge bg="warning-subtle" text="warning-emphasis">
            <IconPending className="feather admin-bookings-badge-icon" />{" "}
            {t("pendingApproval")}
          </Badge>
        )}
        {booking.isRecurring() && (
          <Badge bg="secondary-subtle" text="secondary-emphasis">
            <IconRecurring className="feather admin-bookings-badge-icon" />{" "}
            {t("recurringBooking")}
          </Badge>
        )}
        {RuntimeConfig.INFOS.publicBookingEnabled && booking.public && (
          <Badge bg="info-subtle" text="info-emphasis">
            <IconPublic className="feather admin-bookings-badge-icon" />{" "}
            {t("public")}
          </Badge>
        )}
      </div>
    );
  };

  renderItem = (booking: Booking) => {
    const t = this.props.t;
    const past = DateUtil.isInPast(booking.leave);
    const active = !past && DateUtil.isInPast(booking.enter);
    let rowClass = "";
    if (past) rowClass = "admin-bookings-row-past";
    else if (!booking.approved) rowClass = "admin-bookings-row-pending";
    else if (active) rowClass = "admin-bookings-row-active";
    const name = RendererUtils.fullname(
      booking.user.firstname,
      booking.user.lastname,
    );
    return (
      <tr
        key={booking.id}
        className={rowClass}
        tabIndex={0}
        onClick={() => this.openBooking(booking.id)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            this.openBooking(booking.id);
          }
        }}
      >
        <td>
          <div className="admin-bookings-primary">
            {name || booking.user.email}
          </div>
          {name && (
            <div className="admin-bookings-secondary">{booking.user.email}</div>
          )}
        </td>
        <td>
          <div className="admin-bookings-primary">{booking.space.name}</div>
          <div className="admin-bookings-secondary">
            {booking.space.location.name}
          </div>
        </td>
        <td className="admin-bookings-time">{this.renderPeriod(booking)}</td>
        <td className="admin-bookings-subject" title={booking.subject}>
          {booking.subject}
        </td>
        <td>{this.renderBadges(booking, active)}</td>
        <td className="admin-bookings-actions">
          {this.canCancel(booking) && (
            <Button
              variant="outline-danger"
              size="sm"
              className="admin-bookings-action-btn"
              aria-label={t("cancelBooking")}
              title={t("cancelBooking")}
              onClick={(e) => {
                e.stopPropagation();
                this.setState({ cancelBookingItem: booking });
              }}
              onKeyDown={(e) => e.stopPropagation()}
            >
              <IconX className="feather" />
            </Button>
          )}
        </td>
      </tr>
    );
  };

  renderSortHeader = (key: SortKey, label: string) => {
    const active = this.state.sortKey === key;
    const Icon = active && !this.state.sortAsc ? IconSortDesc : IconSortAsc;
    return (
      <th
        aria-sort={
          active ? (this.state.sortAsc ? "ascending" : "descending") : "none"
        }
      >
        <button
          type="button"
          className={
            "admin-bookings-sort" +
            (active ? " admin-bookings-sort-active" : "")
          }
          onClick={() => this.onSort(key)}
        >
          {label}
          {active && <Icon className="feather" />}
        </button>
      </th>
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    return (
      <>
        {this.state.activeTab === "all" && this.data.length > 0 && (
          // ExcellentExport needs an anchor element to attach the download to
          <a
            download="seatsurfing-bookings.xlsx"
            href="#"
            className="btn btn-sm btn-outline-secondary"
            onClick={this.exportTable}
          >
            <IconDownload className="feather" /> {t("download")}
          </a>
        )}
        {RuntimeConfig.hasPermission(
          Permission.Bookings,
          PermissionLevel.Admin,
        ) && (
          <Link
            href="/admin/bookings/add"
            className="btn btn-sm btn-outline-secondary"
          >
            <IconPlus className="feather" /> {t("add")}
          </Link>
        )}
      </>
    );
  };

  renderNav = () => {
    if (!this.canSearchUsers()) {
      return <></>;
    }
    return (
      <Nav
        variant="tabs"
        className="mb-3"
        activeKey={this.state.activeTab}
        onSelect={this.onTabSelect}
      >
        <Nav.Item>
          <Nav.Link eventKey="all">{this.props.t("all")}</Nav.Link>
        </Nav.Item>
        <Nav.Item>
          <Nav.Link eventKey="user">{this.props.t("user")}</Nav.Link>
        </Nav.Item>
      </Nav>
    );
  };

  renderFilter = () => {
    const t = this.props.t;
    return (
      <Form
        onSubmit={this.onFilterSubmit}
        id="form"
        className="admin-bookings-filter"
      >
        <div className="admin-bookings-filter-grid admin-bookings-filter-grid-3">
          <Form.Group>
            <Form.Label htmlFor="input-enter">{t("enter")}</Form.Label>
            <DateTimePicker
              id="input-enter"
              value={this.state.start}
              onChange={this.onStartChange}
              disabled={this.state.onlyCurrent}
              required={true}
              enableTime={true}
            />
          </Form.Group>
          <Form.Group>
            <Form.Label htmlFor="input-leave">{t("leave")}</Form.Label>
            <DateTimePicker
              id="input-leave"
              value={this.state.end}
              onChange={this.onEndChange}
              disabled={this.state.onlyCurrent}
              required={true}
              enableTime={true}
            />
          </Form.Group>
          <Form.Group className="admin-bookings-current">
            <Form.Check
              type="switch"
              id="filter-current"
              role="switch"
              label={t("filterBookingCurrent")}
              checked={this.state.onlyCurrent}
              onChange={(e) => this.onOnlyCurrentChange(e.target.checked)}
            />
          </Form.Group>
          <Form.Group>
            <Form.Label htmlFor="area-select">{t("area")}</Form.Label>
            <Form.Select
              id="area-select"
              value={this.state.filterLocation}
              onChange={(e) =>
                this.setState({ filterLocation: e.target.value })
              }
            >
              <option value="">({t("all")})</option>
              {this.locations.map((location) => (
                <option key={location.id} value={location.id}>
                  {location.name}
                </option>
              ))}
            </Form.Select>
          </Form.Group>
          {this.canSearchUsers() && (
            <Form.Group>
              <Form.Label htmlFor="filter-users">{t("user")}</Form.Label>
              <UserSearchTypeahead
                t={t}
                id="filter-users-typeahead"
                inputProps={{ id: "filter-users" }}
                selected={this.state.filterUsers.map((email) => ({ email }))}
                multiple={true}
                onChange={(selected: any[]) =>
                  this.setState({
                    filterUsers: selected.map((user: any) => user.email),
                  })
                }
              />
            </Form.Group>
          )}
          <Form.Group>
            <Form.Label htmlFor="filter-subject">{t("subject")}</Form.Label>
            <Form.Control
              id="filter-subject"
              type="text"
              value={this.state.filterSubject}
              onChange={(e) => this.setState({ filterSubject: e.target.value })}
            />
          </Form.Group>
        </div>
        <div className="admin-bookings-filter-footer">
          <div
            className="admin-bookings-periods"
            role="group"
            aria-label={t("period")}
          >
            {PERIOD_CHIPS.map((option) => (
              <button
                key={option}
                type="button"
                className="admin-bookings-chip"
                aria-pressed={
                  !this.state.onlyCurrent && this.state.filterOption === option
                }
                onClick={() => this.onPeriodSelect(option)}
              >
                {t(FILTER_LABELS[option])}
              </button>
            ))}
          </div>
          <div className="admin-bookings-filter-actions">
            <Button
              variant="link"
              type="button"
              className="admin-bookings-reset"
              onClick={this.onFilterReset}
            >
              <IconReset className="feather" /> {t("reset")}
            </Button>
            <Button variant="primary" type="submit">
              <IconSearch className="feather" /> {t("search")}
            </Button>
          </div>
        </div>
      </Form>
    );
  };

  renderResults = () => {
    const t = this.props.t;
    if (this.state.loading) {
      return (
        <div className="admin-bookings-results">
          <Loading />
        </div>
      );
    }
    if (this.data.length === 0) {
      return (
        <div className="admin-bookings-results">
          <div className="admin-bookings-empty">
            <IconEmpty className="feather" />
            <p>{t("noRecords")}</p>
          </div>
        </div>
      );
    }
    const items = this.getVisibleItems();
    return (
      <div className="admin-bookings-results">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">
            {t("numRecords")}
            <span className="admin-bookings-count">
              {items.length !== this.data.length
                ? `${items.length} / ${this.data.length}`
                : this.data.length}
            </span>
          </span>
          <InputGroup size="sm" className="admin-bookings-quickfilter">
            <InputGroup.Text>
              <IconSearch className="feather" />
            </InputGroup.Text>
            <Form.Control
              type="search"
              placeholder={t("filterResults")}
              aria-label={t("filterResults")}
              value={this.state.quickFilter}
              onChange={(e) => this.setState({ quickFilter: e.target.value })}
            />
          </InputGroup>
        </div>
        {items.length === 0 ? (
          <div className="admin-bookings-empty">
            <IconEmpty className="feather" />
            <p>{t("noRecords")}</p>
          </div>
        ) : (
          <div className="table-responsive">
            <table
              className="table admin-bookings-table clickable-table"
              id="datatable"
            >
              <thead>
                <tr>
                  {this.renderSortHeader("user", t("user"))}
                  {this.renderSortHeader("space", t("space"))}
                  {this.renderSortHeader("enter", t("period"))}
                  <th>{t("subject")}</th>
                  <th>{t("status")}</th>
                  <th>
                    <span className="visually-hidden">{t("actions")}</span>
                  </th>
                </tr>
              </thead>
              <tbody>{items.map((item) => this.renderItem(item))}</tbody>
            </table>
          </div>
        )}
      </div>
    );
  };

  renderUserTab = () => {
    const t = this.props.t;
    return (
      <>
        <Form
          onSubmit={this.onCalendarUserSubmit}
          className="admin-bookings-filter"
        >
          <div className="admin-bookings-filter-grid">
            <Form.Group>
              <Form.Label htmlFor="calendar-user">{t("user")}</Form.Label>
              <UserSearchTypeahead
                t={t}
                inputProps={{ id: "calendar-user" }}
                defaultSelected={[{ email: this.state.calendarUserInput }]}
                multiple={false}
                onChange={this.onCalendarUserSelected}
              />
            </Form.Group>
          </div>
          <div className="admin-bookings-filter-footer">
            <Button variant="primary" type="submit">
              <IconSearch className="feather" /> {t("search")}
            </Button>
          </div>
        </Form>
        {this.state.calendarUser && (
          <UserBookingCalendar
            key={this.state.calendarUser}
            t={t}
            userEmail={this.state.calendarUser}
            onSelectBooking={this.openBooking}
          />
        )}
      </>
    );
  };

  render() {
    const t = this.props.t;
    const cancelItem = this.state.cancelBookingItem;
    return (
      <FullLayout headline={t("bookings")} buttons={this.renderButtons()}>
        {this.renderNav()}
        {this.state.activeTab === "user" ? (
          this.renderUserTab()
        ) : (
          <>
            {this.renderFilter()}
            {this.renderResults()}
          </>
        )}
        <ConfirmModal
          show={cancelItem !== null}
          message={
            cancelItem
              ? RendererUtils.decodeHtmlEntities(
                  t("confirmCancelBooking", {
                    enter: Formatting.getBookingDateFormatter().format(
                      cancelItem.enter,
                    ),
                  }),
                )
              : ""
          }
          onCancel={() => this.setState({ cancelBookingItem: null })}
          onConfirm={() => {
            this.setState({ cancelBookingItem: null });
            if (cancelItem) {
              this.performCancelBooking(cancelItem);
            }
          }}
        />
        <AlertModal
          show={this.state.alertMessage !== null}
          message={this.state.alertMessage || ""}
          onConfirm={() => this.setState({ alertMessage: null })}
        />
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Bookings as any,
      Permission.Bookings,
      PermissionLevel.Read,
    ) as any,
  ),
);
