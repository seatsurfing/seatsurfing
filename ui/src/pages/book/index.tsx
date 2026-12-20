import React from "react";
import {
  Form,
  Button,
  Alert,
  InputGroup,
  Modal,
  Nav,
  Card,
  Row,
  Col,
  Spinner,
} from "react-bootstrap";
import {
  AlertCircle as IconAlert,
  CheckCircle as IconCheck,
  Clock as IconClock,
  Info as IconInfo,
  Map as IconMap,
  Send as IconSend,
} from "react-feather";
import { NextRouter } from "next/router";
import withReadyRouter from "@/components/withReadyRouter";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import SeatsurfingAppLogo from "@/components/SeatsurfingAppLogo";
import Loading from "@/components/Loading";
import Ajax from "@/util/Ajax";
import BrowserUtil from "@/util/BrowserUtil";
import DateUtil from "@/util/DateUtil";
import DateTimePicker from "@/components/DateTimePicker";
import Validation from "@/util/Validation";
import RendererUtils from "@/util/RendererUtils";
import CopyrightFooter from "@/components/CopyrightFooter";
import SpaceTrapezoidOutline from "@/components/SpaceTrapezoidOutline";
import BookingAttribute from "@/types/BookingAttribute";

interface PublicBookableSpace {
  spaceId: string;
  spaceName: string;
  locationId: string;
  locationName: string;
  requireSubject: boolean;
  bookableDays: number[];
  locationBlockedFrom: string;
  locationBlockedUntil: string;
  spaceBlockedFrom: string;
  spaceBlockedUntil: string;
  x: number;
  y: number;
  width: number;
  height: number;
  rotation: number;
  shape: string;
  fontSize: string;
}

interface PublicLocationMap {
  width: number;
  height: number;
  scale: number;
  mimeType: string;
  data: string;
  noDarkInvert?: boolean;
}

interface State {
  loading: boolean;
  spaces: PublicBookableSpace[];
  spaceId: string;
  fixedSpaceId: string;
  enter: Date;
  leave: Date;
  maxDaysInAdvance: number;
  minDurationHours: number;
  maxDurationHours: number;
  name: string;
  email: string;
  subject: string;
  attributes: BookingAttribute[];
  attributeValues: { [attributeId: string]: string };
  submitting: boolean;
  submitted: boolean;
  error: boolean;
  durationError: boolean;
  customLogoUrl: string;
  showMap: boolean;
  showAvailability: boolean;
  availability: { [spaceId: string]: boolean } | null;
  availabilityPending: boolean;
  mapLocationId: string;
  mapData: PublicLocationMap | null;
  mapLoading: boolean;
  mapModalOpen: boolean;
  mapContainerWidth: number;
  mapContainerHeight: number;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
  lang: string;
}

class PublicBooking extends React.Component<Props, State> {
  orgId: string = "";
  mapCache: { [locationId: string]: PublicLocationMap | null } = {};
  mapContainerObserver: ResizeObserver | null = null;
  availabilityRequestId: number = 0;

  constructor(props: any) {
    super(props);
    const enter = new Date();
    enter.setDate(enter.getDate() + 1);
    enter.setHours(9, 0, 0, 0);
    const leave = new Date(enter);
    leave.setHours(17, 0, 0, 0);
    this.state = {
      loading: true,
      spaces: [],
      spaceId: "",
      fixedSpaceId: "",
      enter: enter,
      leave: leave,
      maxDaysInAdvance: 0,
      minDurationHours: 0,
      maxDurationHours: 0,
      name: "",
      email: "",
      subject: "",
      attributes: [],
      attributeValues: {},
      submitting: false,
      submitted: false,
      error: false,
      durationError: false,
      customLogoUrl: "",
      showMap: false,
      showAvailability: false,
      availability: null,
      availabilityPending: false,
      mapLocationId: "",
      mapData: null,
      mapLoading: false,
      mapModalOpen: false,
      mapContainerWidth: 0,
      mapContainerHeight: 0,
    };
  }

  componentDidMount = () => {
    BrowserUtil.applyLanguageFromQuery();
    this.loadOrgAndSpaces();
  };

  componentWillUnmount = () => {
    this.mapContainerObserver?.disconnect();
  };

  // Tracks the size of the map container in the modal so that the floor
  // plan can be scaled to fill it completely.
  setMapContainerRef = (el: HTMLDivElement | null) => {
    this.mapContainerObserver?.disconnect();
    this.mapContainerObserver = null;
    if (!el) {
      return;
    }
    this.mapContainerObserver = new ResizeObserver((entries) => {
      const rect = entries[0].contentRect;
      this.setState({
        mapContainerWidth: rect.width,
        mapContainerHeight: rect.height,
      });
    });
    this.mapContainerObserver.observe(el);
  };

  loadOrgAndSpaces = async () => {
    const domain = window.location.host.split(":").shift();
    let res;
    try {
      res = await Ajax.get(Ajax.path`/auth/org/${domain ?? ""}`, () => true);
    } catch {
      try {
        res = await Ajax.get("/auth/singleorg", () => true);
      } catch {
        this.props.router.replace("/404");
        return;
      }
    }
    this.setState({ customLogoUrl: res.json.customLogoUrl || "" });
    await this.onOrgResolved(res.json.organization.id);
  };

  onOrgResolved = async (orgId: string) => {
    this.orgId = orgId;
    try {
      const res = await Ajax.get(
        Ajax.path`/public-booking/${orgId}/spaces`,
        () => true,
      );
      const spaces: PublicBookableSpace[] = res.json.spaces || [];
      // A space passed via "/book/<id>/" is preselected and cannot be changed.
      const spaceParam = this.props.router.query["spaceId"];
      const fixedSpace = spaces.find((s) => s.spaceId === spaceParam);
      if (spaceParam !== undefined && !fixedSpace) {
        this.props.router.replace("/404");
        return;
      }
      if (spaces.length === 0) {
        this.setState({ loading: false });
        return;
      }
      const maxDaysInAdvance: number = res.json.maxDaysInAdvance || 0;
      const showMap: boolean = res.json.showMap === true;
      const showAvailability: boolean = res.json.showAvailability === true;
      const relevantSpaces = fixedSpace ? [fixedSpace] : spaces;
      const maxDate = new Date();
      maxDate.setDate(maxDate.getDate() + maxDaysInAdvance);
      maxDate.setHours(23, 59, 59, 999);
      let enter = this.state.enter;
      let leave = this.state.leave;
      if (enter > maxDate) {
        enter = DateUtil.copyDate(maxDate, enter);
        leave = DateUtil.copyDate(maxDate, leave);
      }
      const bookableDate = this.findBookableDate(
        (date) => relevantSpaces.some((s) => this.isDateBookable(s, date)),
        enter,
        maxDaysInAdvance,
      );
      enter = DateUtil.copyDate(bookableDate, enter);
      leave = DateUtil.copyDate(bookableDate, leave);
      this.setState(
        {
          loading: false,
          spaces: spaces,
          attributes: BookingAttribute.createFromRawArray(
            res.json.attributes || [],
          ),
          spaceId: fixedSpace?.spaceId || "",
          fixedSpaceId: fixedSpace?.spaceId || "",
          maxDaysInAdvance: maxDaysInAdvance,
          minDurationHours: res.json.minDurationHours || 0,
          maxDurationHours: res.json.maxDurationHours || 0,
          enter: enter,
          leave: leave,
          showMap: showMap,
          showAvailability: showAvailability,
          availability: null,
          availabilityPending: this.needsAvailability(
            showAvailability,
            enter,
            leave,
          ),
        },
        this.onTimesChanged,
      );
    } catch {
      this.props.router.replace("/404");
    }
  };

  loadMap = async (locationId: string) => {
    if (!(locationId in this.mapCache)) {
      this.setState({ mapData: null, mapLoading: true });
      try {
        const res = await Ajax.get(
          Ajax.path`/public-booking/${this.orgId}/location/${locationId}/map`,
          () => true,
        );
        this.mapCache[locationId] = res.json;
      } catch {
        this.mapCache[locationId] = null;
      }
    }
    if (this.state.mapLocationId === locationId) {
      this.setState({
        mapData: this.mapCache[locationId],
        mapLoading: false,
      });
    }
  };

  getLocations = (): { id: string; name: string }[] => {
    const locations: { id: string; name: string }[] = [];
    this.state.spaces.forEach((s) => {
      if (!locations.find((l) => l.id === s.locationId)) {
        locations.push({ id: s.locationId, name: s.locationName });
      }
    });
    return locations;
  };

  onLocationChange = (locationId: string) => {
    this.setState({ mapLocationId: locationId, mapData: null }, () =>
      this.loadMap(locationId),
    );
  };

  getMapLocationName = (): string | undefined => {
    return this.state.spaces.find(
      (s) => s.locationId === this.state.mapLocationId,
    )?.locationName;
  };

  getSelectedSpace = (): PublicBookableSpace | undefined => {
    return this.state.spaces.find((s) => s.spaceId === this.state.spaceId);
  };

  getMaxDate = (): Date => {
    const maxDate = DateUtil.getTodayStart();
    maxDate.setDate(maxDate.getDate() + this.state.maxDaysInAdvance);
    return maxDate;
  };

  isDateBookable = (
    space: PublicBookableSpace | undefined,
    date: Date,
  ): boolean => {
    if (!space) {
      return true;
    }
    if (
      DateUtil.isInPeriod(
        date,
        space.locationBlockedFrom,
        space.locationBlockedUntil,
      )
    ) {
      return false;
    }
    if (
      DateUtil.isInPeriod(date, space.spaceBlockedFrom, space.spaceBlockedUntil)
    ) {
      return false;
    }
    if (!space.bookableDays || space.bookableDays.length === 0) {
      return true;
    }
    return space.bookableDays.includes(date.getDay());
  };

  getRelevantSpaces = (): PublicBookableSpace[] => {
    if (this.state.fixedSpaceId) {
      return this.state.spaces.filter(
        (s) => s.spaceId === this.state.fixedSpaceId,
      );
    }
    return this.state.spaces;
  };

  isDateBookableForAnySpace = (date: Date): boolean => {
    return this.getRelevantSpaces().some((s) => this.isDateBookable(s, date));
  };

  isSpaceAvailable = (space: PublicBookableSpace | undefined): boolean => {
    if (!space || !this.isDateBookable(space, this.state.enter)) {
      return false;
    }
    return (
      this.state.availability === null ||
      this.state.availability[space.spaceId] === true
    );
  };

  isSpaceSelectable = (space: PublicBookableSpace | undefined): boolean => {
    if (this.state.fixedSpaceId) {
      return false;
    }
    return !this.state.availabilityPending && this.isSpaceAvailable(space);
  };

  needsAvailability = (
    showAvailability: boolean,
    enter: Date,
    leave: Date,
  ): boolean => {
    return showAvailability && leave > enter;
  };

  findBookableDate = (
    isBookable: (date: Date) => boolean,
    start: Date,
    maxDaysInAdvance: number,
  ): Date => {
    const today = DateUtil.getTodayStart();
    const date = new Date(start);
    for (let i = 0; i < 7; i++) {
      const daysAhead = Math.round(
        (DateUtil.setHoursToMin(date).getTime() - today.getTime()) /
          (24 * 60 * 60 * 1000),
      );
      if (daysAhead > maxDaysInAdvance) {
        break;
      }
      if (isBookable(date)) {
        return date;
      }
      date.setDate(date.getDate() + 1);
    }
    return start;
  };

  onSpaceChange = (spaceId: string) => {
    if (this.state.availabilityPending || this.state.fixedSpaceId) {
      return;
    }
    this.setState({ spaceId: spaceId });
  };

  setTimes = (enter: Date, leave: Date) => {
    // Invalidate the previous interval's availability together with the times,
    // so neither selection nor submission can rely on stale results. The
    // request ID is bumped synchronously so an in-flight request for the old
    // interval that resolves before the state callback runs is discarded.
    this.availabilityRequestId++;
    this.setState(
      {
        enter: enter,
        leave: leave,
        availability: null,
        availabilityPending: this.needsAvailability(
          this.state.showAvailability,
          enter,
          leave,
        ),
      },
      this.onTimesChanged,
    );
  };

  getMaxEnterTime = (): Date => {
    const max = new Date(this.state.enter);
    max.setHours(23, 58, 0, 0);
    return max;
  };

  onEnterTimeChange = (value: Date) => {
    const enter = DateUtil.copyTime(value, this.state.enter);
    let leave = this.state.leave;
    if (leave <= enter) {
      const duration = Math.max(
        this.state.leave.getTime() - this.state.enter.getTime(),
        60 * 60 * 1000,
      );
      leave = new Date(enter.getTime() + duration);
      if (!DateUtil.isSameDay(enter, leave)) {
        leave = new Date(enter);
        leave.setHours(23, 59, 0, 0);
      }
    }
    this.setTimes(enter, leave);
  };

  onTimesChanged = () => {
    this.resetUnavailableSpace();
    this.loadAvailability();
  };

  resetUnavailableSpace = () => {
    // A fixed space stays selected; its unavailability is shown instead.
    if (
      this.state.spaceId &&
      !this.state.fixedSpaceId &&
      !this.isSpaceAvailable(this.getSelectedSpace())
    ) {
      this.setState({ spaceId: "" });
    }
  };

  loadAvailability = async () => {
    if (!this.state.showAvailability) {
      return;
    }
    const requestId = ++this.availabilityRequestId;
    if (this.state.leave <= this.state.enter) {
      this.setState({ availability: null, availabilityPending: false });
      return;
    }
    const enter = DateUtil.convertToFakeUTCDate(this.state.enter).toISOString();
    const leave = DateUtil.convertToFakeUTCDate(this.state.leave).toISOString();
    let availability: { [spaceId: string]: boolean } | null = null;
    try {
      const res = await Ajax.get(
        Ajax.path`/public-booking/${this.orgId}/availability` +
          "?enter=" +
          encodeURIComponent(enter) +
          "&leave=" +
          encodeURIComponent(leave),
        () => true,
      );
      availability = {};
      for (const item of res.json || []) {
        availability[item.spaceId] = item.available;
      }
    } catch {
      availability = null;
    }
    if (requestId !== this.availabilityRequestId) {
      return;
    }
    this.setState(
      { availability: availability, availabilityPending: false },
      this.resetUnavailableSpace,
    );
  };

  isDurationValid = (): boolean => {
    const minutes = Math.round(
      (this.state.leave.getTime() - this.state.enter.getTime()) / (60 * 1000),
    );
    if (
      this.state.minDurationHours > 0 &&
      minutes < this.state.minDurationHours * 60
    ) {
      return false;
    }
    if (
      this.state.maxDurationHours > 0 &&
      minutes > this.state.maxDurationHours * 60
    ) {
      return false;
    }
    return true;
  };

  getDurationHint = (): string => {
    const min = this.state.minDurationHours;
    const max = this.state.maxDurationHours;
    if (min > 0 && max > 0) {
      return this.props.t("publicBookingDurationMinMax", { min, max });
    }
    if (min > 0) {
      return this.props.t("publicBookingDurationMin", { min });
    }
    if (max > 0) {
      return this.props.t("publicBookingDurationMax", { max });
    }
    return "";
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    if (!this.state.spaceId || this.state.availabilityPending) {
      return;
    }
    if (
      this.state.leave <= this.state.enter ||
      !DateUtil.isSameDay(this.state.enter, this.state.leave) ||
      !this.isSpaceAvailable(this.getSelectedSpace())
    ) {
      this.setState({ error: true, durationError: false });
      return;
    }
    if (!this.isDurationValid()) {
      this.setState({ error: false, durationError: true });
      return;
    }
    this.setState({ submitting: true, error: false, durationError: false });
    const payload = {
      spaceId: this.state.spaceId,
      enter: DateUtil.convertToFakeUTCDate(this.state.enter).toISOString(),
      leave: DateUtil.convertToFakeUTCDate(this.state.leave).toISOString(),
      name: this.state.name,
      email: this.state.email,
      subject: this.state.subject,
      language: this.props.lang,
      attributes: this.getAttributePayload(),
    };
    try {
      await Ajax.postData(
        Ajax.path`/public-booking/${this.orgId}/request`,
        payload,
        () => true,
      );
      this.setState({ submitting: false, submitted: true });
    } catch {
      this.setState({ submitting: false, error: true });
    }
  };

  getAttributePayload = (): { [attributeId: string]: string } => {
    const res: { [attributeId: string]: string } = {};
    this.state.attributes.forEach((a) => {
      const value = (this.state.attributeValues[a.id] || "").trim();
      if (value !== "") {
        res[a.id] = value;
      }
    });
    return res;
  };

  setAttributeValue = (attributeId: string, value: string) => {
    this.setState({
      attributeValues: { ...this.state.attributeValues, [attributeId]: value },
    });
  };

  renderAttribute = (a: BookingAttribute) => {
    const value = this.state.attributeValues[a.id] || "";
    const onChange = (e: any) => this.setAttributeValue(a.id, e.target.value);
    let control;
    if (a.type === BookingAttribute.TYPE_TEXT_MULTILINE) {
      control = (
        <Form.Control
          as="textarea"
          rows={3}
          value={value}
          onChange={onChange}
          required={a.required}
          maxLength={4096}
        />
      );
    } else if (a.type === BookingAttribute.TYPE_CHECKBOX) {
      control = (
        <Form.Check
          type="checkbox"
          checked={value === BookingAttribute.CHECKBOX_CHECKED}
          onChange={(e: any) =>
            this.setAttributeValue(
              a.id,
              e.target.checked ? BookingAttribute.CHECKBOX_CHECKED : "",
            )
          }
          required={a.required}
        />
      );
    } else if (a.type === BookingAttribute.TYPE_NUMBER) {
      control = (
        <Form.Control
          type="text"
          inputMode="numeric"
          pattern={BookingAttribute.NUMBER_PATTERN}
          maxLength={BookingAttribute.NUMBER_MAX_LENGTH}
          value={value}
          onChange={onChange}
          required={a.required}
        />
      );
    } else {
      control = (
        <Form.Control
          type="text"
          value={value}
          onChange={onChange}
          required={a.required}
          maxLength={256}
        />
      );
    }
    return (
      <Form.Group
        className="mb-3"
        key={a.id}
        controlId={"booking-attribute-" + a.id}
      >
        <Form.Label>
          {a.label}
          {!a.required && (
            <span className="text-muted">
              {" "}
              ({this.props.t("optionalField")})
            </span>
          )}
        </Form.Label>
        {control}
      </Form.Group>
    );
  };

  renderMapSpace = (item: PublicBookableSpace) => {
    const selected = item.spaceId === this.state.spaceId;
    const available = this.isSpaceAvailable(item);
    const selectable = this.isSpaceSelectable(item);
    const boxStyle: React.CSSProperties = {
      position: "absolute",
      left: item.x,
      top: item.y,
      width: item.width,
      height: item.height,
      transform: `rotate(${item.rotation}deg)`,
      cursor: selectable ? "pointer" : "not-allowed",
      backgroundColor: selected ? "var(--bs-primary)" : undefined,
      // Unselected spaces get their 6px radius from .space-tinted
      borderRadius:
        item.shape === "circle" ? "50%" : selected ? "6px" : undefined,
      clipPath:
        item.shape === "trapezoid"
          ? "polygon(20% 0%, 80% 0%, 100% 100%, 0% 100%)"
          : undefined,
    };
    const innerStyle: React.CSSProperties = {
      transform: `rotate(${-item.rotation}deg)`,
      display: "flex",
      alignItems: "center",
      justifyContent: "center",
      width: "100%",
      height: "100%",
    };
    const textStyle: React.CSSProperties = {
      textAlign: "center",
      fontSize: RendererUtils.spaceFontSizePx(item.fontSize),
    };
    const className =
      "space space-box" +
      (selected
        ? ""
        : available
          ? " space-tinted space-available"
          : " space-tinted space-notavailable") +
      (item.shape === "trapezoid" ? " space-trapezoid" : "") +
      (RendererUtils.isSpaceVertical(item.width, item.height, item.rotation)
        ? " space-box-vertical"
        : "");
    return (
      <div
        key={item.spaceId}
        style={boxStyle}
        className={className}
        role="button"
        tabIndex={0}
        aria-label={item.spaceName}
        aria-pressed={selected}
        aria-disabled={!selectable}
        onClick={() => selectable && this.onMapSpaceSelect(item.spaceId)}
        onKeyDown={(e) => {
          if (selectable && (e.key === "Enter" || e.key === " ")) {
            e.preventDefault();
            this.onMapSpaceSelect(item.spaceId);
          }
        }}
      >
        {!selected && item.shape === "trapezoid" && (
          <SpaceTrapezoidOutline width={item.width} height={item.height} />
        )}
        <div style={innerStyle}>
          <p style={textStyle}>{item.spaceName}</p>
        </div>
      </div>
    );
  };

  openMapModal = () => {
    const locationId =
      this.getSelectedSpace()?.locationId || this.state.spaces[0]?.locationId;
    if (!locationId) {
      return;
    }
    this.setState({ mapModalOpen: true, mapLocationId: locationId }, () =>
      this.loadMap(locationId),
    );
  };

  onMapSpaceSelect = (spaceId: string) => {
    this.onSpaceChange(spaceId);
    this.setState({ mapModalOpen: false });
  };

  renderMap = () => {
    const mapData = this.state.mapData;
    if (this.state.mapLoading) {
      return <Loading />;
    }
    if (!mapData) {
      return <p>{this.props.t("publicBookingNoMap")}</p>;
    }
    const mapWidth = mapData.width * mapData.scale;
    const mapHeight = mapData.height * mapData.scale;
    const fitScale =
      this.state.mapContainerWidth > 0 &&
      this.state.mapContainerHeight > 0 &&
      mapWidth > 0 &&
      mapHeight > 0
        ? Math.min(
            this.state.mapContainerWidth / mapWidth,
            this.state.mapContainerHeight / mapHeight,
          )
        : 1;
    const scaledStyle: React.CSSProperties = {
      width: mapWidth * fitScale + "px",
      height: mapHeight * fitScale + "px",
      flexShrink: 0,
    };
    const floorPlanStyle: React.CSSProperties = {
      position: "relative",
      width: mapWidth + "px",
      height: mapHeight + "px",
      transform: `scale(${fitScale})`,
      transformOrigin: "top left",
    };
    // Separate layer so the dark theme can invert the image without
    // inverting the spaces drawn on top of it
    const floorPlanImageStyle: React.CSSProperties = {
      position: "absolute",
      inset: 0,
      pointerEvents: "none",
      backgroundSize: "contain",
      backgroundRepeat: "no-repeat",
      backgroundImage:
        "url(data:image/" + mapData.mimeType + ";base64," + mapData.data + ")",
    };
    const spaces = this.state.spaces.filter(
      (s) => s.locationId === this.state.mapLocationId,
    );
    return (
      <div
        className="public-booking-map border rounded bg-body-secondary"
        data-testid="public-booking-map"
        ref={this.setMapContainerRef}
      >
        <div style={scaledStyle}>
          <div style={floorPlanStyle}>
            <div
              className={
                mapData.noDarkInvert
                  ? "floor-plan-bg floor-plan-bg-no-invert"
                  : "floor-plan-bg"
              }
              style={floorPlanImageStyle}
            ></div>
            {spaces.map((s) => this.renderMapSpace(s))}
          </div>
        </div>
      </div>
    );
  };

  renderMapModal = () => {
    if (!this.state.showMap) {
      return <></>;
    }
    return (
      <Modal
        show={this.state.mapModalOpen}
        onHide={() => this.setState({ mapModalOpen: false })}
        size="xl"
        dialogClassName="public-booking-map-modal"
      >
        <Modal.Header
          className={
            this.getLocations().length > 1 && !this.state.fixedSpaceId
              ? "public-booking-map-modal-header-tabs"
              : undefined
          }
        >
          {this.getLocations().length > 1 && !this.state.fixedSpaceId ? (
            <Nav
              variant="tabs"
              aria-label={this.props.t("area")}
              activeKey={this.state.mapLocationId}
              onSelect={(key) => key && this.onLocationChange(key)}
            >
              {this.getLocations().map((l) => (
                <Nav.Item key={l.id}>
                  <Nav.Link eventKey={l.id}>{l.name}</Nav.Link>
                </Nav.Item>
              ))}
            </Nav>
          ) : (
            <Modal.Title>{this.getMapLocationName()}</Modal.Title>
          )}
        </Modal.Header>
        <Modal.Body>{this.renderMap()}</Modal.Body>
        <Modal.Footer>
          {this.state.mapData &&
            !this.state.mapLoading &&
            !this.state.fixedSpaceId && (
              <span className="text-muted me-auto">
                {this.props.t("publicBookingSelectOnMap")}
              </span>
            )}
          <Button
            variant="secondary"
            onClick={() => this.setState({ mapModalOpen: false })}
          >
            {this.props.t("close")}
          </Button>
        </Modal.Footer>
      </Modal>
    );
  };

  renderShell = (content: React.ReactNode) => {
    return (
      <div className="public-booking">
        <div className="public-booking-inner">
          <header className="public-booking-header">
            <SeatsurfingAppLogo customLogoUrl={this.state.customLogoUrl} />
          </header>
          <Card className="public-booking-card">
            <Card.Body>{content}</Card.Body>
          </Card>
        </div>
        <CopyrightFooter />
      </div>
    );
  };

  renderStatus = (icon: React.ReactNode, message: string, success = false) => {
    return this.renderShell(
      <div className="public-booking-status" role="status">
        <div
          className={"public-booking-status-icon" + (success ? " success" : "")}
        >
          {icon}
        </div>
        <p>{message}</p>
      </div>,
    );
  };

  renderSectionTitle = (step: number, title: string) => {
    return (
      <h2 className="public-booking-section-title">
        <span className="public-booking-step" aria-hidden="true">
          {step}
        </span>
        {title}
      </h2>
    );
  };

  render() {
    if (this.state.loading) {
      return <Loading />;
    }

    if (this.state.spaces.length === 0) {
      return this.renderStatus(
        <IconInfo />,
        this.props.t("publicBookingNoSpaces"),
      );
    }

    if (this.state.submitted) {
      return this.renderStatus(
        <IconCheck />,
        this.props.t("publicBookingRequestSubmitted"),
        true,
      );
    }

    const noSpaceAvailable = !this.getRelevantSpaces().some((s) =>
      this.isSpaceAvailable(s),
    );
    const durationHint = this.getDurationHint();
    return this.renderShell(
      <Form onSubmit={this.onSubmit}>
        <h1 className="public-booking-title">
          {this.props.t("publicBookingTitle")}
        </h1>
        <p className="public-booking-intro">
          {this.props.t("publicBookingIntro")}
        </p>
        {this.state.error && (
          <Alert variant="danger">
            {this.props.t("publicBookingRequestError")}
          </Alert>
        )}
        {this.state.durationError && (
          <Alert variant="danger">{durationHint}</Alert>
        )}
        <section className="public-booking-section">
          {this.renderSectionTitle(1, this.props.t("publicBookingStepTime"))}
          <Form.Group className="mb-3">
            <Form.Label>{this.props.t("date")}</Form.Label>
            <DateTimePicker
              value={this.state.enter}
              onChange={(value: Date) =>
                this.setTimes(
                  DateUtil.copyDate(value, this.state.enter),
                  DateUtil.copyDate(value, this.state.leave),
                )
              }
              required={true}
              enableTime={false}
              minDate={DateUtil.getTodayStart()}
              maxDate={this.getMaxDate()}
              isDateDisabled={(date: Date) =>
                !this.isDateBookableForAnySpace(date)
              }
            />
          </Form.Group>
          <Row className="g-3">
            <Form.Group as={Col} sm={6}>
              <Form.Label>{this.props.t("enter")}</Form.Label>
              <DateTimePicker
                value={this.state.enter}
                onChange={(value: Date) => this.onEnterTimeChange(value)}
                required={true}
                noCalendar={true}
                enableTime={true}
                maxDate={this.getMaxEnterTime()}
              />
            </Form.Group>
            <Form.Group as={Col} sm={6}>
              <Form.Label>{this.props.t("leave")}</Form.Label>
              <DateTimePicker
                value={this.state.leave}
                onChange={(value: Date) =>
                  this.setTimes(
                    this.state.enter,
                    DateUtil.copyTime(value, this.state.leave),
                  )
                }
                required={true}
                noCalendar={true}
                enableTime={true}
                minDate={new Date(this.state.enter.getTime() + 60 * 1000)}
              />
            </Form.Group>
          </Row>
          {durationHint && (
            <Form.Text as="div" className="public-booking-hint text-muted">
              <IconClock aria-hidden="true" />
              <span>{durationHint}</span>
            </Form.Text>
          )}
        </section>
        <section className="public-booking-section">
          {this.renderSectionTitle(2, this.props.t("space"))}
          <Form.Group controlId="select-space">
            <Form.Label visuallyHidden={true}>
              {this.props.t("space")}
            </Form.Label>
            <InputGroup>
              <Form.Select
                value={this.state.spaceId}
                onChange={(e: any) => this.onSpaceChange(e.target.value)}
                required={true}
                disabled={
                  this.state.availabilityPending || !!this.state.fixedSpaceId
                }
              >
                <option value="" disabled={true}>
                  {this.props.t("pleaseSelect")}
                </option>
                {this.getRelevantSpaces().map((s) => {
                  const available = this.isSpaceAvailable(s);
                  return (
                    <option
                      key={s.spaceId}
                      value={s.spaceId}
                      disabled={!available}
                    >
                      {s.locationName} / {s.spaceName}
                      {!available && " (" + this.props.t("notAvailable") + ")"}
                    </option>
                  );
                })}
              </Form.Select>
              {this.state.showMap && (
                <Button
                  variant="outline-secondary"
                  type="button"
                  className="public-booking-map-button"
                  onClick={this.openMapModal}
                >
                  <IconMap aria-hidden="true" />
                  {this.props.t("publicBookingShowFloorplan")}
                </Button>
              )}
            </InputGroup>
            {noSpaceAvailable && (
              <Form.Text as="div" className="public-booking-hint text-danger">
                <IconAlert aria-hidden="true" />
                <span>
                  {this.state.fixedSpaceId
                    ? this.props.t("publicBookingFixedSpaceNotAvailable")
                    : this.props.t("publicBookingNoSpaceAvailable")}
                </span>
              </Form.Text>
            )}
          </Form.Group>
          {this.renderMapModal()}
        </section>
        <section className="public-booking-section">
          {this.renderSectionTitle(3, this.props.t("publicBookingStepContact"))}
          <Row className="g-3 mb-3">
            <Form.Group as={Col} sm={6} controlId="public-booking-name">
              <Form.Label>{this.props.t("name")}</Form.Label>
              <Form.Control
                type="text"
                autoComplete="name"
                value={this.state.name}
                onChange={(e: any) => this.setState({ name: e.target.value })}
                required={true}
                minLength={2}
                maxLength={64}
                pattern={Validation.HUMAN_NAME_PATTERN}
                title={this.props.t("nameRequirements")}
              />
            </Form.Group>
            <Form.Group as={Col} sm={6} controlId="public-booking-email">
              <Form.Label>{this.props.t("emailAddress")}</Form.Label>
              <Form.Control
                type="email"
                autoComplete="email"
                value={this.state.email}
                onChange={(e: any) => this.setState({ email: e.target.value })}
                required={true}
                pattern={Validation.EMAIL_PATTERN}
                maxLength={256}
              />
            </Form.Group>
          </Row>
          <Form.Group className="mb-3" controlId="public-booking-subject">
            <Form.Label>
              {this.props.t("subject")}
              {!this.getSelectedSpace()?.requireSubject && (
                <span className="text-muted">
                  {" "}
                  ({this.props.t("optionalField")})
                </span>
              )}
            </Form.Label>
            <Form.Control
              type="text"
              value={this.state.subject}
              onChange={(e: any) => this.setState({ subject: e.target.value })}
              required={this.getSelectedSpace()?.requireSubject}
              minLength={this.getSelectedSpace()?.requireSubject ? 3 : 0}
              maxLength={256}
            />
          </Form.Group>
          {this.state.attributes.map((a) => this.renderAttribute(a))}
        </section>
        <div className="public-booking-actions">
          <Button
            variant="primary"
            type="submit"
            size="lg"
            className="public-booking-submit"
            disabled={
              this.state.submitting ||
              this.state.availabilityPending ||
              noSpaceAvailable
            }
          >
            {this.state.submitting ? (
              <Spinner animation="border" size="sm" aria-hidden="true" />
            ) : (
              <IconSend aria-hidden="true" />
            )}
            {this.props.t("publicBookingSubmit")}
          </Button>
        </div>
      </Form>,
    );
  }
}

export default withTranslation(withReadyRouter(PublicBooking as any));
