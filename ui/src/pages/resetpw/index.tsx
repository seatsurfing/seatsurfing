import React from "react";
import { Button, Form, Spinner } from "react-bootstrap";
import Link from "next/link";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthLayout from "@/components/AuthLayout";
import Organization from "@/types/Organization";
import Ajax from "@/util/Ajax";
import Navigation from "@/util/Navigation";

interface State {
  loading: boolean;
  complete: boolean;
  success: boolean;
  email: string;
}

interface Props {
  t: TranslationFunc;
}

class InitPasswordReset extends React.Component<Props, State> {
  org: Organization | null;

  constructor(props: any) {
    super(props);
    this.org = null;
    this.state = {
      loading: false,
      complete: false,
      success: false,
      email: "",
    };
  }

  componentDidMount = () => {
    this.loadOrgDetails();
  };

  loadOrgDetails = async () => {
    const domain = window.location.host.split(":").shift() ?? "";
    let res;
    try {
      res = await Ajax.get(
        Navigation.PATH_API_AUTH_ORG + Ajax.path`${domain}`,
        () => true,
      );
    } catch {
      res = await Ajax.get(Navigation.PATH_API_AUTH_SINGLE_ORG, () => true);
    }
    this.org = new Organization();
    this.org.deserialize(res.json.organization);
  };

  onPasswordSubmit = async (e: any) => {
    e.preventDefault();
    this.setState({ loading: true, complete: false, success: false });
    const payload = {
      email: this.state.email,
      organizationId: this.org?.id ?? "",
    };
    try {
      const res = await Ajax.postData(
        Navigation.PATH_API_AUTH_INIT_PW_RESET,
        payload,
        () => true,
      );
      const success = res.status >= 200 && res.status <= 299;
      this.setState({ loading: false, complete: true, success });
    } catch {
      this.setState({ loading: false, complete: true, success: false });
    }
  };

  renderBackLink() {
    return (
      <Link href="/login" className="btn btn-link login-link w-100 mt-3">
        {this.props.t("back")}
      </Link>
    );
  }

  render() {
    if (this.state.complete) {
      return (
        <AuthLayout
          status={this.state.success ? "mail" : "error"}
          subtitle={
            this.state.success
              ? this.props.t("initPasswordResetEmail")
              : this.props.t("initPasswordResetFailed")
          }
        >
          {this.renderBackLink()}
        </AuthLayout>
      );
    }

    return (
      <AuthLayout title={this.props.t("forgotPassword")}>
        <Form onSubmit={this.onPasswordSubmit}>
          <Form.Group className="mb-4" controlId="resetEmail">
            <Form.Label>{this.props.t("emailAddress")}</Form.Label>
            <Form.Control
              type="email"
              autoComplete="username"
              placeholder={this.props.t("emailPlaceholder")}
              value={this.state.email}
              onChange={(e: any) => this.setState({ email: e.target.value })}
              required={true}
              autoFocus={true}
              readOnly={this.state.loading}
            />
          </Form.Group>
          <Button
            className="login-submit"
            variant="primary"
            type="submit"
            disabled={this.state.loading}
          >
            {this.state.loading ? (
              <Spinner animation="border" size="sm" />
            ) : (
              this.props.t("changePassword")
            )}
          </Button>
          {this.renderBackLink()}
        </Form>
      </AuthLayout>
    );
  }
}

export default withTranslation(InitPasswordReset as any);
