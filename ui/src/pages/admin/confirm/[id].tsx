import React from "react";
import { Spinner } from "react-bootstrap";
import { NextRouter } from "next/router";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthLayout from "@/components/AuthLayout";
import Ajax from "@/util/Ajax";
import Validation from "@/util/Validation";

interface State {
  loading: boolean;
  success: boolean;
  domain: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class ConfirmSignup extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      success: false,
      domain: "",
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  loadData = () => {
    const { id } = this.props.router.query;
    // The ID is attacker-controllable (link) and ends up in a request path.
    // Only accept the expected UUID shape to prevent path confusion.
    if (typeof id === "string" && Validation.isUuid(id)) {
      Ajax.postData(
        Ajax.path`/cloud-features/signup/confirm/${id}`,
        null,
        () => true,
      )
        .then((res) => {
          if (res.status >= 200 && res.status <= 299) {
            this.setState({
              loading: false,
              success: true,
              domain: res.json.domain,
            });
          } else {
            this.setState({ loading: false, success: false });
          }
        })
        .catch((e) => {
          this.setState({ loading: false, success: false });
        });
    } else {
      this.setState({ loading: false, success: false });
    }
  };

  render() {
    if (this.state.loading) {
      return (
        <AuthLayout subtitle={this.props.t("loadingHint")}>
          <div className="text-center">
            <Spinner animation="border" />
          </div>
        </AuthLayout>
      );
    }

    if (this.state.success) {
      return (
        <AuthLayout
          status="success"
          subtitle={this.props.t("orgSignupSuccess")}
        >
          <Link
            href={"https://" + this.state.domain + "/ui/login"}
            className="btn btn-primary login-submit"
          >
            {this.props.t("orgSignupGoToLogin")}
          </Link>
        </AuthLayout>
      );
    }

    return (
      <AuthLayout
        wide={true}
        status="error"
        subtitle={this.props.t("orgSignupFailedIntro")}
      >
        <ul className="login-reasons">
          <li>{this.props.t("orgSignupFailedReasonAlreadyConfirmed")}</li>
          <li>{this.props.t("orgSignupFailedReasonTimeout")}</li>
          <li>{this.props.t("orgSignupFailedReasonDomain")}</li>
        </ul>
        <Link
          href="https://seatsurfing.io/sign-up"
          className="btn btn-primary login-submit"
        >
          {this.props.t("orgSignupRetry")}
        </Link>
      </AuthLayout>
    );
  }
}

export default withTranslation(withReadyRouter(ConfirmSignup as any));
