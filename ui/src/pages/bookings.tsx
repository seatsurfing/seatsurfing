import React from "react";
import Loading from "../components/Loading";
import { Button, Form, Modal } from "react-bootstrap";
import {
  Loader as IconLoad,
  Calendar as IconCalendar,
  Map as IconMap,
  MapPin as IconLocation,
  Clock as IconTime,
  AlertCircle as IconPending,
  RefreshCw as IconRecurring,
  Download as IconDownload,
  Trash2 as IconCancel,
  Plus as IconPlus,
} from "react-feather";
import Link from "next/link";
import { NextRouter } from "next/router";
import NavBar from "@/components/NavBar";
import withReadyRouter from "@/components/withReadyRouter";
import ErrorText from "@/types/ErrorText";
import { getIcal } from "@/components/Ical";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Booking from "@/types/Booking";
import RecurringBooking from "@/types/RecurringBooking";
import Formatting from "@/util/Formatting";
import AjaxError from "@/util/AjaxError";
import AlertModal from "@/components/AlertModal";

import { Calendar, View } from "react-big-calendar";
import CustomToolbar from "@/components/calendar/CustomToolbar";
import {
  bookingToCalendarEvent,
  CalendarEvent,
} from "@/components/calendar/CustomEvent";
import { getCalendarComponents } from "@/components/calendar/CalendarComponents";
import moment from "moment-timezone";
import "react-big-calendar/lib/css/react-big-calendar.css";
import {
  IoCalendarNumber as CalendarIcon,
  IoList as ListIcon,
} from "react-icons/io5";
import DateUtil from "@/util/DateUtil";
import SearchUtil from "@/util/SearchUtil";
import CalendarUtil from "@/util/CalendarUtil";
import BrowserUtil from "@/util/BrowserUtil";
import UserPreference from "@/types/UserPreference";
import Validation from "@/util/Validation";
import RuntimeConfig from "@/components/RuntimeConfig";

const PAST_PAGE_SIZE = 10;
const PAST_INITIAL_COUNT = 3;
const MAX_PAST_REQUEST_DAYS = 365;
const DAY_MS = 24 * 60 * 60 * 1000;

interface State {
  loading: boolean;
  pastListLoading: boolean;
  pastListHasMore: boolean;
  deletingItem: boolean;
  selectedItem: Booking | null;
  selectedFromCalendar: boolean;
  cancelSeries: boolean;
  calendarDate: Date;
  calendarShow: boolean;
  calendarView: View;
  workdays: number[];
  alertMessage: string | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Bookings extends React.Component<Props, State> {
  data: Booking[];
  pastData: Booking[] = [];
  pastListData: Booking[] = [];
  pastIds = new Set<string>();
  pastDataIds = new Set<string>();
  pastFrom: Date = new Date(Date.now() + DAY_MS);
  pastLoadPromise: Promise<void> | null = null;
  workdayStart: string;

  constructor(props: any) {
    super(props);
    this.workdayStart = UserPreference.DEFAULT_WORKDAY_START;
    this.data = [];
    this.state = {
      loading: true,
      pastListLoading: false,
      pastListHasMore: false,
      deletingItem: false,
      selectedItem: null,
      selectedFromCalendar: false,
      cancelSeries: false,
      calendarDate: new Date(),
      calendarShow: (() =>
        BrowserUtil.tryLocalStorageGetItem(
          BrowserUtil.LOCAL_STORAGE_KEY_MY_BOOKINGS_VIEW,
          "1",
        ) === "1")(),
      calendarView: "week",
      workdays: [],
      alertMessage: null,
    };
  }

  componentDidMount = () => {
    this.loadData();
    this.loadPastPage(PAST_INITIAL_COUNT);
    if (this.state.calendarShow) {
      this.loadPastForCalendar(
        this.state.calendarDate,
        this.state.calendarView,
      );
    }
  };

  loadData = async () => {
    const [list, workDayStart, workdays] = await Promise.all([
      Booking.list(),
      UserPreference.getOne(UserPreference.PREF_WORKDAY_START),
      UserPreference.getOne(UserPreference.PREF_WORKDAYS),
    ]);
    this.data = list;
    this.workdayStart = Validation.isValidTimeString(workDayStart)
      ? workDayStart
      : UserPreference.DEFAULT_WORKDAY_START;
    const parsedWorkdays = workdays
      ? workdays.split(",").map((v: string) => parseInt(v))
      : [];
    this.setState({ loading: false, workdays: parsedWorkdays });
  };

  loadPastFrom = async (from: Date) => {
    while (this.pastLoadPromise) {
      await this.pastLoadPromise;
    }
    if (from >= this.pastFrom) {
      return;
    }
    this.pastLoadPromise = this.fetchPastFrom(from);
    try {
      await this.pastLoadPromise;
    } finally {
      this.pastLoadPromise = null;
    }
  };

  fetchPastFrom = async (from: Date) => {
    try {
      while (this.pastFrom > from) {
        const chunkStart = new Date(
          Math.max(
            from.getTime(),
            this.pastFrom.getTime() - MAX_PAST_REQUEST_DAYS * DAY_MS,
          ),
        );
        const list = await Booking.listPast(chunkStart, this.pastFrom);
        for (const item of list) {
          this.pastIds.add(item.id);
          if (!this.pastDataIds.has(item.id)) {
            this.pastDataIds.add(item.id);
            this.pastData.push(item);
          }
        }
        this.pastFrom = chunkStart;
      }
      this.pastData.sort((a, b) => b.enter.getTime() - a.enter.getTime());
      this.forceUpdate();
    } catch (e) {
      console.error(e);
    }
  };

  loadPastPage = async (pageSize = PAST_PAGE_SIZE) => {
    this.setState({ pastListLoading: true });
    try {
      const list = await Booking.listPastPage(
        this.pastListData.length,
        pageSize + 1,
      );
      const hasMore = list.length > pageSize;
      for (const item of list.slice(0, pageSize)) {
        this.pastIds.add(item.id);
        if (!this.pastListData.some((b) => b.id === item.id)) {
          this.pastListData.push(item);
        }
      }
      this.setState({ pastListHasMore: hasMore });
    } catch (e) {
      console.error(e);
    } finally {
      this.setState({ pastListLoading: false });
    }
  };

  collapsePastList = () => {
    if (this.pastListData.length > PAST_INITIAL_COUNT) {
      this.pastListData = this.pastListData.slice(0, PAST_INITIAL_COUNT);
      this.setState({ pastListHasMore: true });
    }
  };

  setCalendarShow = (calendarShow: boolean) => {
    if (this.state.calendarShow === calendarShow) {
      return;
    }
    if (this.state.calendarShow) {
      this.collapsePastList();
    }
    this.setState({ calendarShow }, () => {
      BrowserUtil.tryLocalStorageSetItem(
        BrowserUtil.LOCAL_STORAGE_KEY_MY_BOOKINGS_VIEW,
        this.state.calendarShow ? "1" : "0",
      );
      if (this.state.calendarShow) {
        this.loadPastForCalendar(
          this.state.calendarDate,
          this.state.calendarView,
        );
      }
    });
  };

  loadPastForCalendar = (date: Date, view: View) => {
    const rangeStart = moment(date)
      .startOf(view === "month" ? "month" : "week")
      .subtract(7, "days")
      .toDate();
    if (rangeStart < new Date()) {
      this.loadPastFrom(rangeStart);
    }
  };

  isPast = (item: Booking | null): boolean =>
    item !== null && this.pastIds.has(item.id);

  onItemPress = (item: Booking, fromCalendar = false) => {
    this.setState({
      selectedItem: item,
      selectedFromCalendar: fromCalendar,
      cancelSeries: false,
    });
  };

  cancelBooking = async () => {
    if (!this.state.selectedItem) {
      return;
    }
    this.setState({
      deletingItem: true,
    });
    let item: any;
    item = this.state.selectedItem;
    if (this.state.cancelSeries && item.isRecurring()) {
      item = await RecurringBooking.get(item.recurringId);
    }
    item.delete().then(
      () => {
        this.setState(
          {
            selectedItem: null,
            deletingItem: false,
            loading: true,
          },
          this.loadData,
        );
      },
      (reason: any) => {
        if (reason instanceof AjaxError && reason.httpStatusCode === 403) {
          this.setState({
            alertMessage: ErrorText.getTextForAppCode(
              reason.appErrorCode,
              this.props.t,
            ),
          });
        } else {
          this.setState({ alertMessage: this.props.t("errorDeleteBooking") });
        }
        this.setState(
          {
            selectedItem: null,
            deletingItem: false,
            loading: true,
          },
          this.loadData,
        );
      },
    );
  };

  getTimeRangeText = (item: Booking): string => {
    const dateFormatter = Formatting.getFormatterDate();
    const multiDay =
      dateFormatter.format(item.enter) !== dateFormatter.format(item.leave);
    if (RuntimeConfig.INFOS.dailyBasisBooking) {
      return multiDay
        ? `${this.props.t("allDay")} · ${dateFormatter.format(item.enter)} – ${dateFormatter.format(item.leave)}`
        : this.props.t("allDay");
    }
    if (multiDay) {
      const formatter = Formatting.getFormatterShort();
      return `${formatter.format(item.enter)} – ${formatter.format(item.leave)}`;
    }
    const timeFormatter = Formatting.getFormatterTime();
    return `${timeFormatter.format(item.enter)} – ${timeFormatter.format(item.leave)}`;
  };

  downloadIcal = (item: Booking) => {
    if (item.isRecurring()) {
      getIcal(item.recurringId, true);
    } else {
      getIcal(item.id);
    }
  };

  renderItem = (item: Booking, past = false) => {
    const weekday = Formatting.getFormatterPart({ weekday: "short" });
    const day = Formatting.getFormatterPart({ day: "numeric" });
    const month = Formatting.getFormatterPart({ month: "short" });
    const offsetText = past
      ? Formatting.getFormatterPart({ year: "numeric" }).format(item.enter)
      : Formatting.getDateOffsetText(item.enter, item.leave);
    const isToday = !past && offsetText === this.props.t("today");
    const isActive =
      !past &&
      item.approved !== false &&
      DateUtil.isInPast(item.enter) &&
      !DateUtil.isInPast(item.leave);
    return (
      <li
        key={item.id}
        className={
          "card-list-item" +
          (isToday ? " my-booking-today" : "") +
          (isActive ? " card-list-item-active" : "") +
          (past ? " my-booking-past" : "")
        }
      >
        <div className="my-booking-date" aria-hidden="true">
          <span className="my-booking-date-weekday">
            {weekday.format(item.enter)}
          </span>
          <span className="my-booking-date-day">{day.format(item.enter)}</span>
          <span className="my-booking-date-month">
            {month.format(item.enter)}
          </span>
        </div>
        <div className="card-list-body">
          <div className="my-booking-meta">
            <span className="my-booking-offset">{offsetText}</span>
            {isActive && (
              <span className="badge card-list-badge card-list-badge-active">
                {this.props.t("activeNow")}
              </span>
            )}
            {item.approved === false && (
              <span className="badge card-list-badge my-booking-badge-pending">
                <IconPending className="feather" />
                {this.props.t("approval")}: {this.props.t("pending")}
              </span>
            )}
            {item.isRecurring() && (
              <span className="badge card-list-badge my-booking-badge-recurring">
                <IconRecurring className="feather" />
                {this.props.t("recurring")}
              </span>
            )}
          </div>
          <div className="card-list-name">
            {item.space.name}
            {item.subject && (
              <span className="my-booking-subject"> · {item.subject}</span>
            )}
          </div>
          <div className="card-list-detail">
            <IconLocation className="feather" />
            {item.space.location.name}
          </div>
          <div className="card-list-detail">
            <IconTime className="feather" />
            {this.getTimeRangeText(item)}
          </div>
        </div>
        <div className="my-booking-actions">
          {!past && (
            <Link
              className="card-list-action"
              title={this.props.t("showOnMap")}
              aria-label={this.props.t("showOnMap")}
              href={{
                pathname: "/search/",
                query: SearchUtil.getBookingLinkQuery(
                  item.space.location.id,
                  item.space.id,
                  item.enter,
                  item.leave,
                ),
              }}
            >
              <IconMap className="feather" />
            </Link>
          )}
          <button
            type="button"
            className="card-list-action"
            title={this.props.t("download")}
            aria-label={this.props.t("download")}
            onClick={() => this.downloadIcal(item)}
          >
            <IconDownload className="feather" />
          </button>
          {!past && (
            <button
              type="button"
              className="card-list-action card-list-action-danger"
              title={this.props.t("cancelBooking")}
              aria-label={this.props.t("cancelBooking")}
              onClick={() => this.onItemPress(item)}
            >
              <IconCancel className="feather" />
            </button>
          )}
        </div>
      </li>
    );
  };

  render() {
    if (this.state.loading) {
      return <Loading />;
    }

    const calendarEvents: CalendarEvent[] = [];
    for (const item of this.pastData) {
      calendarEvents.push(bookingToCalendarEvent(item, "user", this.props.t));
    }
    for (const item of this.data) {
      if (!this.pastIds.has(item.id)) {
        calendarEvents.push(bookingToCalendarEvent(item, "user", this.props.t));
      }
    }
    const eventPropGetter = (event: CalendarEvent) => {
      const props = CalendarUtil.eventPropGetter(event);
      if (this.pastIds.has(event.bookingId)) {
        props.className += " calendar-event-past";
      }
      return props;
    };

    const toolbar = (props: object) => (
      <CustomToolbar
        toolbar={props as any}
        t={this.props.t}
        events={calendarEvents}
        variant="panels"
        listViewToggle={{
          calendarActive: this.state.calendarShow,
          onSelect: (calendar) => this.setCalendarShow(calendar),
        }}
      />
    );

    const calendarLocalizer = CalendarUtil.getLocalizer();

    return (
      <>
        <NavBar />
        {/* In list view the calendar - and with it the toolbar holding the
            calendar/list toggle - is hidden, so the toggle is offered as a
            small floating pill at the top right instead. In calendar view
            it lives in the toolbar's view panel. Desktop only, as before. */}
        {!this.state.calendarShow && (
          <div className="my-bookings-floating-controls d-none d-lg-block">
            <div className="floating-control-group">
              <div className="d-flex gap-1 floating-view-buttons">
                <button
                  type="button"
                  className={
                    "floating-view-btn" +
                    (this.state.calendarShow ? " active" : "")
                  }
                  onClick={() => this.setCalendarShow(true)}
                  aria-pressed={this.state.calendarShow}
                  title={this.props.t("calendar")}
                  aria-label={this.props.t("calendar")}
                >
                  <CalendarIcon height="16px" width="16px" />
                </button>
                <button
                  type="button"
                  className={
                    "floating-view-btn" +
                    (this.state.calendarShow ? "" : " active")
                  }
                  onClick={() => this.setCalendarShow(false)}
                  aria-pressed={!this.state.calendarShow}
                  title={this.props.t("list")}
                  aria-label={this.props.t("list")}
                >
                  <ListIcon height="16px" width="16px" />
                </button>
              </div>
            </div>
          </div>
        )}
        <div className="container-signin my-bookings-container">
          {/* classic view */}
          <div
            className={
              !this.state.calendarShow ? "card-list" : "card-list d-lg-none"
            }
          >
            <h1 className="card-list-title">
              {this.props.t("myBookings")}
              <span className="card-list-count">{this.data.length}</span>
            </h1>
            {this.data.length === 0 && (
              <div className="card-list-empty">
                <IconCalendar className="feather" />
                <p>{this.props.t("noBookings")}</p>
                <Button
                  variant="primary"
                  className="my-bookings-empty-action"
                  onClick={() => this.props.router.push("/search/")}
                >
                  <IconPlus className="feather" />
                  {this.props.t("bookSeat")}
                </Button>
              </div>
            )}
            {this.data.length > 0 && (
              <ul aria-label={this.props.t("myBookings")}>
                {this.data.map((item) => this.renderItem(item))}
              </ul>
            )}
            {this.pastListData.length > 0 && (
              <>
                <h2 className="card-list-title my-bookings-title-past">
                  {this.props.t("pastBookings")}
                </h2>
                <ul aria-label={this.props.t("pastBookings")}>
                  {this.pastListData.map((item) => this.renderItem(item, true))}
                </ul>
              </>
            )}
            {this.state.pastListHasMore && (
              <div className="my-bookings-more">
                <Button
                  variant="outline-secondary"
                  onClick={() => this.loadPastPage()}
                  disabled={this.state.pastListLoading}
                >
                  {this.state.pastListLoading && (
                    <IconLoad className="feather loader" />
                  )}
                  {this.props.t("showMore")}
                </Button>
              </div>
            )}
          </div>

          {/* calendar view */}
          <div
            className={this.state.calendarShow ? "d-none d-lg-block" : "d-none"}
            style={{ width: "100%" }}
          >
            <Calendar
              showMultiDayTimes={true}
              getNow={CalendarUtil.getNow}
              localizer={calendarLocalizer}
              formats={CalendarUtil.getFormats()}
              events={calendarEvents}
              startAccessor={CalendarUtil.startAccessor}
              endAccessor={CalendarUtil.endAccessor}
              style={{
                /* 75px = top padding of .container-signin; together with
                   the removed bottom padding (see MyBookings.css) the
                   calendar reaches the viewport bottom. The toolbar sits
                   at the top of the calendar (see Calendar.css), so the
                   root's 10px padding becomes its top margin. */
                height: "calc(100vh - 75px)",
                width: "100%",
                padding: "10px",
                margin: "auto",
              }}
              view={this.state.calendarView}
              onView={(view: View) => {
                this.setState({ calendarView: view });
                this.loadPastForCalendar(this.state.calendarDate, view);
              }}
              date={this.state.calendarDate}
              drilldownView="week"
              onNavigate={(newDate: Date, view: View) => {
                this.setState({ calendarDate: newDate });
                this.loadPastForCalendar(newDate, view);
              }}
              onSelectEvent={(e) => {
                const booking =
                  this.pastData.find((b) => b.id === e.bookingId) ??
                  this.data.find((b) => b.id === e.bookingId);
                if (booking) this.onItemPress(booking, true);
              }}
              culture={Formatting.Language}
              length={7}
              views={["week", "month"]}
              eventPropGetter={eventPropGetter}
              components={getCalendarComponents(toolbar)}
              scrollToTime={DateUtil.convertToFakeUTCDate(
                DateUtil.getTodayTimeFromTimeString(this.workdayStart),
              )}
              dayPropGetter={CalendarUtil.getDayPropGetter(this.state.workdays)}
            ></Calendar>
          </div>
        </div>

        <Modal
          show={this.state.selectedItem != null}
          onHide={() => this.setState({ selectedItem: null })}
          centered
          className="booking-modal"
          dialogClassName="cancel-booking-modal"
        >
          <Modal.Header closeButton>
            <div className="booking-modal-heading">
              <div className="booking-modal-eyebrow">
                {this.state.selectedItem?.space.location.name}
              </div>
              <Modal.Title>{this.state.selectedItem?.space.name}</Modal.Title>
            </div>
          </Modal.Header>
          <Modal.Body>
            {this.state.selectedItem && (
              <div className="cancel-booking-summary">
                {this.state.selectedItem.subject && (
                  <div className="card-list-name text-wrap text-break">
                    {this.state.selectedItem.subject}
                  </div>
                )}
                <div className="card-list-detail">
                  <IconCalendar className="feather" />
                  {Formatting.getFormatterNoTime().format(
                    this.state.selectedItem.enter,
                  )}
                </div>
                <div className="card-list-detail">
                  <IconTime className="feather" />
                  {this.getTimeRangeText(this.state.selectedItem)}
                </div>
              </div>
            )}
            {this.state.selectedItem?.isRecurring() &&
              !this.isPast(this.state.selectedItem) && (
                <Form.Check
                  type="switch"
                  id="cancelAllUpcomingBookings"
                  className="cancel-booking-series"
                  onChange={(e) =>
                    this.setState({ cancelSeries: e.target.checked })
                  }
                  checked={this.state.cancelSeries}
                  label={this.props.t("cancelAllUpcomingBookings")}
                />
              )}
          </Modal.Body>
          {this.isPast(this.state.selectedItem) ? (
            <Modal.Footer className="cancel-booking-footer">
              <Button
                variant="light"
                onClick={() => {
                  if (this.state.selectedItem) {
                    this.downloadIcal(this.state.selectedItem);
                  }
                }}
              >
                <IconDownload className="feather" />
                {this.props.t("download")}
              </Button>
            </Modal.Footer>
          ) : (
            <Modal.Footer
              className={
                "cancel-booking-footer cancel-booking-footer-confirm" +
                (this.state.selectedFromCalendar
                  ? " cancel-booking-footer-download"
                  : "")
              }
            >
              <Button
                variant="danger"
                onClick={() => this.cancelBooking()}
                disabled={this.state.deletingItem}
              >
                {this.state.deletingItem ? (
                  <IconLoad className="feather loader" />
                ) : (
                  <IconCancel className="feather" />
                )}
                {this.props.t("cancelBooking")}
              </Button>
              {this.state.selectedFromCalendar && (
                <Button
                  variant="light"
                  title={this.props.t("download")}
                  aria-label={this.props.t("download")}
                  onClick={() => {
                    if (this.state.selectedItem) {
                      this.downloadIcal(this.state.selectedItem);
                    }
                  }}
                >
                  <IconDownload className="feather" />
                </Button>
              )}
              <Button
                variant="light"
                onClick={() => this.setState({ selectedItem: null })}
                disabled={this.state.deletingItem}
              >
                {this.props.t("back")}
              </Button>
            </Modal.Footer>
          )}
        </Modal>
        <AlertModal
          show={this.state.alertMessage !== null}
          message={this.state.alertMessage || ""}
          onConfirm={() => this.setState({ alertMessage: null })}
        />
      </>
    );
  }
}

export default withTranslation(withReadyRouter(Bookings as any));
