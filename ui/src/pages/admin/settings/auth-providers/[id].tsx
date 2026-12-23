import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  InputGroup,
  Card,
  Badge,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Edit2 as IconEdit,
  Loader as IconLoad,
  Check as IconCheck,
  Info as IconInfo,
  Link as IconLink,
  Key as IconKey,
  User as IconUser,
  Users as IconUsers,
  LogIn as IconLogIn,
  LogOut as IconLogOut,
  Shield as IconShield,
  Lock as IconLock,
  Plus as IconPlus,
  X as IconX,
  CornerDownLeft as IconCornerDownLeft,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import AuthProvider, { AuthProviderMapping } from "@/types/AuthProvider";
import Role from "@/types/Role";
import Group from "@/types/Group";
import ErrorText from "@/types/ErrorText";
import AjaxError from "@/util/AjaxError";
import RendererUtils from "@/util/RendererUtils";
import UrlInput from "@/components/form/UrlInput";
import ConfirmModal from "@/components/ConfirmModal";
import CopyToClipboardButton from "@/components/CopyToClipboardButton";

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  wasCreated: boolean;
  goBack: boolean;
  error: boolean;
  errorText: string;
  name: string;
  providerType: number;
  authUrl: string;
  tokenUrl: string;
  authStyle: number;
  scopes: string;
  userInfoUrl: string;
  userInfoEmailField: string;
  userInfoFirstnameField: string;
  userInfoLastnameField: string;
  userInfoGroupsField: string;
  allowUnverifiedEmail: boolean;
  mappings: AuthProviderMapping[];
  roles: Role[];
  groups: Group[];
  clientId: string;
  clientSecret: string;
  clientSecretEditing: boolean;
  logoutUrl: string;
  profilePageUrl: string;
  readOnly: boolean;
  showDeleteConfirm: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class EditAuthProvider extends React.Component<Props, State> {
  entity: AuthProvider = new AuthProvider();
  // Mappings as last loaded from / saved to the server, serialized, so that
  // submitting the form only rewrites them when they were actually changed.
  savedMappings: string = "[]";
  savedTokenUrl: string = "";

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      wasCreated: false,
      goBack: false,
      error: false,
      errorText: "",
      name: "",
      providerType: 0,
      authUrl: "",
      tokenUrl: "",
      authStyle: 0,
      scopes: "",
      userInfoUrl: "",
      userInfoEmailField: "",
      userInfoFirstnameField: "",
      userInfoLastnameField: "",
      userInfoGroupsField: "",
      allowUnverifiedEmail: false,
      mappings: [],
      roles: [],
      groups: [],
      clientId: "",
      clientSecret: "",
      clientSecretEditing: true,
      logoutUrl: "",
      profilePageUrl: "",
      readOnly: false,
      showDeleteConfirm: false,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  loadData = async () => {
    const { id } = this.props.router.query;
    if (id && typeof id === "string" && id !== "add") {
      try {
        const authProvider = await AuthProvider.get(id);
        this.entity = authProvider;
        const mappings = await AuthProviderMapping.list(authProvider.id).catch(
          () => [],
        );
        this.savedMappings = this.serializeMappings(mappings);
        this.savedTokenUrl = authProvider.tokenUrl;
        // Only fetch what the user may read; a 403 here would trigger the
        // global "forbidden" modal.
        const roles = RuntimeConfig.hasPermission(
          Permission.Roles,
          PermissionLevel.Read,
        )
          ? await Role.list().catch(() => [])
          : [];
        const groups = RuntimeConfig.hasPermission(
          Permission.Groups,
          PermissionLevel.Read,
        )
          ? await Group.list().catch(() => [])
          : [];
        this.setState({
          name: authProvider.name,
          providerType: authProvider.providerType,
          authUrl: authProvider.authUrl,
          tokenUrl: authProvider.tokenUrl,
          authStyle: authProvider.authStyle,
          scopes: authProvider.scopes,
          userInfoUrl: authProvider.userInfoUrl,
          userInfoEmailField: authProvider.userInfoEmailField,
          userInfoFirstnameField: authProvider.userInfoFirstnameField,
          userInfoLastnameField: authProvider.userInfoLastnameField,
          userInfoGroupsField: authProvider.userInfoGroupsField,
          allowUnverifiedEmail: authProvider.allowUnverifiedEmail,
          mappings,
          roles,
          groups,
          clientId: authProvider.clientId,
          clientSecret: authProvider.clientSecret,
          clientSecretEditing: false,
          logoutUrl: authProvider.logoutUrl,
          profilePageUrl: authProvider.profilePageUrl,
          readOnly: authProvider.readOnly,
          loading: false,
        });
      } catch {
        this.setState({ loading: false, error: true });
      }
    } else {
      this.setState({
        loading: false,
      });
    }
  };

  addMapping = () => {
    this.setState((state) => ({
      mappings: [...state.mappings, new AuthProviderMapping()],
    }));
  };

  removeMapping = (index: number) => {
    this.setState((state) => ({
      mappings: state.mappings.filter((_, i) => i !== index),
    }));
  };

  updateMapping = (index: number, changes: Partial<AuthProviderMapping>) => {
    this.setState((state) => ({
      mappings: state.mappings.map((m, i) =>
        i === index ? Object.assign(new AuthProviderMapping(), m, changes) : m,
      ),
    }));
  };

  // Incomplete rows are dropped rather than rejected.
  completeMappings = (mappings: AuthProviderMapping[]): AuthProviderMapping[] =>
    mappings.filter((m) => m.claimValue && m.targetId);

  serializeMappings = (mappings: AuthProviderMapping[]): string =>
    JSON.stringify(
      this.completeMappings(mappings).map((m) => [
        m.claimValue,
        m.targetType,
        m.targetId,
      ]),
    );

  // The server refuses to forward the stored secret to a different token URL.
  isTokenUrlChanged = (): boolean =>
    !!this.entity.id && this.state.tokenUrl !== this.savedTokenUrl;

  isClientSecretEditable = (): boolean =>
    this.state.clientSecretEditing || this.isTokenUrlChanged();

  onSubmit = async (e: any) => {
    e.preventDefault();
    const wasCreated = !this.entity.id;
    this.setState({ submitting: true, saved: false, error: false });
    const sendClientSecret = this.isClientSecretEditable();
    this.entity.name = this.state.name;
    this.entity.providerType = this.state.providerType;
    this.entity.authUrl = this.state.authUrl;
    this.entity.tokenUrl = this.state.tokenUrl;
    this.entity.authStyle = this.state.authStyle;
    this.entity.scopes = this.state.scopes;
    this.entity.userInfoUrl = this.state.userInfoUrl;
    this.entity.userInfoEmailField = this.state.userInfoEmailField;
    this.entity.userInfoFirstnameField = this.state.userInfoFirstnameField;
    this.entity.userInfoLastnameField = this.state.userInfoLastnameField;
    this.entity.userInfoGroupsField = this.state.userInfoGroupsField;
    this.entity.allowUnverifiedEmail = this.state.allowUnverifiedEmail;
    this.entity.clientId = this.state.clientId;
    this.entity.clientSecret = sendClientSecret ? this.state.clientSecret : "";
    this.entity.logoutUrl = this.state.logoutUrl;
    this.entity.profilePageUrl = this.state.profilePageUrl;

    try {
      await this.entity.save();
      // Mappings are saved after the provider so that a newly created one
      // already has an ID to attach them to.
      const mappings = this.serializeMappings(this.state.mappings);
      if (this.state.userInfoGroupsField && mappings !== this.savedMappings) {
        await AuthProviderMapping.save(
          this.entity.id,
          this.completeMappings(this.state.mappings),
        );
        this.savedMappings = mappings;
      }
      this.entity.clientSecret = "";
      this.savedTokenUrl = this.entity.tokenUrl;
      this.props.router.push(
        "/admin/settings/auth-providers/" + this.entity.id,
      );
      this.setState({
        saved: true,
        wasCreated,
        submitting: false,
        clientSecretEditing: false,
        clientSecret: "",
      });
    } catch (e) {
      let code: number = 0;
      if (e instanceof AjaxError) {
        code = e.appErrorCode;
      }
      this.setState({
        submitting: false,
        error: true,
        errorText: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorSave"),
      });
    }
  };

  // Options for a mapping's target select. A target the user cannot list
  // (no read access to roles or groups) is still shown, by its ID, so a
  // read-only view does not pretend the mapping has no target.
  getMappingTargets = (
    mapping: AuthProviderMapping,
  ): { id: string; name: string }[] => {
    const targets: { id: string; name: string }[] =
      mapping.targetType === "role" ? this.state.roles : this.state.groups;
    if (mapping.targetId && !targets.some((t) => t.id === mapping.targetId)) {
      return [...targets, { id: mapping.targetId, name: mapping.targetId }];
    }
    return targets;
  };

  deleteItem = () => {
    this.setState({ showDeleteConfirm: true });
  };

  confirmDeleteItem = async () => {
    this.setState({ showDeleteConfirm: false });
    try {
      await this.entity.delete();
      this.setState({ goBack: true });
    } catch (e) {
      let code: number = 0;
      if (e instanceof AjaxError) {
        code = e.appErrorCode;
      }
      this.setState({
        error: true,
        errorText: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorUnknown"),
      });
    }
  };

  templateGoogle = () => {
    this.setState({
      name: "Google",
      providerType: 1,
      authUrl: "https://accounts.google.com/o/oauth2/auth",
      tokenUrl: "https://oauth2.googleapis.com/token",
      authStyle: 1,
      scopes:
        "https://www.googleapis.com/auth/userinfo.email,https://www.googleapis.com/auth/userinfo.profile",
      userInfoUrl: "https://www.googleapis.com/oauth2/v3/userinfo",
      userInfoEmailField: "email",
      userInfoFirstnameField: "given_name",
      userInfoLastnameField: "family_name",
      allowUnverifiedEmail: false,
      logoutUrl: "",
    });
  };

  templateMicrosoft = () => {
    this.setState({
      name: "Microsoft",
      providerType: 1,
      authUrl: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
      tokenUrl: "https://login.microsoftonline.com/common/oauth2/v2.0/token",
      authStyle: 1,
      scopes: "openid,email,profile",
      userInfoUrl: "https://graph.microsoft.com/oidc/userinfo",
      userInfoEmailField: "email",
      userInfoFirstnameField: "given_name",
      userInfoLastnameField: "family_name",
      allowUnverifiedEmail: false,
      logoutUrl:
        "https://login.microsoftonline.com/common/oauth2/v2.0/logout?post_logout_redirect_uri={logoutRedirectUri}",
    });
  };

  templateKeycloak = () => {
    this.setState({
      name: "Keycloak",
      providerType: 1,
      authUrl:
        "https://keycloakhost.sample/auth/realms/master/protocol/openid-connect/auth",
      tokenUrl:
        "https://keycloakhost.sample/auth/realms/master/protocol/openid-connect/token",
      authStyle: 1,
      scopes: "openid email",
      userInfoUrl:
        "https://keycloakhost.sample/auth/realms/master/protocol/openid-connect/userinfo",
      userInfoEmailField: "email",
      userInfoFirstnameField: "given_name",
      userInfoLastnameField: "family_name",
      allowUnverifiedEmail: true,
      logoutUrl:
        "https://keycloakhost.sample/auth/realms/master/protocol/openid-connect/logout?client_id=CLIENT_ID&post_logout_redirect_uri={logoutRedirectUri}",
    });
  };

  templateOkta = () => {
    this.setState({
      name: "Okta",
      providerType: 1,
      authUrl: "https://tenantname.okta.com/oauth2/default/v1/authorize",
      tokenUrl: "https://tenantname.okta.com/oauth2/default/v1/token",
      authStyle: 1,
      scopes: "openid,email,profile",
      userInfoUrl: "https://tenantname.okta.com/oauth2/default/v1/userinfo",
      userInfoEmailField: "email",
      userInfoFirstnameField: "given_name",
      userInfoLastnameField: "family_name",
      allowUnverifiedEmail: false,
      logoutUrl:
        "https://tenantname.okta.com/oauth2/default/v1/logout?post_logout_redirect_uri={logoutRedirectUri}",
    });
  };

  getCallbackUrl = (): string => {
    const base = RuntimeConfig.INFOS.orgPrimaryDomain
      ? `https://${RuntimeConfig.INFOS.orgPrimaryDomain}`
      : window.location.origin;
    return `${base}/auth/${this.entity.id}/callback`;
  };

  getScopes = (): string[] =>
    this.state.scopes
      .split(/[\s,]+/)
      .map((s) => s.trim())
      .filter((s) => s !== "");

  renderSectionTitle = (Icon: React.ElementType, label: string) => (
    <h2 className="admin-users-section-title">
      <Icon className="feather" />
      {label}
    </h2>
  );

  renderButtons = () => {
    const t = this.props.t;
    const disabled = this.state.submitting || this.state.readOnly;
    return (
      <>
        <Link
          href="/admin/settings"
          className="btn btn-sm btn-outline-secondary"
        >
          <IconBack className="feather" /> {t("back")}
        </Link>
        {!this.state.loading && (
          <>
            {this.entity.id && (
              <Button
                className="btn-sm"
                variant="outline-danger"
                disabled={disabled}
                onClick={this.deleteItem}
              >
                <IconDelete className="feather" /> {t("delete")}
              </Button>
            )}
            <Button
              className="btn-sm"
              variant="primary"
              type="submit"
              form="form"
              disabled={disabled}
            >
              {this.state.submitting ? (
                <IconLoad className="feather loader" />
              ) : (
                <IconSave className="feather" />
              )}{" "}
              {t("save")}
            </Button>
          </>
        )}
      </>
    );
  };

  renderTemplates = () => {
    const templates: [string, () => void][] = [
      ["Google", this.templateGoogle],
      ["Microsoft", this.templateMicrosoft],
      ["Keycloak", this.templateKeycloak],
      ["Okta", this.templateOkta],
    ];
    return (
      <Col xs="12">
        <Form.Label as="div">{this.props.t("templates")}</Form.Label>
        <div className="admin-attribute-types">
          {templates.map(([name, apply]) => (
            <button
              key={name}
              type="button"
              className={
                "admin-attribute-type edit-auth-provider-template" +
                (this.state.name === name
                  ? " admin-attribute-type-checked"
                  : "")
              }
              onClick={apply}
            >
              <span className="admin-attributes-icon" aria-hidden={true}>
                <IconLogIn className="feather" />
              </span>
              <span className="admin-attribute-type-label">{name}</span>
            </button>
          ))}
        </div>
      </Col>
    );
  };

  renderGeneralSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconInfo, t("sectionGeneral"))}
        <Row className="g-3">
          {!this.entity.id && this.renderTemplates()}
          <Col md="6">
            <Form.Label htmlFor="authprovider-name">{t("name")}</Form.Label>
            <Form.Control
              id="authprovider-name"
              type="text"
              placeholder={t("name")}
              value={this.state.name}
              onChange={(e: any) => this.setState({ name: e.target.value })}
              required={true}
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="authprovider-type">{t("type")}</Form.Label>
            <Form.Select
              id="authprovider-type"
              value={this.state.providerType}
              onChange={(e: any) =>
                this.setState({ providerType: parseInt(e.target.value) })
              }
              required={true}
            >
              <option value="0">({t("pleaseSelect")})</option>
              <option value="1">OAuth 2</option>
            </Form.Select>
          </Col>
        </Row>
      </div>
    );
  };

  renderEndpointsSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconLink, t("sectionEndpoints"))}
        <Row className="g-3">
          <Col xs="12">
            <Form.Label htmlFor="authprovider-authurl">Auth URL</Form.Label>
            <UrlInput
              id="authprovider-authurl"
              value={this.state.authUrl}
              onChange={(e: any) => this.setState({ authUrl: e.target.value })}
              required={true}
            />
          </Col>
          <Col xs="12">
            <Form.Label htmlFor="authprovider-tokenurl">Token URL</Form.Label>
            <UrlInput
              id="authprovider-tokenurl"
              value={this.state.tokenUrl}
              onChange={(e: any) => this.setState({ tokenUrl: e.target.value })}
              required={true}
            />
          </Col>
          <Col xs="12">
            <Form.Label htmlFor="authprovider-userinfourl">
              Userinfo URL
            </Form.Label>
            <UrlInput
              id="authprovider-userinfourl"
              value={this.state.userInfoUrl}
              onChange={(e: any) =>
                this.setState({ userInfoUrl: e.target.value })
              }
              required={true}
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="authprovider-authstyle">Auth Style</Form.Label>
            <Form.Select
              id="authprovider-authstyle"
              value={this.state.authStyle}
              onChange={(e: any) =>
                this.setState({ authStyle: parseInt(e.target.value) })
              }
              required={true}
            >
              <option value="0">{t("automatic")}</option>
              <option value="1">Parameter (HTTP POST body)</option>
              <option value="2">Header (HTTP Basic Authorization)</option>
            </Form.Select>
          </Col>
          <Col md="6">
            <Form.Label htmlFor="authprovider-scopes">Scopes</Form.Label>
            <Form.Control
              id="authprovider-scopes"
              type="text"
              placeholder="scope1,scope2,..."
              value={this.state.scopes}
              onChange={(e: any) => this.setState({ scopes: e.target.value })}
              required={true}
            />
          </Col>
        </Row>
      </div>
    );
  };

  renderCredentialsSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconKey, t("sectionClientCredentials"))}
        <Row className="g-3">
          <Col md="6">
            <Form.Label htmlFor="authprovider-clientid">Client ID</Form.Label>
            <Form.Control
              id="authprovider-clientid"
              type="text"
              placeholder="Client ID"
              value={this.state.clientId}
              onChange={(e: any) => this.setState({ clientId: e.target.value })}
              required={true}
              pattern="[^\s]+"
              title="Client ID (whitespaces are not allowed)"
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="authprovider-clientsecret">
              Client Secret
            </Form.Label>
            {!this.isClientSecretEditable() && this.entity.id ? (
              <InputGroup>
                <Form.Control
                  id="authprovider-clientsecret"
                  type="text"
                  value={RendererUtils.SECRET_PLACEHOLDER}
                  readOnly={true}
                />
                <Button
                  variant="outline-secondary"
                  onClick={() =>
                    this.setState({
                      clientSecretEditing: true,
                      clientSecret: "",
                    })
                  }
                  title={t("edit")}
                  aria-label={t("edit")}
                >
                  <IconEdit className="feather" />
                </Button>
              </InputGroup>
            ) : (
              <Form.Control
                id="authprovider-clientsecret"
                type="text"
                placeholder={
                  this.isTokenUrlChanged()
                    ? t("clientSecretRequiredTokenUrlChanged")
                    : "Client Secret"
                }
                className={
                  this.isTokenUrlChanged() && !this.state.clientSecret
                    ? "border-warning"
                    : undefined
                }
                value={this.state.clientSecret}
                onChange={(e: any) =>
                  this.setState({ clientSecret: e.target.value })
                }
                required={true}
                pattern="[^\s]+"
                title="Client Secret (whitespaces are not allowed)"
                autoFocus={this.state.clientSecretEditing && !!this.entity.id}
              />
            )}
          </Col>
        </Row>
      </div>
    );
  };

  renderUserAttributesSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconUser, t("sectionUserAttributes"))}
        <Row className="g-3">
          <Col md="4">
            <Form.Label htmlFor="authprovider-emailfield">
              {t("userinfoEmailField")}
            </Form.Label>
            <Form.Control
              id="authprovider-emailfield"
              type="text"
              placeholder="email"
              value={this.state.userInfoEmailField}
              onChange={(e: any) =>
                this.setState({ userInfoEmailField: e.target.value })
              }
              required={true}
            />
          </Col>
          <Col md="4">
            <Form.Label htmlFor="authprovider-firstnamefield">
              {t("userinfoFirstnameField")}
            </Form.Label>
            <Form.Control
              id="authprovider-firstnamefield"
              type="text"
              placeholder="given_name"
              value={this.state.userInfoFirstnameField}
              onChange={(e: any) =>
                this.setState({ userInfoFirstnameField: e.target.value })
              }
            />
          </Col>
          <Col md="4">
            <Form.Label htmlFor="authprovider-lastnamefield">
              {t("userinfoLastnameField")}
            </Form.Label>
            <Form.Control
              id="authprovider-lastnamefield"
              type="text"
              placeholder="family_name"
              value={this.state.userInfoLastnameField}
              onChange={(e: any) =>
                this.setState({ userInfoLastnameField: e.target.value })
              }
            />
          </Col>
          <Col xs="12">
            <Form.Check
              id="authprovider-allowunverifiedemail"
              type="checkbox"
              label={t("allowUnverifiedEmail")}
              checked={this.state.allowUnverifiedEmail}
              onChange={(e: any) =>
                this.setState({ allowUnverifiedEmail: e.target.checked })
              }
            />
            <Form.Text className="text-muted">
              {t("allowUnverifiedEmailHint")}
            </Form.Text>
          </Col>
        </Row>
      </div>
    );
  };

  renderMappingRow = (mapping: AuthProviderMapping, idx: number) => {
    const t = this.props.t;
    return (
      <div key={idx} className="edit-auth-provider-mapping-row">
        <Form.Control
          type="text"
          placeholder={t("idpClaimValue")}
          aria-label={t("idpClaimValue")}
          value={mapping.claimValue}
          onChange={(e: any) =>
            this.updateMapping(idx, { claimValue: e.target.value })
          }
        />
        <Form.Select
          aria-label={t("type")}
          value={mapping.targetType}
          onChange={(e: any) =>
            this.updateMapping(idx, {
              targetType: e.target.value,
              targetId: "",
            })
          }
        >
          <option value="role">{t("role")}</option>
          <option value="group">{t("group")}</option>
        </Form.Select>
        <Form.Select
          aria-label={t(mapping.targetType === "role" ? "role" : "group")}
          value={mapping.targetId}
          onChange={(e: any) =>
            this.updateMapping(idx, { targetId: e.target.value })
          }
        >
          <option value="">{t("pleaseSelect")}</option>
          {this.getMappingTargets(mapping).map((target) => (
            <option key={target.id} value={target.id}>
              {target.name}
            </option>
          ))}
        </Form.Select>
        <Button
          variant="link"
          className="edit-location-attr-remove"
          onClick={() => this.removeMapping(idx)}
          title={t("remove")}
          aria-label={t("remove")}
        >
          <IconX className="feather" />
        </Button>
      </div>
    );
  };

  renderMappingsSection = () => {
    const t = this.props.t;
    const canMap = !!this.entity.id && !!this.state.userInfoGroupsField;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconUsers, t("idpMappings"))}
        <p className="admin-attributes-secondary">{t("idpMappingsHint")}</p>
        <Row className="g-3">
          <Col xs="12">
            <Form.Label htmlFor="authprovider-groupsfield">
              {t("userinfoGroupsField")}
            </Form.Label>
            <div className="d-flex gap-2">
              <Form.Control
                id="authprovider-groupsfield"
                type="text"
                placeholder="groups"
                value={this.state.userInfoGroupsField}
                onChange={(e: any) =>
                  this.setState({ userInfoGroupsField: e.target.value })
                }
              />
              <Button
                className="text-nowrap"
                variant="outline-secondary"
                onClick={this.addMapping}
                disabled={!canMap}
              >
                <IconPlus className="feather" /> {t("add")}
              </Button>
            </div>
            <Form.Text className="text-muted">
              {t("userinfoGroupsFieldHint")}
            </Form.Text>
          </Col>
          {canMap && this.state.mappings.length > 0 && (
            <Col xs="12">
              <div className="edit-location-attr-list">
                {this.state.mappings.map(this.renderMappingRow)}
              </div>
            </Col>
          )}
        </Row>
      </div>
    );
  };

  renderLogoutSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconLogOut, t("sectionLogoutProfile"))}
        <Row className="g-3">
          <Col xs="12">
            <Form.Label htmlFor="authprovider-logouturl">Logout URL</Form.Label>
            <UrlInput
              id="authprovider-logouturl"
              value={this.state.logoutUrl}
              onChange={(e: any) =>
                this.setState({ logoutUrl: e.target.value })
              }
            />
          </Col>
          <Col xs="12">
            <Form.Label htmlFor="authprovider-profileurl">
              Profile Page URL
            </Form.Label>
            <UrlInput
              id="authprovider-profileurl"
              value={this.state.profilePageUrl}
              onChange={(e: any) =>
                this.setState({ profilePageUrl: e.target.value })
              }
            />
          </Col>
        </Row>
      </div>
    );
  };

  renderSummaryItem = (
    Icon: React.ElementType,
    label: string,
    value: React.ReactNode,
  ) => (
    <div className="admin-booking-summary-item">
      <Icon className="feather" />
      <div className="flex-grow-1 min-w-0">
        <dt>{label}</dt>
        <dd>{value}</dd>
      </div>
    </div>
  );

  renderSummary = () => {
    const t = this.props.t;
    const isNew = !this.entity.id;
    const scopes = this.getScopes();
    const mappingCount = this.completeMappings(this.state.mappings).length;
    const none = <span className="text-body-secondary">–</span>;
    return (
      <Card
        className={
          "admin-booking-card admin-booking-summary" +
          (isNew && !this.state.name ? " admin-booking-summary-pending" : "")
        }
      >
        <Card.Body>
          <div className="admin-attribute-summary-head">
            <span className="admin-attributes-icon" aria-hidden={true}>
              <IconLogIn className="feather" />
            </span>
            <div className="admin-attributes-name-text flex-grow-1">
              <div className="admin-booking-summary-date text-break">
                {this.state.name || t("addAuthProvider")}
              </div>
              <div className="admin-attributes-secondary">
                {this.state.providerType === 1 ? "OAuth 2" : "–"}
              </div>
            </div>
            {this.state.readOnly && (
              <Badge bg="secondary-subtle" text="secondary-emphasis">
                <IconLock className="feather" /> {t("readOnly")}
              </Badge>
            )}
          </div>
          <dl className="admin-booking-summary-list mt-3">
            {!isNew &&
              this.renderSummaryItem(
                IconCornerDownLeft,
                "Callback URL",
                <div className="edit-auth-provider-callback">
                  <code className="text-break">{this.getCallbackUrl()}</code>
                  <CopyToClipboardButton
                    text={this.getCallbackUrl()}
                    small={true}
                    ariaLabel={t("copyToClipboard")}
                  />
                </div>,
              )}
            {this.renderSummaryItem(
              IconKey,
              "Client ID",
              this.state.clientId ? (
                <code className="text-break">{this.state.clientId}</code>
              ) : (
                none
              ),
            )}
            {this.renderSummaryItem(
              IconShield,
              "Scopes",
              scopes.length > 0 ? (
                <div className="admin-attributes-scopes mt-1">
                  {scopes.map((s) => (
                    <Badge
                      key={s}
                      bg="primary-subtle"
                      text="primary-emphasis"
                      className="admin-auth-provider-scope"
                      title={s}
                    >
                      {s}
                    </Badge>
                  ))}
                </div>
              ) : (
                none
              ),
            )}
            {this.renderSummaryItem(
              IconUsers,
              t("idpMappings"),
              this.state.userInfoGroupsField ? mappingCount : none,
            )}
          </dl>
        </Card.Body>
      </Card>
    );
  };

  render() {
    const t = this.props.t;
    if (this.state.goBack) {
      this.props.router.push(`/admin/settings`);
      return <></>;
    }

    const isNew = !this.entity.id;
    if (this.state.loading) {
      return (
        <FullLayout
          headline={t("editAuthProvider")}
          buttons={this.renderButtons()}
        >
          <Loading />
        </FullLayout>
      );
    }

    const headline = isNew
      ? t("addAuthProvider")
      : this.entity.name || t("editAuthProvider");
    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        {this.state.error ? (
          <Alert
            variant="danger"
            dismissible
            onClose={() => this.setState({ error: false })}
          >
            {this.state.errorText || t("errorTryAgain")}
          </Alert>
        ) : (
          <></>
        )}
        <Row className="g-3">
          <Col lg="8">
            <Form onSubmit={this.onSubmit} id="form">
              <fieldset disabled={this.state.readOnly}>
                <Card className="admin-booking-card">
                  <Card.Body>
                    {this.renderGeneralSection()}
                    {this.renderEndpointsSection()}
                    {this.renderCredentialsSection()}
                    {this.renderUserAttributesSection()}
                    {this.renderMappingsSection()}
                    {this.renderLogoutSection()}
                  </Card.Body>
                </Card>
              </fieldset>
            </Form>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={t("confirmDeleteAuthProvider")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.confirmDeleteItem}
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
      EditAuthProvider as any,
      Permission.OrgSettings,
      PermissionLevel.Admin,
    ) as any,
  ),
);
