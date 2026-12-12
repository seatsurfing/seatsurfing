import React from "react";
import {
  Form,
  Button,
  InputGroup,
  Modal,
  Alert,
  Spinner,
} from "react-bootstrap";
import {
  Eye as IconEye,
  EyeOff as IconEyeOff,
  Key as IconKey,
} from "react-feather";
import { NextRouter } from "next/router";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthProvider from "@/types/AuthProvider";
import Organization from "@/types/Organization";
import Ajax from "@/util/Ajax";
import AjaxCredentials from "@/util/AjaxCredentials";
import RuntimeConfig from "@/components/RuntimeConfig";
import JwtDecoder from "@/util/JwtDecoder";
import Loading from "@/components/Loading";
import { AuthHeader } from "@/components/AuthLayout";
import NewPasswordForm from "@/components/NewPasswordForm";
import CopyrightFooter from "@/components/CopyrightFooter";
import Validation from "@/util/Validation";
import Navigation from "@/util/Navigation";
import AjaxError from "@/util/AjaxError";
import { ResponseCode } from "@/types/ErrorText";
import TotpInput from "@/components/TotpInput";
import Passkey, {
  prepareRequestOptions,
  serializeAssertionResponse,
  PasskeyChallengeResponse,
} from "@/types/Passkey";

interface State {
  email: string;
  password: string;
  code: string;
  requireTotp: boolean;
  requirePasskey: boolean;
  passkeyStateId: string;
  passkeyOptions: any;
  allowTotpFallback: boolean;
  inPasskeyLogin: boolean;
  passkeyLoginFailed: boolean;
  invalid: boolean;
  redirect: string | null;
  requirePassword: boolean;
  disablePasswordLogin: boolean;
  providers: AuthProvider[] | null;
  inPasswordSubmit: boolean;
  inAuthProviderLogin: boolean;
  singleOrgMode: boolean;
  noPasswords: boolean;
  loading: boolean;
  orgDomain: string;
  domainNotFound: boolean;
  passkeyAvailable: boolean;
  requirePasswordUpdate: boolean;
  newPassword: string;
  showPasswordChangedModal: boolean;
  showPassword: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Login extends React.Component<Props, State> {
  org: Organization | null;

  constructor(props: any) {
    super(props);
    this.org = null;
    this.state = {
      email: "",
      password: "",
      code: "",
      requireTotp: false,
      requirePasskey: false,
      passkeyStateId: "",
      passkeyOptions: null,
      allowTotpFallback: false,
      inPasskeyLogin: false,
      passkeyLoginFailed: false,
      invalid: false,
      redirect: null,
      requirePassword: false,
      disablePasswordLogin: false,
      providers: null,
      inPasswordSubmit: false,
      inAuthProviderLogin: false,
      singleOrgMode: false,
      noPasswords: false,
      loading: true,
      orgDomain: "",
      domainNotFound: false,
      passkeyAvailable: Passkey.isSupported(),
      requirePasswordUpdate: false,
      newPassword: "",
      showPasswordChangedModal: false,
      showPassword: false,
    };
  }

  componentDidMount = () => {
    if (this.state.email === "") {
      const emailParam = this.props.router.query["email"];
      if (emailParam !== "") {
        this.setState({
          email: emailParam as string,
        });
      }
    }
    this.loadOrgDetails();
  };

  applyOrg = (res: any) => {
    this.org = new Organization();
    this.org.deserialize(res.json.organization);
    this.setState(
      {
        providers: res.json.authProviders,
        noPasswords: !res.json.requirePassword,
        disablePasswordLogin: res.json.disablePasswordLogin,
        singleOrgMode: true,
        loading: false,
      },
      () => {
        const noRedirect = this.props.router.query["noredirect"];
        if (
          noRedirect !== "1" &&
          this.state.noPasswords &&
          this.state.providers &&
          this.state.providers.length === 1
        ) {
          this.useProvider(this.state.providers[0].id);
        } else {
          this.setState({ loading: false });
        }
      },
    );
  };

  loadOrgDetails = () => {
    const domain = window.location.host.split(":").shift();
    Ajax.get(Ajax.path`/auth/org/${domain ?? ""}`, () => true)
      .then((res) => {
        this.applyOrg(res);
      })
      .catch(() => {
        // No org for domain found
        this.checkSingleOrg();
      });
  };

  checkSingleOrg = () => {
    Ajax.get("/auth/singleorg", () => true)
      .then((res) => {
        this.applyOrg(res);
      })
      .catch(() => {
        this.setState({
          domainNotFound: true,
          loading: false,
        });
      });
  };

  onSuccessfulLogin = async (data: {
    accessToken: string;
    logoutUrl: string;
    refreshToken: string;
  }): Promise<void> => {
    const credentials: AjaxCredentials = {
      accessToken: data.accessToken,
      accessTokenExpiry: JwtDecoder.getExpiryDate(data.accessToken),
      logoutUrl: data.logoutUrl,
      profilePageUrl: "",
    };
    Ajax.PERSISTER.updateCredentialsLocalStorage(credentials);
    Ajax.PERSISTER.persistRefreshTokenInLocalStorage(data.refreshToken);
    await RuntimeConfig.loadUserAndSettings();
    this.setState({ redirect: this.getRedirectUrl() });
  };

  onPasswordSubmit = (e: any) => {
    e.preventDefault();
    this.setState({
      inPasswordSubmit: true,
    });
    const payload: any = {
      email: this.state.email,
      password: this.state.password,
      organizationId: this.org?.id,
      code: this.state.code,
    };
    // If we have a pending passkey challenge response, attach it
    if (this.state.requirePasskey && this.state.passkeyStateId) {
      payload.passkeyStateId = this.state.passkeyStateId;
    }
    Ajax.postData("/auth/login", payload, () => true)
      .then((res) => {
        this.onSuccessfulLogin(res.json);
      })
      .catch((err) => {
        if (
          err instanceof AjaxError &&
          (err as AjaxError).httpStatusCode === 401
        ) {
          if (err.appErrorCode === ResponseCode.PasswordUpdateRequired) {
            this.setState({
              requirePasswordUpdate: true,
              invalid: false,
              inPasswordSubmit: false,
            });
            return;
          }

          // Check if the body contains a passkey challenge
          if ((err as any).responseBody) {
            try {
              const body: PasskeyChallengeResponse = JSON.parse(
                (err as any).responseBody,
              );
              if (body.requirePasskey) {
                const rawOpts =
                  body.passkeyChallenge?.publicKey ?? body.passkeyChallenge;
                this.setState({
                  requirePasskey: true,
                  passkeyStateId: body.stateId,
                  passkeyOptions: rawOpts,
                  allowTotpFallback: body.allowTotpFallback,
                  invalid: false,
                  inPasswordSubmit: false,
                });
                // Automatically trigger the passkey ceremony
                this.performPasskeyAssertion(body.stateId, rawOpts);
                return;
              }
            } catch {}
          }
          this.setState({
            requireTotp: true,
            invalid: false,
            inPasswordSubmit: false,
          });
          return;
        }
        this.setState({
          invalid: true,
          inPasswordSubmit: false,
        });
      });
  };

  onNewPasswordSubmit = async (e: any) => {
    e.preventDefault();
    this.setState({
      inPasswordSubmit: true,
    });

    const payload: any = {
      email: this.state.email,
      password: this.state.password,
      organizationId: this.org?.id,
      newPassword: this.state.newPassword,
    };
    try {
      const res = await Ajax.postData("/auth/updatepw", payload, () => true);
      // No session is issued if a second factor is configured
      if (res.status === 204) {
        this.setState({
          invalid: false,
          inPasswordSubmit: false,
          showPasswordChangedModal: true,
        });
        return;
      }
      await this.onSuccessfulLogin(res.json);
    } catch {
      this.setState({
        invalid: true,
        inPasswordSubmit: false,
      });
    }
  };

  cancelPasswordLogin = (e: any) => {
    e.preventDefault();
    this.setState({
      requirePassword: false,
      providers: null,
      invalid: false,
    });
  };

  performPasskeyAssertion = async (stateId: string, rawOptions: any) => {
    this.setState({ inPasskeyLogin: true, invalid: false });
    try {
      const publicKeyOptions = prepareRequestOptions(rawOptions);
      const credential = await navigator.credentials.get({
        publicKey: publicKeyOptions,
      });
      if (!credential) {
        throw new Error("No credential returned");
      }
      const serialized = serializeAssertionResponse(
        credential as PublicKeyCredential,
      );
      // Submit password + passkey together
      const payload: any = {
        email: this.state.email,
        password: this.state.password,
        organizationId: this.org?.id,
        code: this.state.code,
        passkeyStateId: stateId,
        passkeyCredential: serialized,
      };
      const res = await Ajax.postData("/auth/login", payload, () => true);
      await this.onSuccessfulLogin(res.json);
      this.setState({ inPasskeyLogin: false });
    } catch (err: any) {
      // On passkey failure, offer TOTP fallback if available (spec §6.1)
      if (this.state.allowTotpFallback) {
        this.setState({
          inPasskeyLogin: false,
          requirePasskey: false,
          requireTotp: true,
          invalid: false,
        });
      } else {
        this.setState({
          invalid: true,
          inPasskeyLogin: false,
          requirePasskey: false,
        });
      }
    }
  };

  loginWithPasskey = async () => {
    if (!this.state.passkeyAvailable) return;
    this.setState({ inPasskeyLogin: true, invalid: false });
    try {
      const beginResponse = await Passkey.beginLogin(this.org?.id ?? "");
      const rawOpts =
        beginResponse.challenge?.publicKey ?? beginResponse.challenge;
      const publicKeyOptions = prepareRequestOptions(rawOpts);
      const credential = await navigator.credentials.get({
        publicKey: publicKeyOptions,
      });
      if (!credential) {
        throw new Error("No credential returned");
      }
      const serialized = serializeAssertionResponse(
        credential as PublicKeyCredential,
      );
      const res = await Passkey.finishLogin(beginResponse.stateId, serialized);
      await this.onSuccessfulLogin({ ...res, logoutUrl: "" });
      this.setState({ inPasskeyLogin: false, passkeyLoginFailed: false });
    } catch (err: any) {
      console.log("Passkey login failed", err);
      // NotAllowedError = user dismissed the browser passkey dialog — no error shown.
      const cancelled =
        err instanceof DOMException && err.name === "NotAllowedError";
      this.setState({
        inPasskeyLogin: false,
        passkeyLoginFailed: !cancelled,
      });
    }
  };

  getRedirectUrl = () => {
    // only allow relative redirect URLs to prevent (open) redirects
    const redirectUrl = this.props.router.query["redir"] as string;
    if (!redirectUrl || !Validation.isRelativeUrl(redirectUrl)) {
      return Navigation.PATH_PAGE_SEARCH;
    }

    // do not redirect to admin pages for non-admin users (to prevent "auto logout")
    if (
      Navigation.isAdminPath(redirectUrl) &&
      !RuntimeConfig.hasAnyPermission()
    ) {
      return Navigation.PATH_PAGE_SEARCH;
    }

    return redirectUrl;
  };

  renderAuthProviderButton = (provider: AuthProvider) => {
    return (
      <Button
        key={provider.id}
        variant="outline-primary"
        className="btn-auth-provider"
        onClick={() => this.useProvider(provider.id)}
        disabled={this.state.inAuthProviderLogin}
      >
        {this.state.inAuthProviderLogin ? (
          <Spinner animation="border" size="sm" />
        ) : (
          provider.name
        )}
      </Button>
    );
  };

  renderHeader = (subtitle?: React.ReactNode) => {
    return <AuthHeader title={this.org?.name} subtitle={subtitle} />;
  };

  renderSubmitButton = (label: string) => {
    return (
      <Button
        variant="primary"
        type="submit"
        className="login-submit"
        disabled={this.state.inPasswordSubmit}
      >
        {this.state.inPasswordSubmit ? (
          <Spinner animation="border" size="sm" />
        ) : (
          label
        )}
      </Button>
    );
  };

  renderPasswordVisibilityToggle = () => {
    return (
      <Button
        variant="outline-secondary"
        className="login-password-toggle"
        type="button"
        onClick={() =>
          this.setState({ showPassword: !this.state.showPassword })
        }
        aria-pressed={this.state.showPassword}
      >
        {this.state.showPassword ? (
          <IconEyeOff size={18} />
        ) : (
          <IconEye size={18} />
        )}
      </Button>
    );
  };

  useProvider = (providerId: string) => {
    this.setState({
      inAuthProviderLogin: true,
    });
    let target =
      Ajax.getBackendUrl() + Ajax.path`/auth/${providerId}/login/ui/`;
    const redir = this.props.router.query["redir"] as string;
    if (redir) {
      target += "?redir=" + encodeURIComponent(redir);
    }
    window.location.href = target;
  };

  render() {
    if (this.state.redirect != null) {
      this.props.router.push(this.state.redirect);
      return <></>;
    }
    if (Ajax.hasAccessToken()) {
      this.props.router.push(this.getRedirectUrl());
      return <></>;
    }

    if (this.state.loading) {
      return (
        <>
          <Loading />
        </>
      );
    }

    if (this.state.domainNotFound) {
      return (
        <div className="container-signin login-page">
          <Form className="form-signin login-card">
            <AuthHeader title="Domain not found." />
            <p className="login-text">
              Please make sure your domain name is set up correctly in
              Seatsurfing&#39;s settings.
            </p>
            <p className="login-text mb-0">
              If you believe this is an error, please contact support.
            </p>
          </Form>
        </div>
      );
    }

    if (this.state.providers != null && this.state.providers.length > 0) {
      const buttons = this.state.providers.map((provider) =>
        this.renderAuthProviderButton(provider),
      );
      let providerSelection: React.ReactNode = this.props.t("signinAsAt", {
        user: this.state.email,
        org: this.org?.name,
      });
      if (this.state.singleOrgMode) {
        providerSelection = this.props.t("loginSubtitle");
      }
      if (buttons.length === 0) {
        providerSelection = this.props.t("errorNoAuthProviders");
      }
      return (
        <div className="container-signin login-page">
          <Form className="form-signin login-card">
            {this.renderHeader(providerSelection)}
            <div className="login-provider-list">{buttons}</div>
            {!this.state.disablePasswordLogin && (
              <>
                <div className="login-divider">
                  <span>{this.props.t("or")}</span>
                </div>
                <Button
                  variant="link"
                  className="login-link w-100"
                  onClick={() => this.setState({ providers: null })}
                >
                  {this.props.t("loginUseUsernamePassword")}
                </Button>
              </>
            )}
          </Form>
          <CopyrightFooter />
        </div>
      );
    }

    if (this.state.disablePasswordLogin) {
      return (
        <div className="container-signin login-page">
          <Form className="form-signin login-card">
            {this.renderHeader()}
            <p className="text-body-secondary mb-0">
              Password Login is disabled, but no Auth Providers are configured.
              Please contact your administrator.
            </p>
          </Form>
        </div>
      );
    }

    return (
      <div className="container-signin login-page">
        {/* ------------------ */}
        {/* Passkey 2FA prompt */}
        {/* ------------------ */}

        <Form
          className="form-signin login-card"
          name="passkey-2fa"
          hidden={
            !this.state.requirePasskey || this.state.requirePasswordUpdate
          }
        >
          {this.renderHeader(this.props.t("passkeyRequired"))}
          <Button
            variant="primary"
            className="login-submit"
            onClick={() =>
              this.performPasskeyAssertion(
                this.state.passkeyStateId,
                this.state.passkeyOptions,
              )
            }
            disabled={this.state.inPasskeyLogin}
          >
            {this.state.inPasskeyLogin ? (
              <Spinner animation="border" size="sm" />
            ) : (
              <>
                <IconKey size={18} className="me-2" />
                {this.props.t("signInWithPasskey")}
              </>
            )}
          </Button>
          {this.state.allowTotpFallback && (
            <Button
              variant="link"
              className="login-link w-100 mt-2"
              onClick={() =>
                this.setState({ requirePasskey: false, requireTotp: true })
              }
              disabled={this.state.inPasskeyLogin}
            >
              {this.props.t("useTotpInstead")}
            </Button>
          )}
          {this.state.invalid && (
            <Alert variant="danger" className="login-alert">
              {this.props.t("errorUnknown")}
            </Alert>
          )}
        </Form>

        {/* -------- */}
        {/* TOTP 2FA */}
        {/* -------- */}

        <Form
          className="form-signin login-card"
          onSubmit={this.onPasswordSubmit}
          name="totp-login"
          hidden={!this.state.requireTotp}
        >
          {this.renderHeader(this.props.t("enterTotpCode"))}
          <Form.Group className="login-totp">
            <InputGroup>
              <TotpInput
                value={this.state.code}
                onChange={(value: string) =>
                  this.setState({ code: value, invalid: false })
                }
                onComplete={(value: string) => {
                  this.setState({ code: value, invalid: false }, () => {
                    this.onPasswordSubmit(new Event("submit") as any);
                  });
                }}
                disabled={this.state.inPasswordSubmit}
                invalid={this.state.invalid}
                hidden={!this.state.requireTotp}
                required={true}
              />
            </InputGroup>
          </Form.Group>
        </Form>

        {/* --------------- */}
        {/* Password update */}
        {/* --------------- */}

        <div
          className="form-signin login-card"
          hidden={
            this.state.requireTotp ||
            this.state.requirePasskey ||
            !this.state.requirePasswordUpdate
          }
        >
          {this.renderHeader(this.props.t("passwordUpdateInfo"))}
          <NewPasswordForm
            name="password-update"
            username={this.state.email}
            value={this.state.newPassword}
            onChange={(value) => this.setState({ newPassword: value })}
            onSubmit={this.onNewPasswordSubmit}
            loading={this.state.inPasswordSubmit}
            invalid={this.state.invalid}
            submitLabel={this.props.t("save")}
            visibilityToggle={true}
          >
            <Button
              variant="link"
              className="login-link w-100 mt-3"
              onClick={() =>
                this.setState({
                  requirePasswordUpdate: false,
                  email: "",
                  password: "",
                  newPassword: "",
                })
              }
            >
              {this.props.t("back")}
            </Button>
          </NewPasswordForm>
        </div>

        {/* -------------- */}
        {/* Standard login */}
        {/* -------------- */}

        <Form
          className="form-signin login-card"
          onSubmit={this.onPasswordSubmit}
          name="password-login"
          hidden={
            this.state.requireTotp ||
            this.state.requirePasskey ||
            this.state.requirePasswordUpdate
          }
        >
          {this.renderHeader(this.props.t("loginSubtitle"))}
          <Form.Group className="mb-3" controlId="loginEmail">
            <Form.Label>{this.props.t("emailAddress")}</Form.Label>
            <Form.Control
              type="email"
              autoComplete="username webauthn"
              readOnly={this.state.inPasswordSubmit}
              placeholder={this.props.t("emailPlaceholder")}
              value={this.state.email}
              onChange={(e: any) =>
                this.setState({
                  email: e.target.value,
                  invalid: false,
                  passkeyLoginFailed: false,
                })
              }
              required={true}
              isInvalid={this.state.invalid}
              autoFocus={true}
            />
          </Form.Group>
          <Form.Group className="mb-4" controlId="loginPassword">
            <div className="login-label-row">
              <Form.Label>{this.props.t("password")}</Form.Label>
              {this.org && (
                <Link href="/resetpw" className="login-forgot">
                  {this.props.t("forgotPassword")}
                </Link>
              )}
            </div>
            <InputGroup hasValidation>
              <Form.Control
                type={this.state.showPassword ? "text" : "password"}
                autoComplete="current-password"
                readOnly={this.state.inPasswordSubmit}
                value={this.state.password}
                onChange={(e: any) =>
                  this.setState({
                    password: e.target.value,
                    invalid: false,
                    passkeyLoginFailed: false,
                  })
                }
                required={true}
                isInvalid={this.state.invalid}
              />
              {this.renderPasswordVisibilityToggle()}
            </InputGroup>
          </Form.Group>
          {this.state.invalid && (
            <Alert variant="danger" className="login-alert">
              {this.props.t("errorLoginFailed")}
            </Alert>
          )}
          {this.renderSubmitButton(this.props.t("signin"))}
          {this.state.passkeyAvailable && (
            <>
              <div className="login-divider">
                <span>{this.props.t("or")}</span>
              </div>
              <Button
                variant="outline-secondary"
                className="login-passkey"
                onClick={this.loginWithPasskey}
                disabled={
                  this.state.inPasskeyLogin || this.state.inPasswordSubmit
                }
                type="button"
              >
                {this.state.inPasskeyLogin ? (
                  <Spinner animation="border" size="sm" />
                ) : (
                  <>
                    <IconKey size={18} className="me-2" />
                    {this.props.t("signInWithPasskey")}
                  </>
                )}
              </Button>
              {this.state.passkeyLoginFailed && (
                <Alert variant="danger" className="login-alert mt-3 mb-0">
                  {this.props.t("passkeyLoginFailed")}
                </Alert>
              )}
            </>
          )}
        </Form>
        <Modal
          show={this.state.showPasswordChangedModal}
          onHide={() => {}}
          backdrop="static"
          keyboard={false}
        >
          <Modal.Body>
            <p>{this.props.t("passwordChangedLoginAgain")}</p>
          </Modal.Body>
          <Modal.Footer>
            <Button
              variant="primary"
              onClick={() =>
                this.setState({
                  showPasswordChangedModal: false,
                  requirePasswordUpdate: false,
                  password: "",
                  newPassword: "",
                })
              }
            >
              {this.props.t("ok")}
            </Button>
          </Modal.Footer>
        </Modal>
        <CopyrightFooter />
      </div>
    );
  }
}

export default withTranslation(withReadyRouter(Login as any) as any);
