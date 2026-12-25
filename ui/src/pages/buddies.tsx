import React from "react";
import Loading from "../components/Loading";
import { Button, Form, InputGroup, Modal } from "react-bootstrap";
import {
  Clock as IconTime,
  Calendar as IconBook,
  Loader as IconLoad,
  MapPin as IconLocation,
  UserMinus as IconRemove,
  UserPlus as IconAdd,
  Users as IconUsers,
} from "react-feather";
import { NextRouter } from "next/router";
import NavBar from "@/components/NavBar";
import withReadyRouter from "@/components/withReadyRouter";
import RuntimeConfig from "@/components/RuntimeConfig";
import AlertModal from "@/components/AlertModal";
import UserSearchTypeahead from "@/components/UserSearchTypeahead";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Buddy, { BuddyBooking, BuddySearchResult } from "@/types/Buddy";
import Formatting from "@/util/Formatting";
import RendererUtils from "@/util/RendererUtils";
import DateUtil from "@/util/DateUtil";
import SearchUtil from "@/util/SearchUtil";

interface State {
  loading: boolean;
  selectedItem: Buddy | null;
  selectedBuddy: BuddySearchResult | null;
  adding: boolean;
  removing: boolean;
  alertMessage: string | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Buddies extends React.Component<Props, State> {
  data: Buddy[] = [];

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      selectedItem: null,
      selectedBuddy: null,
      adding: false,
      removing: false,
      alertMessage: null,
    };
  }

  componentDidMount = () => {
    if (!RuntimeConfig.INFOS.showNames || RuntimeConfig.INFOS.disableBuddies) {
      this.props.router.push("/search");
      return;
    }
    this.loadData();
  };

  loadData = async () => {
    this.data = await Buddy.list();
    this.setState({ loading: false });
  };

  removeBuddy = async () => {
    const item = this.state.selectedItem;
    if (!item) {
      return;
    }
    this.setState({ removing: true });
    try {
      await item.delete();
      await this.loadData();
    } finally {
      this.setState({ removing: false, selectedItem: null });
    }
  };

  searchBuddyCandidates = async (
    query: string,
  ): Promise<BuddySearchResult[]> => {
    const users = await Buddy.search(query);
    const existingIds = this.data.map((item) => item.buddy.id);
    return users.filter((user) => !existingIds.includes(user.id));
  };

  addBuddy = async (e: React.FormEvent) => {
    e.preventDefault();
    const { selectedBuddy } = this.state;
    if (!selectedBuddy) {
      return;
    }
    const buddy = new Buddy();
    buddy.buddy.id = selectedBuddy.id;
    buddy.buddy.email = selectedBuddy.email;
    this.setState({ adding: true });
    try {
      await buddy.save();
      this.setState({ selectedBuddy: null });
      await this.loadData();
    } catch {
      this.setState({ alertMessage: this.props.t("userNotFound") });
    } finally {
      this.setState({ adding: false });
    }
  };

  getInitials = (item: Buddy): string => {
    const { firstname, lastname, email } = item.buddy;
    const initials = (firstname.charAt(0) + lastname.charAt(0)).toUpperCase();
    if (initials) {
      return initials;
    }
    return email ? email.charAt(0).toUpperCase() : "?";
  };

  renderAddBuddy() {
    return (
      <Form onSubmit={this.addBuddy} className="buddies-add">
        <InputGroup>
          <UserSearchTypeahead
            t={this.props.t}
            id="search-buddy"
            inputProps={{ "aria-label": this.props.t("addBuddy") }}
            multiple={false}
            selected={
              this.state.selectedBuddy ? [this.state.selectedBuddy] : []
            }
            searchFn={this.searchBuddyCandidates}
            onChange={(selected: any[]) =>
              this.setState({
                selectedBuddy: selected.length > 0 ? selected[0] : null,
              })
            }
            disabled={this.state.adding}
          />
          <Button
            variant="primary"
            type="submit"
            disabled={!this.state.selectedBuddy || this.state.adding}
          >
            {this.state.adding ? (
              <IconLoad className="feather loader" />
            ) : (
              <IconAdd className="feather" />
            )}{" "}
            {this.props.t("addBuddy")}
          </Button>
        </InputGroup>
      </Form>
    );
  }

  bookNearBuddy = (booking: BuddyBooking) => {
    const query = SearchUtil.getBookingLinkQuery(
      booking.locationId,
      booking.spaceId,
      new Date(booking.enter),
      new Date(booking.leave),
    );
    this.props.router.push({ pathname: "/search/", query });
  };

  isBookingActive = (booking?: BuddyBooking | null): boolean =>
    !!booking &&
    DateUtil.isInPast(new Date(booking.enter)) &&
    !DateUtil.isInPast(new Date(booking.leave));

  renderBooking = (item: Buddy) => {
    const booking = item.buddy.firstBooking;
    if (!booking) {
      return (
        <div className="card-list-detail buddy-no-booking">
          {this.props.t("noBooking")}
        </div>
      );
    }
    const enter = new Date(booking.enter);
    const leave = new Date(booking.leave);
    return (
      <>
        <div className="card-list-detail">
          <IconLocation className="feather" />
          <span className="text-truncate">
            {booking.room} · {booking.desk}
          </span>
        </div>
        <div className="card-list-detail">
          <IconTime className="feather" />
          <span>
            <span className="buddy-offset">
              {Formatting.getDateOffsetText(enter, leave)}
            </span>{" "}
            {Formatting.formatRange(enter, leave, true)}
          </span>
          {this.isBookingActive(booking) && (
            <span className="badge card-list-badge card-list-badge-active">
              {this.props.t("activeNow")}
            </span>
          )}
        </div>
        {booking.locationId && (
          <button
            type="button"
            className="buddy-book"
            onClick={() => this.bookNearBuddy(booking)}
          >
            <IconBook className="feather" />
            {this.props.t("bookNearBuddy")}
          </button>
        )}
      </>
    );
  };

  renderItem = (item: Buddy) => {
    const email = item.buddy.email;
    const name = RendererUtils.fullname(
      item.buddy.firstname,
      item.buddy.lastname,
    );
    return (
      <li
        key={item.id}
        className={
          "card-list-item" +
          (this.isBookingActive(item.buddy.firstBooking)
            ? " card-list-item-active"
            : "")
        }
      >
        <span className="buddy-avatar" aria-hidden="true">
          {this.getInitials(item)}
        </span>
        <div className="card-list-body">
          <div className="card-list-name">{name || email}</div>
          {name && <div className="buddy-email">{email}</div>}
          {this.renderBooking(item)}
        </div>
        <button
          type="button"
          className="card-list-action card-list-action-danger"
          title={this.props.t("removeBuddy")}
          aria-label={this.props.t("removeBuddy") + ": " + email}
          onClick={() => this.setState({ selectedItem: item })}
        >
          <IconRemove className="feather" />
        </button>
      </li>
    );
  };

  renderList = () => {
    if (this.data.length === 0) {
      return (
        <div className="card-list-empty buddies-empty">
          <IconUsers className="feather" />
          <p>{this.props.t("noBuddies")}</p>
        </div>
      );
    }
    return (
      <ul aria-label={this.props.t("myBuddies")}>
        {this.data.map((item) => this.renderItem(item))}
      </ul>
    );
  };

  render() {
    if (this.state.loading) {
      return <Loading />;
    }
    const t = this.props.t;
    return (
      <>
        <NavBar />
        <div className="container-signin">
          <div className="card-list">
            <h1 className="card-list-title">
              {t("myBuddies")}
              <span className="card-list-count">{this.data.length}</span>
            </h1>
            {this.renderAddBuddy()}
            {this.renderList()}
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
            <Modal.Title>{t("removeBuddy")}</Modal.Title>
          </Modal.Header>
          <Modal.Body>
            <p>{t("confirmRemoveBuddy")}</p>
            <div className="cancel-booking-summary">
              <div className="card-list-name text-wrap text-break">
                {this.state.selectedItem &&
                  RendererUtils.fullname(
                    this.state.selectedItem.buddy.firstname,
                    this.state.selectedItem.buddy.lastname,
                    this.state.selectedItem.buddy.email,
                  )}
              </div>
            </div>
          </Modal.Body>
          <Modal.Footer className="cancel-booking-footer cancel-booking-footer-confirm">
            <Button
              variant="danger"
              onClick={this.removeBuddy}
              disabled={this.state.removing}
            >
              {this.state.removing ? (
                <IconLoad className="feather loader" />
              ) : (
                <IconRemove className="feather" />
              )}
              {t("removeBuddy")}
            </Button>
            <Button
              variant="light"
              onClick={() => this.setState({ selectedItem: null })}
              disabled={this.state.removing}
            >
              {t("back")}
            </Button>
          </Modal.Footer>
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

export default withTranslation(withReadyRouter(Buddies as any));
