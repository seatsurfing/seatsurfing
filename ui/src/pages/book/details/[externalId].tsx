import React from "react";
import { Button, Card } from "react-bootstrap";
import { NextRouter } from "next/router";
import Link from "next/link";
import {
  AlertCircle as IconInvalid,
  Calendar as IconDate,
  CheckCircle as IconDeleted,
  Loader as IconLoad,
  XCircle as IconCancel,
} from "react-feather";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import SeatsurfingAppLogo from "@/components/SeatsurfingAppLogo";
import CopyrightFooter from "@/components/CopyrightFooter";
import Loading from "@/components/Loading";
import Ajax from "@/util/Ajax";
import BrowserUtil from "@/util/BrowserUtil";
import Formatting from "@/util/Formatting";

interface PublicBookingDetails {
  enter: Date;
  leave: Date;
  subject: string;
  spaceName: string;
  locationName: string;
}

interface State {
  loading: boolean;
  notFound: boolean;
  deleted: boolean;
  deleting: boolean;
  confirmDelete: boolean;
  booking: PublicBookingDetails | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class PublicBookingDetailsPage extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      notFound: false,
      deleted: false,
      deleting: false,
      confirmDelete: false,
      booking: null,
    };
  }

  getExternalId = (): string | null => {
    const { externalId } = this.props.router.query;
    if (typeof externalId !== "string" || externalId.length === 0) {
      return null;
    }
    return externalId;
  };

  componentDidMount = async () => {
    BrowserUtil.applyLanguageFromQuery();
    const externalId = this.getExternalId();
    if (!externalId) {
      this.setState({ loading: false, notFound: true });
      return;
    }
    try {
      const res = await Ajax.get(
        Ajax.path`/public-booking/details/${externalId}`,
        () => true,
      );
      this.setState({
        loading: false,
        booking: {
          enter: new Date(Formatting.stripTimezoneDetails(res.json.enter)),
          leave: new Date(Formatting.stripTimezoneDetails(res.json.leave)),
          subject: res.json.subject || "",
          spaceName: res.json.spaceName,
          locationName: res.json.locationName,
        },
      });
    } catch {
      this.setState({ loading: false, notFound: true });
    }
  };

  deleteBooking = async () => {
    const externalId = this.getExternalId();
    if (!externalId || this.state.deleting) {
      return;
    }
    this.setState({ deleting: true });
    try {
      await Ajax.delete(
        Ajax.path`/public-booking/details/${externalId}`,
        () => true,
      );
      this.setState({ deleted: true });
    } catch {
      this.setState({ notFound: true });
    } finally {
      this.setState({ deleting: false, confirmDelete: false });
    }
  };

  renderLayout = (content: React.ReactNode) => {
    return (
      <div className="public-booking-details">
        <div className="public-booking-details-inner">
          <div className="public-booking-details-header">
            <SeatsurfingAppLogo />
          </div>
          <Card className="public-booking-details-card">
            <Card.Body>{content}</Card.Body>
          </Card>
        </div>
        <CopyrightFooter />
      </div>
    );
  };

  renderStatus = (
    variant: "success" | "danger",
    icon: React.ReactNode,
    message: string,
  ) => {
    return this.renderLayout(
      <div className="public-booking-details-status">
        <div
          className={`public-booking-details-status-icon public-booking-details-status-${variant}`}
        >
          {icon}
        </div>
        <p role="status">{message}</p>
        <Link href="/book/" className="btn btn-primary">
          {this.props.t("publicBookingConfirmNewBooking")}
        </Link>
      </div>,
    );
  };

  renderActions = () => {
    const t = this.props.t;
    if (!this.state.confirmDelete) {
      return (
        <Button
          variant="outline-danger"
          className="public-booking-details-btn"
          onClick={() => this.setState({ confirmDelete: true })}
        >
          <IconCancel className="feather" />
          {t("publicBookingDetailsDelete")}
        </Button>
      );
    }
    return (
      <div
        className="public-booking-details-confirm"
        role="alert"
        aria-live="polite"
      >
        <p>{t("publicBookingDetailsDeleteConfirm")}</p>
        <div className="public-booking-details-confirm-buttons">
          <Button
            variant="light"
            className="public-booking-details-btn"
            onClick={() => this.setState({ confirmDelete: false })}
            disabled={this.state.deleting}
          >
            {t("back")}
          </Button>
          <Button
            variant="danger"
            className="public-booking-details-btn"
            onClick={this.deleteBooking}
            disabled={this.state.deleting}
          >
            {this.state.deleting ? (
              <IconLoad className="feather loader" />
            ) : (
              <IconCancel className="feather" />
            )}
            {t("publicBookingDetailsDelete")}
          </Button>
        </div>
      </div>
    );
  };

  render() {
    const t = this.props.t;
    if (this.state.loading) {
      return <Loading />;
    }
    if (this.state.deleted) {
      return this.renderStatus(
        "success",
        <IconDeleted size={28} />,
        t("publicBookingDetailsDeleted"),
      );
    }
    if (this.state.notFound || !this.state.booking) {
      return this.renderStatus(
        "danger",
        <IconInvalid size={28} />,
        t("publicBookingDetailsInvalid"),
      );
    }

    const booking = this.state.booking;
    return this.renderLayout(
      <>
        <div className="public-booking-details-eyebrow">
          {booking.locationName}
        </div>
        <h1 className="public-booking-details-title">{booking.spaceName}</h1>
        {booking.subject && (
          <p className="public-booking-details-subject">{booking.subject}</p>
        )}
        <dl className="public-booking-details-summary">
          <div className="public-booking-details-row">
            <dt>
              <IconDate className="feather" />
              <span className="visually-hidden">{t("date")}</span>
            </dt>
            <dd>
              {Formatting.formatRange(booking.enter, booking.leave, true)}
            </dd>
          </div>
        </dl>
        {this.renderActions()}
      </>,
    );
  }
}

export default withTranslation(
  withReadyRouter(PublicBookingDetailsPage as any),
);
