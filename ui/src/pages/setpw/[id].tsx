import React from "react";
import { Spinner } from "react-bootstrap";
import { NextRouter } from "next/router";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthLayout from "@/components/AuthLayout";
import NewPasswordForm from "@/components/NewPasswordForm";
import Ajax from "@/util/Ajax";
import Validation from "@/util/Validation";

interface State {
  loading: boolean;
  complete: boolean;
  success: boolean;
  newPassword: string;
  linkValid: boolean | null; // null = checking, true = valid, false = expired
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class CompleteUserInvitation extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      loading: false,
      complete: false,
      success: false,
      newPassword: "",
      linkValid: null, // Start with null to indicate checking
    };
  }

  componentDidMount() {
    const { id } = this.props.router.query;
    if (typeof id !== "string" || !Validation.isUuid(id)) {
      this.setState({ linkValid: false });
      return;
    }
    // Validate the invite link
    Ajax.get(Ajax.path`/auth/setpw/${id}`, () => true)
      .then((res) => {
        if (res.status === 204 || res.status === 200) {
          this.setState({ linkValid: true });
        } else if (res.status === 410) {
          // Password already set - link is no longer valid
          this.setState({ linkValid: false });
        } else {
          // Link not found or other error
          this.setState({ linkValid: false });
        }
      })
      .catch((e) => {
        this.setState({ linkValid: false });
      });
  }

  onPasswordSubmit = (e: any) => {
    e.preventDefault();
    const { id } = this.props.router.query;
    if (this.state.newPassword.length < 8) {
      return;
    }
    if (typeof id !== "string" || !Validation.isUuid(id)) {
      // Never put an unvalidated ID into a request path: show the failure
      // feedback instead of sending a request.
      this.setState({ loading: false, complete: true, success: false });
      return;
    }
    this.setState({ loading: true, complete: false, success: false });
    let payload = {
      password: this.state.newPassword,
    };
    Ajax.postData(Ajax.path`/auth/setpw/${id}`, payload, () => true)
      .then((res) => {
        if (res.status >= 200 && res.status <= 299) {
          this.setState({ loading: false, complete: true, success: true });
        } else {
          this.setState({ loading: false, complete: true, success: false });
        }
      })
      .catch(() => {
        this.setState({ loading: false, complete: true, success: false });
      });
  };

  render() {
    if (this.state.linkValid === null) {
      return (
        <AuthLayout>
          <div className="text-center">
            <Spinner animation="border" />
          </div>
        </AuthLayout>
      );
    }

    if (this.state.linkValid === false) {
      return (
        <AuthLayout status="error" subtitle={this.props.t("inviteLinkExpired")}>
          <Link href="/login" className="btn btn-primary login-submit">
            {this.props.t("proceedToLogin")}
          </Link>
        </AuthLayout>
      );
    }

    if (this.state.complete && this.state.success) {
      return (
        <AuthLayout status="success" subtitle={this.props.t("passwordChanged")}>
          <Link href="/login" className="btn btn-primary login-submit">
            {this.props.t("proceedToLogin")}
          </Link>
        </AuthLayout>
      );
    }

    return (
      <AuthLayout
        title={this.props.t("setPassword")}
        subtitle={this.props.t("welcomeSetPassword")}
      >
        <NewPasswordForm
          value={this.state.newPassword}
          onChange={(value) =>
            this.setState({ newPassword: value, complete: false })
          }
          onSubmit={this.onPasswordSubmit}
          loading={this.state.loading}
          invalid={this.state.complete && !this.state.success}
          submitLabel={this.props.t("setPassword")}
        />
      </AuthLayout>
    );
  }
}

export default withTranslation(withReadyRouter(CompleteUserInvitation as any));
