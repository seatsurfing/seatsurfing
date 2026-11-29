import React from "react";
import { Form, Button, Modal, OverlayTrigger, Tooltip } from "react-bootstrap";
import {
  Search as IconSearch,
  RotateCcw as IconReset,
  CheckCircle as IconSuccess,
  XCircle as IconFailure,
  Key as IconPassword,
  Smartphone as IconTotp,
  Shield as IconPasskey,
  LogIn as IconOAuth,
  HelpCircle as IconUnknown,
  Inbox as IconEmpty,
  User as IconUser,
  ChevronLeft as IconPrev,
  ChevronRight as IconNext,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import { NextRouter } from "next/router";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthAttempt from "@/types/AuthAttempt";
import DateUtil from "@/util/DateUtil";
import Formatting from "@/util/Formatting";
import DateTimePicker from "@/components/DateTimePicker";

const PAGE_SIZE = 50;

type Outcome = "" | "success" | "failure";

interface State {
  loading: boolean;
  start: Date;
  end: Date;
  filterUser: string;
  filterOutcome: Outcome;
  page: number;
  total: number;
  selectedItem: AuthAttempt | null;
  outcomeTooltip: Outcome | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Audit extends React.Component<Props, State> {
  data: AuthAttempt[];
  outcomeLabelRefs: Partial<Record<Outcome, HTMLSpanElement | null>> = {};

  constructor(props: any) {
    super(props);
    this.data = [];

    const getDateFromQuery = (
      paramName: string,
      defaultOffsetDays: number,
    ): Date => {
      const queryValue = this.props.router.query[paramName] as string;
      if (queryValue && DateUtil.isValidDateTime(queryValue)) {
        return new Date(queryValue);
      }
      return Audit.getDefaultDate(defaultOffsetDays);
    };

    const outcomeQuery = this.props.router.query["outcome"] as string;
    this.state = {
      loading: true,
      start: getDateFromQuery("start", -7),
      end: getDateFromQuery("end", 0),
      filterUser: (this.props.router.query["user"] as string) ?? "",
      filterOutcome:
        outcomeQuery === "success" || outcomeQuery === "failure"
          ? outcomeQuery
          : "",
      page: 0,
      total: 0,
      selectedItem: null,
      outcomeTooltip: null,
    };
  }

  static getDefaultDate = (offsetDays: number): Date => {
    const date = new Date();
    date.setDate(date.getDate() + offsetDays);
    return offsetDays < 0
      ? DateUtil.setHoursToMin(date)
      : DateUtil.setHoursToMax(date);
  };

  componentDidMount = () => {
    this.loadItems();
  };

  updateUrlParams = () => {
    const currentQuery = {
      start: DateUtil.formatToDateTimeString(this.state.start),
      end: DateUtil.formatToDateTimeString(this.state.end),
      ...(this.state.filterUser && { user: this.state.filterUser }),
      ...(this.state.filterOutcome && { outcome: this.state.filterOutcome }),
    };
    this.props.router.replace(
      {
        pathname: this.props.router.pathname,
        query: currentQuery,
      },
      undefined,
      { shallow: true },
    );
  };

  loadItems = async (page: number = 0) => {
    const result = await AuthAttempt.list({
      start: this.state.start,
      end: DateUtil.setSecondsToMax(this.state.end),
      user: this.state.filterUser,
      success:
        this.state.filterOutcome === ""
          ? undefined
          : this.state.filterOutcome === "success",
      limit: PAGE_SIZE,
      offset: page * PAGE_SIZE,
    });
    this.data = result.items;
    this.setState({ loading: false, total: result.total, page: page });
    this.updateUrlParams();
  };

  reload = (page: number = 0) => {
    this.setState({ loading: true }, () => this.loadItems(page));
  };

  onFilterSubmit = (e: any) => {
    e.preventDefault();
    this.reload();
  };

  onPresetSelect = (hours: number) => {
    const end = new Date();
    const start = new Date(end.getTime() - hours * 60 * 60 * 1000);
    this.setState({ start: start, end: end, loading: true }, () =>
      this.loadItems(),
    );
  };

  onFilterReset = () => {
    this.setState(
      {
        start: Audit.getDefaultDate(-7),
        end: Audit.getDefaultDate(0),
        filterUser: "",
        filterOutcome: "",
        loading: true,
      },
      () => this.loadItems(),
    );
  };

  onOutcomeSelect = (outcome: Outcome) => {
    this.setState({ filterOutcome: outcome, loading: true }, () =>
      this.loadItems(),
    );
  };

  onOutcomeTooltipToggle = (outcome: Outcome, show: boolean) => {
    // Only show the tooltip if the label is actually truncated
    const el = this.outcomeLabelRefs[outcome];
    const truncated = !!el && el.scrollWidth > el.clientWidth;
    this.setState({ outcomeTooltip: show && truncated ? outcome : null });
  };

  getErrorCodeLabel = (errorCode: string): string => {
    if (!errorCode) {
      return "";
    }
    if (AuthAttempt.ERROR_CODES.indexOf(errorCode) < 0) {
      return errorCode;
    }
    return this.props.t("autherror_" + errorCode);
  };

  getMethodLabel = (method: string): string => {
    if (!method || AuthAttempt.METHODS.indexOf(method) < 0) {
      return this.props.t("unknown");
    }
    return this.props.t("authmethod_" + method);
  };

  renderMethodIcon = (method: string) => {
    switch (method) {
      case "password":
        return <IconPassword className="feather" />;
      case "totp":
        return <IconTotp className="feather" />;
      case "passkey":
      case "passkey_2fa":
        return <IconPasskey className="feather" />;
      case "oauth":
        return <IconOAuth className="feather" />;
      default:
        return <IconUnknown className="feather" />;
    }
  };

  renderOutcome = (successful: boolean) => {
    if (successful) {
      return (
        <span className="audit-status audit-status-success">
          <IconSuccess className="feather" />
          {this.props.t("successful")}
        </span>
      );
    }
    return (
      <span className="audit-status audit-status-failure">
        <IconFailure className="feather" />
        {this.props.t("failed")}
      </span>
    );
  };

  renderItem = (item: AuthAttempt) => {
    const select = () => this.setState({ selectedItem: item });
    return (
      <tr
        key={item.id}
        className={item.successful ? "" : "audit-row-failure"}
        tabIndex={0}
        onClick={select}
        onKeyDown={(e) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            select();
          }
        }}
      >
        <td className="audit-cell-timestamp">
          {Formatting.getFormatterShort().format(item.timestamp)}
        </td>
        <td className="audit-cell-user">{item.email}</td>
        <td>
          <span className="audit-method">
            {this.renderMethodIcon(item.method)}
            {this.getMethodLabel(item.method)}
          </span>
        </td>
        <td className="audit-cell-muted">{item.authProviderName}</td>
        <td>{this.renderOutcome(item.successful)}</td>
        <td className="audit-cell-muted">
          {this.getErrorCodeLabel(item.errorCode)}
        </td>
      </tr>
    );
  };

  getPageNumbers = (numPages: number): (number | null)[] => {
    // Show first, last and a window around the current page; null = ellipsis
    const current = this.state.page;
    const pages: (number | null)[] = [];
    for (let i = 0; i < numPages; i++) {
      if (i === 0 || i === numPages - 1 || Math.abs(i - current) <= 1) {
        pages.push(i);
      } else if (pages[pages.length - 1] !== null) {
        pages.push(null);
      }
    }
    return pages;
  };

  renderPagination = () => {
    const numPages = Math.ceil(this.state.total / PAGE_SIZE);
    if (numPages <= 1) {
      return <></>;
    }
    return (
      <nav className="audit-pagination" aria-label={this.props.t("audit")}>
        <button
          type="button"
          className="audit-page-btn"
          disabled={this.state.page === 0}
          aria-label={this.props.t("previous")}
          onClick={() => this.reload(this.state.page - 1)}
        >
          <IconPrev className="feather" />
        </button>
        {this.getPageNumbers(numPages).map((page, idx) =>
          page === null ? (
            <span key={"ellipsis-" + idx} className="audit-page-ellipsis">
              …
            </span>
          ) : (
            <button
              key={page}
              type="button"
              className={
                "audit-page-btn" +
                (page === this.state.page ? " audit-page-btn-active" : "")
              }
              aria-current={page === this.state.page ? "page" : undefined}
              onClick={() => this.reload(page)}
            >
              {page + 1}
            </button>
          ),
        )}
        <button
          type="button"
          className="audit-page-btn"
          disabled={this.state.page >= numPages - 1}
          aria-label={this.props.t("next")}
          onClick={() => this.reload(this.state.page + 1)}
        >
          <IconNext className="feather" />
        </button>
      </nav>
    );
  };

  renderDetailRow = (label: string, value: React.ReactNode) => {
    return (
      <div className="audit-detail-row">
        <dt>{label}</dt>
        <dd>{value}</dd>
      </div>
    );
  };

  renderDetailsModal = () => {
    const item = this.state.selectedItem;
    if (!item) {
      return <></>;
    }
    return (
      <Modal
        show={true}
        onHide={() => this.setState({ selectedItem: null })}
        size="lg"
        centered
        className="audit-modal"
      >
        <Modal.Header closeButton>
          <div className="audit-modal-heading">
            <div className="audit-modal-eyebrow">
              {Formatting.getFormatterShort().format(item.timestamp)}
            </div>
            <Modal.Title>{item.email}</Modal.Title>
          </div>
        </Modal.Header>
        <Modal.Body>
          <dl className="audit-details">
            {this.renderDetailRow(
              this.props.t("outcome"),
              this.renderOutcome(item.successful),
            )}
            {this.renderDetailRow(
              this.props.t("authMethod"),
              <span className="audit-method">
                {this.renderMethodIcon(item.method)}
                {this.getMethodLabel(item.method)}
              </span>,
            )}
            {item.authProviderName
              ? this.renderDetailRow(
                  this.props.t("authProvider"),
                  item.authProviderName,
                )
              : null}
            {item.errorCode
              ? this.renderDetailRow(
                  this.props.t("errorCode"),
                  <>
                    {this.getErrorCodeLabel(item.errorCode)}{" "}
                    <code>{item.errorCode}</code>
                  </>,
                )
              : null}
            {item.errorDetail
              ? this.renderDetailRow(
                  this.props.t("errorDetail"),
                  <pre className="audit-code">{item.errorDetail}</pre>,
                )
              : null}
            {this.renderDetailRow(
              this.props.t("device"),
              <span className="text-break">{item.device}</span>,
            )}
            {item.userId
              ? this.renderDetailRow(
                  this.props.t("userId"),
                  <code>{item.userId}</code>,
                )
              : null}
          </dl>
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="secondary"
            onClick={() => this.setState({ selectedItem: null })}
          >
            {this.props.t("close")}
          </Button>
        </Modal.Footer>
      </Modal>
    );
  };

  renderFilter = () => {
    const outcomes: { value: Outcome; label: string }[] = [
      { value: "", label: this.props.t("all") },
      { value: "success", label: this.props.t("successful") },
      { value: "failure", label: this.props.t("failed") },
    ];
    const presets: { hours: number; label: string }[] = [
      { hours: 24, label: this.props.t("last24Hours") },
      { hours: 7 * 24, label: this.props.t("last7Days") },
      { hours: 30 * 24, label: this.props.t("last30Days") },
    ];
    return (
      <Form onSubmit={this.onFilterSubmit} id="form" className="audit-filter">
        <div className="audit-filter-grid">
          <Form.Group>
            <Form.Label htmlFor="input-start">
              {this.props.t("from")}
            </Form.Label>
            <DateTimePicker
              id="input-start"
              value={this.state.start}
              onChange={(value: Date | null) => {
                if (value != null) this.setState({ start: value });
              }}
              clearIcon={null}
              required={true}
              enableTime={true}
            />
          </Form.Group>
          <Form.Group>
            <Form.Label htmlFor="input-end">{this.props.t("end")}</Form.Label>
            <DateTimePicker
              id="input-end"
              value={this.state.end}
              onChange={(value: Date | null) => {
                if (value != null) this.setState({ end: value });
              }}
              clearIcon={null}
              required={true}
              enableTime={true}
            />
          </Form.Group>
          <Form.Group>
            <Form.Label htmlFor="input-user">{this.props.t("user")}</Form.Label>
            <div className="audit-input-icon">
              <IconUser className="feather" />
              <Form.Control
                id="input-user"
                type="text"
                value={this.state.filterUser}
                placeholder={this.props.t("emailPlaceholder")}
                onChange={(e: any) =>
                  this.setState({ filterUser: e.target.value })
                }
              />
            </div>
          </Form.Group>
          <Form.Group>
            <span className="form-label d-inline-block" id="outcome-label">
              {this.props.t("outcome")}
            </span>
            <div
              className="audit-segmented"
              role="group"
              aria-labelledby="outcome-label"
            >
              {outcomes.map((o) => (
                <OverlayTrigger
                  key={o.value}
                  placement="top"
                  show={this.state.outcomeTooltip === o.value}
                  onToggle={(show) =>
                    this.onOutcomeTooltipToggle(o.value, show)
                  }
                  overlay={<Tooltip>{o.label}</Tooltip>}
                >
                  <button
                    type="button"
                    className={
                      "audit-segment" +
                      (this.state.filterOutcome === o.value
                        ? " audit-segment-active"
                        : "")
                    }
                    aria-pressed={this.state.filterOutcome === o.value}
                    onClick={() => this.onOutcomeSelect(o.value)}
                  >
                    <span
                      className="audit-segment-label"
                      ref={(el) => {
                        this.outcomeLabelRefs[o.value] = el;
                      }}
                    >
                      {o.label}
                    </span>
                  </button>
                </OverlayTrigger>
              ))}
            </div>
          </Form.Group>
        </div>
        <div className="audit-filter-footer">
          <div className="audit-presets">
            {presets.map((p) => (
              <button
                key={p.hours}
                type="button"
                className="audit-chip"
                onClick={() => this.onPresetSelect(p.hours)}
              >
                {p.label}
              </button>
            ))}
          </div>
          <div className="audit-filter-actions">
            <Button
              variant="link"
              type="button"
              className="audit-reset"
              onClick={this.onFilterReset}
            >
              <IconReset className="feather" /> {this.props.t("reset")}
            </Button>
            <Button variant="primary" type="submit">
              <IconSearch className="feather" /> {this.props.t("search")}
            </Button>
          </div>
        </div>
      </Form>
    );
  };

  renderResults = () => {
    if (this.state.loading) {
      return (
        <div className="audit-results">
          <Loading />
        </div>
      );
    }
    if (this.data.length === 0) {
      return (
        <div className="audit-results">
          <div className="audit-empty">
            <IconEmpty className="feather" />
            <p>{this.props.t("noRecords")}</p>
          </div>
        </div>
      );
    }
    const from = this.state.page * PAGE_SIZE + 1;
    const to = from + this.data.length - 1;
    return (
      <div className="audit-results">
        <div className="audit-results-header">
          <span className="audit-results-title">
            {this.props.t("numRecords")}
            <span className="audit-count">{this.state.total}</span>
          </span>
          <span className="audit-results-range">
            {this.props.t("paginationRange", {
              from: from,
              to: to,
              total: this.state.total,
            })}
          </span>
        </div>
        <div className="table-responsive">
          <table className="table audit-table clickable-table" id="datatable">
            <thead>
              <tr>
                <th>{this.props.t("timestamp")}</th>
                <th>{this.props.t("username")}</th>
                <th>{this.props.t("authMethod")}</th>
                <th>{this.props.t("authProvider")}</th>
                <th>{this.props.t("outcome")}</th>
                <th>{this.props.t("errorCode")}</th>
              </tr>
            </thead>
            <tbody>{this.data.map((item) => this.renderItem(item))}</tbody>
          </table>
        </div>
        {this.renderPagination()}
      </div>
    );
  };

  render() {
    return (
      <FullLayout headline={this.props.t("audit")}>
        {this.renderFilter()}
        {this.renderResults()}
        {this.renderDetailsModal()}
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Audit as any,
      Permission.AuditLog,
      PermissionLevel.Read,
    ) as any,
  ),
);
