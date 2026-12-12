import React from "react";
import { Card } from "react-bootstrap";
import { ChevronLeft as IconBack, User as IconUser } from "react-feather";
import { NextRouter } from "next/router";
import Link from "next/link";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import UserBookingCalendar from "@/components/calendar/UserBookingCalendar";
import User from "@/types/User";
import { Permission, PermissionLevel } from "@/types/Permission";
import RendererUtils from "@/util/RendererUtils";

interface State {
  user: User | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class UserBookingCalendarPage extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      user: null,
    };
  }

  componentDidMount = async () => {
    const { id } = this.props.router.query;
    if (typeof id !== "string" || !id) {
      this.props.router.push("/404");
      return;
    }
    const user = await User.get(id);
    if (
      user.accountType === User.AccountTypeServiceAccountRO ||
      user.accountType === User.AccountTypeServiceAccountRW
    ) {
      this.props.router.push("/404");
      return;
    }
    this.setState({ user });
  };

  renderCalendar = (user: User) => {
    const name = RendererUtils.fullname(user.firstname, user.lastname, "");
    return (
      <Card className="admin-booking-card">
        <Card.Header className="bg-body">
          <div className="admin-users-identity">
            <span className="admin-users-avatar" aria-hidden={true}>
              {RendererUtils.initials(
                user.firstname,
                user.lastname,
                user.email,
              ) || <IconUser className="feather" />}
            </span>
            <div>
              <div className="admin-bookings-primary">{name || user.email}</div>
              {name && (
                <div className="admin-bookings-secondary">{user.email}</div>
              )}
            </div>
          </div>
        </Card.Header>
        <Card.Body>
          <UserBookingCalendar
            t={this.props.t}
            userEmail={user.email}
            height="calc(100vh - 300px)"
            onSelectBooking={(id: string) =>
              this.props.router.push(`/admin/bookings/${id}`)
            }
          />
        </Card.Body>
      </Card>
    );
  };

  render() {
    const user = this.state.user;
    const backHref = user ? `/admin/users/${user.id}` : "/admin/users";
    const buttons = (
      <Link href={backHref} className="btn btn-sm btn-outline-secondary">
        <IconBack className="feather" /> {this.props.t("back")}
      </Link>
    );
    return (
      <FullLayout headline={this.props.t("bookingCalendar")} buttons={buttons}>
        {user ? this.renderCalendar(user) : <Loading />}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      withPermission(
        UserBookingCalendarPage as any,
        Permission.Bookings,
        PermissionLevel.Read,
      ) as any,
      Permission.Users,
      PermissionLevel.Read,
    ) as any,
  ),
);
