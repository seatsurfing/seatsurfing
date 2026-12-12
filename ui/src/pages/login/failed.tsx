import React from "react";
import Link from "next/link";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import AuthLayout from "@/components/AuthLayout";

interface State {}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class LoginFailed extends React.Component<Props, State> {
  render() {
    const reason = this.props.router.query["reason"];
    const error = this.props.router.query["error"];
    const errorDescription = this.props.router.query["error_description"];

    return (
      <AuthLayout
        status="error"
        title={this.props.t("errorLoginFailed")}
        subtitle={this.props.t("loginFailedDescription")}
      >
        {(reason || error || errorDescription) && (
          <p className="login-details">
            {reason && `${this.props.t("code")}: ${reason}`}
            {error && ` (${error})`}
            {errorDescription && ` ${errorDescription}`}
          </p>
        )}
        {!RuntimeConfig.EMBEDDED && (
          <Link className="btn btn-primary login-submit" href="/login">
            {this.props.t("back")}
          </Link>
        )}
      </AuthLayout>
    );
  }
}

export default withTranslation(withReadyRouter(LoginFailed as any) as any);
