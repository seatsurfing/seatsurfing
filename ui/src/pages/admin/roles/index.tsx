import React from "react";
import { Badge, Form, InputGroup } from "react-bootstrap";
import {
  Plus as IconPlus,
  Search as IconSearch,
  Shield as IconShield,
  Lock as IconLock,
  Inbox as IconEmpty,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import Role, { PermissionDefinition } from "@/types/Role";
import { Permission, PermissionLevel } from "@/types/Permission";

interface State {
  loading: boolean;
  quickFilter: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Roles extends React.Component<Props, State> {
  data: Role[] = [];
  definitions: PermissionDefinition[] = [];

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      quickFilter: "",
    };
  }

  componentDidMount = () => {
    this.loadItems();
  };

  loadItems = async () => {
    const [roles, definitions] = await Promise.all([
      Role.list(),
      PermissionDefinition.list(),
    ]);
    this.data = roles;
    this.definitions = definitions;
    this.setState({ loading: false });
  };

  openRole = (id: string) => {
    this.props.router.push(`/admin/roles/${encodeURIComponent(id)}`);
  };

  getGrantedCount = (role: Role): number =>
    this.definitions.filter(
      (definition) =>
        (role.permissions[definition.key] ?? PermissionLevel.None) >
        PermissionLevel.None,
    ).length;

  getVisibleItems = (): Role[] => {
    const query = this.state.quickFilter.trim().toLowerCase();
    if (!query) {
      return this.data;
    }
    return this.data.filter(
      (role) =>
        role.name.toLowerCase().includes(query) ||
        role.description.toLowerCase().includes(query),
    );
  };

  renderCoverage = (role: Role) => {
    const total = this.definitions.length;
    const count = this.getGrantedCount(role);
    const percent = total > 0 ? Math.round((count / total) * 100) : 0;
    return (
      <div className="admin-roles-coverage">
        <span className="admin-roles-coverage-value">
          {this.props.t("countOfTotal", { count, total })}
        </span>
        <div
          className="admin-roles-coverage-bar"
          role="progressbar"
          aria-label={this.props.t("grantedPermissions")}
          aria-valuemin={0}
          aria-valuemax={total}
          aria-valuenow={count}
        >
          <span style={{ width: percent + "%" }} />
        </div>
      </div>
    );
  };

  renderItem = (role: Role) => {
    const t = this.props.t;
    return (
      <tr
        key={role.id}
        tabIndex={0}
        onClick={() => this.openRole(role.id)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            this.openRole(role.id);
          }
        }}
      >
        <td>
          <div className="admin-roles-name">
            <span
              className={
                "admin-roles-icon" +
                (role.system ? " admin-roles-icon-system" : "")
              }
              aria-hidden={true}
            >
              {role.system ? (
                <IconLock className="feather" />
              ) : (
                <IconShield className="feather" />
              )}
            </span>
            <div className="admin-roles-name-text">
              <div className="admin-roles-primary">
                {role.name}
                {role.system && (
                  <Badge bg="secondary" className="ms-2">
                    {t("systemRole")}
                  </Badge>
                )}
              </div>
              {role.description && (
                <div
                  className="admin-roles-secondary admin-roles-description"
                  title={role.description}
                >
                  {role.description}
                </div>
              )}
            </div>
          </div>
        </td>
        <td className="admin-roles-coverage-cell">
          {this.renderCoverage(role)}
        </td>
      </tr>
    );
  };

  renderEmpty = () => (
    <div className="admin-bookings-empty">
      <IconEmpty className="feather" />
      <p>{this.props.t("noRecords")}</p>
    </div>
  );

  renderResults = () => {
    const t = this.props.t;
    if (this.state.loading) {
      return (
        <div className="admin-bookings-results">
          <Loading />
        </div>
      );
    }
    if (this.data.length === 0) {
      return <div className="admin-bookings-results">{this.renderEmpty()}</div>;
    }
    const items = this.getVisibleItems();
    return (
      <div className="admin-bookings-results">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">
            {t("roles")}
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
              onChange={(e) => this.setState({ quickFilter: e.target.value })}
            />
          </InputGroup>
        </div>
        {items.length === 0 ? (
          this.renderEmpty()
        ) : (
          <div className="table-responsive">
            <table className="table admin-bookings-table clickable-table">
              <thead>
                <tr>
                  <th>{t("role")}</th>
                  <th>{t("grantedPermissions")}</th>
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
    const buttons = RuntimeConfig.hasPermission(
      Permission.Roles,
      PermissionLevel.Admin,
    ) ? (
      <Link
        href="/admin/roles/add"
        className="btn btn-sm btn-outline-secondary"
      >
        <IconPlus className="feather" /> {this.props.t("add")}
      </Link>
    ) : (
      <></>
    );

    return (
      <FullLayout headline={this.props.t("roles")} buttons={buttons}>
        {this.renderResults()}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(Roles as any, Permission.Roles, PermissionLevel.Read) as any,
  ),
);
