import React from "react";
import { Form, InputGroup } from "react-bootstrap";
import {
  Plus as IconPlus,
  Download as IconDownload,
  Search as IconSearch,
  Inbox as IconEmpty,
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
import RuntimeConfig from "@/components/RuntimeConfig";
import { Permission, PermissionLevel } from "@/types/Permission";
import CloudFeatureHint from "@/components/CloudFeatureHint";
import Group from "@/types/Group";

type SortKey = "name" | "members";

interface State {
  loading: boolean;
  quickFilter: string;
  sortKey: SortKey;
  sortAsc: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Groups extends React.Component<Props, State> {
  data: Group[] = [];
  ExcellentExport: any;

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      quickFilter: "",
      sortKey: "name",
      sortAsc: true,
    };
  }

  componentDidMount = async () => {
    if (this.isUnavailable()) {
      return;
    }
    await this.loadExport();
    this.loadItems();
  };

  isUnavailable = (): boolean =>
    RuntimeConfig.INFOS.cloudHosted && !RuntimeConfig.INFOS.subscriptionActive;

  loadExport = async () => {
    this.ExcellentExport = (await import("excellentexport")).default;
  };

  loadItems = async () => {
    try {
      this.data = await Group.list();
    } finally {
      this.setState({ loading: false });
    }
  };

  openGroup = (id: string) => {
    this.props.router.push(`/admin/groups/${id}`);
  };

  getVisibleItems = (): Group[] => {
    const filter = this.state.quickFilter.trim().toLowerCase();
    const items = filter
      ? this.data.filter((g) => g.name.toLowerCase().includes(filter))
      : [...this.data];
    const dir = this.state.sortAsc ? 1 : -1;
    items.sort((a, b) => {
      let res = 0;
      if (this.state.sortKey === "members") {
        res = a.userCount - b.userCount;
      }
      return (res || a.name.localeCompare(b.name)) * dir;
    });
    return items;
  };

  onSort = (key: SortKey) => {
    this.setState({
      sortKey: key,
      sortAsc: this.state.sortKey === key ? !this.state.sortAsc : true,
    });
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const rows = this.getVisibleItems().map((g) => [g.name, g.userCount]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-groups", format: "xlsx" },
      [
        {
          name: "Seatsurfing Groups",
          from: { array: [[t("name"), t("members")], ...rows] },
        },
      ],
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    return (
      <>
        {!this.state.loading && this.data.length > 0 && (
          // ExcellentExport needs an anchor element to attach the download to
          <a
            download="seatsurfing-groups.xlsx"
            href="#"
            className="btn btn-sm btn-outline-secondary"
            onClick={this.exportTable}
          >
            <IconDownload className="feather" /> {t("download")}
          </a>
        )}
        {RuntimeConfig.hasPermission(
          Permission.Groups,
          PermissionLevel.Admin,
        ) && (
          <Link
            href="/admin/groups/add"
            className="btn btn-sm btn-outline-secondary"
          >
            <IconPlus className="feather" /> {t("add")}
          </Link>
        )}
      </>
    );
  };

  renderSortHeader = (key: SortKey, label: string, className?: string) => {
    const active = this.state.sortKey === key;
    const Icon = active && !this.state.sortAsc ? IconSortDesc : IconSortAsc;
    return (
      <th
        className={className}
        aria-sort={
          active ? (this.state.sortAsc ? "ascending" : "descending") : "none"
        }
      >
        <button
          type="button"
          className={
            "admin-groups-sort" + (active ? " admin-groups-sort-active" : "")
          }
          onClick={() => this.onSort(key)}
        >
          {label}
          {active && <Icon className="feather" />}
        </button>
      </th>
    );
  };

  renderItem = (group: Group) => {
    return (
      <tr
        key={group.id}
        tabIndex={0}
        onClick={() => this.openGroup(group.id)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            this.openGroup(group.id);
          }
        }}
      >
        <td>
          <span className="admin-groups-primary">{group.name}</span>
        </td>
        <td className="admin-groups-members">
          <span
            className={
              "admin-groups-member-count" +
              (group.userCount === 0 ? " admin-groups-member-count-empty" : "")
            }
          >
            {group.userCount}
          </span>
        </td>
      </tr>
    );
  };

  renderEmpty = (text: string, showAdd: boolean) => {
    const t = this.props.t;
    return (
      <div className="admin-groups-empty">
        <IconEmpty className="feather" />
        <p>{text}</p>
        {showAdd &&
          RuntimeConfig.hasPermission(
            Permission.Groups,
            PermissionLevel.Admin,
          ) && (
            <Link href="/admin/groups/add" className="btn btn-sm btn-primary">
              <IconPlus className="feather" /> {t("addGroup")}
            </Link>
          )}
      </div>
    );
  };

  renderResults = () => {
    const t = this.props.t;
    if (this.state.loading) {
      return (
        <div className="admin-groups-card">
          <Loading />
        </div>
      );
    }
    if (this.data.length === 0) {
      return (
        <div className="admin-groups-card">
          {this.renderEmpty(t("noGroups"), true)}
        </div>
      );
    }
    const items = this.getVisibleItems();
    return (
      <div className="admin-groups-card">
        <div className="admin-groups-card-header">
          <span className="admin-groups-card-title">
            {t("groups")}
            <span className="admin-groups-count">
              {items.length !== this.data.length
                ? `${items.length} / ${this.data.length}`
                : this.data.length}
            </span>
          </span>
          <InputGroup size="sm" className="admin-groups-quickfilter">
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
          this.renderEmpty(t("noRecords"), false)
        ) : (
          <div className="table-responsive">
            <table
              className="table admin-groups-table clickable-table"
              id="datatable"
            >
              <thead>
                <tr>
                  {this.renderSortHeader("name", t("name"))}
                  {this.renderSortHeader(
                    "members",
                    t("members"),
                    "admin-groups-members",
                  )}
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
    if (this.isUnavailable()) {
      return (
        <FullLayout headline={t("groups")}>
          <CloudFeatureHint />
        </FullLayout>
      );
    }
    return (
      <FullLayout headline={t("groups")} buttons={this.renderButtons()}>
        {this.renderResults()}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Groups as any,
      Permission.Groups,
      PermissionLevel.Read,
    ) as any,
  ),
);
