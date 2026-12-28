import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  InputGroup,
  Modal,
  Card,
  Badge,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  RefreshCw as IconRefresh,
  XCircle as IconReset,
  Calendar as IconCalendar,
  Check as IconCheck,
  User as IconUser,
  Key as IconKey,
  Shield as IconShield,
  Lock as IconLock,
  Clock as IconClock,
  Mail as IconPending,
  UserCheck as IconStatus,
  Unlock as IconUnlock,
  Cpu as IconServiceAccount,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Link from "next/link";
import Loading from "@/components/Loading";
import CopyToClipboardButton from "@/components/CopyToClipboardButton";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import RuntimeConfig from "@/components/RuntimeConfig";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import User from "@/types/User";
import OrgSettings from "@/types/Settings";
import Organization from "@/types/Organization";

import AuthProvider from "@/types/AuthProvider";
import ErrorText from "@/types/ErrorText";
import AjaxError from "@/util/AjaxError";
import Validation from "@/util/Validation";
import Formatting from "@/util/Formatting";
import RendererUtils from "@/util/RendererUtils";
import Role from "@/types/Role";
import { Permission, PermissionLevel } from "@/types/Permission";
import ConfirmModal from "@/components/ConfirmModal";

type PendingConfirmAction =
  "delete" | "resetPasskeys" | "resetTotp" | "revokeApiToken" | "unlock";

interface State {
  loading: boolean;
  saved: boolean;
  wasCreated: boolean;
  error: boolean;
  errorText: string;
  email: string;
  originalEmail: string;
  firstname: string;
  lastname: string;
  requirePassword: boolean;
  password: string;
  changePassword: boolean;
  authMethod: string; // one of User.AuthMethodPassword | User.AuthMethodProvider | User.AuthMethodInvitation
  authProviderId: string;
  resendInvitation: boolean;
  accountType: number;
  roleIds: string[];
  totpEnabled: boolean;
  hasPasskeys: boolean;
  enabled: boolean;
  banExpiry: Date | null;
  apiTokenConfigured: boolean;
  showApiTokenModal: boolean;
  generatedToken: string;
  lastActivity: Date | null;
  createdAt: Date | null;
  pendingConfirmAction: PendingConfirmAction | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class EditUser extends React.Component<Props, State> {
  entity: User = new User();
  authProviders: AuthProvider[] = [];
  usersMax: number = 0;
  usersCur: number = -1;
  roles: Role[] = [];
  // Auth settings of the person account, remembered while a service account type is selected
  savedPersonAuth: { authMethod: string } | null = null;

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      saved: false,
      wasCreated: false,
      error: false,
      errorText: "",
      email: "",
      originalEmail: "",
      firstname: "",
      lastname: "",
      requirePassword: false,
      password: "",
      changePassword: false,
      authMethod: RuntimeConfig.INFOS.disablePasswordLogin
        ? User.AuthMethodProvider
        : User.AuthMethodPassword,
      authProviderId: "",
      resendInvitation: false,
      accountType: User.AccountTypePerson,
      roleIds: [],
      totpEnabled: false,
      hasPasskeys: false,
      enabled: true,
      banExpiry: null,
      apiTokenConfigured: false,
      showApiTokenModal: false,
      generatedToken: "",
      lastActivity: null,
      createdAt: null,
      pendingConfirmAction: null,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  sameRoleIds = (a: string[], b: string[]): boolean => {
    return (
      a.length === b.length && [...a].sort().join() === [...b].sort().join()
    );
  };

  toggleRole = (roleId: string, assigned: boolean) => {
    this.setState((state) => ({
      roleIds: assigned
        ? [...state.roleIds, roleId]
        : state.roleIds.filter((id) => id !== roleId),
    }));
  };

  isServiceAccount = (accountType: number) => {
    return (
      accountType === User.AccountTypeServiceAccountRO ||
      accountType === User.AccountTypeServiceAccountRW
    );
  };

  isOwnUser = () => {
    return !!this.entity.id && RuntimeConfig.INFOS.userId === this.entity.id;
  };

  // Accounts holding access beyond the caller's own can only be viewed.
  isReadOnly = () => {
    return !!this.entity.id && !this.entity.canManage;
  };

  loadData = async () => {
    const { id } = this.props.router.query;
    const [noUserLimit, usersCur, authProviders, roles] = await Promise.all([
      OrgSettings.getOne(Organization.PREF_FEATURE_NO_USER_LIMIT),
      User.getCount(),
      AuthProvider.listPublicForOrg(RuntimeConfig.INFOS.organizationId),
      RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Read)
        ? Role.list()
        : Promise.resolve([] as Role[]),
    ]);
    this.usersMax = noUserLimit === "1" ? 1000000 : 10;
    this.usersCur = usersCur;
    this.authProviders = authProviders;
    this.roles = roles;
    if (id && typeof id === "string" && id !== "add") {
      const user = await User.get(id);
      this.entity = user;
      // Determine auth method from user data
      let authMethod = User.AuthMethodPassword;
      if (user.passwordPending) {
        authMethod = User.AuthMethodInvitation;
      } else if (user.authProviderId) {
        authMethod = User.AuthMethodProvider;
      }
      let apiTokenConfigured = false;
      if (this.isServiceAccount(user.accountType)) {
        try {
          apiTokenConfigured = await User.getApiTokenStatus(user.id);
        } catch {
          apiTokenConfigured = false;
        }
      }
      this.setState({
        email: user.email,
        originalEmail: user.email,
        firstname: user.firstname,
        lastname: user.lastname,
        requirePassword: user.requirePassword,
        authMethod,
        authProviderId: user.authProviderId || "",
        accountType: user.accountType,
        roleIds: user.roleIds,
        totpEnabled: user.totpEnabled,
        hasPasskeys: user.hasPasskeys,
        enabled: !user.disabled,
        banExpiry: user.banExpiry,
        apiTokenConfigured,
        lastActivity: user.lastActivity,
        createdAt: user.createdAt,
      });
    }
    this.setState({ loading: false });
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    this.setState({
      error: false,
      saved: false,
    });
    const isNewUser = !this.entity.id;
    this.entity.email = this.state.email;
    const isServiceAccount = this.isServiceAccount(this.state.accountType);
    this.entity.firstname = isServiceAccount ? "" : this.state.firstname;
    this.entity.lastname = isServiceAccount ? "" : this.state.lastname;
    this.entity.accountType = this.state.accountType;

    // Set authentication fields based on selected auth method
    if (this.state.authMethod === User.AuthMethodInvitation) {
      // Only send invitation if email changed or explicitly requested
      const emailChanged = this.state.email !== this.state.originalEmail;
      // Invitations set a password, which is pointless if password login is disabled
      this.entity.sendInvitation =
        !RuntimeConfig.INFOS.disablePasswordLogin &&
        (isNewUser || emailChanged || this.state.resendInvitation);
      this.entity.password = "";
      this.entity.authProviderId = "";
    } else if (this.state.authMethod === User.AuthMethodProvider) {
      this.entity.sendInvitation = false;
      this.entity.password = "";
      this.entity.authProviderId = this.state.authProviderId;
    } else {
      // password method
      this.entity.sendInvitation = false;
      this.entity.authProviderId = "";
      if (this.state.changePassword || isNewUser) {
        this.entity.password = this.state.password;
      } else {
        this.entity.password = "";
      }
    }

    // Only send the account status if it was changed here, so a form which was
    // loaded earlier can't re-enable an account disabled in the meantime
    this.entity.changeDisabled =
      !isNewUser && this.state.enabled === this.entity.disabled
        ? !this.state.enabled
        : null;

    try {
      await this.entity.save();
      this.entity.changeDisabled = null;
      if (
        RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Admin) &&
        !this.sameRoleIds(this.entity.roleIds, this.state.roleIds)
      ) {
        await Role.setRoleIdsForUser(this.entity.id, this.state.roleIds);
        this.entity.roleIds = this.state.roleIds;
      }
      // The invitation status is decided by the server, e.g. an invitation
      // is pending once sent and resolved once a password is set
      const saved = await User.get(this.entity.id);
      this.entity.passwordPending = saved.passwordPending;
      this.entity.createdAt = saved.createdAt;
      this.entity.disabled = saved.disabled;
      if (isNewUser) {
        this.props.router.replace(
          `/admin/users/${encodeURIComponent(this.entity.id)}`,
        );
      }
      this.setState({
        saved: true,
        wasCreated: isNewUser,
        createdAt: saved.createdAt,
        enabled: !saved.disabled,
        banExpiry: saved.banExpiry,
        resendInvitation: false,
        // Keep a service account's generated password visible for copying
        changePassword: false,
        password: this.isServiceAccount(this.state.accountType)
          ? this.state.password
          : "",
        originalEmail: this.entity.email, // don't (re)send invitation mails on second save
      });
    } catch (e) {
      let code: number = 0;
      if (e instanceof AjaxError) {
        code = e.appErrorCode;
      }
      this.setState({
        error: true,
        errorText: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorSave"),
      });
    }
  };

  generatePassword = () => {
    const password = Validation.generatePassword();
    this.setState({ password, changePassword: true });
  };

  changeAccountType = (accountType: number) => {
    const wasServiceAccount = this.isServiceAccount(this.state.accountType);
    const isServiceAccount = this.isServiceAccount(accountType);
    let authMethod = this.state.authMethod;
    let changePassword = this.state.changePassword;
    if (isServiceAccount && !wasServiceAccount) {
      this.savedPersonAuth = { authMethod };
      authMethod = User.AuthMethodPassword;
      changePassword = true;
    } else if (!isServiceAccount && wasServiceAccount) {
      // The password field is cleared below, so nothing is left to change
      changePassword = false;
      if (this.savedPersonAuth) {
        ({ authMethod } = this.savedPersonAuth);
        this.savedPersonAuth = null;
      } else if (RuntimeConfig.INFOS.disablePasswordLogin) {
        authMethod = User.AuthMethodProvider;
      }
    }
    this.setState({
      accountType,
      changePassword,
      authMethod,
      // Don't carry a generated service account password over to a person
      password:
        !isServiceAccount && wasServiceAccount ? "" : this.state.password,
    });
    if (isServiceAccount && !wasServiceAccount) {
      this.generatePassword();
    }
  };

  generateApiToken = async () => {
    const token = await User.generateApiToken(this.entity.id);
    this.setState({
      apiTokenConfigured: true,
      showApiTokenModal: true,
      generatedToken: token,
    });
  };

  confirmPendingAction = async () => {
    const action = this.state.pendingConfirmAction;
    this.setState({ pendingConfirmAction: null });
    switch (action) {
      case "delete":
        await this.entity.delete();
        this.props.router.push("/admin/users");
        break;
      case "unlock":
        await User.adminUnlock(this.entity.id);
        this.setState({ banExpiry: null });
        break;
      case "resetPasskeys":
        await User.adminResetPasskeys(this.entity.id);
        this.setState({ hasPasskeys: false });
        break;
      case "resetTotp":
        await User.adminResetTotp(this.entity.id);
        this.setState({ totpEnabled: false });
        break;
      case "revokeApiToken":
        await User.revokeApiToken(this.entity.id);
        this.setState({ apiTokenConfigured: false });
        break;
    }
  };

  getPendingConfirmMessage = () => {
    switch (this.state.pendingConfirmAction) {
      case "delete":
        return this.props.t("confirmDeleteUser");
      case "unlock":
        return this.props.t("confirmUnlockUser");
      case "resetPasskeys":
        return this.props.t("confirmResetPasskeys");
      case "resetTotp":
        return this.props.t("confirmResetTotp");
      case "revokeApiToken":
        return this.props.t("confirmRevokeApiToken");
      default:
        return "";
    }
  };

  getAuthMethodName = (): string => {
    let name = RendererUtils.authMethodName(
      this.state.authMethod,
      this.props.t,
    );
    if (this.state.authMethod === User.AuthMethodProvider) {
      const provider = this.authProviders.find(
        (p) => p.id === this.state.authProviderId,
      );
      if (provider) {
        name += ` (${provider.name})`;
      }
    }
    return name;
  };

  renderSectionTitle = (Icon: React.ElementType, label: string) => {
    return (
      <h2 className="admin-users-section-title">
        <Icon className="feather" />
        {label}
      </h2>
    );
  };

  renderAccountTypeField = () => {
    const t = this.props.t;
    const canManageServiceAccounts = RuntimeConfig.hasPermission(
      Permission.ServiceAccounts,
      PermissionLevel.Admin,
    );
    const isNewUser = !this.entity.id;
    const isServiceAccount = this.isServiceAccount(this.entity.accountType);
    if (
      canManageServiceAccounts &&
      (isNewUser || (isServiceAccount && !this.isOwnUser()))
    ) {
      return (
        <Form.Select
          id="accountType"
          value={this.state.accountType}
          onChange={(e: any) =>
            this.changeAccountType(parseInt(e.target.value))
          }
          required={true}
        >
          {isNewUser && (
            <option value={User.AccountTypePerson}>{t("roleUser")}</option>
          )}
          <option value={User.AccountTypeServiceAccountRO}>
            {t("roleServiceAccountRO")}
          </option>
          <option value={User.AccountTypeServiceAccountRW}>
            {t("roleServiceAccountRW")}
          </option>
        </Form.Select>
      );
    }
    return (
      <Form.Control
        id="accountType"
        disabled={true}
        value={RendererUtils.accountTypeName(this.state.accountType, t)}
      />
    );
  };

  renderAccountSection = () => {
    const t = this.props.t;
    const isServiceAccount = this.isServiceAccount(this.state.accountType);
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconUser, t("account"))}
        <Row className="g-3">
          <Col md="6">
            <Form.Label htmlFor="accountType">{t("accountType")}</Form.Label>
            {this.renderAccountTypeField()}
          </Col>
          {!isServiceAccount && (
            <Col md="6">
              <Form.Label htmlFor="email">{t("emailAddress")}</Form.Label>
              <InputGroup>
                <Form.Control
                  id="email"
                  type="email"
                  placeholder="some@domain.com"
                  value={this.state.email}
                  onChange={(e: any) =>
                    this.setState({ email: e.target.value })
                  }
                  required={true}
                  pattern={Validation.EMAIL_PATTERN}
                  readOnly={this.isOwnUser()}
                />
                <CopyToClipboardButton text={this.state.email} />
              </InputGroup>
            </Col>
          )}
          {/* A person's username is their email address; only service
              accounts have a separate one */}
          {isServiceAccount && (
            <Col md="6">
              <Form.Label htmlFor="username">{t("username")}</Form.Label>
              <InputGroup>
                <Form.Control
                  id="username"
                  type="text"
                  value={this.state.email}
                  onChange={(e: any) =>
                    this.setState({ email: e.target.value })
                  }
                  required={true}
                  pattern={Validation.SERVICE_ACCOUNT_USERNAME_PATTERN}
                />
                <CopyToClipboardButton text={this.state.email} />
              </InputGroup>
            </Col>
          )}
          {!isServiceAccount && (
            <Col md="6">
              <Form.Label htmlFor="firstname">{t("firstname")}</Form.Label>
              <Form.Control
                id="firstname"
                type="text"
                value={this.state.firstname}
                onChange={(e: any) =>
                  this.setState({ firstname: e.target.value })
                }
                required={true}
                minLength={2}
                maxLength={64}
                pattern={Validation.HUMAN_NAME_PATTERN}
                title={t("nameRequirements")}
              />
            </Col>
          )}
          {!isServiceAccount && (
            <Col md="6">
              <Form.Label htmlFor="lastname">{t("lastname")}</Form.Label>
              <Form.Control
                id="lastname"
                type="text"
                value={this.state.lastname}
                onChange={(e: any) =>
                  this.setState({ lastname: e.target.value })
                }
                required={true}
                minLength={2}
                maxLength={64}
                pattern={Validation.HUMAN_NAME_PATTERN}
                title={t("nameRequirements")}
              />
            </Col>
          )}
        </Row>
      </div>
    );
  };

  renderRolesSection = () => {
    const t = this.props.t;
    if (!RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Read)) {
      return <></>;
    }
    const canAssign =
      !this.isOwnUser() &&
      RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Admin);
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconShield, t("roles"))}
        {this.roles.length === 0 ? (
          <Form.Text className="text-muted">{t("noRolesDefined")}</Form.Text>
        ) : (
          <div
            className="admin-users-role-list"
            role="group"
            aria-label={t("roles")}
          >
            {this.roles.map((role) => (
              <Form.Check
                key={role.id}
                type="checkbox"
                id={"role-" + role.id}
                label={
                  <>
                    {role.name}
                    {role.system && (
                      <Badge
                        bg="secondary-subtle"
                        text="secondary-emphasis"
                        className="ms-2"
                      >
                        {t("systemRole")}
                      </Badge>
                    )}
                  </>
                }
                checked={this.state.roleIds.includes(role.id)}
                disabled={!canAssign}
                onChange={(e: any) =>
                  this.toggleRole(role.id, e.target.checked)
                }
              />
            ))}
          </div>
        )}
      </div>
    );
  };

  renderAuthMethodField = () => {
    const t = this.props.t;
    if (this.isOwnUser()) {
      // Read-only when editing your own account
      return (
        <>
          <Form.Label htmlFor="authMethod">{t("authMethod")}</Form.Label>
          <Form.Control
            id="authMethod"
            plaintext={true}
            readOnly={true}
            value={this.getAuthMethodName()}
          />
        </>
      );
    }
    const disablePasswordLogin = RuntimeConfig.INFOS.disablePasswordLogin;
    const option = (id: string, method: string, label: string) => (
      <Form.Check
        type="radio"
        id={id}
        name="authMethod"
        className="admin-users-auth-option"
        label={label}
        checked={this.state.authMethod === method}
        onChange={() => this.setState({ authMethod: method })}
      />
    );
    return (
      <div role="radiogroup" aria-label={t("authMethod")}>
        {disablePasswordLogin && this.authProviders.length === 0 && (
          <Alert variant="warning">{t("authProviderRequiredHint")}</Alert>
        )}
        <div className="admin-users-auth-options">
          {!disablePasswordLogin &&
            option(
              "auth-method-password",
              User.AuthMethodPassword,
              t("authMethodPassword"),
            )}
          {this.authProviders.length > 0 &&
            option(
              "auth-method-provider",
              User.AuthMethodProvider,
              t("authMethodProvider"),
            )}
          {!disablePasswordLogin &&
            option(
              "auth-method-invitation",
              User.AuthMethodInvitation,
              t("authMethodInvitation"),
            )}
        </div>
      </div>
    );
  };

  renderPasswordField = () => {
    const t = this.props.t;
    const isServiceAccount = this.isServiceAccount(this.state.accountType);
    const isPasswordMethod = this.state.authMethod === User.AuthMethodPassword;
    if (this.isOwnUser()) {
      return <></>;
    }
    if (
      !isServiceAccount &&
      (RuntimeConfig.INFOS.disablePasswordLogin || !isPasswordMethod)
    ) {
      return <></>;
    }
    const isNew = !this.entity.id;
    // For existing people the password is only changed if a new one is entered
    const isOptional = !isServiceAccount && !isNew;
    return (
      <Col md="9">
        <Form.Label htmlFor="password">
          {t(isOptional ? "newPassword" : "password")}
        </Form.Label>
        <InputGroup>
          <Form.Control
            id="password"
            type={isServiceAccount ? "text" : "password"}
            autoComplete="new-password"
            value={this.state.password}
            onChange={(e: any) =>
              this.setState({
                password: e.target.value,
                changePassword: isOptional
                  ? e.target.value !== ""
                  : this.state.changePassword,
              })
            }
            required={!isOptional}
            disabled={isServiceAccount}
            minLength={
              isServiceAccount
                ? Validation.PASSWORD_MIN_LENGTH_SA
                : Validation.PASSWORD_MIN_LENGTH
            }
            pattern={Validation.PASSWORD_PATTERN}
            title={t("passwordRequirements")}
          />
          {isServiceAccount && (
            <>
              <Button
                onClick={() => this.generatePassword()}
                variant="outline-secondary"
                aria-label={t("generatePassword")}
                title={t("generatePassword")}
              >
                <IconRefresh className="feather" />
              </Button>
              <CopyToClipboardButton text={this.state.password} />
            </>
          )}
        </InputGroup>
      </Col>
    );
  };

  renderAuthSection = () => {
    const t = this.props.t;
    const isServiceAccount = this.isServiceAccount(this.state.accountType);
    const isOwnUser = this.isOwnUser();
    const isExisting = !!this.entity.id;
    const disablePasswordLogin = RuntimeConfig.INFOS.disablePasswordLogin;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconKey, t("authMethod"))}
        <Row className="g-3">
          {!isServiceAccount && (
            <Col xs="12">{this.renderAuthMethodField()}</Col>
          )}
          {!isOwnUser &&
            !isServiceAccount &&
            this.state.authMethod === User.AuthMethodProvider && (
              <Col md="6">
                <Form.Label htmlFor="authProvider">
                  {t("chooseAuthProvider")}
                </Form.Label>
                <Form.Select
                  id="authProvider"
                  value={this.state.authProviderId}
                  onChange={(e: any) =>
                    this.setState({ authProviderId: e.target.value })
                  }
                  required={true}
                >
                  <option value="">{t("pleaseSelect")}</option>
                  {this.authProviders.map((provider) => (
                    <option key={provider.id} value={provider.id}>
                      {provider.name}
                    </option>
                  ))}
                </Form.Select>
              </Col>
            )}
          {!isOwnUser &&
            !isServiceAccount &&
            isExisting &&
            this.state.authMethod === User.AuthMethodInvitation &&
            !disablePasswordLogin && (
              <Col xs="12">
                <Form.Check
                  type="switch"
                  id="check-resendInvitation"
                  label={t("resendInvitation")}
                  checked={this.state.resendInvitation}
                  onChange={(e: any) =>
                    this.setState({ resendInvitation: e.target.checked })
                  }
                />
              </Col>
            )}
          {this.renderPasswordField()}
        </Row>
      </div>
    );
  };

  renderStatusSection = () => {
    const t = this.props.t;
    if (!this.entity.id) {
      return <></>;
    }
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconStatus, t("accountStatus"))}
        <Form.Check
          type="switch"
          id="check-enabled"
          label={t("accountEnabled")}
          checked={this.state.enabled}
          disabled={this.isOwnUser()}
          onChange={(e: any) => this.setState({ enabled: e.target.checked })}
        />
        <Form.Text className="text-muted">{t("accountEnabledHint")}</Form.Text>
        {this.state.banExpiry && (
          <div className="admin-users-security-row">
            <div>
              <div className="fw-medium">{t("accountLocked")}</div>
              <span className="small text-body-secondary">
                {t("accountLockedUntil")}{" "}
                {Formatting.getFormatterShort(true).format(
                  this.state.banExpiry,
                )}
              </span>
            </div>
            <Button
              size="sm"
              variant="outline-danger"
              onClick={() => this.setState({ pendingConfirmAction: "unlock" })}
            >
              <IconUnlock className="feather" /> {t("unlockAccount")}
            </Button>
          </div>
        )}
      </div>
    );
  };

  renderSecuritySection = () => {
    const t = this.props.t;
    if (!this.entity.id) {
      return <></>;
    }
    if (this.isServiceAccount(this.state.accountType)) {
      return (
        <div className="admin-booking-section">
          {this.renderSectionTitle(IconLock, t("security"))}
          <div className="admin-users-security-row">
            <div>
              <div className="fw-medium">{t("apiToken")}</div>
              <Badge
                bg={
                  this.state.apiTokenConfigured
                    ? "success-subtle"
                    : "secondary-subtle"
                }
                text={
                  this.state.apiTokenConfigured
                    ? "success-emphasis"
                    : "secondary-emphasis"
                }
              >
                {this.state.apiTokenConfigured
                  ? t("apiTokenConfigured")
                  : t("apiTokenNotConfigured")}
              </Badge>
            </div>
            <div className="d-flex gap-2">
              <Button
                size="sm"
                variant="outline-secondary"
                onClick={this.generateApiToken}
              >
                {t("generateApiToken")}
              </Button>
              {this.state.apiTokenConfigured && (
                <Button
                  size="sm"
                  variant="outline-danger"
                  onClick={() =>
                    this.setState({ pendingConfirmAction: "revokeApiToken" })
                  }
                >
                  {t("revokeApiToken")}
                </Button>
              )}
            </div>
          </div>
        </div>
      );
    }
    const factor = (
      label: string,
      enabled: boolean,
      resetLabel: string,
      action: PendingConfirmAction,
    ) => (
      <div className="admin-users-security-row">
        <div>
          <div className="fw-medium">{label}</div>
          <Badge
            bg={enabled ? "success-subtle" : "secondary-subtle"}
            text={enabled ? "success-emphasis" : "secondary-emphasis"}
          >
            {enabled ? t("enabled") : t("disabled")}
          </Badge>
        </div>
        {enabled && (
          <Button
            size="sm"
            variant="outline-danger"
            onClick={() => this.setState({ pendingConfirmAction: action })}
          >
            <IconReset className="feather" /> {resetLabel}
          </Button>
        )}
      </div>
    );
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconLock, t("secondFactor"))}
        {factor(t("totp"), this.state.totpEnabled, t("resetTotp"), "resetTotp")}
        {factor(
          t("passkeys"),
          this.state.hasPasskeys,
          t("resetPasskeys"),
          "resetPasskeys",
        )}
      </div>
    );
  };

  renderSummaryItem = (
    Icon: React.ElementType,
    label: string,
    value: React.ReactNode,
  ) => {
    return (
      <div className="admin-booking-summary-item">
        <Icon className="feather" />
        <div className="flex-grow-1 min-w-0">
          <dt>{label}</dt>
          <dd>{value}</dd>
        </div>
      </div>
    );
  };

  renderSummary = () => {
    const t = this.props.t;
    const isServiceAccount = this.isServiceAccount(this.state.accountType);
    const name = isServiceAccount
      ? ""
      : RendererUtils.fullname(this.state.firstname, this.state.lastname);
    const roleNames = this.roles
      .filter((role) => this.state.roleIds.includes(role.id))
      .map((role) => role.name);
    const isNew = !this.entity.id;
    return (
      <Card
        className={
          "admin-booking-card admin-booking-summary" +
          (isNew && !name && !this.state.email
            ? " admin-booking-summary-pending"
            : "")
        }
      >
        <Card.Body>
          <div className="admin-users-summary-head">
            {isServiceAccount ? (
              <span
                className="admin-users-avatar admin-users-avatar-lg admin-users-avatar-service"
                aria-hidden={true}
              >
                <IconServiceAccount className="feather" />
              </span>
            ) : (
              <span
                className="admin-users-avatar admin-users-avatar-lg"
                aria-hidden={true}
              >
                {RendererUtils.initials(
                  this.state.firstname,
                  this.state.lastname,
                  this.state.email,
                ) || <IconUser className="feather" />}
              </span>
            )}
            <div className="admin-users-summary-name">
              {name || this.state.email || t(isNew ? "newUser" : "editUser")}
            </div>
            {name && this.state.email && !isServiceAccount && (
              <span className="small text-body-secondary">
                {this.state.email}
              </span>
            )}
            <div className="admin-bookings-badges">
              {this.entity.disabled && (
                <Badge bg="danger-subtle" text="danger-emphasis">
                  {t("disabled")}
                </Badge>
              )}
              {this.state.banExpiry && (
                <Badge bg="warning-subtle" text="warning-emphasis">
                  {t("accountLocked")}
                </Badge>
              )}
              {this.entity.passwordPending && (
                <Badge bg="warning-subtle" text="warning-emphasis">
                  <IconPending className="feather admin-bookings-badge-icon" />{" "}
                  {t("passwordPending")}
                </Badge>
              )}
              {(this.state.totpEnabled || this.state.hasPasskeys) && (
                <Badge bg="success-subtle" text="success-emphasis">
                  <IconLock className="feather admin-bookings-badge-icon" />{" "}
                  {t("secondFactor")}
                </Badge>
              )}
            </div>
          </div>
          <dl className="admin-booking-summary-list">
            {!isServiceAccount &&
              this.renderSummaryItem(
                IconKey,
                t("authMethod"),
                this.getAuthMethodName(),
              )}
            {RuntimeConfig.hasPermission(
              Permission.Roles,
              PermissionLevel.Read,
            ) &&
              this.renderSummaryItem(
                IconShield,
                t("roles"),
                roleNames.length > 0 ? (
                  <div className="admin-users-roles mt-1">
                    {roleNames.map((role) => (
                      <Badge
                        key={role}
                        bg="primary-subtle"
                        text="primary-emphasis"
                      >
                        {role}
                      </Badge>
                    ))}
                  </div>
                ) : (
                  <span className="text-body-secondary">–</span>
                ),
              )}
            {!isNew &&
              this.renderSummaryItem(
                IconClock,
                t("lastActivity"),
                this.state.lastActivity ? (
                  Formatting.getFormatterShort(true).format(
                    this.state.lastActivity,
                  )
                ) : (
                  <span className="text-body-secondary">{t("never")}</span>
                ),
              )}
            {!isNew &&
              this.renderSummaryItem(
                IconCalendar,
                t("createdAt"),
                this.state.createdAt ? (
                  Formatting.getFormatterShort(true).format(
                    this.state.createdAt,
                  )
                ) : (
                  <span className="text-body-secondary">{t("unknown")}</span>
                ),
              )}
          </dl>
        </Card.Body>
      </Card>
    );
  };

  renderNotices = () => {
    const t = this.props.t;
    return (
      <>
        {this.state.error && (
          <Alert
            variant="danger"
            dismissible
            onClose={() => this.setState({ error: false })}
          >
            {this.state.errorText}
          </Alert>
        )}
        {this.isOwnUser() && (
          <Alert variant="info">{t("selfEditRestrictedFields")}</Alert>
        )}
        {this.isReadOnly() && (
          <Alert variant="warning">{t("userHigherPrivilegesReadOnly")}</Alert>
        )}
      </>
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    const backButton = (
      <Link href="/admin/users" className="btn btn-sm btn-outline-secondary">
        <IconBack className="feather" /> {t("back")}
      </Link>
    );
    if (this.state.loading) {
      return backButton;
    }
    const isExisting = !!this.entity.id;
    const showCalendar =
      isExisting &&
      !this.isServiceAccount(this.entity.accountType) &&
      RuntimeConfig.hasPermission(Permission.Bookings, PermissionLevel.Read);
    const editable = !this.isReadOnly();
    return (
      <>
        {backButton}
        {showCalendar && (
          <Link
            href={`/admin/users/${this.entity.id}/calendar`}
            className="btn btn-sm btn-outline-secondary"
          >
            <IconCalendar className="feather" /> {t("bookingCalendar")}
          </Link>
        )}
        {isExisting && editable && (
          <Button
            className="btn-sm"
            variant="outline-danger"
            onClick={() => this.setState({ pendingConfirmAction: "delete" })}
            disabled={this.isOwnUser()}
          >
            <IconDelete className="feather" /> {t("delete")}
          </Button>
        )}
        {editable && (
          <Button
            className="btn-sm"
            variant="primary"
            type="submit"
            form="form"
          >
            <IconSave className="feather" /> {t("save")}
          </Button>
        )}
      </>
    );
  };

  render() {
    const t = this.props.t;
    const headline = t(
      !this.state.loading && !this.entity.id ? "newUser" : "editUser",
    );

    if (this.state.loading) {
      return (
        <FullLayout headline={headline} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    if (this.usersCur >= this.usersMax && !this.entity.id) {
      return (
        <FullLayout headline={headline} buttons={this.renderButtons()}>
          <Alert variant="warning">{t("errorSubscriptionLimit")}</Alert>
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        {this.renderNotices()}
        <Row className="g-3">
          <Col lg="8">
            <Card className="admin-booking-card">
              <Card.Body>
                <Form onSubmit={this.onSubmit} id="form">
                  <fieldset disabled={this.isReadOnly()}>
                    {this.renderAccountSection()}
                    {this.renderRolesSection()}
                    {this.renderAuthSection()}
                    {this.renderSecuritySection()}
                    {this.renderStatusSection()}
                  </fieldset>
                </Form>
              </Card.Body>
            </Card>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>

        <Modal
          show={this.state.showApiTokenModal}
          onHide={() =>
            this.setState({ showApiTokenModal: false, generatedToken: "" })
          }
        >
          <Modal.Header closeButton>
            <Modal.Title>{t("apiToken")}</Modal.Title>
          </Modal.Header>
          <Modal.Body>
            <Alert variant="warning">{t("apiTokenOnceWarning")}</Alert>
            <InputGroup>
              <Form.Control
                type="text"
                readOnly
                value={this.state.generatedToken}
              />
              <CopyToClipboardButton text={this.state.generatedToken} />
            </InputGroup>
          </Modal.Body>
          <Modal.Footer>
            <Button
              variant="secondary"
              onClick={() =>
                this.setState({ showApiTokenModal: false, generatedToken: "" })
              }
            >
              {t("close")}
            </Button>
          </Modal.Footer>
        </Modal>

        <ConfirmModal
          show={this.state.pendingConfirmAction !== null}
          message={this.getPendingConfirmMessage()}
          onCancel={() => this.setState({ pendingConfirmAction: null })}
          onConfirm={this.confirmPendingAction}
        />

        <ToastContainer
          position="bottom-end"
          containerPosition="fixed"
          className="p-3"
        >
          <Toast
            show={this.state.saved}
            onClose={() => this.setState({ saved: false })}
            delay={3000}
            autohide
            bg="success"
          >
            <Toast.Body className="text-white d-flex align-items-center gap-2">
              <IconCheck className="feather" />
              {t(this.state.wasCreated ? "entryCreated" : "entryUpdated")}
            </Toast.Body>
          </Toast>
        </ToastContainer>
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      EditUser as any,
      Permission.Users,
      PermissionLevel.Read,
    ) as any,
  ),
);
