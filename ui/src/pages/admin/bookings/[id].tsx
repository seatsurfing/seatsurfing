import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  InputGroup,
  Card,
  Badge,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Mail as IconMail,
  User as IconUser,
  MapPin as IconMapPin,
  Clock as IconPending,
  RefreshCw as IconRecurring,
  Globe as IconPublic,
  Check as IconCheck,
  ExternalLink as IconLink,
} from "react-feather";
import { NextRouter } from "next/router";
import Link from "next/link";
import Loading from "@/components/Loading";
import OrgSettings from "@/types/Settings";
import Organization from "@/types/Organization";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Space from "@/types/Space";
import User from "@/types/User";
import Location from "@/types/Location";
import Booking from "@/types/Booking";
import BookingAttribute from "@/types/BookingAttribute";
import UserPreference from "@/types/UserPreference";
import Formatting from "@/util/Formatting";
import FullLayout from "@/components/FullLayout";
import DateUtil from "@/util/DateUtil";
import DateTimePicker from "@/components/DateTimePicker";
import RendererUtils from "@/util/RendererUtils";
import UserSearchTypeahead from "@/components/UserSearchTypeahead";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";
import ConfirmModal from "@/components/ConfirmModal";
import RuntimeConfig from "@/components/RuntimeConfig";

interface State {
  loading: boolean;
  saved: boolean;
  error: boolean;
  errorText: string;
  wasCreated: boolean;
  enter: Date;
  leave: Date;
  selectedUserEmail: string;
  selectedLocationId: string;
  selectedSpaceId: string;
  locations: Location[];
  spaces: Space[];
  isDisabledLocation: boolean;
  isDisabledSpace: boolean;
  canSearch: boolean;
  canSearchHint: string;
  canSave: boolean;
  canEdit: boolean;
  canDelete: boolean;
  prefEnterTime: number;
  prefWorkdayStart: string;
  prefWorkdayEnd: string;
  prefWorkdays: number[];
  prefLocationId: string;
  selfEmail: string;
  subject: string;
  typeaheadSelected: [{ email: string }];
  showDeleteConfirm: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class EditBooking extends React.Component<Props, State> {
  entity: Booking = new Booking();
  dailyBasisBooking: boolean = false;
  noAdminRestrictions: boolean = false;
  maxBookingsPerUser: number = 0;
  maxDaysInAdvance: number = 0;
  maxBookingDurationHours: number = 0;
  minBookingDurationHours: number = 0;
  maxHoursBeforeDelete: number = 0;
  isNewBooking: boolean = false;
  enterChangeTimer: number | undefined = undefined;
  leaveChangeTimer: number | undefined = undefined;
  curBookingCount: number = 0;

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      saved: false,
      error: false,
      errorText: "",
      wasCreated: false,
      enter: new Date(),
      leave: new Date(),
      selectedUserEmail: "",
      selectedLocationId: "",
      selectedSpaceId: "",
      locations: [],
      spaces: [],
      isDisabledLocation: true,
      isDisabledSpace: true,
      canSearch: false,
      canSearchHint: "",
      canSave: false,
      canEdit: false,
      canDelete: false,
      prefEnterTime: 0,
      prefWorkdayStart: UserPreference.DEFAULT_WORKDAY_START,
      prefWorkdayEnd: UserPreference.DEFAULT_WORKDAY_END,
      prefWorkdays: [],
      prefLocationId: "",
      selfEmail: "",
      subject: "",
      typeaheadSelected: [{ email: "" }],
      showDeleteConfirm: false,
    };
  }

  componentDidMount = async () => {
    await Promise.all([
      this.loadData(),
      this.loadSettings(),
      this.loadLocations(),
      this.loadPreferences(),
      this.loadSelf(),
    ]);
    this.applyPermissionRestrictions();
    this.setState({ loading: false });
    this.initDates();
  };

  componentWillUnmount = () => {
    window.clearTimeout(this.enterChangeTimer);
    window.clearTimeout(this.leaveChangeTimer);
  };

  applyPermissionRestrictions = () => {
    if (this.isNewBooking) {
      return;
    }
    const hasFullBookingsAccess = RuntimeConfig.hasPermission(
      Permission.Bookings,
      PermissionLevel.Admin,
    );
    const isOwnBooking = this.entity.user?.email === this.state.selfEmail;
    const canManage = isOwnBooking || hasFullBookingsAccess;
    this.setState((prevState) => ({
      canDelete: hasFullBookingsAccess,
      canSave: canManage && prevState.canSave,
      canEdit: canManage && prevState.canEdit,
    }));
  };

  loadData = async (): Promise<void> => {
    const { id } = this.props.router.query;
    if (!id || typeof id !== "string") {
      return;
    }
    if (id === "add") {
      this.isNewBooking = true;
      this.setState({
        isDisabledLocation: false,
        isDisabledSpace: false,
        enter: new Date(),
        canSave: true,
        canEdit: true,
      });
      return;
    }
    this.entity = await Booking.get(id);
    this.isNewBooking = false;
    const canSave =
      !DateUtil.isInPast(this.entity.leave) && !this.entity.public;
    this.setState({
      enter: DateUtil.convertFromFakeUTCDate(this.entity.enter),
      leave: DateUtil.convertFromFakeUTCDate(this.entity.leave),
      selectedLocationId: this.entity.space.locationId,
      selectedSpaceId: this.entity.space.id,
      selectedUserEmail: this.entity.user.email,
      isDisabledLocation: false,
      isDisabledSpace: false,
      canSave: canSave,
      canEdit: canSave,
      subject: this.entity.subject,
      typeaheadSelected: this.entity.user.email
        ? [{ email: this.entity.user.email }]
        : [{ email: "" }],
    });
    this.loadSpaces(
      this.entity.space.locationId,
      this.entity.enter,
      this.entity.leave,
    );
  };

  initDates = () => {
    if (!this.isNewBooking) return;

    const { enter, leave } = DateUtil.getNextPreferredEnterAndLeaveTime(
      this.state.prefEnterTime,
      this.state.prefWorkdayStart,
      this.state.prefWorkdayEnd,
      this.state.prefWorkdays,
      this.dailyBasisBooking,
    );

    this.setState({
      enter,
      leave,
    });
  };

  loadSpaces = async (
    selectedLocationId: string,
    enter: Date,
    leave: Date,
  ): Promise<void> => {
    const list = await Space.listAvailability(selectedLocationId, enter, leave);
    this.setState({
      spaces: list,
      isDisabledSpace: false,
    });
  };

  loadSelf = async (): Promise<void> => {
    const user = await User.getSelf();
    this.setState({
      selfEmail: user.email,
    });
    if (!this.state.typeaheadSelected[0]?.email) {
      this.setState({
        typeaheadSelected: [{ email: user.email }],
      });
    }
  };

  loadSettings = async (): Promise<void> => {
    const settings = await OrgSettings.list();
    settings.forEach((s) => {
      if (s.name === Organization.PREF_DAILY_BASIS_BOOKING) {
        this.dailyBasisBooking = s.value === "1";
      }
      if (s.name === Organization.PREF_NO_ADMIN_RESTRICTIONS) {
        this.noAdminRestrictions = s.value === "1";
      }
      if (s.name === Organization.PREF_MAX_BOOKINGS_PER_USER) {
        this.maxBookingsPerUser = window.parseInt(s.value);
      }
      if (s.name === Organization.PREF_MAX_DAYS_IN_ADVANCE) {
        this.maxDaysInAdvance = window.parseInt(s.value);
      }
      if (s.name === Organization.PREF_MAX_BOOKING_DURATION_HOURS) {
        this.maxBookingDurationHours = window.parseInt(s.value);
      }
      if (s.name === Organization.PREF_MIN_BOOKING_DURATION_HOURS) {
        this.minBookingDurationHours = window.parseInt(s.value);
      }
      if (s.name === Organization.PREF_MAX_HOURS_BEFORE_DELETE) {
        this.maxHoursBeforeDelete = window.parseInt(s.value);
      }
    });
  };

  loadPreferences = async (): Promise<void> => {
    const list = await UserPreference.list();
    const state: any = {};
    list.forEach((s) => {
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
      if (s.name === UserPreference.PREF_LOCATION_ID)
        state.prefLocationId = s.value;
    });
    if (this.dailyBasisBooking) {
      state.prefWorkdayStart = "00:00";
      state.prefWorkdayEnd = "23:59";
    }
    await new Promise<void>((resolve) => this.setState(state, resolve));
  };

  loadLocations = async (): Promise<void> => {
    const list = await Location.list();
    this.setState({ locations: list });
  };

  getSaveErrorText = (e: unknown): string => {
    const code = e instanceof AjaxError ? e.appErrorCode : 0;
    return code
      ? ErrorText.getTextForAppCode(code, this.props.t)
      : this.props.t("errorSave");
  };

  normalizeDates = () => {
    const enter = this.state.enter;
    const leave = this.state.leave;
    if (this.dailyBasisBooking) {
      enter.setHours(0, 0, 0, 0);
      leave.setHours(23, 59, 59, 0);
    } else {
      enter.setSeconds(0, 0);
      leave.setSeconds(0, 0);
    }
    this.setState({ enter, leave });
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    this.setState({
      error: false,
      saved: false,
      canSearchHint: "",
    });
    this.normalizeDates();

    let userEmail = this.state.selectedUserEmail;
    if (this.isNewBooking && !userEmail) {
      userEmail = this.state.selfEmail;
    }
    if (!userEmail) {
      this.setState({
        error: true,
        errorText: this.props.t("errorUserRequired"),
      });
      return;
    }

    const wasNew = this.isNewBooking;
    this.entity.enter = this.state.enter;
    this.entity.leave = this.state.leave;
    this.entity.space.id = this.state.selectedSpaceId;
    this.entity.user.email = userEmail;
    this.entity.subject = this.state.subject;
    try {
      await this.entity.save();
    } catch (err) {
      this.setState({
        error: true,
        errorText: this.getSaveErrorText(err),
        saved: false,
        wasCreated: wasNew,
      });
      return;
    }
    if (wasNew) {
      this.isNewBooking = false;
      this.props.router.push("/admin/bookings/" + this.entity.id);
    }
    this.setState({
      saved: true,
      wasCreated: wasNew,
      selectedUserEmail: userEmail,
    });
  };

  confirmDeleteItem = async () => {
    this.setState({ showDeleteConfirm: false, error: false });
    try {
      await this.entity.delete();
    } catch (reason) {
      const maxCancelHit =
        reason instanceof AjaxError &&
        reason.httpStatusCode === 403 &&
        reason.appErrorCode === 1007;
      this.setState({
        error: true,
        errorText: maxCancelHit
          ? this.props.t("errorDeleteBookingBeforeMaxCancel", {
              num: this.maxHoursBeforeDelete,
            })
          : this.props.t("errorDeleteBooking"),
      });
      return;
    }
    this.props.router.push("/admin/bookings");
  };

  updateCanSearch = async () => {
    let res = true;
    let hint = "";
    if (this.curBookingCount >= this.maxBookingsPerUser) {
      res = false;
      hint = this.props.t("errorBookingLimit", {
        num: this.maxBookingsPerUser,
      });
    }
    const todayMorning = DateUtil.convertFromFakeUTCDate(new Date());
    todayMorning.setHours(0, 0, 0);
    const enterTime = new Date(this.state.enter);
    if (this.dailyBasisBooking) {
      enterTime.setHours(23, 59, 59);
    }
    if (enterTime.getTime() < todayMorning.getTime()) {
      res = false;
      hint = this.props.t("errorEnterFuture");
    }
    if (this.state.leave.getTime() <= this.state.enter.getTime()) {
      res = false;
      hint = this.props.t("errorLeaveAfterEnter");
    }
    if (this.state.leave.getTime() < new Date().getTime()) {
      res = false;
      hint = this.props.t("errorLeavePast");
    }

    const bookingAdvanceDays = Math.floor(
      (this.state.enter.getTime() - new Date().getTime()) / DateUtil.MS_PER_DAY,
    );
    if (
      bookingAdvanceDays > this.maxDaysInAdvance &&
      !this.noAdminRestrictions
    ) {
      res = false;
      hint = this.props.t("errorDaysAdvance", { num: this.maxDaysInAdvance });
    }
    const bookingDurationHours =
      Math.floor(
        (this.state.leave.getTime() - this.state.enter.getTime()) /
          DateUtil.MS_PER_MINUTE,
      ) / 60;
    if (
      bookingDurationHours > this.maxBookingDurationHours &&
      !this.noAdminRestrictions
    ) {
      res = false;
      hint = this.props.t("errorMaxBookingDuration", {
        num: this.maxBookingDurationHours,
      });
    }
    if (
      bookingDurationHours < this.minBookingDurationHours &&
      !this.noAdminRestrictions
    ) {
      res = false;
      hint = this.props.t("errorMinBookingDuration", {
        num: this.minBookingDurationHours,
      });
    }
    await new Promise<void>((resolve) =>
      this.setState({ canSearch: res, canSearchHint: hint }, resolve),
    );
  };

  setEnterDate = (enter: Date) => {
    const performChange = () => {
      // Keep the current duration when moving the start
      const prevDuration = this.getDurationMs();
      const leave = new Date(
        enter.getTime() +
          (prevDuration > 0 ? prevDuration : DateUtil.MS_PER_HOUR),
      );
      if (this.dailyBasisBooking) {
        enter.setHours(0, 0, 0);
        leave.setHours(23, 59, 59);
      }
      this.setState(
        {
          enter,
          leave,
          isDisabledLocation: false,
          isDisabledSpace: true,
        },
        this.updateCanSearch,
      );
      if (this.state.selectedLocationId) {
        this.loadSpaces(this.state.selectedLocationId, enter, leave);
      }
    };
    window.clearTimeout(this.enterChangeTimer);
    this.enterChangeTimer = window.setTimeout(performChange, 1000);
  };

  setLeaveDate = (leave: Date) => {
    const performChange = () => {
      let enter = this.state.enter;
      if (leave.getTime() <= enter.getTime()) {
        // Move the start before the new end, keeping the current duration
        const prevDuration = this.getDurationMs();
        enter = new Date(
          leave.getTime() -
            (prevDuration > 0 ? prevDuration : DateUtil.MS_PER_HOUR),
        );
      }
      if (this.dailyBasisBooking) {
        enter.setHours(0, 0, 0);
        leave.setHours(23, 59, 59);
      }
      this.setState(
        {
          enter,
          leave,
          isDisabledLocation: false,
          isDisabledSpace: true,
        },
        this.updateCanSearch,
      );
      if (this.state.selectedLocationId) {
        this.loadSpaces(this.state.selectedLocationId, enter, leave);
      }
    };
    window.clearTimeout(this.leaveChangeTimer);
    this.leaveChangeTimer = window.setTimeout(performChange, 1000);
  };

  getBookersList = (bookings: Booking[]) => {
    return bookings.map((b) => b.user.email).join(", ");
  };

  getSelectedSpace = () => {
    if (this.state.selectedSpaceId) {
      return this.state.spaces.find(
        (space) => space.id === this.state.selectedSpaceId,
      );
    }
    return undefined;
  };

  getSelectedLocation = () => {
    return this.state.locations.find(
      (l) => l.id === this.state.selectedLocationId,
    );
  };

  canSearchUsers = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Users, PermissionLevel.Read) ||
    RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Write);

  // Whole minutes, matching the displayed times (leave may carry seconds)
  getDurationMs = (): number => {
    const toMinute = (d: Date) =>
      Math.floor(d.getTime() / DateUtil.MS_PER_MINUTE);
    return (
      (toMinute(this.state.leave) - toMinute(this.state.enter)) *
      DateUtil.MS_PER_MINUTE
    );
  };

  formatDuration = (): string => {
    const t = this.props.t;
    const ms = this.getDurationMs();
    if (ms <= 0) {
      return "";
    }
    if (this.dailyBasisBooking) {
      const days = Math.round(ms / DateUtil.MS_PER_DAY);
      return days === 1
        ? t("durationOneDay")
        : t("durationDays", { count: days });
    }
    const totalMinutes = ms / DateUtil.MS_PER_MINUTE;
    const hours = Math.floor(totalMinutes / 60);
    const minutes = totalMinutes % 60;
    if (minutes === 0) {
      return t("durationHours", { hours });
    }
    return t("durationHoursMinutes", { hours, minutes });
  };

  renderStatusBadges = () => {
    const t = this.props.t;
    if (this.isNewBooking) {
      return <></>;
    }
    const past = DateUtil.isInPast(this.entity.leave);
    const active = !past && DateUtil.isInPast(this.entity.enter);
    return (
      <div className="admin-bookings-badges mb-2">
        {past && (
          <Badge bg="secondary-subtle" text="secondary-emphasis">
            {t("bookingEnded")}
          </Badge>
        )}
        {active && (
          <Badge bg="success-subtle" text="success-emphasis">
            {t("activeNow")}
          </Badge>
        )}
        {!this.entity.approved && (
          <Badge bg="warning-subtle" text="warning-emphasis">
            <IconPending className="feather admin-bookings-badge-icon" />{" "}
            {t("pendingApproval")}
          </Badge>
        )}
        {this.entity.isRecurring() && (
          <Badge bg="secondary-subtle" text="secondary-emphasis">
            <IconRecurring className="feather admin-bookings-badge-icon" />{" "}
            {t("recurringBooking")}
          </Badge>
        )}
        {this.entity.public && (
          <Badge bg="info-subtle" text="info-emphasis">
            <IconPublic className="feather admin-bookings-badge-icon" />{" "}
            {t("public")}
          </Badge>
        )}
      </div>
    );
  };

  renderSummaryItem = (
    Icon: React.ElementType,
    label: string,
    value: React.ReactNode,
  ) => {
    return (
      <div className="admin-booking-summary-item">
        <Icon className="feather" />
        <div className="flex-grow-1 min-w-0">
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      </div>
    );
  };

  renderPendingSummary = () => {
    const t = this.props.t;
    const placeholder = (width: string) => (
      <span className="admin-booking-summary-skeleton" style={{ width }} />
    );
    return (
      <Card
        className="admin-booking-card admin-booking-summary admin-booking-summary-pending"
        aria-disabled={true}
      >
        <Card.Body>
          <div className="admin-booking-summary-date">{placeholder("75%")}</div>
          <div className="mt-2 mb-3">{placeholder("35%")}</div>
          <dl className="admin-booking-summary-list">
            {this.renderSummaryItem(
              IconUser,
              t("user"),
              <span className="d-block">{placeholder("65%")}</span>,
            )}
            {this.renderSummaryItem(
              IconMapPin,
              t("space"),
              <span className="d-block">{placeholder("50%")}</span>,
            )}
          </dl>
        </Card.Body>
      </Card>
    );
  };

  renderSummary = () => {
    const t = this.props.t;
    if (this.isNewBooking) {
      return this.renderPendingSummary();
    }
    const email = this.state.selectedUserEmail;
    const name = this.entity.public
      ? this.entity.user.firstname
      : RendererUtils.fullname(
          this.entity.user.firstname,
          this.entity.user.lastname,
        );
    const space = this.getSelectedSpace();
    const location = this.getSelectedLocation();
    const duration = this.formatDuration();
    return (
      <Card className="admin-booking-card admin-booking-summary">
        <Card.Body>
          {this.renderStatusBadges()}
          <div className="admin-booking-summary-date">
            {Formatting.formatRange(
              this.state.enter,
              this.state.leave,
              true,
              true,
            )}
          </div>
          {duration && (
            <div className="text-body-secondary small mb-3">{duration}</div>
          )}
          <dl className="admin-booking-summary-list">
            {this.renderSummaryItem(
              IconUser,
              t("user"),
              email ? (
                <>
                  {name && name !== email && <div>{name}</div>}
                  <a href={`mailto:${email}`} className="small">
                    {email}
                  </a>
                </>
              ) : (
                <span className="text-body-secondary">–</span>
              ),
            )}
            {this.renderSummaryItem(
              IconMapPin,
              t("space"),
              space || location ? (
                <>
                  <div>{space?.name ?? "–"}</div>
                  <div className="small text-body-secondary">
                    {location?.name}
                  </div>
                </>
              ) : (
                <span className="text-body-secondary">–</span>
              ),
            )}
          </dl>
          {this.renderSummaryLinks()}
        </Card.Body>
      </Card>
    );
  };

  renderSummaryLinks = () => {
    const t = this.props.t;
    if (this.isNewBooking) {
      return <></>;
    }
    const showUserLink =
      this.canSearchUsers() &&
      !this.entity.public &&
      !!this.state.selectedUserEmail;
    const showApprovalsLink =
      !this.entity.approved &&
      RuntimeConfig.hasPermission(Permission.Approvals, PermissionLevel.Write);
    if (!showUserLink && !showApprovalsLink) {
      return <></>;
    }
    return (
      <div className="d-grid gap-2 mt-3">
        {showApprovalsLink && (
          <Link
            href="/admin/approvals"
            className="btn btn-sm btn-outline-warning"
          >
            <IconPending className="feather" /> {t("openApprovals")}
          </Link>
        )}
        {showUserLink && (
          <Link
            href={{
              pathname: "/admin/bookings/",
              query: { tab: "user", user: this.state.selectedUserEmail },
            }}
            className="btn btn-sm btn-outline-secondary"
          >
            <IconLink className="feather" /> {t("showUserBookings")}
          </Link>
        )}
      </div>
    );
  };

  renderUserField = () => {
    if (this.entity.public) {
      return (
        <Form.Control
          id="booking-user"
          type="text"
          disabled
          value={this.entity.user.firstname}
        />
      );
    }
    if (this.state.canEdit) {
      return (
        <UserSearchTypeahead
          t={this.props.t}
          selected={this.state.typeaheadSelected}
          inputProps={{ id: "booking-user" }}
          multiple={false}
          onChange={(selected) => {
            this.setState({
              typeaheadSelected: selected as [{ email: string }],
              selectedUserEmail: selected[0]?.email,
            });
          }}
        />
      );
    }
    return (
      <Form.Control
        id="booking-user"
        type="text"
        disabled
        value={this.state.selectedUserEmail}
      />
    );
  };

  renderUserSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        <Form.Group>
          <Form.Label htmlFor="booking-user">
            {this.entity.public ? t("name") : t("user")}
          </Form.Label>
          {this.renderUserField()}
        </Form.Group>
        {this.entity.public && (
          <Form.Group className="mt-3">
            <Form.Label htmlFor="booking-user-email">
              {t("emailAddress")}
            </Form.Label>
            <InputGroup>
              <Form.Control
                id="booking-user-email"
                type="text"
                disabled
                value={this.state.selectedUserEmail}
              />
              <Button
                variant="outline-secondary"
                href={`mailto:${this.state.selectedUserEmail}`}
                disabled={!this.state.selectedUserEmail}
                aria-label={t("emailAddress")}
              >
                <IconMail className="feather" />
              </Button>
            </InputGroup>
          </Form.Group>
        )}
      </div>
    );
  };

  renderTimeSection = () => {
    const t = this.props.t;
    const showHint = !this.state.canSearch && !!this.state.canSearchHint;
    return (
      <div className="admin-booking-section">
        <Row className="g-3">
          <Col md="6">
            <Form.Label htmlFor="booking-enter">{t("enter")}</Form.Label>
            <DateTimePicker
              id="booking-enter"
              value={this.state.enter}
              onChange={(value: Date | null) => {
                if (value != null) this.setEnterDate(value);
              }}
              required={true}
              disabled={!this.state.canEdit}
              enableTime={!this.dailyBasisBooking}
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="booking-leave">{t("leave")}</Form.Label>
            <DateTimePicker
              id="booking-leave"
              value={this.state.leave}
              onChange={(value: Date | null) => {
                if (value != null) this.setLeaveDate(value);
              }}
              required={true}
              disabled={!this.state.canEdit}
              enableTime={!this.dailyBasisBooking}
            />
          </Col>
        </Row>
        {showHint && (
          <div className="invalid-search-config mt-2" role="alert">
            {this.state.canSearchHint}
          </div>
        )}
      </div>
    );
  };

  getOtherBookings = (space: Space): Booking[] => {
    return Booking.createFromRawArray(space.rawBookings).filter(
      (b) => !this.entity.id || b.id !== this.entity.id,
    );
  };

  isSpaceAvailable = (space: Space): boolean => {
    return space.available || this.getOtherBookings(space).length === 0;
  };

  renderSpaceOption = (space: Space) => {
    const disabledInfo = space.enabled ? "" : ` - ${this.props.t("disabled")}`;
    if (this.isSpaceAvailable(space)) {
      return (
        <option key={space.id} value={space.id}>
          {space.name}
          {disabledInfo}
        </option>
      );
    }
    const booker = RendererUtils.preAndSuffixIfDefined(
      this.getBookersList(this.getOtherBookings(space)),
      " (",
      ")",
    );
    return (
      <option key={space.id} disabled value={space.id}>
        {space.name}
        {booker}
        {disabledInfo}
      </option>
    );
  };

  renderPlaceSection = () => {
    const t = this.props.t;
    const available = this.state.spaces.filter(
      (s) => this.isSpaceAvailable(s) || s.id === this.state.selectedSpaceId,
    );
    const occupied = this.state.spaces.filter(
      (s) => !this.isSpaceAvailable(s) && s.id !== this.state.selectedSpaceId,
    );
    const numAvailable = this.state.spaces.filter(this.isSpaceAvailable).length;
    return (
      <div className="admin-booking-section">
        <Row className="g-3">
          <Col md="6">
            <Form.Label htmlFor="booking-location">{t("area")}</Form.Label>
            <Form.Select
              id="booking-location"
              disabled={this.state.isDisabledLocation || !this.state.canEdit}
              required={true}
              value={this.state.selectedLocationId}
              onChange={(e) => {
                this.setState({
                  selectedLocationId: e.target.value,
                  isDisabledSpace: false,
                  selectedSpaceId: "",
                });
                this.loadSpaces(
                  e.target.value,
                  this.state.enter,
                  this.state.leave,
                );
              }}
            >
              <option disabled={true} value="">
                -
              </option>
              {this.state.locations.map((location) => (
                <option key={location.id} value={location.id}>
                  {location.name}
                  {location.enabled ? "" : ` - ${t("disabled")}`}
                </option>
              ))}
            </Form.Select>
          </Col>
          <Col md="6">
            <Form.Label htmlFor="booking-space">
              {t("space")}
              {this.state.selectedLocationId &&
                this.state.canEdit &&
                this.state.spaces.length > 0 && (
                  <span className="admin-booking-label-hint">
                    {t("numSpacesAvailable", { available: numAvailable })}
                  </span>
                )}
            </Form.Label>
            <Form.Select
              id="booking-space"
              disabled={this.state.isDisabledSpace || !this.state.canEdit}
              required={true}
              value={this.state.selectedSpaceId}
              onChange={(e) =>
                this.setState({ selectedSpaceId: e.target.value })
              }
            >
              <option disabled={true} value="">
                -
              </option>
              {occupied.length > 0 ? (
                <>
                  <optgroup label={t("availableSpaces")}>
                    {available.map(this.renderSpaceOption)}
                  </optgroup>
                  <optgroup label={t("occupiedSpaces")}>
                    {occupied.map(this.renderSpaceOption)}
                  </optgroup>
                </>
              ) : (
                available.map(this.renderSpaceOption)
              )}
            </Form.Select>
          </Col>
        </Row>
      </div>
    );
  };

  renderDetailsSection = () => {
    const t = this.props.t;
    const requireSubject = this.getSelectedSpace()?.requireSubject;
    return (
      <div className="admin-booking-section">
        <Form.Group>
          <Form.Label htmlFor="booking-subject">{t("subject")}</Form.Label>
          <Form.Control
            id="booking-subject"
            type="text"
            value={this.state.subject}
            minLength={requireSubject ? 3 : 0}
            disabled={!this.state.canEdit}
            onChange={(e) => this.setState({ subject: e.target.value })}
            required={requireSubject}
          />
        </Form.Group>
        {this.entity.attributes.length > 0 && (
          <>
            <div className="admin-bookings-label mt-4 mb-1">
              {t("bookingAttributes")}
            </div>
            <dl className="admin-booking-attributes">
              {this.entity.attributes.map((a) => (
                <div
                  className="admin-booking-attribute"
                  key={a.attributeId}
                  id={"booking-attribute-" + a.attributeId}
                >
                  <dt>{a.label}</dt>
                  <dd>
                    {a.type === BookingAttribute.TYPE_TEXT_MULTILINE
                      ? a.value
                      : BookingAttribute.formatValue(a)}
                  </dd>
                </div>
              ))}
            </dl>
          </>
        )}
      </div>
    );
  };

  renderNotices = () => {
    const t = this.props.t;
    const notices: React.ReactNode[] = [];
    if (this.state.error) {
      notices.push(
        <Alert
          key="error"
          variant="danger"
          dismissible
          onClose={() => this.setState({ error: false })}
        >
          {this.state.errorText}
        </Alert>,
      );
    }
    if (this.entity.public) {
      notices.push(
        <Alert key="public" variant="info">
          {t("publicBookingNotEditableHint")}
        </Alert>,
      );
    } else if (!this.isNewBooking && !this.state.canEdit) {
      notices.push(
        <Alert key="readonly" variant="secondary">
          {DateUtil.isInPast(this.entity.leave)
            ? t("bookingEndedNotEditable")
            : t("bookingNotEditable")}
        </Alert>,
      );
    }
    return <>{notices}</>;
  };

  renderButtons = () => {
    const t = this.props.t;
    const backButton = (
      <Link href="/admin/bookings" className="btn btn-sm btn-outline-secondary">
        <IconBack className="feather" /> {t("back")}
      </Link>
    );
    if (this.state.loading) {
      return backButton;
    }
    return (
      <>
        {backButton}
        {this.entity.id && this.state.canDelete && (
          <Button
            className="btn-sm"
            variant="outline-danger"
            onClick={() => this.setState({ showDeleteConfirm: true })}
            disabled={!this.state.canEdit && !this.entity.public}
          >
            <IconDelete className="feather" /> {t("delete")}
          </Button>
        )}
        {(this.isNewBooking || this.state.canEdit) && (
          <Button
            disabled={!(this.state.canSave && this.state.canEdit)}
            className="btn-sm"
            variant="primary"
            type="submit"
            form="form"
          >
            <IconSave className="feather" /> {t("save")}
          </Button>
        )}
      </>
    );
  };

  render() {
    const t = this.props.t;
    const headline = t(this.isNewBooking ? "newBooking" : "editBooking");

    if (this.state.loading) {
      return (
        <FullLayout headline={headline} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        {this.renderNotices()}
        <Row className="g-3">
          <Col lg="8">
            <Card className="admin-booking-card">
              <Card.Body>
                <Form onSubmit={this.onSubmit} id="form">
                  {this.renderUserSection()}
                  {this.renderTimeSection()}
                  {this.renderPlaceSection()}
                  {this.renderDetailsSection()}
                </Form>
              </Card.Body>
            </Card>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={
            this.state.showDeleteConfirm
              ? RendererUtils.decodeHtmlEntities(
                  t("confirmCancelBooking", {
                    enter: Formatting.getBookingDateFormatter().format(
                      this.entity.enter,
                    ),
                  }),
                )
              : ""
          }
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.confirmDeleteItem}
        />
        <ToastContainer
          position="bottom-end"
          containerPosition="fixed"
          className="p-3"
        >
          <Toast
            show={this.state.saved}
            onClose={() => this.setState({ saved: false })}
            delay={3000}
            autohide
            bg="success"
          >
            <Toast.Body className="text-white d-flex align-items-center gap-2">
              <IconCheck className="feather" />
              {t(this.state.wasCreated ? "entryCreated" : "entryUpdated")}
            </Toast.Body>
          </Toast>
        </ToastContainer>
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      EditBooking as any,
      Permission.Bookings,
      PermissionLevel.Read,
    ) as any,
  ),
);
