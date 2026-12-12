import React from "react";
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
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class CompletePasswordReset extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      loading: false,
      complete: false,
      success: false,
      newPassword: "",
    };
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
    Ajax.postData(Ajax.path`/auth/pwreset/${id}`, payload, () => true)
      .then((res) => {
        if (res.status >= 200 && res.status <= 299) {
          this.setState({ loading: false, complete: true, success: true });
        } else {
          this.setState({ loading: false, complete: true, success: false });
        }
      })
      .catch((e) => {
        this.setState({ loading: false, complete: true, success: false });
      });
  };

  render() {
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
      <AuthLayout title={this.props.t("changePassword")}>
        <NewPasswordForm
          value={this.state.newPassword}
          onChange={(value) =>
            this.setState({ newPassword: value, complete: false })
          }
          onSubmit={this.onPasswordSubmit}
          loading={this.state.loading}
          invalid={this.state.complete && !this.state.success}
          submitLabel={this.props.t("changePassword")}
        />
      </AuthLayout>
    );
  }
}

export default withTranslation(withReadyRouter(CompletePasswordReset as any));
