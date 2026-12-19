import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  Card,
  InputGroup,
} from "react-bootstrap";
import {
  Search as IconSearch,
  Download as IconDownload,
  Check as IconCheck,
  Users as IconUsers,
  UserCheck as IconUserCheck,
  Calendar as IconCalendar,
  Percent as IconPercent,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";

import DateUtil from "@/util/DateUtil";
import Ajax from "@/util/Ajax";
import Location from "@/types/Location";

import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";
import DateTimePicker from "@/components/DateTimePicker";
import RuntimeConfig from "@/components/RuntimeConfig";
import { Permission, PermissionLevel } from "@/types/Permission";
import RendererUtils from "@/util/RendererUtils";
import Formatting from "@/util/Formatting";

type RangePreset = "thisWeek" | "lastWeek" | "thisMonth" | "lastMonth";

const RANGE_PRESETS: RangePreset[] = [
  "thisWeek",
  "lastWeek",
  "thisMonth",
  "lastMonth",
];

interface ReportUser {
  userId: string;
  email: string;
  firstname: string;
  lastname: string;
}

interface ReportData {
  users: ReportUser[];
  dates: string[];
  presences: number[][];
}

interface State {
  loading: boolean;
  start: Date;
  end: Date;
  locationId: string;
  preset: RangePreset | null;
  nameFilter: string;
  error: boolean;
  errorCode: number;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class ReportAnalysis extends React.Component<Props, State> {
  locations: Location[];
  data: ReportData | null;
  ExcellentExport: any;
  // Incremented per report request so responses of superseded requests
  // (e.g. a slow "Last week" after "This month" was chosen) are discarded.
  reportRequestId = 0;

  constructor(props: any) {
    super(props);
    this.locations = [];
    this.data = null;
    let end = new Date();
    let start = new Date();
    start.setDate(end.getDate() - 7);
    this.state = {
      loading: true,
      start,
      end,
      locationId: "",
      preset: null,
      nameFilter: "",
      error: false,
      errorCode: 0,
    };
  }

  componentDidMount = async () => {
    if (
      RuntimeConfig.INFOS.hideReports ||
      !RuntimeConfig.hasPermission(
        Permission.PresenceReport,
        PermissionLevel.Read,
      )
    ) {
      this.props.router.push("/404");
      return;
    }
    // Independent loads: a pending or failed area request must not keep the
    // exporter from loading (Ajax may leave failed requests unresolved).
    this.loadItems();
    this.loadLocations();
    this.loadExporter();
  };

  loadLocations = async () => {
    try {
      this.locations = await Location.list();
      this.forceUpdate();
    } catch (e) {
      // Area filter stays limited to "all" if locations can't be loaded
    }
  };

  loadExporter = async () => {
    try {
      const imp = await import("excellentexport");
      this.ExcellentExport = imp.default;
    } catch (e) {
      console.error(e);
    }
  };

  loadItems = async () => {
    const requestId = ++this.reportRequestId;
    const end = new Date(this.state.end);
    end.setHours(23, 59, 59);
    let params =
      "start=" +
      encodeURIComponent(
        DateUtil.convertToFakeUTCDate(this.state.start).toISOString(),
      );
    params +=
      "&end=" +
      encodeURIComponent(DateUtil.convertToFakeUTCDate(end).toISOString());
    params += "&locationId=" + encodeURIComponent(this.state.locationId);
    try {
      const res = await Ajax.get("/booking/report/presence/?" + params);
      if (requestId !== this.reportRequestId) return;
      this.data = res.json;
      this.setState({ loading: false, error: false, errorCode: 0 });
    } catch (e: any) {
      if (requestId !== this.reportRequestId) return;
      const errorCode: number = AjaxError.getAppErrorCode(e);
      this.data = null;
      this.setState({ loading: false, errorCode, error: true });
    }
  };

  getPresetRange = (preset: RangePreset): [Date, Date] => {
    const now = new Date();
    const y = now.getFullYear();
    const m = now.getMonth();
    const weekStart = RuntimeConfig.INFOS.weekStartDay ?? 1;
    const firstOfWeek = now.getDate() - ((now.getDay() - weekStart + 7) % 7);
    switch (preset) {
      case "thisWeek":
        return [new Date(y, m, firstOfWeek), new Date(y, m, firstOfWeek + 6)];
      case "lastWeek":
        return [
          new Date(y, m, firstOfWeek - 7),
          new Date(y, m, firstOfWeek - 1),
        ];
      case "thisMonth":
        return [new Date(y, m, 1), new Date(y, m + 1, 0)];
      case "lastMonth":
        return [new Date(y, m - 1, 1), new Date(y, m, 0)];
    }
  };

  applyPreset = (preset: RangePreset) => {
    const [start, end] = this.getPresetRange(preset);
    this.setState(
      { start, end, preset, loading: true, error: false },
      this.loadItems,
    );
  };

  onFilterSubmit = (e: any) => {
    e.preventDefault();
    this.setState({ loading: true, error: false });
    this.loadItems();
  };

  hasData = (): boolean => {
    return (
      this.data != null &&
      Array.isArray(this.data.users) &&
      Array.isArray(this.data.dates) &&
      this.data.users.length > 0 &&
      this.data.dates.length > 0
    );
  };

  isPresent = (num: number) => num > 0;

  isWeekend = (date: Date) => {
    const day = date.getUTCDay();
    return day === 0 || day === 6;
  };

  getUserName = (user: ReportUser) => {
    const name = RendererUtils.fullname(user.firstname, user.lastname);
    return name ? name : user.email;
  };

  getFilteredRows = (data: ReportData) => {
    const filter = this.state.nameFilter.trim().toLowerCase();
    return data.users
      .map((user, i) => ({ user, presences: data.presences[i] }))
      .filter(
        ({ user }) =>
          !filter ||
          this.getUserName(user).toLowerCase().includes(filter) ||
          user.email.toLowerCase().includes(filter),
      );
  };

  exportTable = (e: any) => {
    if (!this.data || !this.ExcellentExport) {
      e.preventDefault();
      return false;
    }
    const data = this.data;
    const formatter = Formatting.getFormatterDate();
    const header = [
      this.props.t("name"),
      ...data.dates.map((date) => formatter.format(new Date(date))),
    ];
    const rows = this.getFilteredRows(data).map(({ user, presences }) => [
      this.getUserName(user),
      ...presences.map((num) => (this.isPresent(num) ? 1 : 0)),
    ]);
    return this.ExcellentExport.convert(
      {
        anchor: e.currentTarget,
        filename: "seatsurfing-analysis",
        format: "xlsx",
      },
      [
        {
          name: "Seatsurfing Analysis",
          from: { array: [header, ...rows] },
        },
      ],
    );
  };

  renderStat = (icon: React.ReactNode, value: string, label: string) => {
    return (
      <Col xs="6" lg="3" className="mb-3">
        <Card className="analysis-stat h-100">
          <Card.Body>
            <div className="analysis-stat-icon">{icon}</div>
            <div>
              <div className="analysis-stat-value">{value}</div>
              <div className="analysis-stat-label">{label}</div>
            </div>
          </Card.Body>
        </Card>
      </Col>
    );
  };

  renderStats = (data: ReportData) => {
    const numUsers = data.users.length;
    const numDates = data.dates.length;
    let presenceDays = 0;
    let usersPresent = 0;
    data.presences.forEach((row) => {
      const count = row.filter(this.isPresent).length;
      presenceDays += count;
      if (count > 0) usersPresent++;
    });
    const rate =
      numUsers * numDates > 0
        ? (presenceDays / (numUsers * numDates)) * 100
        : 0;
    const numberFormatter = new Intl.NumberFormat(RuntimeConfig.getLanguage());
    return (
      <Row>
        {this.renderStat(
          <IconUsers />,
          numberFormatter.format(numUsers),
          this.props.t("users"),
        )}
        {this.renderStat(
          <IconUserCheck />,
          numberFormatter.format(usersPresent),
          this.props.t("analysisUsersPresent"),
        )}
        {this.renderStat(
          <IconCalendar />,
          numberFormatter.format(presenceDays),
          this.props.t("analysisPresenceDays"),
        )}
        {this.renderStat(
          <IconPercent />,
          Math.round(rate) + " %",
          this.props.t("analysisAttendanceRate"),
        )}
      </Row>
    );
  };

  renderTable = (data: ReportData) => {
    const formatter = Formatting.getFormatterDate();
    const dates = data.dates.map((date) => new Date(date));
    const rows = this.getFilteredRows(data);
    const dayTotals = dates.map((_, j) =>
      rows.reduce(
        (sum, row) => sum + (this.isPresent(row.presences[j]) ? 1 : 0),
        0,
      ),
    );
    const presentLabel = this.props.t("analysisPresent");

    return (
      <Card className="analysis-table-card">
        <div className="analysis-table-toolbar">
          <span className="analysis-table-title">
            {this.props.t("numRecords")}
            <span className="analysis-table-count">
              {rows.length !== data.users.length
                ? `${rows.length} / ${data.users.length}`
                : data.users.length}
            </span>
          </span>
          <InputGroup size="sm" className="analysis-name-filter">
            <InputGroup.Text>
              <IconSearch className="feather" />
            </InputGroup.Text>
            <Form.Control
              type="search"
              placeholder={this.props.t("filterResults")}
              aria-label={this.props.t("filterResults")}
              value={this.state.nameFilter}
              onChange={(e) => this.setState({ nameFilter: e.target.value })}
            />
          </InputGroup>
        </div>
        <div className="analysis-table-scroll">
          <table className="table analysis-table mb-0">
            <thead>
              <tr>
                <th scope="col" className="analysis-name-col">
                  {this.props.t("name")}
                </th>
                {dates.map((d, j) => (
                  <th
                    scope="col"
                    key={"date-" + data.dates[j]}
                    className={
                      "analysis-day-col" +
                      (this.isWeekend(d) ? " analysis-weekend" : "")
                    }
                    title={this.props.t("workday-" + d.getUTCDay())}
                  >
                    <span className="analysis-day-weekday">
                      {this.props.t("workday-short-" + d.getUTCDay())}
                    </span>
                    <span className="analysis-day-date">
                      {formatter.format(d)}
                    </span>
                  </th>
                ))}
                <th scope="col" className="analysis-total-col">
                  {this.props.t("total")}
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map(({ user, presences }) => {
                const total = presences.filter(this.isPresent).length;
                return (
                  <tr key={user.userId}>
                    <th scope="row" className="analysis-name-col">
                      <div className="analysis-user-name">
                        {this.getUserName(user)}
                      </div>
                      <div className="analysis-user-email">{user.email}</div>
                    </th>
                    {presences.map((num, j) => (
                      <td
                        key={"cell-" + user.userId + "-" + j}
                        className={
                          "analysis-day-col" +
                          (this.isWeekend(dates[j]) ? " analysis-weekend" : "")
                        }
                      >
                        {this.isPresent(num) ? (
                          <span
                            className="analysis-presence-dot"
                            role="img"
                            aria-label={presentLabel}
                            title={presentLabel}
                          >
                            <IconCheck />
                          </span>
                        ) : (
                          <span
                            className="analysis-absence"
                            aria-hidden="true"
                          />
                        )}
                      </td>
                    ))}
                    <td className="analysis-total-col">
                      <span className="analysis-total-value">{total}</span>
                      <span className="analysis-total-bar" aria-hidden="true">
                        <span
                          style={{
                            width: (total / dates.length) * 100 + "%",
                          }}
                        />
                      </span>
                    </td>
                  </tr>
                );
              })}
              {rows.length === 0 && (
                <tr>
                  <td colSpan={dates.length + 2} className="analysis-empty-row">
                    {this.props.t("noRecords")}
                  </td>
                </tr>
              )}
            </tbody>
            {rows.length > 0 && (
              <tfoot>
                <tr>
                  <th scope="row" className="analysis-name-col">
                    {this.props.t("total")}
                  </th>
                  {dayTotals.map((total, j) => (
                    <td
                      key={"total-" + j}
                      className={
                        "analysis-day-col" +
                        (this.isWeekend(dates[j]) ? " analysis-weekend" : "")
                      }
                    >
                      {total}
                    </td>
                  ))}
                  <td className="analysis-total-col">
                    {dayTotals.reduce((a, b) => a + b, 0)}
                  </td>
                </tr>
              </tfoot>
            )}
          </table>
        </div>
      </Card>
    );
  };

  renderFilter = () => {
    return (
      <Card className="analysis-filter mb-4">
        <Card.Body>
          <Form onSubmit={this.onFilterSubmit} id="form">
            <Row className="g-3 align-items-end mb-0">
              <Col xs="12" sm="6" lg="3">
                <Form.Label htmlFor="analysis-start">
                  {this.props.t("from")}
                </Form.Label>
                <DateTimePicker
                  id="analysis-start"
                  value={this.state.start}
                  onChange={(value: Date) =>
                    this.setState({ start: value, preset: null })
                  }
                  required={true}
                />
              </Col>
              <Col xs="12" sm="6" lg="3">
                <Form.Label htmlFor="analysis-end">
                  {this.props.t("end")}
                </Form.Label>
                <DateTimePicker
                  id="analysis-end"
                  value={this.state.end}
                  onChange={(value: Date) =>
                    this.setState({ end: value, preset: null })
                  }
                  required={true}
                />
              </Col>
              <Col xs="12" sm="6" lg="3">
                <Form.Label htmlFor="analysis-area">
                  {this.props.t("area")}
                </Form.Label>
                <Form.Select
                  id="analysis-area"
                  value={this.state.locationId}
                  onChange={(e) =>
                    this.setState({ locationId: e.target.value })
                  }
                >
                  <option value="">({this.props.t("all")})</option>
                  {this.locations.map((location) => (
                    <option key={location.id} value={location.id}>
                      {location.name}
                    </option>
                  ))}
                </Form.Select>
              </Col>
              <Col xs="12" sm="6" lg="3">
                <Button variant="primary" type="submit" className="w-100">
                  <IconSearch className="feather" /> {this.props.t("search")}
                </Button>
              </Col>
            </Row>
          </Form>
          <div
            className="analysis-presets"
            role="group"
            aria-label={this.props.t("period")}
          >
            {RANGE_PRESETS.map((preset) => (
              <Button
                key={preset}
                size="sm"
                variant="outline-secondary"
                className="analysis-preset"
                active={this.state.preset === preset}
                aria-pressed={this.state.preset === preset}
                onClick={() => this.applyPreset(preset)}
              >
                {this.props.t(preset)}
              </Button>
            ))}
          </div>
        </Card.Body>
      </Card>
    );
  };

  renderContent = () => {
    if (this.state.loading) {
      return <Loading />;
    }
    if (this.state.error) {
      return (
        <Alert variant="danger">
          {ErrorText.getTextForAppCode(this.state.errorCode, this.props.t)}
        </Alert>
      );
    }
    if (!this.hasData() || !this.data) {
      return (
        <div className="analysis-empty">
          <IconCalendar />
          <p>{this.props.t("noRecords")}</p>
        </div>
      );
    }
    return (
      <>
        {this.renderStats(this.data)}
        {this.renderTable(this.data)}
      </>
    );
  };

  render() {
    // eslint-disable-next-line
    const downloadButton = (
      <a
        download="seatsurfing-analysis.xlsx"
        href="#"
        className="btn btn-sm btn-outline-secondary"
        onClick={this.exportTable}
      >
        <IconDownload className="feather" /> {this.props.t("download")}
      </a>
    );
    const buttons =
      !this.state.loading && !this.state.error && this.hasData() ? (
        downloadButton
      ) : (
        <></>
      );

    return (
      <FullLayout headline={this.props.t("analysis")} buttons={buttons}>
        {this.renderFilter()}
        {this.renderContent()}
      </FullLayout>
    );
  }
}

export default withTranslation(withReadyRouter(ReportAnalysis as any));
