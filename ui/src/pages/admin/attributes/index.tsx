import React from "react";
import { Form, InputGroup } from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Plus as IconPlus,
  Download as IconDownload,
  Search as IconSearch,
  Inbox as IconEmpty,
  Check as IconCheck,
  Minus as IconMinus,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import { NextRouter } from "next/router";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import SpaceAttribute from "@/types/SpaceAttribute";
import RendererUtils from "@/util/RendererUtils";
import AttributeTypeIcon, {
  attributeTypeLabelKey,
} from "@/components/AttributeTypeIcon";

interface State {
  loading: boolean;
  quickFilter: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Attributes extends React.Component<Props, State> {
  data: SpaceAttribute[] = [];
  ExcellentExport: any;

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      quickFilter: "",
    };
  }

  componentDidMount = async () => {
    this.ExcellentExport = (await import("excellentexport")).default;
    this.loadItems();
  };

  loadItems = async () => {
    this.data = await SpaceAttribute.list();
    this.data.sort((a, b) => a.label.localeCompare(b.label));
    this.setState({ loading: false });
  };

  openItem = (id: string) => {
    this.props.router.push(`/admin/attributes/${encodeURIComponent(id)}`);
  };

  getTextForType = (type: number) => this.props.t(attributeTypeLabelKey(type));

  getVisibleItems = (): SpaceAttribute[] => {
    const query = this.state.quickFilter.trim().toLowerCase();
    if (!query) {
      return this.data;
    }
    return this.data.filter(
      (item) =>
        item.label.toLowerCase().includes(query) ||
        this.getTextForType(item.type).toLowerCase().includes(query),
    );
  };

  renderApplicable = (applicable: boolean) => {
    const t = this.props.t;
    return (
      <td className="admin-attributes-scope-cell">
        {applicable ? (
          <IconCheck className="feather admin-attributes-scope-yes" />
        ) : (
          <IconMinus className="feather admin-attributes-scope-no" />
        )}
        <span className="visually-hidden">
          {applicable ? t("yes") : t("no")}
        </span>
      </td>
    );
  };

  renderItem = (item: SpaceAttribute) => {
    return (
      <tr
        key={item.id}
        tabIndex={0}
        onClick={() => this.openItem(item.id)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            this.openItem(item.id);
          }
        }}
      >
        <td>
          <div className="admin-attributes-name">
            <span className="admin-attributes-icon" aria-hidden={true}>
              <AttributeTypeIcon type={item.type} />
            </span>
            <span className="admin-attributes-primary text-break">
              {item.label}
            </span>
          </div>
        </td>
        <td className="admin-attributes-type">
          {this.getTextForType(item.type)}
        </td>
        {this.renderApplicable(item.locationApplicable)}
        {this.renderApplicable(item.spaceApplicable)}
      </tr>
    );
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const headers = [t("name"), t("type"), t("areas"), t("spaces")];
    const rows = this.data.map((item) => [
      item.label,
      this.getTextForType(item.type),
      RendererUtils.stateXls(item.locationApplicable, t),
      RendererUtils.stateXls(item.spaceApplicable, t),
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-attributes", format: "xlsx" },
      [{ name: "Seatsurfing Attributes", from: { array: [headers, ...rows] } }],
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
            {t("attributes")}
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
                  <th>{t("name")}</th>
                  <th>{t("type")}</th>
                  <th className="admin-attributes-scope-cell">{t("areas")}</th>
                  <th className="admin-attributes-scope-cell">{t("spaces")}</th>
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
    const buttons = (
      <>
        <Link
          href="/admin/locations"
          className="btn btn-sm btn-outline-secondary"
        >
          <IconBack className="feather" /> {t("areas")}
        </Link>
        {this.data.length > 0 && (
          // eslint-disable-next-line
          <a
            download="seatsurfing-attributes.xlsx"
            href="#"
            className="btn btn-sm btn-outline-secondary"
            onClick={this.exportTable}
          >
            <IconDownload className="feather" /> {t("download")}
          </a>
        )}
        <Link
          href="/admin/attributes/add"
          className="btn btn-sm btn-outline-secondary"
        >
          <IconPlus className="feather" /> {t("add")}
        </Link>
      </>
    );

    return (
      <FullLayout headline={t("attributes")} buttons={buttons}>
        {this.renderResults()}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Attributes as any,
      Permission.SpaceAttributes,
      PermissionLevel.Admin,
    ) as any,
  ),
);
