import React from "react";
import {
  Badge,
  Button,
  Form,
  InputGroup,
  OverlayTrigger,
  Tooltip,
} from "react-bootstrap";
import {
  Plus as IconPlus,
  Download as IconDownload,
  Shield as IconAdmin,
  Search as IconSearch,
  RotateCcw as IconReset,
  Users as IconEmpty,
  Lock as IconSecondFactor,
  Cpu as IconServiceAccount,
  ChevronUp as IconSortAsc,
  ChevronDown as IconSortDesc,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import User from "@/types/User";
import AuthProvider from "@/types/AuthProvider";
import RuntimeConfig from "@/components/RuntimeConfig";
import RendererUtils from "@/util/RendererUtils";
import Formatting from "@/util/Formatting";
import Role from "@/types/Role";
import { Permission, PermissionLevel } from "@/types/Permission";
import DateTimePicker from "@/components/DateTimePicker";
import DateUtil from "@/util/DateUtil";

const TYPE_FILTERS = ["all", "person", "service"] as const;
type TypeFilter = (typeof TYPE_FILTERS)[number];
const TYPE_FILTER_LABELS: Record<TypeFilter, string> = {
  all: "all",
  person: "personAccounts",
  service: "serviceAccounts",
};

type SortKey = "name" | "lastActivity" | "createdAt";

type DateInputKey =
  | "activityFromInput"
  | "activityToInput"
  | "createdFromInput"
  | "createdToInput";

interface State {
  loading: boolean;
  typeFilter: TypeFilter;
  // Applied filters; the inputs below only take effect on "Search"
  roleFilter: string;
  activityFrom: Date | null;
  activityTo: Date | null;
  activityNever: boolean;
  createdFrom: Date | null;
  createdTo: Date | null;
  roleInput: string;
  activityFromInput: Date | null;
  activityToInput: Date | null;
  createdFromInput: Date | null;
  createdToInput: Date | null;
  quickFilter: string;
  sortKey: SortKey;
  sortAsc: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Users extends React.Component<Props, State> {
  authProviders: { [key: string]: string } = {};
  roles: Role[] = [];
  roleNames: { [key: string]: string } = {};
  data: User[] = [];
  ExcellentExport: any;
  metadataLoaded: boolean = false;
  loadItemsSeq: number = 0;
  quickFilterTimer: ReturnType<typeof setTimeout> | null = null;

  constructor(props: any) {
    super(props);
    // A repeated query parameter (?q=a&q=b) is an array: use the first value
    const param = (name: string): string => {
      const value = this.props.router.query[name];
      return (Array.isArray(value) ? value[0] : value) ?? "";
    };
    const type = param("type") as TypeFilter;
    const role = param("role");
    const dateParam = (name: string): Date | null => {
      const value = param(name);
      if (!DateUtil.isValidDate(value)) {
        return null;
      }
      const [y, m, d] = value.split("-").map(Number);
      return new Date(y, m - 1, d);
    };
    const activityFrom = dateParam("activityFrom");
    const activityTo = dateParam("activityTo");
    const createdFrom = dateParam("createdFrom");
    const createdTo = dateParam("createdTo");
    this.state = {
      loading: true,
      typeFilter: TYPE_FILTERS.includes(type) ? type : "all",
      roleFilter: role,
      activityFrom,
      activityTo,
      activityNever: param("activityNever") === "1",
      createdFrom,
      createdTo,
      roleInput: role,
      activityFromInput: activityFrom,
      activityToInput: activityTo,
      createdFromInput: createdFrom,
      createdToInput: createdTo,
      quickFilter: param("q"),
      sortKey: "name",
      sortAsc: true,
    };
  }

  componentDidMount = async () => {
    this.loadExport();
    await this.loadMetadata();
    this.loadItems();
  };

  componentWillUnmount = () => {
    if (this.quickFilterTimer) {
      clearTimeout(this.quickFilterTimer);
    }
  };

  loadExport = async () => {
    this.ExcellentExport = (await import("excellentexport")).default;
    // The download link is only shown once the export module is available
    this.forceUpdate();
  };

  loadMetadata = async () => {
    // Uses the public (id + name only) listing so that displaying a user's
    // auth provider doesn't require the org_settings permission.
    const providers = await AuthProvider.listPublicForOrg(
      RuntimeConfig.INFOS.organizationId,
    );
    providers.forEach((provider) => {
      this.authProviders[provider.id] = provider.name;
    });
    // Role names are resolved once for the whole table rather than per row.
    if (RuntimeConfig.hasPermission(Permission.Roles, PermissionLevel.Read)) {
      this.roles = (await Role.list()).sort((a, b) =>
        a.name.localeCompare(b.name),
      );
      this.roles.forEach((role) => {
        this.roleNames[role.id] = role.name;
      });
    }
    this.metadataLoaded = true;
  };

  loadItems = async () => {
    // Ignore responses of requests superseded by a newer search
    const requestSeq = ++this.loadItemsSeq;
    // Searched on the server: without a search term, the list is capped
    const search = this.state.quickFilter.trim();
    const data = await User.list({ search: search || null });
    if (requestSeq !== this.loadItemsSeq) {
      return;
    }
    this.data = data;
    this.setState({ loading: false });
  };

  // Keeps the filters in the URL, so they survive navigating to a user and
  // back.
  updateUrlParams = () => {
    const q = this.state.quickFilter.trim();
    this.props.router.replace(
      {
        pathname: this.props.router.pathname,
        query: {
          ...(this.state.typeFilter !== "all" && {
            type: this.state.typeFilter,
          }),
          ...(this.state.roleFilter && { role: this.state.roleFilter }),
          ...(this.state.activityFrom && {
            activityFrom: this.toDateParam(this.state.activityFrom),
          }),
          ...(this.state.activityTo && {
            activityTo: this.toDateParam(this.state.activityTo),
          }),
          ...(this.state.activityNever && { activityNever: "1" }),
          ...(this.state.createdFrom && {
            createdFrom: this.toDateParam(this.state.createdFrom),
          }),
          ...(this.state.createdTo && {
            createdTo: this.toDateParam(this.state.createdTo),
          }),
          ...(q && { q }),
        },
      },
      undefined,
      { shallow: true },
    );
  };

  toDateParam = (date: Date): string => {
    return DateUtil.formatToDateTimeString(date).split("T")[0];
  };

  canEdit = () => {
    return RuntimeConfig.hasPermission(Permission.Users, PermissionLevel.Admin);
  };

  isServiceAccount = (user: User) => {
    return (
      user.accountType === User.AccountTypeServiceAccountRO ||
      user.accountType === User.AccountTypeServiceAccountRW
    );
  };

  openUser = (user: User) => {
    this.props.router.push(`/admin/users/${user.id}`);
  };

  getFullname = (user: User): string => {
    if (this.isServiceAccount(user)) {
      return "";
    }
    return RendererUtils.fullname(user.firstname, user.lastname);
  };

  getName = (user: User): string => {
    return this.getFullname(user) || user.email;
  };

  getAuthProvider = (user: User): string => {
    if (user.passwordPending) {
      return this.props.t("passwordPending");
    }
    if (user.requirePassword) {
      return this.props.t("password");
    }
    return this.authProviders[user.authProviderId] ?? "";
  };

  // A user may hold several roles, or none at all.
  getRoleNames = (user: User): string[] => {
    return user.roleIds
      .map((id) => this.roleNames[id])
      .filter((name) => name)
      .sort();
  };

  matchesType = (user: User, type: TypeFilter): boolean => {
    switch (type) {
      case "person":
        return !this.isServiceAccount(user);
      case "service":
        return this.isServiceAccount(user);
      default:
        return true;
    }
  };

  // Users without a date are excluded once a bound is set
  matchesDateRange = (
    value: Date | null,
    from: Date | null,
    to: Date | null,
  ): boolean => {
    if (!from && !to) {
      return true;
    }
    if (!value) {
      return false;
    }
    return (
      (!from || value >= DateUtil.setHoursToMin(new Date(from))) &&
      (!to || value <= DateUtil.setHoursToMax(new Date(to)))
    );
  };

  // Same fields as the server-side search, so both yield the same result
  matchesQuickFilter = (user: User, filter: string): boolean => {
    return [user.email, user.firstname, user.lastname].some((v) =>
      (v || "").toLowerCase().includes(filter),
    );
  };

  countType = (type: TypeFilter): number => {
    return this.data.filter((u) => this.matchesType(u, type)).length;
  };

  getVisibleItems = (): User[] => {
    const quickFilter = this.state.quickFilter.trim().toLowerCase();
    const items = this.data.filter(
      (u) =>
        this.matchesType(u, this.state.typeFilter) &&
        (!this.state.roleFilter || u.roleIds.includes(this.state.roleFilter)) &&
        (this.state.activityNever
          ? !u.lastActivity
          : this.matchesDateRange(
              u.lastActivity,
              this.state.activityFrom,
              this.state.activityTo,
            )) &&
        this.matchesDateRange(
          u.createdAt,
          this.state.createdFrom,
          this.state.createdTo,
        ) &&
        (!quickFilter || this.matchesQuickFilter(u, quickFilter)),
    );
    const dir = this.state.sortAsc ? 1 : -1;
    const byName = (a: User, b: User) =>
      this.getName(a).localeCompare(this.getName(b));
    items.sort((a, b) => {
      const sortKey = this.state.sortKey;
      if (sortKey === "lastActivity" || sortKey === "createdAt") {
        // Users without a date (never active, or created before the
        // creation date was recorded) are always listed last
        const ta = a[sortKey]?.getTime() ?? null;
        const tb = b[sortKey]?.getTime() ?? null;
        if (ta === null || tb === null) {
          if (ta === tb) return byName(a, b);
          return ta === null ? 1 : -1;
        }
        return (ta - tb) * dir || byName(a, b);
      }
      return byName(a, b) * dir;
    });
    return items;
  };

  onSort = (key: SortKey) => {
    this.setState({
      sortKey: key,
      sortAsc:
        this.state.sortKey === key
          ? !this.state.sortAsc
          : // Most recent date first
            key === "name",
    });
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const headers = [
      t("firstname"),
      t("lastname"),
      t("emailAddress"),
      t("accountType"),
      t("roles"),
      t("loginMeans"),
      t("secondFactor"),
      t("lastActivity"),
      t("createdAt"),
    ];
    const rows = this.getVisibleItems().map((u) => [
      this.isServiceAccount(u) ? "" : u.firstname,
      this.isServiceAccount(u) ? "" : u.lastname,
      u.email,
      RendererUtils.accountTypeName(u.accountType, t),
      this.getRoleNames(u).join(", "),
      this.getAuthProvider(u),
      RendererUtils.stateXls(u.totpEnabled || u.hasPasskeys, t),
      u.lastActivity
        ? Formatting.getFormatterShort(true).format(u.lastActivity)
        : "",
      u.createdAt ? Formatting.getFormatterShort(true).format(u.createdAt) : "",
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-users", format: "xlsx" },
      [{ name: "Seatsurfing Users", from: { array: [headers, ...rows] } }],
    );
  };

  renderAvatar = (user: User) => {
    if (this.isServiceAccount(user)) {
      return (
        <span
          className="admin-users-avatar admin-users-avatar-service"
          aria-hidden={true}
        >
          <IconServiceAccount className="feather" />
        </span>
      );
    }
    return (
      <span className="admin-users-avatar" aria-hidden={true}>
        {RendererUtils.initials(user.firstname, user.lastname, user.email)}
      </span>
    );
  };

  renderStatus = (user: User) => {
    const t = this.props.t;
    return (
      <div className="admin-bookings-badges">
        {this.isServiceAccount(user) && (
          <Badge bg="secondary-subtle" text="secondary-emphasis">
            {RendererUtils.accountTypeName(user.accountType, t)}
          </Badge>
        )}
        {user.disabled && (
          <Badge bg="danger-subtle" text="danger-emphasis">
            {t("disabled")}
          </Badge>
        )}
        {user.banExpiry && (
          <Badge bg="warning-subtle" text="warning-emphasis">
            {t("accountLocked")}
          </Badge>
        )}
        {(user.totpEnabled || user.hasPasskeys) && (
          <Badge bg="success-subtle" text="success-emphasis">
            <IconSecondFactor className="feather admin-bookings-badge-icon" />{" "}
            {t("secondFactor")}
          </Badge>
        )}
      </div>
    );
  };

  renderItem = (user: User) => {
    const t = this.props.t;
    const name = this.getFullname(user);
    const roleNames = this.getRoleNames(user);
    const clickable = this.canEdit();
    const systemRoles = user.systemRoleNames.join(", ");
    return (
      <tr
        key={user.id}
        tabIndex={clickable ? 0 : undefined}
        onClick={clickable ? () => this.openUser(user) : undefined}
        onKeyDown={
          clickable
            ? (e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  this.openUser(user);
                }
              }
            : undefined
        }
        style={clickable ? undefined : { cursor: "default" }}
      >
        <td>
          <div className="admin-users-identity">
            {this.renderAvatar(user)}
            <div>
              <div className="admin-bookings-primary">
                {name || user.email}
                {systemRoles && (
                  <OverlayTrigger
                    placement="top"
                    overlay={<Tooltip>{systemRoles}</Tooltip>}
                  >
                    <span role="img" aria-label={systemRoles}>
                      <IconAdmin className="feather admin-users-admin-icon" />
                    </span>
                  </OverlayTrigger>
                )}
              </div>
              {name && (
                <div className="admin-bookings-secondary">{user.email}</div>
              )}
            </div>
          </div>
        </td>
        <td>
          {roleNames.length > 0 ? (
            <div className="admin-users-roles">
              {roleNames.map((role) => (
                <Badge key={role} bg="primary-subtle" text="primary-emphasis">
                  {role}
                </Badge>
              ))}
            </div>
          ) : (
            <span className="admin-users-muted">–</span>
          )}
        </td>
        <td>{this.getAuthProvider(user)}</td>
        <td>{this.renderStatus(user)}</td>
        <td className="admin-users-activity">
          {user.lastActivity ? (
            Formatting.getFormatterShort(true).format(user.lastActivity)
          ) : (
            <span className="admin-users-muted">{t("never")}</span>
          )}
        </td>
        <td className="admin-users-activity">
          {user.createdAt ? (
            Formatting.getFormatterShort(true).format(user.createdAt)
          ) : (
            <span className="admin-users-muted">{t("unknown")}</span>
          )}
        </td>
      </tr>
    );
  };

  renderSortHeader = (key: SortKey, label: string) => {
    const active = this.state.sortKey === key;
    const Icon = active && !this.state.sortAsc ? IconSortDesc : IconSortAsc;
    return (
      <th
        aria-sort={
          active ? (this.state.sortAsc ? "ascending" : "descending") : "none"
        }
      >
        <button
          type="button"
          className={
            "admin-bookings-sort" +
            (active ? " admin-bookings-sort-active" : "")
          }
          onClick={() => this.onSort(key)}
        >
          {label}
          {active && <Icon className="feather" />}
        </button>
      </th>
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    return (
      <>
        {this.ExcellentExport && this.data.length > 0 && (
          // ExcellentExport needs an anchor element to attach the download to
          <a
            download="seatsurfing-users.xlsx"
            href="#"
            className="btn btn-sm btn-outline-secondary"
            onClick={this.exportTable}
          >
            <IconDownload className="feather" /> {t("download")}
          </a>
        )}
        {this.canEdit() && (
          <Link
            href="/admin/users/add"
            className="btn btn-sm btn-outline-secondary"
          >
            <IconPlus className="feather" /> {t("add")}
          </Link>
        )}
      </>
    );
  };

  onFilterSubmit = (e: any) => {
    e.preventDefault();
    this.setState(
      {
        roleFilter: this.state.roleInput,
        activityFrom: this.state.activityFromInput,
        activityTo: this.state.activityToInput,
        createdFrom: this.state.createdFromInput,
        createdTo: this.state.createdToInput,
      },
      this.updateUrlParams,
    );
  };

  onFilterReset = () => {
    const reload =
      this.state.quickFilter.trim() !== "" || this.quickFilterTimer !== null;
    if (this.quickFilterTimer) {
      clearTimeout(this.quickFilterTimer);
    }
    this.setState(
      {
        typeFilter: "all",
        roleFilter: "",
        activityFrom: null,
        activityTo: null,
        activityNever: false,
        createdFrom: null,
        createdTo: null,
        roleInput: "",
        activityFromInput: null,
        activityToInput: null,
        createdFromInput: null,
        createdToInput: null,
        quickFilter: "",
        loading: reload,
      },
      () => {
        this.updateUrlParams();
        if (reload) {
          this.loadItems();
        }
      },
    );
  };

  // Filters the loaded list right away; the debounced server search also
  // finds users beyond the capped unfiltered list.
  onQuickFilterChange = (value: string) => {
    this.setState({ quickFilter: value });
    if (this.quickFilterTimer) {
      clearTimeout(this.quickFilterTimer);
    }
    this.quickFilterTimer = setTimeout(() => {
      this.quickFilterTimer = null;
      this.updateUrlParams();
      this.loadItems();
    }, 300);
  };

  renderDateFilter = (
    id: string,
    label: string,
    key: DateInputKey,
    disabled: boolean = false,
  ) => {
    return (
      <Form.Group>
        <Form.Label htmlFor={id}>{label}</Form.Label>
        <DateTimePicker
          id={id}
          disabled={disabled}
          value={this.state[key]}
          onChange={(value: Date) =>
            this.setState({ [key]: value } as Pick<State, DateInputKey>)
          }
          onClear={() =>
            this.setState({ [key]: null } as Pick<State, DateInputKey>)
          }
        />
      </Form.Group>
    );
  };

  renderFilter = () => {
    const t = this.props.t;
    return (
      <Form onSubmit={this.onFilterSubmit} className="admin-bookings-filter">
        <div className="admin-bookings-filter-grid admin-bookings-filter-grid-3">
          {this.renderDateFilter(
            "filter-activity-from",
            t("lastActivityFrom"),
            "activityFromInput",
            this.state.activityNever,
          )}
          {this.renderDateFilter(
            "filter-activity-to",
            t("lastActivityTo"),
            "activityToInput",
            this.state.activityNever,
          )}
          <Form.Group className="admin-bookings-current">
            <Form.Check
              type="switch"
              id="filter-activity-never"
              role="switch"
              label={t("lastActivityNever")}
              checked={this.state.activityNever}
              onChange={(e) =>
                this.setState(
                  { activityNever: e.target.checked },
                  this.updateUrlParams,
                )
              }
            />
          </Form.Group>
          {this.renderDateFilter(
            "filter-created-from",
            t("createdFrom"),
            "createdFromInput",
          )}
          {this.renderDateFilter(
            "filter-created-to",
            t("createdTo"),
            "createdToInput",
          )}
          {this.roles.length > 0 && (
            <Form.Group>
              <Form.Label htmlFor="filter-role">{t("role")}</Form.Label>
              <Form.Select
                id="filter-role"
                value={this.state.roleInput}
                onChange={(e) => this.setState({ roleInput: e.target.value })}
              >
                <option value="">({t("all")})</option>
                {this.roles.map((role) => (
                  <option key={role.id} value={role.id}>
                    {role.name}
                  </option>
                ))}
              </Form.Select>
            </Form.Group>
          )}
        </div>
        <div className="admin-bookings-filter-footer">
          <div
            className="admin-bookings-periods"
            role="group"
            aria-label={t("accountType")}
          >
            {TYPE_FILTERS.map((type) => (
              <button
                key={type}
                type="button"
                className="admin-bookings-chip"
                aria-pressed={this.state.typeFilter === type}
                onClick={() =>
                  this.setState({ typeFilter: type }, this.updateUrlParams)
                }
              >
                {t(TYPE_FILTER_LABELS[type])}{" "}
                <span className="admin-users-muted">
                  {this.countType(type)}
                </span>
              </button>
            ))}
          </div>
          <div className="admin-bookings-filter-actions">
            <Button
              variant="link"
              type="button"
              className="admin-bookings-reset"
              onClick={this.onFilterReset}
            >
              <IconReset className="feather" /> {t("reset")}
            </Button>
            <Button variant="primary" type="submit">
              <IconSearch className="feather" /> {t("search")}
            </Button>
          </div>
        </div>
      </Form>
    );
  };

  renderResults = () => {
    const t = this.props.t;
    if (this.data.length === 0 && !this.state.quickFilter.trim()) {
      return (
        <div className="admin-bookings-results">
          <div className="admin-bookings-empty">
            <IconEmpty className="feather" />
            <p>{t("noRecords")}</p>
          </div>
        </div>
      );
    }
    const items = this.getVisibleItems();
    return (
      <div className="admin-bookings-results">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">
            {t("numRecords")}
            <span className="admin-bookings-count">
              {items.length !== this.data.length
                ? `${items.length} / ${this.data.length}`
                : this.data.length}
            </span>
          </span>
          <InputGroup size="sm" className="admin-bookings-quickfilter">
            <InputGroup.Text>
              <IconSearch className="feather" />
            </InputGroup.Text>
            <Form.Control
              type="search"
              placeholder={t("filterResults")}
              aria-label={t("filterResults")}
              value={this.state.quickFilter}
              onChange={(e) => this.onQuickFilterChange(e.target.value)}
            />
          </InputGroup>
        </div>
        {items.length === 0 ? (
          <div className="admin-bookings-empty">
            <IconEmpty className="feather" />
            <p>{t("noRecords")}</p>
          </div>
        ) : (
          <div className="table-responsive">
            <table
              className={
                "table admin-bookings-table" +
                (this.canEdit() ? " clickable-table" : "")
              }
              id="datatable"
            >
              <thead>
                <tr>
                  {this.renderSortHeader("name", t("user"))}
                  <th>{t("roles")}</th>
                  <th>{t("loginMeans")}</th>
                  <th>{t("status")}</th>
                  {this.renderSortHeader("lastActivity", t("lastActivity"))}
                  {this.renderSortHeader("createdAt", t("createdAt"))}
                </tr>
              </thead>
              <tbody>{items.map((item) => this.renderItem(item))}</tbody>
            </table>
          </div>
        )}
      </div>
    );
  };

  render() {
    const t = this.props.t;
    if (!this.metadataLoaded) {
      return (
        <FullLayout headline={t("users")} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }
    return (
      <FullLayout headline={t("users")} buttons={this.renderButtons()}>
        <>
          {this.renderFilter()}
          {this.state.loading ? (
            <div className="admin-bookings-results">
              <Loading />
            </div>
          ) : (
            this.renderResults()
          )}
        </>
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(Users as any, Permission.Users, PermissionLevel.Read) as any,
  ),
);
