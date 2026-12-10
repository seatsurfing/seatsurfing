import React from "react";
import {
  Form,
  Col,
  Row,
  Alert,
  Button,
  Badge,
  Card,
  ToggleButton,
  ButtonGroup,
  OverlayTrigger,
  Tooltip,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Shield as IconShield,
  Lock as IconLock,
  Users as IconUsers,
  Check as IconCheck,
  Info as IconInfo,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import ConfirmModal from "@/components/ConfirmModal";
import Validation from "@/util/Validation";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";
import Role, { PermissionDefinition } from "@/types/Role";
import {
  Permission,
  PermissionLevel,
  PermissionMap,
  permissionLabelKey,
  permissionLevelLabelKey,
} from "@/types/Permission";

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  wasCreated: boolean;
  error: boolean;
  errorText: string;
  showDeleteConfirm: boolean;
  name: string;
  description: string;
  permissions: PermissionMap;
  userCount: number | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class EditRole extends React.Component<Props, State> {
  entity: Role = new Role();
  definitions: PermissionDefinition[] = [];

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      wasCreated: false,
      error: false,
      errorText: "",
      showDeleteConfirm: false,
      name: "",
      description: "",
      permissions: {},
      userCount: null,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  canAdmin = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Admin);

  loadData = async () => {
    this.definitions = await PermissionDefinition.list();
    const { id } = this.props.router.query;
    if (id && typeof id === "string" && id !== "add") {
      const role = await Role.get(id);
      this.entity = role;
      this.setState({
        name: role.name,
        description: role.description,
        permissions: { ...role.permissions },
        loading: false,
      });
      // Listing a role's holders requires full access to roles; read-only
      // admins would otherwise run into a 403.
      if (this.canAdmin()) {
        const userIds = await Role.getUserIds(role.id);
        this.setState({ userCount: userIds.length });
      }
    } else {
      // A role that does not exist yet can not have been assigned to anyone.
      this.setState({ userCount: 0 });
    }
    this.setState({ loading: false });
  };

  setLevel = (key: string, level: number) => {
    this.setState((state) => {
      const permissions = { ...state.permissions };
      if (level === PermissionLevel.None) {
        delete permissions[key];
      } else {
        permissions[key] = level;
      }
      return { permissions };
    });
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    const isNew = !this.entity.id;
    this.setState({ error: false, saved: false, submitting: true });
    this.entity.name = this.state.name;
    this.entity.description = this.state.description;
    this.entity.permissions = this.state.permissions;
    try {
      await this.entity.save();
      this.setState({ saved: true, wasCreated: isNew, submitting: false });
      if (isNew) {
        this.props.router.push(
          `/admin/roles/${encodeURIComponent(this.entity.id)}`,
        );
      }
    } catch (e) {
      this.setState({
        error: true,
        submitting: false,
        errorText: this.getErrorText(e, "errorSave"),
      });
    }
  };

  onDelete = async () => {
    this.setState({ showDeleteConfirm: false });
    try {
      await this.entity.delete();
      this.props.router.push("/admin/roles");
    } catch (e) {
      this.setState({
        error: true,
        errorText: this.getErrorText(e, "errorDelete"),
      });
    }
  };

  getErrorText = (e: unknown, fallbackKey: string): string => {
    const code = e instanceof AjaxError ? e.appErrorCode : 0;
    return code
      ? ErrorText.getTextForAppCode(code, this.props.t)
      : this.props.t(fallbackKey);
  };

  /** Falls back to the raw key for plugin permissions, which have no translation. */
  permissionLabel = (key: string): string => {
    const label = this.props.t(permissionLabelKey(key));
    return label === permissionLabelKey(key) ? key : label;
  };

  /** What the given level allows, if a description exists for it. */
  levelHint = (key: string, level: number): string | null => {
    if (level === PermissionLevel.None) {
      return null;
    }
    const levelKey = permissionLevelLabelKey(level)
      .replace("permissionLevel", "")
      .toLowerCase();
    const hintKey = "permissionHint_" + key + "_" + levelKey;
    const hint = this.props.t(hintKey);
    return hint === hintKey ? null : hint;
  };

  levelClass = (level: number): string => {
    switch (level) {
      case PermissionLevel.Admin:
        return "admin-role-level-admin";
      case PermissionLevel.Write:
        return "admin-role-level-write";
      case PermissionLevel.Read:
        return "admin-role-level-read";
      default:
        return "admin-role-level-none";
    }
  };

  renderPermissionRow = (
    definition: PermissionDefinition,
    readOnly: boolean,
  ) => {
    const t = this.props.t;
    const current =
      this.state.permissions[definition.key] ?? PermissionLevel.None;
    const labelId = "perm-label-" + definition.key;
    return (
      <div
        key={definition.key}
        className={
          "admin-role-perm" +
          (current > PermissionLevel.None ? " admin-role-perm-granted" : "")
        }
      >
        <div id={labelId} className="admin-role-perm-label">
          {this.permissionLabel(definition.key)}
          {definition.system && (
            <OverlayTrigger
              placement="top"
              overlay={
                <Tooltip id={"system-" + definition.key}>
                  {t("permissionSystemHint")}
                </Tooltip>
              }
            >
              <span
                className="admin-role-perm-system"
                aria-label={t("permissionSystemHint")}
              >
                <IconLock className="feather" />
              </span>
            </OverlayTrigger>
          )}
        </div>
        {/* Only the levels this permission actually declares are offered:
            a uniform ladder would present choices that do nothing. */}
        <ButtonGroup
          size="sm"
          className="admin-role-levels"
          aria-labelledby={labelId}
        >
          {definition.allowedLevels.map((level) => {
            const button = (
              <ToggleButton
                key={level}
                type="radio"
                id={definition.key + "-" + level}
                name={definition.key}
                value={level}
                checked={current === level}
                onChange={() => this.setLevel(definition.key, level)}
                variant="outline-secondary"
                disabled={readOnly || definition.system}
                className={this.levelClass(level)}
              >
                {t(permissionLevelLabelKey(level))}
              </ToggleButton>
            );
            const hint = this.levelHint(definition.key, level);
            if (!hint) {
              return button;
            }
            return (
              <OverlayTrigger
                key={level}
                placement="top"
                overlay={
                  <Tooltip id={"hint-" + definition.key + "-" + level}>
                    {hint}
                  </Tooltip>
                }
              >
                {button}
              </OverlayTrigger>
            );
          })}
        </ButtonGroup>
      </div>
    );
  };

  renderPermissionCard = (
    title: string,
    hint: string | null,
    definitions: PermissionDefinition[],
    readOnly: boolean,
  ) => (
    <Card className="admin-booking-card">
      <Card.Body>
        <h2 className="admin-role-card-title">{title}</h2>
        {hint && <p className="admin-role-card-hint">{hint}</p>}
        <div className="admin-role-perms">
          {definitions.map((d) => this.renderPermissionRow(d, readOnly))}
        </div>
      </Card.Body>
    </Card>
  );

  renderSummary = () => {
    const t = this.props.t;
    const total = this.definitions.length;
    const granted = this.definitions.filter(
      (d) =>
        (this.state.permissions[d.key] ?? PermissionLevel.None) >
        PermissionLevel.None,
    );
    const percent = total > 0 ? Math.round((granted.length / total) * 100) : 0;
    return (
      <Card className="admin-booking-card admin-booking-summary">
        <Card.Body>
          <div className="admin-role-summary-head">
            <span
              className={
                "admin-roles-icon" +
                (this.entity.system ? " admin-roles-icon-system" : "")
              }
              aria-hidden={true}
            >
              {this.entity.system ? (
                <IconLock className="feather" />
              ) : (
                <IconShield className="feather" />
              )}
            </span>
            <div className="admin-roles-name-text">
              <div className="admin-booking-summary-date text-break">
                {this.state.name || t("addRole")}
              </div>
              {this.entity.system && (
                <Badge bg="secondary">{t("systemRole")}</Badge>
              )}
            </div>
          </div>
          <div className="admin-role-summary-stats">
            <div className="admin-roles-coverage">
              <span className="admin-roles-coverage-value">
                {t("countOfTotal", {
                  count: granted.length,
                  total,
                })}
              </span>
              <div
                className="admin-roles-coverage-bar"
                role="progressbar"
                aria-label={t("grantedPermissions")}
                aria-valuemin={0}
                aria-valuemax={total}
                aria-valuenow={granted.length}
              >
                <span style={{ width: percent + "%" }} />
              </div>
            </div>
            {this.state.userCount !== null && (
              <div className="admin-role-summary-users">
                <IconUsers className="feather" />
                {t("users")}: {this.state.userCount}
              </div>
            )}
          </div>
        </Card.Body>
      </Card>
    );
  };

  renderButtons = (readOnly: boolean) => {
    const t = this.props.t;
    return (
      <>
        <Link href="/admin/roles" className="btn btn-sm btn-outline-secondary">
          <IconBack className="feather" /> {t("back")}
        </Link>
        {!this.state.loading && !readOnly && (
          <>
            {this.entity.id && (
              <Button
                className="btn-sm"
                variant="outline-danger"
                onClick={() => this.setState({ showDeleteConfirm: true })}
              >
                <IconDelete className="feather" /> {t("delete")}
              </Button>
            )}
            <Button
              className="btn-sm"
              variant="primary"
              type="submit"
              form="form"
              disabled={this.state.submitting}
            >
              <IconSave className="feather" /> {t("save")}
            </Button>
          </>
        )}
      </>
    );
  };

  renderNotices = () => (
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
      {this.entity.system && (
        <Alert variant="info" className="d-flex gap-2">
          <IconInfo className="feather flex-shrink-0 mt-1" />
          <span>{this.props.t("systemRoleHint")}</span>
        </Alert>
      )}
    </>
  );

  render() {
    const t = this.props.t;
    // System roles are shown but not editable: every organization keeps one
    // role that grants everything, so that it can never be edited away.
    const readOnly = this.entity.system || !this.canAdmin();
    const headline = this.entity.id ? this.entity.name : t("addRole");

    if (this.state.loading) {
      return (
        <FullLayout headline={t("roles")} buttons={this.renderButtons(true)}>
          <Loading />
        </FullLayout>
      );
    }

    const builtIn = this.definitions
      .filter((d) => !d.pluginId)
      .sort((a, b) => Number(a.system) - Number(b.system));
    const fromPlugins = this.definitions.filter((d) => d.pluginId);

    return (
      <FullLayout headline={headline} buttons={this.renderButtons(readOnly)}>
        {this.renderNotices()}
        <Row className="g-3">
          <Col lg="8">
            <Form onSubmit={this.onSubmit} id="form">
              <Card className="admin-booking-card">
                <Card.Body>
                  <Row className="g-3">
                    <Col xs="12">
                      <Form.Group>
                        <Form.Label htmlFor="name">{t("name")}</Form.Label>
                        <Form.Control
                          id="name"
                          type="text"
                          value={this.state.name}
                          onChange={(e: any) =>
                            this.setState({ name: e.target.value })
                          }
                          required={true}
                          maxLength={128}
                          pattern={Validation.ROLE_NAME_PATTERN}
                          readOnly={readOnly}
                          autoFocus={!this.entity.id}
                        />
                      </Form.Group>
                    </Col>
                    <Col xs="12">
                      <Form.Group>
                        <Form.Label htmlFor="description">
                          {t("description")}
                        </Form.Label>
                        <Form.Control
                          id="description"
                          type="text"
                          value={this.state.description}
                          onChange={(e: any) =>
                            this.setState({ description: e.target.value })
                          }
                          maxLength={512}
                          readOnly={readOnly}
                        />
                      </Form.Group>
                    </Col>
                  </Row>
                </Card.Body>
              </Card>
              {this.renderPermissionCard(
                t("permissions"),
                t("permissionsHint"),
                builtIn,
                readOnly,
              )}
              {fromPlugins.length > 0 &&
                this.renderPermissionCard(
                  t("pluginPermissions"),
                  null,
                  fromPlugins,
                  readOnly,
                )}
            </Form>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={t("confirmDeleteRole")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.onDelete}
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
      EditRole as any,
      Permission.Roles,
      PermissionLevel.Read,
    ) as any,
  ),
);
