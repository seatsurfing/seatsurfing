import React from "react";
import { Alert, Button, Form, InputGroup, Badge, Modal } from "react-bootstrap";
import {
  Download as IconDownload,
  X as IconX,
  Check as IconCheck,
  RefreshCw as IconRecurring,
  Search as IconSearch,
  Globe as IconPublic,
  List as IconAttributes,
  Bell as IconBell,
  CheckCircle as IconAllDone,
  ChevronUp as IconSortAsc,
  ChevronDown as IconSortDesc,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import { NextRouter } from "next/router";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import CloudFeatureHint from "@/components/CloudFeatureHint";
import Booking from "@/types/Booking";
import BookingAttribute from "@/types/BookingAttribute";
import UserPreference from "@/types/UserPreference";
import Formatting from "@/util/Formatting";
import RendererUtils from "@/util/RendererUtils";
import Event from "@/util/Event";
import ConfirmModal from "@/components/ConfirmModal";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";

type SortKey = "user" | "space" | "enter";

interface State {
  data: Booking[];
  loading: boolean;
  // IDs of bookings with an approve/decline request in flight
  updatingIds: string[];
  approvalNotifications: boolean;
  loadingPreference: boolean;
  declineBooking: Booking | null;
  attributesBooking: Booking | null;
  quickFilter: string;
  sortKey: SortKey;
  sortAsc: boolean;
  // Why the last approve/decline request was rejected, empty if it wasn't
  errorText: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Approvals extends React.Component<Props, State> {
  ExcellentExport: any;

  constructor(props: any) {
    super(props);
    this.state = {
      data: [],
      loading: true,
      updatingIds: [],
      approvalNotifications: false,
      loadingPreference: true,
      declineBooking: null,
      attributesBooking: null,
      quickFilter: "",
      sortKey: "enter",
      sortAsc: true,
      errorText: "",
    };
  }

  componentDidMount = () => {
    this.loadExport();
    this.loadItems();
    this.loadApprovalNotificationPreference();
  };

  loadExport = async () => {
    this.ExcellentExport = (await import("excellentexport")).default;
  };

  loadItems = async () => {
    const data = await Booking.listPendingApprovals();
    this.setState({ data, loading: false });
  };

  loadApprovalNotificationPreference = async () => {
    try {
      const value = await UserPreference.getOne("approval_notifications");
      this.setState({
        approvalNotifications: value === "1",
        loadingPreference: false,
      });
    } catch {
      this.setState({ loadingPreference: false });
    }
  };

  toggleApprovalNotifications = async (checked: boolean) => {
    this.setState({ approvalNotifications: checked });
    try {
      await UserPreference.setOne(
        "approval_notifications",
        checked ? "1" : "0",
      );
    } catch {
      // Revert on error
      this.setState({ approvalNotifications: !checked });
    }
  };

  performApproveBooking = async (booking: Booking, approve: boolean) => {
    this.setState((prev) => ({
      updatingIds: [...prev.updatingIds, booking.id],
      errorText: "",
    }));
    try {
      await booking.approve(approve);
      this.setState((prev) => ({
        data: prev.data.filter((b) => b.id !== booking.id),
      }));
      window.dispatchEvent(Event.ApprovalCountChanged());
    } catch (e) {
      if (e instanceof AjaxError && e.appErrorCode) {
        this.setState({
          errorText: ErrorText.getTextForAppCode(e.appErrorCode, this.props.t),
        });
      }
      // Re-load items as another approver may have approved/declined the booking
      await this.loadItems();
    } finally {
      this.setState((prev) => ({
        updatingIds: prev.updatingIds.filter((id) => id !== booking.id),
      }));
    }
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
      ? this.state.data.filter((b) =>
          [
            this.getUserName(b),
            b.user.email,
            b.space.name,
            b.space.location.name,
            b.subject,
          ].some((v) => (v || "").toLowerCase().includes(filter)),
        )
      : [...this.state.data];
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
      RendererUtils.stateXls(b.isRecurring(), t),
      ...(RuntimeConfig.INFOS.publicBookingEnabled
        ? [RendererUtils.stateXls(b.public, t)]
        : []),
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-approvals", format: "xlsx" },
      [{ name: "Seatsurfing Approvals", from: { array: [headers, ...rows] } }],
    );
  };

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

  renderBadges = (booking: Booking) => {
    const t = this.props.t;
    return (
      <div className="admin-bookings-badges">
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
        {booking.attributes.length > 0 && (
          <button
            type="button"
            className="badge approvals-attributes-badge"
            title={t("showBookingAttributes")}
            aria-label={t("showBookingAttributes")}
            onClick={() => this.setState({ attributesBooking: booking })}
          >
            <IconAttributes className="feather admin-bookings-badge-icon" />{" "}
            {t("bookingAttributes")}
            <span className="approvals-attributes-count">
              {booking.attributes.length}
            </span>
          </button>
        )}
      </div>
    );
  };

  renderItem = (booking: Booking) => {
    const t = this.props.t;
    const updating = this.state.updatingIds.includes(booking.id);
    const name = RendererUtils.fullname(
      booking.user.firstname,
      booking.user.lastname,
    );
    return (
      <tr
        key={booking.id}
        className={updating ? "approvals-row-busy" : undefined}
        aria-busy={updating}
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
        <td>{this.renderBadges(booking)}</td>
        <td className="admin-bookings-actions">
          <div className="approvals-actions">
            <Button
              variant="outline-danger"
              size="sm"
              className="approvals-action-btn"
              disabled={updating}
              aria-label={t("decline")}
              title={t("decline")}
              onClick={() => this.setState({ declineBooking: booking })}
            >
              <IconX className="feather" />
              <span className="approvals-action-label">{t("decline")}</span>
            </Button>
            <Button
              variant="success"
              size="sm"
              className="approvals-action-btn"
              disabled={updating}
              aria-label={t("approve")}
              title={t("approve")}
              onClick={() => this.performApproveBooking(booking, true)}
            >
              <IconCheck className="feather" />
              <span className="approvals-action-label">{t("approve")}</span>
            </Button>
          </div>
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

  renderNotificationSetting = () => {
    const t = this.props.t;
    return (
      <div className="approvals-notifications">
        <span className="approvals-notifications-icon" aria-hidden="true">
          <IconBell className="feather" />
        </span>
        <div className="approvals-notifications-text">
          <label
            htmlFor="approvalNotificationsSwitch"
            className="approvals-notifications-title"
          >
            {t("approvalNotifications")}
          </label>
          <div className="admin-bookings-secondary">
            {t("approvalNotificationsHint")}
          </div>
        </div>
        <Form.Check
          type="switch"
          id="approvalNotificationsSwitch"
          role="switch"
          className="approvals-notifications-switch"
          checked={this.state.approvalNotifications}
          disabled={this.state.loadingPreference}
          onChange={(e) => this.toggleApprovalNotifications(e.target.checked)}
        />
      </div>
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
    if (this.state.data.length === 0) {
      return (
        <div className="admin-bookings-results">
          <div className="admin-bookings-empty approvals-empty">
            <IconAllDone className="feather" />
            <p>{t("noPendingApprovalsHint")}</p>
          </div>
        </div>
      );
    }
    const items = this.getVisibleItems();
    const total = this.state.data.length;
    return (
      <div className="admin-bookings-results">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">
            {t("numRecords")}
            <span className="admin-bookings-count">
              {items.length !== total ? `${items.length} / ${total}` : total}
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
            <IconSearch className="feather" />
            <p>{t("noRecords")}</p>
          </div>
        ) : (
          <div className="table-responsive">
            <table className="table admin-bookings-table" id="datatable">
              <thead>
                <tr>
                  {this.renderSortHeader("user", t("user"))}
                  {this.renderSortHeader("space", t("space"))}
                  {this.renderSortHeader("enter", t("period"))}
                  <th>{t("subject")}</th>
                  <th>{t("details")}</th>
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

  renderAttributesModal = () => {
    const t = this.props.t;
    const booking = this.state.attributesBooking;
    const close = () => this.setState({ attributesBooking: null });
    return (
      <Modal show={booking !== null} onHide={close}>
        <Modal.Header closeButton>
          <Modal.Title>{t("bookingAttributes")}</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {booking && (
            <dl className="mb-0">
              {booking.attributes.map((a) => (
                <React.Fragment key={a.attributeId}>
                  <dt>{a.label}</dt>
                  <dd className="booking-attribute-value">
                    {BookingAttribute.formatValue(a)}
                  </dd>
                </React.Fragment>
              ))}
            </dl>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button variant="secondary" onClick={close}>
            {t("close")}
          </Button>
        </Modal.Footer>
      </Modal>
    );
  };

  renderDeclineModal = () => {
    const t = this.props.t;
    const booking = this.state.declineBooking;
    return (
      <ConfirmModal
        show={booking !== null}
        message={
          booking
            ? RendererUtils.decodeHtmlEntities(
                t("confirmCancelBooking", {
                  enter: Formatting.getBookingDateFormatter().format(
                    booking.enter,
                  ),
                }),
              )
            : ""
        }
        onCancel={() => this.setState({ declineBooking: null })}
        onConfirm={() => {
          this.setState({ declineBooking: null });
          if (booking) {
            this.performApproveBooking(booking, false);
          }
        }}
      />
    );
  };

  render() {
    const t = this.props.t;
    if (
      RuntimeConfig.INFOS.cloudHosted &&
      !RuntimeConfig.INFOS.subscriptionActive
    ) {
      return (
        <FullLayout headline={t("approvals")}>
          <CloudFeatureHint />
        </FullLayout>
      );
    }

    const buttons =
      this.state.data.length > 0 ? (
        // ExcellentExport needs an anchor element to attach the download to
        <a
          download="seatsurfing-approvals.xlsx"
          href="#"
          className="btn btn-sm btn-outline-secondary"
          onClick={this.exportTable}
        >
          <IconDownload className="feather" /> {t("download")}
        </a>
      ) : (
        <></>
      );

    return (
      <FullLayout headline={t("approvals")} buttons={buttons}>
        {this.renderNotificationSetting()}
        {this.state.errorText ? (
          <Alert
            variant="danger"
            dismissible
            onClose={() => this.setState({ errorText: "" })}
          >
            {this.state.errorText}
          </Alert>
        ) : (
          <></>
        )}
        {this.renderResults()}
        {this.renderAttributesModal()}
        {this.renderDeclineModal()}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Approvals as any,
      Permission.Approvals,
      PermissionLevel.Write,
    ) as any,
  ),
);
