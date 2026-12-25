import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  Card,
  InputGroup,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Check as IconCheck,
  Search as IconSearch,
  UserPlus as IconUserPlus,
  UserMinus as IconUserMinus,
  Users as IconUsers,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import UserSearchTypeahead from "@/components/UserSearchTypeahead";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import User from "@/types/User";
import Group from "@/types/Group";
import Search, { SearchOptions } from "@/types/Search";
import ConfirmModal from "@/components/ConfirmModal";
import RendererUtils from "@/util/RendererUtils";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";
import RuntimeConfig from "@/components/RuntimeConfig";
import { Permission, PermissionLevel } from "@/types/Permission";

interface State {
  loading: boolean;
  saving: boolean;
  saved: boolean;
  wasCreated: boolean;
  error: string;
  membersBusy: boolean;
  membersError: string;
  name: string;
  members: User[];
  addUsers: any[];
  selectedIds: string[];
  memberFilter: string;
  showDeleteConfirm: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

export class EditGroup extends React.Component<Props, State> {
  entity: Group = new Group();

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      saving: false,
      saved: false,
      wasCreated: false,
      error: "",
      membersBusy: false,
      membersError: "",
      name: "",
      members: [],
      addUsers: [],
      selectedIds: [],
      memberFilter: "",
      showDeleteConfirm: false,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  canManageGroups = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Admin);

  canManageMembers = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Write);

  canViewUsers = (): boolean =>
    RuntimeConfig.hasPermission(Permission.Users, PermissionLevel.Read);

  loadData = async () => {
    const { id } = this.props.router.query;
    try {
      if (id && typeof id === "string" && id !== "add") {
        this.entity = await Group.get(id);
        await this.loadMembers();
        this.setState({ name: this.entity.name });
      }
    } finally {
      this.setState({ loading: false });
    }
  };

  loadMembers = async () => {
    const members = await this.entity.getMembers();
    members.sort((a, b) =>
      this.getDisplayName(a).localeCompare(this.getDisplayName(b)),
    );
    // Drop selections of users that are no longer members
    const ids = new Set(members.map((m) => m.id));
    this.setState({
      members,
      selectedIds: this.state.selectedIds.filter((id) => ids.has(id)),
    });
  };

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const isNew = !this.entity.id;
    this.setState({ saving: true, saved: false, error: "" });
    this.entity.name = this.state.name.trim();
    try {
      await this.entity.save();
      this.setState({ saved: true, wasCreated: isNew, name: this.entity.name });
      if (isNew) {
        this.props.router.replace("/admin/groups/" + this.entity.id);
      }
    } catch (err) {
      const code = err instanceof AjaxError ? err.appErrorCode : 0;
      this.setState({
        error: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorSave"),
      });
    } finally {
      this.setState({ saving: false });
    }
  };

  onDeleteConfirmed = async () => {
    this.setState({ showDeleteConfirm: false, error: "" });
    try {
      await this.entity.delete();
      this.props.router.push("/admin/groups");
    } catch (err) {
      const code = err instanceof AjaxError ? err.appErrorCode : 0;
      this.setState({
        error: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorDelete"),
      });
    }
  };

  // Search for users to add, leaving out those who are members already
  searchNonMembers = async (query: string): Promise<any[]> => {
    const options = new SearchOptions();
    options.includeUsers = true;
    options.keyword = query;
    const res = await Search.search(options);
    const memberIds = new Set(this.state.members.map((m) => m.id));
    return res.users.filter((u) => !memberIds.has(u.id));
  };

  updateMembers = async (action: () => Promise<void>) => {
    this.setState({ membersBusy: true, membersError: "" });
    try {
      await action();
      await this.loadMembers();
    } catch {
      this.setState({ membersError: this.props.t("errorSave") });
    } finally {
      this.setState({ membersBusy: false });
    }
  };

  addMembers = async (e: React.FormEvent) => {
    e.preventDefault();
    const ids = this.state.addUsers.map((u) => u.id);
    if (ids.length === 0) {
      return;
    }
    await this.updateMembers(async () => {
      await this.entity.addMembers(ids);
      this.setState({ addUsers: [] });
    });
  };

  removeMembers = async (ids: string[]) => {
    if (ids.length === 0) {
      return;
    }
    await this.updateMembers(async () => {
      const batchSize = 64;
      for (let i = 0; i < ids.length; i += batchSize) {
        await this.entity.removeMembers(ids.slice(i, i + batchSize));
      }
    });
  };

  toggleSelected = (userId: string, checked: boolean) => {
    const selected = this.state.selectedIds.filter((id) => id !== userId);
    if (checked) {
      selected.push(userId);
    }
    this.setState({ selectedIds: selected });
  };

  getDisplayName = (user: User): string =>
    RendererUtils.fullname(user.firstname, user.lastname) || user.email;

  getInitials = (user: User): string => {
    const fullname = RendererUtils.fullname(user.firstname, user.lastname);
    const parts = (fullname || user.email).split(/[\s@._-]+/).filter(Boolean);
    return parts
      .slice(0, 2)
      .map((p) => p.charAt(0))
      .join("")
      .toUpperCase();
  };

  getVisibleMembers = (): User[] => {
    const filter = this.state.memberFilter.trim().toLowerCase();
    if (!filter) {
      return this.state.members;
    }
    return this.state.members.filter((u) =>
      [u.email, RendererUtils.fullname(u.firstname, u.lastname)].some((v) =>
        (v || "").toLowerCase().includes(filter),
      ),
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    const backButton = (
      <Link href="/admin/groups" className="btn btn-sm btn-outline-secondary">
        <IconBack className="feather" /> {t("back")}
      </Link>
    );
    // Someone who may only manage membership gets neither delete nor save:
    // the name, and the group's existence, are not theirs to change.
    if (this.state.loading || !this.canManageGroups()) {
      return backButton;
    }
    return (
      <>
        {backButton}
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
          disabled={this.state.saving}
        >
          <IconSave className="feather" /> {t("save")}
        </Button>
      </>
    );
  };

  renderDetails = () => {
    const t = this.props.t;
    return (
      <Card className="admin-group-card">
        <Card.Body>
          <Form onSubmit={this.onSubmit} id="form">
            {this.state.error && (
              <Alert variant="danger">{this.state.error}</Alert>
            )}
            <Form.Group>
              <Form.Label htmlFor="name">{t("name")}</Form.Label>
              <Form.Control
                id="name"
                type="text"
                value={this.state.name}
                minLength={3}
                onChange={(e) => this.setState({ name: e.target.value })}
                required={true}
                readOnly={!this.canManageGroups()}
                autoFocus={!this.entity.id}
              />
            </Form.Group>
          </Form>
        </Card.Body>
      </Card>
    );
  };

  renderAddMembers = () => {
    const t = this.props.t;
    if (!this.canManageMembers()) {
      return <></>;
    }
    return (
      <Form onSubmit={this.addMembers} className="admin-group-add">
        <InputGroup>
          <UserSearchTypeahead
            t={t}
            id="search-users-typeahead"
            inputProps={{ id: "search-users" }}
            multiple={true}
            selected={this.state.addUsers}
            onChange={(selected) => this.setState({ addUsers: selected })}
            searchFn={this.searchNonMembers}
            disabled={this.state.membersBusy}
          />
          <Button
            type="submit"
            variant="primary"
            disabled={
              this.state.membersBusy || this.state.addUsers.length === 0
            }
          >
            <IconUserPlus className="feather" /> {t("add")}
          </Button>
        </InputGroup>
      </Form>
    );
  };

  renderMember = (user: User) => {
    const t = this.props.t;
    const canManage = this.canManageMembers();
    const fullname = RendererUtils.fullname(user.firstname, user.lastname);
    const selected = this.state.selectedIds.includes(user.id);
    const displayName = this.getDisplayName(user);
    return (
      <li
        key={user.id}
        className={
          "admin-group-member" +
          (selected ? " admin-group-member-selected" : "")
        }
      >
        {canManage && (
          <Form.Check
            type="checkbox"
            id={"member-" + user.id}
            aria-label={displayName}
            checked={selected}
            onChange={(e) => this.toggleSelected(user.id, e.target.checked)}
          />
        )}
        <span className="admin-group-avatar" aria-hidden="true">
          {this.getInitials(user)}
        </span>
        <div className="admin-group-member-text">
          <div className="admin-group-primary">
            {this.canViewUsers() ? (
              <Link href={`/admin/users/${user.id}`}>{displayName}</Link>
            ) : (
              displayName
            )}
          </div>
          {fullname && (
            <div className="admin-group-secondary">{user.email}</div>
          )}
        </div>
        {canManage && (
          <Button
            variant="outline-danger"
            size="sm"
            className="admin-group-action-btn"
            aria-label={t("remove")}
            title={t("remove")}
            disabled={this.state.membersBusy}
            onClick={() => this.removeMembers([user.id])}
          >
            <IconUserMinus className="feather" />
          </Button>
        )}
      </li>
    );
  };

  renderMembers = () => {
    const t = this.props.t;
    if (!this.entity.id) {
      return (
        <Card className="admin-group-card admin-group-card-pending">
          <Card.Body className="admin-group-empty">
            <IconUsers className="feather" />
            <p>{t("groupSaveToAddMembers")}</p>
          </Card.Body>
        </Card>
      );
    }
    const canManage = this.canManageMembers();
    const members = this.state.members;
    const visible = this.getVisibleMembers();
    const visibleIds = visible.map((u) => u.id);
    const allSelected =
      visible.length > 0 &&
      visibleIds.every((id) => this.state.selectedIds.includes(id));
    const numSelected = this.state.selectedIds.length;
    return (
      <Card className="admin-group-card admin-group-members-card">
        <div className="admin-group-members-header">
          <h2 className="admin-group-card-title mb-0">
            {t("members")}
            <span
              className={
                "admin-groups-member-count" +
                (members.length === 0 ? " admin-groups-member-count-empty" : "")
              }
            >
              {visible.length !== members.length
                ? `${visible.length} / ${members.length}`
                : members.length}
            </span>
          </h2>
          {members.length > 0 && (
            <InputGroup size="sm" className="admin-group-quickfilter">
              <InputGroup.Text>
                <IconSearch className="feather" />
              </InputGroup.Text>
              <Form.Control
                type="search"
                placeholder={t("filterPlaceholder")}
                aria-label={t("filterPlaceholder")}
                value={this.state.memberFilter}
                onChange={(e) =>
                  this.setState({ memberFilter: e.target.value })
                }
              />
            </InputGroup>
          )}
        </div>
        {canManage && (
          <div className="admin-group-members-section">
            {this.renderAddMembers()}
          </div>
        )}
        {this.state.membersError && (
          <Alert variant="danger" className="m-3 mb-0">
            {this.state.membersError}
          </Alert>
        )}
        {canManage && visible.length > 0 && (
          <div className="admin-group-bulkbar">
            <Form.Check
              type="checkbox"
              id="member-select-all"
              label={t("selectAll")}
              checked={allSelected}
              onChange={(e) =>
                this.setState({
                  selectedIds: e.target.checked
                    ? Array.from(
                        new Set([...this.state.selectedIds, ...visibleIds]),
                      )
                    : this.state.selectedIds.filter(
                        (id) => !visibleIds.includes(id),
                      ),
                })
              }
            />
            {numSelected > 0 && (
              <Button
                variant="outline-danger"
                size="sm"
                disabled={this.state.membersBusy}
                onClick={() => this.removeMembers(this.state.selectedIds)}
              >
                <IconUserMinus className="feather" />{" "}
                {t("removeSelected", { count: numSelected })}
              </Button>
            )}
          </div>
        )}
        {visible.length === 0 ? (
          <div className="admin-group-empty">
            <IconUsers className="feather" />
            <p>{members.length === 0 ? t("noMembers") : t("noRecords")}</p>
          </div>
        ) : (
          <ul className="admin-group-member-list" aria-label={t("members")}>
            {visible.map((user) => this.renderMember(user))}
          </ul>
        )}
      </Card>
    );
  };

  render() {
    const t = this.props.t;
    const headline = t(this.entity.id ? "editGroup" : "addGroup");

    if (this.state.loading) {
      return (
        <FullLayout headline={headline} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        <Row className="g-3">
          <Col lg="4">{this.renderDetails()}</Col>
          <Col lg="8">{this.renderMembers()}</Col>
        </Row>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={t("confirmDeleteGroup")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.onDeleteConfirmed}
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
      EditGroup as any,
      Permission.Groups,
      PermissionLevel.Read,
    ) as any,
  ),
);
