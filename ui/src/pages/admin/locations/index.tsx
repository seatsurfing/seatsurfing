import React from "react";
import {
  Badge,
  Button,
  Card,
  Col,
  Form,
  InputGroup,
  Row,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  Plus as IconPlus,
  Download as IconDownload,
  Tag as IconTag,
  Search as IconSearch,
  Map as IconMap,
  Lock as IconLock,
  Grid as IconGrid,
  Share2 as IconShare,
  Check as IconCheck,
  Star as IconStar,
} from "react-feather";
import FullLayout from "@/components/FullLayout";
import { NextRouter } from "next/router";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Location from "@/types/Location";

import RendererUtils from "@/util/RendererUtils";
import Navigation from "@/util/Navigation";
import CopyToClipboardButton from "@/components/CopyToClipboardButton";
import LocationMapPreview from "@/components/LocationMapPreview";
import MarkdownRenderer from "@/components/MarkdownRenderer";
import RuntimeConfig from "@/components/RuntimeConfig";
import OrgSettings from "@/types/Settings";
import Organization from "@/types/Organization";

interface State {
  loading: boolean;
  filter: string;
  showCopiedToast: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Locations extends React.Component<Props, State> {
  data: Location[] = [];
  defaultLocationId: string = "";
  ExcellentExport: any;

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      filter: "",
      showCopiedToast: false,
    };
  }

  componentDidMount = () => {
    import("excellentexport").then(
      (imp) => (this.ExcellentExport = imp.default),
    );
    this.loadItems();
  };

  loadItems = async () => {
    const [list, settings] = await Promise.all([
      Location.list(),
      OrgSettings.list(),
    ]);
    this.defaultLocationId =
      settings.find((s) => s.name === Organization.PREF_DEFAULT_LOCATION_ID)
        ?.value || "";
    // Default location first, then alphabetically
    this.data = list.sort((a, b) => {
      if (a.id === this.defaultLocationId) return -1;
      if (b.id === this.defaultLocationId) return 1;
      return a.name.localeCompare(b.name);
    });
    this.setState({ loading: false });
  };

  getFilteredItems = (): Location[] => {
    const filter = this.state.filter.trim().toLowerCase();
    if (!filter) return this.data;
    return this.data.filter(
      (loc) =>
        loc.name.toLowerCase().includes(filter) ||
        (loc.description || "").toLowerCase().includes(filter),
    );
  };

  renderItem = (location: Location) => {
    const t = this.props.t;
    const bookingLinkUrl = Navigation.locationAbsolute(location.id);
    const isDefault = location.id === this.defaultLocationId;
    const isRestricted = location.allowedBookerGroupIds?.length > 0;
    return (
      <Col key={location.id}>
        <Card
          className={
            "location-card h-100" + (location.enabled ? "" : " disabled")
          }
          data-testid="location-card"
        >
          <LocationMapPreview location={location} noMapLabel={t("noMap")} />
          <Card.Body>
            <div className="d-flex justify-content-between align-items-start gap-2 mb-2">
              <Card.Title as="h5" className="mb-0 text-break">
                <Link
                  href={`/admin/locations/${location.id}`}
                  className="stretched-link location-card-title"
                >
                  {location.name}
                </Link>
              </Card.Title>
              {isDefault && (
                <Badge bg="primary" className="flex-shrink-0">
                  <IconStar className="feather location-card-badge-icon" />{" "}
                  {t("default")}
                </Badge>
              )}
            </div>
            <div className="d-flex flex-wrap gap-1 mb-3">
              {location.enabled ? (
                <Badge bg="success-subtle" text="success-emphasis">
                  {t("enabled")}
                </Badge>
              ) : (
                <Badge bg="secondary-subtle" text="secondary-emphasis">
                  {t("disabled")}
                </Badge>
              )}
              {isRestricted && (
                <Badge
                  bg="warning-subtle"
                  text="warning-emphasis"
                  title={t("allowBookers")}
                >
                  <IconLock className="feather location-card-badge-icon" />{" "}
                  {t("restrictedBookers")}
                </Badge>
              )}
            </div>
            {location.description && (
              <Card.Text
                as="div"
                className="location-card-description text-body-secondary small mb-0"
              >
                <MarkdownRenderer inline>
                  {location.description}
                </MarkdownRenderer>
              </Card.Text>
            )}
          </Card.Body>
          <Card.Footer className="location-card-footer d-flex align-items-center gap-2 small">
            <span className="text-body-secondary">
              <IconGrid className="feather me-1" />
              {location.numSpaces === 1
                ? t("spaceCountOne")
                : t("spaceCountOther", { count: location.numSpaces })}
            </span>
            <div className="ms-auto">
              <CopyToClipboardButton
                text={bookingLinkUrl}
                small={true}
                ariaLabel={t("copyBookingLink")}
                icon={IconShare}
                onCopied={() => this.setState({ showCopiedToast: true })}
              />
            </div>
          </Card.Footer>
        </Card>
      </Col>
    );
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const headers = [
      t("name"),
      t("enabled"),
      t("map"),
      t("spaces"),
      t("allowBookers"),
      t("bookingLink"),
    ];
    const rows = this.data.map((loc) => [
      loc.name,
      RendererUtils.stateXls(loc.enabled, t),
      `${loc.mapWidth} x ${loc.mapHeight}`,
      loc.numSpaces,
      RendererUtils.stateXls(loc.allowedBookerGroupIds?.length > 0, t),
      Navigation.locationAbsolute(loc.id),
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-areas", format: "xlsx" },
      [{ name: "Seatsurfing Areas", from: { array: [headers, ...rows] } }],
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    return (
      <>
        {this.data.length > 0 && (
          // ExcellentExport needs an anchor element to attach the download to
          <a
            download="seatsurfing-areas.xlsx"
            href="#"
            className="btn btn-sm btn-outline-secondary"
            onClick={this.exportTable}
          >
            <IconDownload className="feather" /> {t("download")}
          </a>
        )}
        {RuntimeConfig.hasPermission(
          Permission.SpaceAttributes,
          PermissionLevel.Admin,
        ) && (
          <Link
            href="/admin/attributes"
            className="btn btn-sm btn-outline-secondary"
          >
            <IconTag className="feather" /> {t("attributes")}
          </Link>
        )}
        <Link
          href="/admin/locations/add"
          className="btn btn-sm btn-outline-secondary"
        >
          <IconPlus className="feather" /> {t("add")}
        </Link>
      </>
    );
  };

  renderEmptyState = () => {
    return (
      <div className="location-empty-state text-center text-body-secondary">
        <IconMap className="location-empty-state-icon mb-3" />
        <p>{this.props.t("noAreasYet")}</p>
        <Button
          variant="primary"
          onClick={() => this.props.router.push("/admin/locations/add")}
        >
          <IconPlus className="feather" /> {this.props.t("add")}
        </Button>
      </div>
    );
  };

  render() {
    const t = this.props.t;
    const buttons = this.renderButtons();

    if (this.state.loading) {
      return (
        <FullLayout headline={t("areas")} buttons={buttons}>
          <Loading />
        </FullLayout>
      );
    }

    if (this.data.length === 0) {
      return (
        <FullLayout headline={t("areas")} buttons={buttons}>
          {this.renderEmptyState()}
        </FullLayout>
      );
    }

    const items = this.getFilteredItems();
    return (
      <FullLayout headline={t("areas")} buttons={buttons}>
        <div className="d-flex flex-wrap justify-content-between align-items-center gap-2 mb-3">
          <InputGroup className="location-search">
            <InputGroup.Text>
              <IconSearch className="feather" />
            </InputGroup.Text>
            <Form.Control
              type="search"
              placeholder={t("searchAreas")}
              aria-label={t("searchAreas")}
              value={this.state.filter}
              onChange={(e) => this.setState({ filter: e.target.value })}
            />
          </InputGroup>
          <span className="text-body-secondary small">
            {t("numRecords")}: {items.length}
            {items.length !== this.data.length && <> / {this.data.length}</>}
          </span>
        </div>
        {items.length === 0 ? (
          <p className="text-body-secondary">{t("noAreasFounds")}</p>
        ) : (
          <Row xs={1} md={2} xl={3} xxl={4} className="g-3">
            {items.map((item) => this.renderItem(item))}
          </Row>
        )}
        <ToastContainer
          position="bottom-end"
          containerPosition="fixed"
          className="p-3"
        >
          <Toast
            show={this.state.showCopiedToast}
            onClose={() => this.setState({ showCopiedToast: false })}
            delay={3000}
            autohide
            bg="success"
          >
            <Toast.Body className="text-white d-flex align-items-center gap-2">
              <IconCheck className="feather" />
              {t("bookingLinkCopied")}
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
      Locations as any,
      Permission.Areas,
      PermissionLevel.Admin,
    ) as any,
  ),
);
