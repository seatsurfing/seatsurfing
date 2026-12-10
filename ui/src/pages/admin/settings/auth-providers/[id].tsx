import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  ButtonGroup,
  InputGroup,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Edit2 as IconEdit,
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

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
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
  mappings: AuthProviderMapping[];
  roles: Role[];
  groups: Group[];
  clientId: string;
  clientSecret: string;
  clientSecretEditing: boolean;
  clientSecretReentryRequired: boolean;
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
  // Writing mappings indirectly grants roles, so the server requires the
  // roles permission on top of org_settings. Without it, mappings are shown
  // read-only and never submitted.
  canEditMappings: boolean = RuntimeConfig.hasPermission(
    Permission.Roles,
    PermissionLevel.Admin,
  );

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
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
      mappings: [],
      roles: [],
      groups: [],
      clientId: "",
      clientSecret: "",
      clientSecretEditing: true,
      clientSecretReentryRequired: false,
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

  urlOrigin = (value: string): string | null => {
    try {
      return new URL(value).origin;
    } catch {
      return null;
    }
  };

  // The server refuses to send the stored secret to a token endpoint on
  // another origin, so a new one has to be entered.
  onTokenUrlChange = (tokenUrl: string) => {
    const originChanged =
      !!this.entity.id &&
      this.urlOrigin(tokenUrl) !== this.urlOrigin(this.entity.tokenUrl);
    if (originChanged && !this.state.clientSecretEditing) {
      this.setState({
        tokenUrl,
        clientSecretEditing: true,
        clientSecret: "",
        clientSecretReentryRequired: true,
      });
      return;
    }
    if (!originChanged && this.state.clientSecretReentryRequired) {
      this.setState({
        tokenUrl,
        clientSecretEditing: false,
        clientSecret: "",
        clientSecretReentryRequired: false,
      });
      return;
    }
    this.setState({ tokenUrl });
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

  onSubmit = async (e: any) => {
    e.preventDefault();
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
    this.entity.clientId = this.state.clientId;
    if (this.state.clientSecretEditing) {
      this.entity.clientSecret = this.state.clientSecret;
    }
    this.entity.logoutUrl = this.state.logoutUrl;
    this.entity.profilePageUrl = this.state.profilePageUrl;

    try {
      await this.entity.save();
      // Mappings are saved after the provider so that a newly created one
      // already has an ID to attach them to.
      const mappings = this.serializeMappings(this.state.mappings);
      if (
        this.canEditMappings &&
        this.state.userInfoGroupsField &&
        mappings !== this.savedMappings
      ) {
        await AuthProviderMapping.save(
          this.entity.id,
          this.completeMappings(this.state.mappings),
        );
        this.savedMappings = mappings;
      }
      this.entity.clientSecret = "";
      this.props.router.push(
        "/admin/settings/auth-providers/" + this.entity.id,
      );
      this.setState({
        saved: true,
        submitting: false,
        clientSecretEditing: false,
        clientSecretReentryRequired: false,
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
      scopes: "openid,email",
      userInfoUrl: "https://tenantname.okta.com/oauth2/default/v1/userinfo",
      userInfoEmailField: "email,profile",
      userInfoFirstnameField: "given_name",
      userInfoLastnameField: "family_name",
      logoutUrl:
        "https://tenantname.okta.com/oauth2/default/v1/logout?post_logout_redirect_uri={logoutRedirectUri}",
    });
  };

  render() {
    if (this.state.goBack) {
      this.props.router.push(`/admin/settings`);
      return <></>;
    }

    let backButton = (
      <Link href="/admin/settings" className="btn btn-sm btn-outline-secondary">
        <IconBack className="feather" /> {this.props.t("back")}
      </Link>
    );
    let buttons = backButton;

    if (this.state.loading) {
      return (
        <FullLayout
          headline={this.props.t("editAuthProvider")}
          buttons={buttons}
        >
          <Loading />
        </FullLayout>
      );
    }

    let hint = <></>;
    if (this.state.saved) {
      hint = <Alert variant="success">{this.props.t("entryUpdated")}</Alert>;
    } else if (this.state.error) {
      hint = <Alert variant="danger">{this.state.errorText}</Alert>;
    }

    let callbackUrlInfo = <></>;
    let buttonDelete = (
      <Button
        className="btn-sm"
        variant="outline-secondary"
        disabled={this.state.submitting || this.state.readOnly}
        onClick={this.deleteItem}
      >
        <IconDelete className="feather" /> {this.props.t("delete")}
      </Button>
    );
    let buttonSave = (
      <Button
        className="btn-sm"
        variant="outline-secondary"
        type="submit"
        disabled={this.state.submitting || this.state.readOnly}
        form="form"
      >
        <IconSave className="feather" /> {this.props.t("save")}
      </Button>
    );
    if (this.entity.id) {
      buttons = (
        <>
          {backButton} {buttonDelete} {buttonSave}
        </>
      );
      callbackUrlInfo = (
        <Form.Group as={Row}>
          <Form.Label column sm="2">
            Callback URL
          </Form.Label>
          <Col sm="9">
            <Form.Control
              plaintext={true}
              readOnly={true}
              onClick={(e: any) => e.target.select()}
              defaultValue={`${
                RuntimeConfig.INFOS.orgPrimaryDomain
                  ? `https://${RuntimeConfig.INFOS.orgPrimaryDomain}`
                  : window.location.origin
              }/auth/${this.entity.id}/callback`}
            />
          </Col>
        </Form.Group>
      );
    } else {
      buttons = (
        <>
          {backButton} {buttonSave}
        </>
      );
    }
    return (
      <FullLayout headline={this.props.t("editAuthProvider")} buttons={buttons}>
        <Form onSubmit={this.onSubmit} id="form">
          {hint}
          <Form.Group as={Row} hidden={this.entity.id !== ""}>
            <Form.Label column sm="2">
              {this.props.t("templates")}
            </Form.Label>
            <Col sm="9">
              <ButtonGroup>
                <Button
                  variant="outline-secondary"
                  onClick={this.templateGoogle}
                >
                  Google
                </Button>
                <Button
                  variant="outline-secondary"
                  onClick={this.templateMicrosoft}
                >
                  Microsoft
                </Button>
                <Button
                  variant="outline-secondary"
                  onClick={this.templateKeycloak}
                >
                  Keycloak
                </Button>
                <Button variant="outline-secondary" onClick={this.templateOkta}>
                  Okta
                </Button>
              </ButtonGroup>
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("name")}
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="Name"
                value={this.state.name}
                onChange={(e: any) => this.setState({ name: e.target.value })}
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("type")}
            </Form.Label>
            <Col sm="9">
              <Form.Select
                value={this.state.providerType}
                onChange={(e: any) =>
                  this.setState({ providerType: parseInt(e.target.value) })
                }
                required={true}
              >
                <option value="0">({this.props.t("pleaseSelect")})</option>
                <option value="1">OAuth 2</option>
              </Form.Select>
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Auth URL
            </Form.Label>
            <Col sm="9">
              <UrlInput
                value={this.state.authUrl}
                onChange={(e: any) =>
                  this.setState({ authUrl: e.target.value })
                }
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Token URL
            </Form.Label>
            <Col sm="9">
              <UrlInput
                value={this.state.tokenUrl}
                onChange={(e: any) => this.onTokenUrlChange(e.target.value)}
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Auth Style
            </Form.Label>
            <Col sm="9">
              <Form.Select
                value={this.state.authStyle}
                onChange={(e: any) =>
                  this.setState({ authStyle: parseInt(e.target.value) })
                }
                required={true}
              >
                <option value="0">{this.props.t("automatic")}</option>
                <option value="1">Parameter (HTTP POST body)</option>
                <option value="2">Header (HTTP Basic Authorization)</option>
              </Form.Select>
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Scopes
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="scope1,scope2,..."
                value={this.state.scopes}
                onChange={(e: any) => this.setState({ scopes: e.target.value })}
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Client ID
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="Client ID"
                value={this.state.clientId}
                onChange={(e: any) =>
                  this.setState({ clientId: e.target.value })
                }
                required={true}
                pattern="[^\s]+"
                title="Client ID (whitespaces are not allowed)"
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Client Secret
            </Form.Label>
            <Col sm="9">
              {!this.state.clientSecretEditing && this.entity.id ? (
                <InputGroup>
                  <Form.Control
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
                    title={this.props.t("edit")}
                  >
                    <IconEdit className="feather" />
                  </Button>
                </InputGroup>
              ) : (
                <Form.Control
                  type="text"
                  placeholder="Client Secret"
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
              {this.state.clientSecretReentryRequired && (
                <Form.Text className="text-muted">
                  {this.props.t("clientSecretReentryRequired")}
                </Form.Text>
              )}
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Userinfo URL
            </Form.Label>
            <Col sm="9">
              <UrlInput
                value={this.state.userInfoUrl}
                onChange={(e: any) =>
                  this.setState({ userInfoUrl: e.target.value })
                }
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("userinfoEmailField")}
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="email"
                value={this.state.userInfoEmailField}
                onChange={(e: any) =>
                  this.setState({ userInfoEmailField: e.target.value })
                }
                required={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("userinfoFirstnameField")}
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="firstname"
                value={this.state.userInfoFirstnameField}
                onChange={(e: any) =>
                  this.setState({ userInfoFirstnameField: e.target.value })
                }
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("userinfoLastnameField")}
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="email"
                value={this.state.userInfoLastnameField}
                onChange={(e: any) =>
                  this.setState({ userInfoLastnameField: e.target.value })
                }
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("userinfoGroupsField")}
            </Form.Label>
            <Col sm="9">
              <Form.Control
                type="text"
                placeholder="groups"
                value={this.state.userInfoGroupsField}
                onChange={(e: any) =>
                  this.setState({ userInfoGroupsField: e.target.value })
                }
              />
              <Form.Text className="text-muted">
                {this.props.t("userinfoGroupsFieldHint")}
              </Form.Text>
            </Col>
          </Form.Group>
          {this.entity.id && this.state.userInfoGroupsField && (
            <>
              <h5 className="mt-4">{this.props.t("idpMappings")}</h5>
              <p className="text-muted">{this.props.t("idpMappingsHint")}</p>
              {!this.canEditMappings && (
                <p className="text-muted">
                  {this.props.t("idpMappingsReadOnly")}
                </p>
              )}
              {this.state.mappings.map((mapping, idx) => (
                <Form.Group as={Row} key={idx} className="mb-2">
                  <Col sm="3">
                    <Form.Control
                      type="text"
                      placeholder={this.props.t("idpClaimValue")}
                      value={mapping.claimValue}
                      disabled={!this.canEditMappings}
                      onChange={(e: any) =>
                        this.updateMapping(idx, { claimValue: e.target.value })
                      }
                    />
                  </Col>
                  <Col sm="2">
                    <Form.Select
                      value={mapping.targetType}
                      disabled={!this.canEditMappings}
                      onChange={(e: any) =>
                        this.updateMapping(idx, {
                          targetType: e.target.value,
                          targetId: "",
                        })
                      }
                    >
                      <option value="role">{this.props.t("role")}</option>
                      <option value="group">{this.props.t("group")}</option>
                    </Form.Select>
                  </Col>
                  <Col sm="3">
                    <Form.Select
                      value={mapping.targetId}
                      disabled={!this.canEditMappings}
                      onChange={(e: any) =>
                        this.updateMapping(idx, { targetId: e.target.value })
                      }
                    >
                      <option value="">{this.props.t("pleaseSelect")}</option>
                      {this.getMappingTargets(mapping).map((target) => (
                        <option key={target.id} value={target.id}>
                          {target.name}
                        </option>
                      ))}
                    </Form.Select>
                  </Col>
                  {this.canEditMappings && (
                    <Col sm="1">
                      <Button
                        variant="outline-secondary"
                        onClick={() => this.removeMapping(idx)}
                      >
                        &times;
                      </Button>
                    </Col>
                  )}
                </Form.Group>
              ))}
              {this.canEditMappings && (
                <Button
                  className="btn-sm"
                  variant="outline-secondary"
                  onClick={this.addMapping}
                >
                  {this.props.t("add")}
                </Button>
              )}
            </>
          )}
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Logout URL
            </Form.Label>
            <Col sm="9">
              <UrlInput
                value={this.state.logoutUrl}
                onChange={(e: any) =>
                  this.setState({ logoutUrl: e.target.value })
                }
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              Profile Page URL
            </Form.Label>
            <Col sm="9">
              <UrlInput
                value={this.state.profilePageUrl}
                onChange={(e: any) =>
                  this.setState({ profilePageUrl: e.target.value })
                }
              />
            </Col>
          </Form.Group>
          {callbackUrlInfo}
        </Form>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={this.props.t("confirmDeleteAuthProvider")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.confirmDeleteItem}
        />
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
