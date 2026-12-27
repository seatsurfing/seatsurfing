import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  InputGroup,
  Dropdown,
  Modal,
  Card,
  Badge,
  Toast,
  ToastContainer,
  Spinner,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  MapPin as IconMap,
  Copy as IconCopy,
  Edit as IconEdit,
  Loader as IconLoad,
  Download as IconDownload,
  Tag as IconTag,
  Square as IconSquare,
  Circle as IconCircle,
  Grid as IconGrid,
  Eye as IconEye,
  Type as IconFontSize,
  Globe as IconGlobe,
  Book as IconBook,
  Check as IconCheck,
  Minus as IconMinus,
  X as IconX,
  Info as IconInfo,
  Calendar as IconCalendar,
  Clock as IconClock,
  Users as IconUsers,
  Layers as IconLayers,
  Upload as IconUpload,
  PenTool as IconPenTool,
  Inbox as IconEmpty,
  Lock as IconLock,
  Image as IconImage,
  Sliders as IconSliders,
  ExternalLink as IconExternalLink,
  Link as IconLink,
} from "react-feather";
import Moveable from "react-moveable";
import { NextRouter } from "next/router";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import GroupSearchTypeahead from "@/components/GroupSearchTypeahead";
import UserSearchTypeahead from "@/components/UserSearchTypeahead";
import SpaceApprovalIcon from "@/components/SpaceApprovalIcon";
import SpacePhotoIcon from "@/components/SpacePhotoIcon";
import CopyToClipboardButton from "@/components/CopyToClipboardButton";
import RuntimeConfig from "@/components/RuntimeConfig";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import SpaceAttributeValue from "@/types/SpaceAttributeValue";
import SpaceAttribute from "@/types/SpaceAttribute";
import Group from "@/types/Group";
import Location from "@/types/Location";
import Ajax from "@/util/Ajax";
import Space, { SpaceApproverUser } from "@/types/Space";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import RendererUtils from "@/util/RendererUtils";
import Navigation from "@/util/Navigation";
import PremiumFeatureIcon from "@/components/PremiumFeatureIcon";
import FloorPlanDesigner, {
  EMPTY_FLOOR_PLAN_DESIGN,
} from "@/components/FloorPlanDesigner";
import WeekdaySelection from "@/components/WeekdaySelection";
import ConfirmModal from "@/components/ConfirmModal";
import HintTooltip from "@/components/HintTooltip";
import MarkdownTextarea from "@/components/MarkdownTextarea";
import DateTimePicker from "@/components/DateTimePicker";
import Formatting from "@/util/Formatting";
import SpaceImageEditor from "@/components/SpaceImageEditor";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";

const IconTrapezoid = ({ className }: { className?: string }) => (
  <svg
    xmlns="http://www.w3.org/2000/svg"
    width="24"
    height="24"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
    strokeLinecap="round"
    strokeLinejoin="round"
    className={className}
  >
    <polygon points="7,3 17,3 23,21 1,21" />
  </svg>
);

interface SpaceState {
  id: string;
  name: string;
  x: number;
  y: number;
  width: string;
  height: string;
  orgWidth: number;
  orgHeight: number;
  orgX: number;
  orgY: number;
  rotation: number;
  requireSubject: boolean;
  enabled: boolean;
  kioskEnabled: boolean;
  kioskEnabledSaved: boolean;
  publicBookingEnabled: boolean;
  hasImage: boolean;
  pendingImage: File | null;
  removeImage: boolean;
  shape: string;
  fontSize: string;
  blockedFrom: string;
  blockedUntil: string;
  changed: boolean;
  attributes: Map<string, string>;
  enabledAttributes: string[];
  approvers: any[] | undefined;
  userApprovers: SpaceApproverUser[];
  allowBookers: any[] | undefined;
}

interface SpaceRectProps {
  space: SpaceState;
  index: number;
  isSelected: boolean;
  onSelect: (i: number) => void;
  onDoubleClick: (i: number) => void;
  onDragEnd: (i: number, x: number, y: number) => void;
  onResizeEnd: (
    i: number,
    x: number,
    y: number,
    width: string,
    height: string,
  ) => void;
  onRotateEnd: (i: number, rotation: number, x: number, y: number) => void;
  onNameChange: (i: number, name: string) => void;
  unnamedLabel: string;
  newSpaceName: (baseName: string) => string;
  mapWidth: number;
  mapHeight: number;
  snapToGrid: boolean;
  outline: boolean;
  fontSize: number;
}

const GRID_SIZE = 50;
const MIN_SPACE_SIZE = 25;

const SpaceRect: React.FC<SpaceRectProps> = ({
  space,
  index,
  isSelected,
  onSelect,
  onDoubleClick,
  onDragEnd,
  onResizeEnd,
  onRotateEnd,
  onNameChange,
  unnamedLabel,
  newSpaceName,
  mapWidth,
  mapHeight,
  snapToGrid,
  outline,
  fontSize,
}) => {
  const targetRef = React.useRef<HTMLDivElement>(null);
  const moveableRef = React.useRef<Moveable>(null);
  const width = parseInt(space.width.replace(/^\D+/g, ""));
  const height = parseInt(space.height.replace(/^\D+/g, ""));
  const [rotateThrottle, setRotateThrottle] = React.useState(0);

  React.useEffect(() => {
    if (isSelected) {
      moveableRef.current?.updateRect();
    }
  }, [space.x, space.y, space.rotation, isSelected]);

  React.useEffect(() => {
    if (!isSelected) {
      setRotateThrottle(0);
      return;
    }
    const getThrottle = (e: KeyboardEvent) => {
      if (e.ctrlKey) return 45;
      if (e.shiftKey) return 15;
      return 0;
    };
    const onKey = (e: KeyboardEvent) => {
      const next = getThrottle(e);
      setRotateThrottle((prev) => (prev !== next ? next : prev));
    };
    window.addEventListener("keydown", onKey);
    window.addEventListener("keyup", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("keyup", onKey);
    };
  }, [isSelected]);

  const clampPosition = (
    left: number,
    top: number,
    rotationDeg: number = space.rotation,
  ) => {
    if (mapWidth <= 0 || mapHeight <= 0) {
      return { left, top };
    }
    const rad = (rotationDeg * Math.PI) / 180;
    const cosA = Math.abs(Math.cos(rad));
    const sinA = Math.abs(Math.sin(rad));
    const boundingWidth = width * cosA + height * sinA;
    const boundingHeight = width * sinA + height * cosA;
    const minLeft = (boundingWidth - width) / 2;
    const maxLeft = mapWidth - (width + boundingWidth) / 2;
    const minTop = (boundingHeight - height) / 2;
    const maxTop = mapHeight - (height + boundingHeight) / 2;
    if (maxLeft < minLeft || maxTop < minTop) {
      return { left, top };
    }
    return {
      left: Math.min(Math.max(minLeft, left), maxLeft),
      top: Math.min(Math.max(minTop, top), maxTop),
    };
  };

  let className = "space-dragger";
  if (RendererUtils.isSpaceVertical(width, height, space.rotation))
    className += " space-dragger-vertical";
  if (space.shape === "circle") className += " space-dragger-circle";
  if (space.shape === "trapezoid") className += " space-dragger-trapezoid";
  if (isSelected) className += " space-dragger-selected";
  const hasImage =
    RuntimeConfig.INFOS.featureSpaceImages &&
    (!!space.pendingImage || (space.hasImage && !space.removeImage));
  const hasApprovers =
    (space.approvers?.length ?? 0) > 0 || space.userApprovers.length > 0;
  const isPublic =
    space.publicBookingEnabled && RuntimeConfig.INFOS.publicBookingEnabled;

  return (
    <>
      <div
        ref={targetRef}
        style={{
          position: "absolute",
          left: space.x,
          top: space.y,
          width: space.width,
          height: space.height,
          transform: `rotate(${space.rotation}deg)`,
          zIndex: isSelected ? 1 : undefined,
          opacity: space.enabled ? 1 : 0.5,
        }}
        className={className}
        onMouseDown={() => {
          onSelect(index);
          onDoubleClick(index);
        }}
      >
        {outline && space.shape === "trapezoid" && (
          <svg
            width="100%"
            height="100%"
            viewBox="0 0 100 100"
            preserveAspectRatio="none"
            style={{
              position: "absolute",
              top: 0,
              left: 0,
              pointerEvents: "none",
            }}
          >
            <polygon
              points="20,0 80,0 100,100 0,100"
              fill="none"
              stroke={isSelected ? "hsl(215, 55%, 45%)" : "hsl(190, 45%, 60%)"}
              strokeWidth="4"
              vectorEffect="non-scaling-stroke"
            />
          </svg>
        )}
        <div
          style={{
            transform: `rotate(${-space.rotation}deg)`,
            display: "flex",
            flexDirection: "column",
            alignItems: "center",
            justifyContent: "center",
            width: "100%",
            height: "100%",
          }}
        >
          {(hasApprovers || isPublic || hasImage) && (
            <div style={{ display: "flex", gap: "4px" }}>
              {hasApprovers && <SpaceApprovalIcon />}
              {isPublic && <IconGlobe size={16} />}
              {hasImage && <SpacePhotoIcon />}
            </div>
          )}
          <input
            type="text"
            id={`spaceName${index}`}
            style={{ fontSize: `${fontSize}px` }}
            value={space.name}
            onChange={(e) => onNameChange(index, e.target.value)}
            onBlur={(e) => {
              if (!e.target.value.trim()) {
                onNameChange(index, newSpaceName(unnamedLabel));
              }
            }}
          />
        </div>
      </div>
      {isSelected && (
        <Moveable
          ref={moveableRef}
          target={targetRef}
          draggable={true}
          resizable={true}
          rotatable={true}
          throttleRotate={rotateThrottle}
          origin={false}
          snappable={snapToGrid}
          snapGridWidth={snapToGrid ? GRID_SIZE : undefined}
          snapGridHeight={snapToGrid ? GRID_SIZE : undefined}
          onDrag={({ target, left, top }) => {
            const clamped = clampPosition(left, top);
            target.style.left = `${clamped.left}px`;
            target.style.top = `${clamped.top}px`;
            if (clamped.left !== left || clamped.top !== top) {
              moveableRef.current?.updateRect();
            }
          }}
          onDragEnd={({ lastEvent }) => {
            if (lastEvent) {
              const clamped = clampPosition(lastEvent.left, lastEvent.top);
              onDragEnd(
                index,
                Math.round(clamped.left),
                Math.round(clamped.top),
              );
            }
            onSelect(index);
          }}
          onResizeStart={({ setMin }) => {
            setMin([MIN_SPACE_SIZE, MIN_SPACE_SIZE]);
          }}
          onResize={({ target, width, height, drag }) => {
            target.style.width = `${width}px`;
            target.style.height = `${height}px`;
            target.style.left = `${drag.left}px`;
            target.style.top = `${drag.top}px`;
          }}
          onResizeEnd={({ lastEvent }) => {
            if (lastEvent) {
              const newWidth = Math.max(
                MIN_SPACE_SIZE,
                Math.round(lastEvent.width),
              );
              const newHeight = Math.max(
                MIN_SPACE_SIZE,
                Math.round(lastEvent.height),
              );
              const newLeft = Math.round(lastEvent.drag.left);
              const newTop = Math.round(lastEvent.drag.top);
              const rad = (space.rotation * Math.PI) / 180;
              const cosA = Math.abs(Math.cos(rad));
              const sinA = Math.abs(Math.sin(rad));
              const bw = newWidth * cosA + newHeight * sinA;
              const bh = newWidth * sinA + newHeight * cosA;
              const minResizeLeft = (bw - newWidth) / 2;
              const maxResizeLeft = mapWidth - (newWidth + bw) / 2;
              const minResizeTop = (bh - newHeight) / 2;
              const maxResizeTop = mapHeight - (newHeight + bh) / 2;
              const isOutside =
                mapWidth > 0 &&
                mapHeight > 0 &&
                maxResizeLeft >= minResizeLeft &&
                maxResizeTop >= minResizeTop &&
                (newLeft < minResizeLeft ||
                  newLeft > maxResizeLeft ||
                  newTop < minResizeTop ||
                  newTop > maxResizeTop);
              if (isOutside) {
                const target = targetRef.current;
                if (target) {
                  target.style.width = space.width;
                  target.style.height = space.height;
                  target.style.left = `${space.x}px`;
                  target.style.top = `${space.y}px`;
                  moveableRef.current?.updateRect();
                }
                return;
              }
              onResizeEnd(
                index,
                newLeft,
                newTop,
                `${newWidth}px`,
                `${newHeight}px`,
              );
            }
          }}
          onRotate={({ target, transform }) => {
            target.style.transform = transform;
          }}
          onRotateEnd={({ lastEvent }) => {
            if (lastEvent) {
              const newRotation =
                ((Math.round(lastEvent.rotation) % 360) + 360) % 360;
              const rad = (newRotation * Math.PI) / 180;
              const cosA = Math.abs(Math.cos(rad));
              const sinA = Math.abs(Math.sin(rad));
              const boundingWidth = width * cosA + height * sinA;
              const boundingHeight = width * sinA + height * cosA;
              const minLeft = (boundingWidth - width) / 2;
              const maxLeft = mapWidth - (width + boundingWidth) / 2;
              const minTop = (boundingHeight - height) / 2;
              const maxTop = mapHeight - (height + boundingHeight) / 2;
              const wouldBeOutside =
                mapWidth > 0 &&
                mapHeight > 0 &&
                (maxLeft < minLeft ||
                  maxTop < minTop ||
                  space.x < minLeft ||
                  space.x > maxLeft ||
                  space.y < minTop ||
                  space.y > maxTop);
              if (wouldBeOutside) {
                const target = targetRef.current;
                if (target) {
                  target.style.transform = `rotate(${space.rotation}deg)`;
                  moveableRef.current?.updateRect();
                }
                return;
              }
              onRotateEnd(index, newRotation, space.x, space.y);
            }
          }}
        />
      )}
    </>
  );
};

const MAX_MAP_FILE_SIZE = 5 * 1024 * 1024;

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  wasCreated: boolean;
  errorSaving: boolean;
  errorSavingText: string;
  goBack: boolean;
  name: string;
  description: string;
  announcement: string;
  mapNoDarkInvert: boolean;
  limitConcurrentBookings: boolean;
  maxConcurrentBookings: number;
  timezone: string;
  enabled: boolean;
  bookableDays: number[];
  blockedFromEnabled: boolean;
  blockedFrom: Date;
  blockedUntilEnabled: boolean;
  blockedUntil: Date;
  mapScale: number;
  mapScaleOnLoad: number;
  fileLabel: string;
  files: FileList | null;
  fileTooLarge: boolean;
  mapType: "upload" | "designed";
  designData: string;
  spaces: SpaceState[];
  selectedSpace: number | null;
  deleteIds: string[];
  changed: boolean;
  attributeValues: SpaceAttributeValue[];
  availableAttributes: SpaceAttribute[];
  changedAttributeIds: string[];
  deletedAttributeIds: string[];
  showEditSpaceDetailsModal: boolean;
  selectedSpaceMouseDownTimestamp: number;
  locationAllowBookers: any[] | undefined;
  showDesignerModal: boolean;
  gridEnabled: boolean;
  outline: boolean;
  showDeleteAreaConfirm: boolean;
  showDiscardConfirm: boolean;
  kioskVariant: "color" | "mono";
  kioskLang: string;
  kioskSecret: string;
  kioskSecretValid: boolean | null;
  kioskSecretChecking: boolean;
  kioskLinkOpen: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class EditLocation extends React.Component<Props, State> {
  entity: Location = new Location();
  groups: Group[] = [];
  mapData: any = null;
  mapRefreshPending = false;
  timezones: string[];
  ExcellentExport: any;
  editSpaceFormRef = React.createRef<HTMLFormElement>();
  kioskVerifyTimer: ReturnType<typeof setTimeout> | null = null;
  kioskVerifySeq = 0;

  constructor(props: any) {
    super(props);
    this.timezones = [];
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      wasCreated: false,
      errorSaving: false,
      errorSavingText: "",
      goBack: false,
      name: "",
      description: "",
      announcement: "",
      mapNoDarkInvert: false,
      limitConcurrentBookings: false,
      maxConcurrentBookings: 0,
      timezone: "",
      enabled: true,
      bookableDays: [0, 1, 2, 3, 4, 5, 6],
      blockedFromEnabled: false,
      blockedFrom: new Date(),
      blockedUntilEnabled: false,
      blockedUntil: new Date(),
      mapScale: 1.0,
      mapScaleOnLoad: 1.0,
      fileLabel: this.props.t("mapFileTypes"),
      files: null,
      fileTooLarge: false,
      mapType: "upload",
      designData: "",
      spaces: [],
      selectedSpace: null,
      kioskVariant: "color",
      kioskLang: RuntimeConfig.getLanguage(),
      kioskSecret: "",
      kioskSecretValid: null,
      kioskSecretChecking: false,
      kioskLinkOpen: false,
      deleteIds: [],
      changed: false,
      attributeValues: [],
      availableAttributes: [],
      changedAttributeIds: [],
      deletedAttributeIds: [],
      showEditSpaceDetailsModal: false,
      selectedSpaceMouseDownTimestamp: 0,
      locationAllowBookers: [],
      showDesignerModal: false,
      gridEnabled: false,
      outline: false,
      showDeleteAreaConfirm: false,
      showDiscardConfirm: false,
    };
  }

  componentDidMount = () => {
    const promises = [this.loadData(), this.loadTimezones()];
    Promise.all(promises).then(() => {
      this.setState({
        loading: false,
      });
    });
    import("excellentexport").then(
      (imp) => (this.ExcellentExport = imp.default),
    );
  };

  componentWillUnmount = () => {
    this.resetKioskSecret();
  };

  resetKioskSecret = () => {
    if (this.kioskVerifyTimer) {
      clearTimeout(this.kioskVerifyTimer);
      this.kioskVerifyTimer = null;
    }
    this.kioskVerifySeq++;
    this.setState({
      kioskSecret: "",
      kioskSecretValid: null,
      kioskSecretChecking: false,
    });
  };

  onKioskSecretChange = (spaceId: string, secret: string) => {
    if (this.kioskVerifyTimer) {
      clearTimeout(this.kioskVerifyTimer);
    }
    const seq = ++this.kioskVerifySeq;
    this.setState({
      kioskSecret: secret,
      kioskSecretValid: null,
      kioskSecretChecking: !!secret,
    });
    if (!secret) {
      return;
    }
    this.kioskVerifyTimer = setTimeout(async () => {
      const valid = await this.verifyKioskSecret(spaceId, secret);
      if (seq === this.kioskVerifySeq) {
        this.setState({ kioskSecretValid: valid, kioskSecretChecking: false });
      }
    }, 500);
  };

  verifyKioskSecret = async (
    spaceId: string,
    secret: string,
  ): Promise<boolean | null> => {
    const url = (Ajax.URL ?? "") + Ajax.path`/kiosk/${spaceId}/status`;
    try {
      const res = await fetch(url, {
        headers: { Authorization: "Bearer " + secret },
      });
      if (res.ok) return true;
      if (res.status === 401) return false;
      return null;
    } catch {
      return null;
    }
  };

  loadTimezones = async (): Promise<void> => {
    return Ajax.get("/setting/timezones").then((res) => {
      this.timezones = res.json;
    });
  };

  parseDate = (s: string): Date => {
    if (!s) {
      return new Date();
    }
    const [year, month, day] = s.split("-").map((p) => parseInt(p));
    return new Date(year, month - 1, day);
  };

  isBeforeDay = (a: Date, b: Date): boolean => {
    return Formatting.getISO8601(a) < Formatting.getISO8601(b);
  };

  loadData = async (locationId?: string): Promise<void> => {
    if (!locationId) {
      const { id } = this.props.router.query;
      if (id && typeof id === "string" && id !== "add") {
        locationId = id;
      }
    }
    if (locationId) {
      return Location.get(locationId).then((location) => {
        this.entity = location;
        const groups = RuntimeConfig.hasPermission(
          Permission.Groups,
          PermissionLevel.Read,
        )
          ? Group.list()
          : Promise.resolve([]);
        return groups.then((groups) => {
          this.groups = groups;
          return Space.list(this.entity.id).then((spaces) => {
            this.setState({
              spaces: spaces.map((s) => {
                const spaceState = this.newSpaceState(s);
                spaceState.changed = false;
                return spaceState;
              }),
            });
            return this.entity.getMap().then((mapData) => {
              this.mapData = mapData;
              return this.entity.getFloorPlanDesign().then((designData) => {
                return SpaceAttribute.list().then((attributes) => {
                  return this.entity.getAttributes().then((attributeValues) => {
                    this.setState({
                      name: location.name,
                      description: location.description,
                      announcement: location.announcement,
                      mapNoDarkInvert: location.mapNoDarkInvert,
                      limitConcurrentBookings:
                        location.maxConcurrentBookings > 0,
                      maxConcurrentBookings: location.maxConcurrentBookings,
                      timezone: location.timezone,
                      enabled: location.enabled,
                      bookableDays:
                        location.bookableDays.length > 0
                          ? location.bookableDays
                          : [0, 1, 2, 3, 4, 5, 6],
                      blockedFromEnabled: location.blockedFrom !== "",
                      blockedFrom: this.parseDate(
                        location.blockedFrom || location.blockedUntil,
                      ),
                      blockedUntilEnabled: location.blockedUntil !== "",
                      blockedUntil: this.parseDate(
                        location.blockedUntil || location.blockedFrom,
                      ),
                      mapScale: location.mapScale,
                      mapScaleOnLoad: location.mapScale,
                      mapType:
                        location.mapType === "designed" ? "designed" : "upload",
                      designData: designData || "",
                      attributeValues: attributeValues,
                      availableAttributes: attributes,
                      locationAllowBookers:
                        location.allowedBookerGroupIds &&
                        location.allowedBookerGroupIds
                          ? this.groups.filter((g) =>
                              location.allowedBookerGroupIds.includes(g.id),
                            )
                          : [],
                      loading: false,
                    });
                    this.mapRefreshPending = false;
                  });
                });
              });
            });
          });
        });
      });
    }
  };

  saveAttributes = async (): Promise<void> => {
    await Promise.all([
      ...this.state.attributeValues.map((av) =>
        this.entity.setAttribute(av.attributeId, av.value),
      ),
      ...this.state.deletedAttributeIds.map((id) =>
        this.entity.deleteAttribute(id),
      ),
    ]);
    this.setState({ changedAttributeIds: [], deletedAttributeIds: [] });
  };

  saveSpaces = async () => {
    const creates: Space[] = [];
    const updates: Space[] = [];

    for (let item of this.state.spaces) {
      if (item.changed) {
        let space: Space = new Space();
        if (item.id) {
          space.id = item.id;
        }
        space.locationId = this.entity.id;
        space.name = item.name;
        space.x = Math.round(item.x);
        space.y = Math.round(item.y);
        space.width = parseInt(item.width.replace(/^\D+/g, ""));
        space.height = parseInt(item.height.replace(/^\D+/g, ""));
        space.rotation = Math.round(item.rotation);
        space.requireSubject = item.requireSubject;
        space.enabled = item.enabled;
        space.kioskEnabled = item.kioskEnabled;
        space.publicBookingEnabled = item.publicBookingEnabled;
        space.shape = item.shape;
        space.fontSize = item.fontSize;
        space.blockedFrom = item.blockedFrom;
        space.blockedUntil = item.blockedUntil;
        space.attributes = [];
        item.enabledAttributes.forEach((attributeId) => {
          let value = item.attributes.get(attributeId);
          const attribute = this.state.availableAttributes.find(
            (a) => a.id === attributeId,
          );
          if (attribute?.type === 2 && !value) {
            value = "0";
          }
          if (value || attribute?.type === 2) {
            let a = new SpaceAttributeValue();
            a.attributeId = attributeId;
            a.value = value!;
            space.attributes.push(a);
          }
        });
        space.approverGroupIds = RuntimeConfig.INFOS.featureGroups
          ? item.approvers?.map((e: any) => e.id) || []
          : [];
        // Disabled controls must not erase existing individual assignments.
        space.approverUserIds = item.userApprovers.map((user) => user.id);
        space.allowedBookerGroupIds = RuntimeConfig.INFOS.featureGroups
          ? item.allowBookers?.map((e: any) => e.id) || []
          : [];
        if (space.id) {
          updates.push(space);
        } else {
          creates.push(space);
        }
      }
    }

    if (
      creates.length > 0 ||
      updates.length > 0 ||
      this.state.deleteIds.length > 0
    ) {
      const bulkUpdateResponse = await Space.bulkUpdate(
        this.entity.id,
        creates,
        updates,
        this.state.deleteIds,
      );
      let createIndex = 0;
      let updateIndex = 0;
      let failed = false;
      for (let item of this.state.spaces) {
        if (item.changed) {
          const result = item.id
            ? bulkUpdateResponse.updates[updateIndex++]
            : bulkUpdateResponse.creates[createIndex++];
          if (!result?.success) {
            failed = true;
            continue;
          }
          item.id = result.id;
          item.changed = false;
          item.kioskEnabledSaved = item.kioskEnabled;
        }
      }
      const deleteIds = this.state.deleteIds.filter(
        (id) =>
          !bulkUpdateResponse.deletes.some(
            (result) => result.id === id && result.success,
          ),
      );
      this.setState({ deleteIds });
      if (failed || deleteIds.length > 0) {
        throw new Error("Could not save all space changes");
      }
    }
    await this.saveSpaceImages();
  };

  saveSpaceImages = async () => {
    for (let item of this.state.spaces) {
      if (!item.id || (!item.pendingImage && !item.removeImage)) {
        continue;
      }
      const space = new Space();
      space.id = item.id;
      space.locationId = this.entity.id;
      if (item.pendingImage) {
        await space.setImage(item.pendingImage);
        item.hasImage = true;
      } else if (item.hasImage) {
        await space.deleteImage();
        item.hasImage = false;
      }
      item.pendingImage = null;
      item.removeImage = false;
    }
  };

  onSubmit = async (e: any) => {
    e.preventDefault();

    const isNew = !this.entity.id;
    this.setState({ submitting: true, errorSaving: false, saved: false });
    this.entity.name = this.state.name;
    this.entity.description = this.state.description;
    this.entity.announcement = this.state.announcement;
    this.entity.mapNoDarkInvert = this.state.mapNoDarkInvert;
    this.entity.maxConcurrentBookings = this.state.limitConcurrentBookings
      ? this.state.maxConcurrentBookings
      : 0;
    this.entity.timezone = this.state.timezone;
    this.entity.enabled = this.state.enabled;
    this.entity.bookableDays =
      this.state.bookableDays.length === 7 ? [] : this.state.bookableDays;
    this.entity.blockedFrom = this.state.blockedFromEnabled
      ? Formatting.getISO8601(this.state.blockedFrom)
      : "";
    this.entity.blockedUntil = this.state.blockedUntilEnabled
      ? Formatting.getISO8601(this.state.blockedUntil)
      : "";
    this.entity.mapScale = this.state.mapScale;
    const newMapType = this.state.mapType === "designed" ? "designed" : "";
    if (this.entity.mapType !== newMapType) {
      this.mapRefreshPending = true;
    }
    this.entity.mapType = newMapType;
    this.entity.allowedBookerGroupIds = RuntimeConfig.INFOS.featureGroups
      ? this.state.locationAllowBookers?.map((e: any) => e.id) || []
      : [];
    try {
      await this.entity.save();
      await this.saveAttributes();
      await this.saveSpaces();
      let reload = this.mapRefreshPending;
      if (this.state.mapType === "designed") {
        await this.entity.setFloorPlanDesign(this.state.designData);
        reload = true;
      } else if (this.state.files && this.state.files.length > 0) {
        await this.entity.setMap(this.state.files.item(0) as File);
        reload = true;
      }
      if (reload) {
        await this.loadData(this.entity.id);
      }
      if (isNew) {
        this.props.router.push("/admin/locations/" + this.entity.id);
      }
      this.setState({
        spaces: this.state.spaces.map((s) => {
          s.orgHeight = parseInt(s.height.replace(/^\D+/g, ""));
          s.orgWidth = parseInt(s.width.replace(/^\D+/g, ""));
          s.orgX = s.x;
          s.orgY = s.y;
          return s;
        }),
        files: null,
        saved: true,
        wasCreated: isNew,
        changed: false,
        submitting: false,
        mapScaleOnLoad: this.state.mapScale,
      });
    } catch (err) {
      this.setState({
        saved: false,
        errorSaving: true,
        errorSavingText:
          err instanceof AjaxError && err.appErrorCode
            ? ErrorText.getTextForAppCode(err.appErrorCode, this.props.t)
            : "",
        submitting: false,
      });
    }
  };

  setMapScale = (scale: number) => {
    const spaces = this.state.spaces;
    spaces.forEach((space) => {
      space.x = Math.round((space.orgX / this.state.mapScaleOnLoad) * scale);
      space.y = Math.round((space.orgY / this.state.mapScaleOnLoad) * scale);
      space.width =
        Math.round((space.orgWidth / this.state.mapScaleOnLoad) * scale) + "";
      space.height =
        Math.round((space.orgHeight / this.state.mapScaleOnLoad) * scale) + "";
      space.changed = true;
    });
    this.setState({
      spaces: spaces,
      changed: true,
      mapScale: scale,
    });
  };

  deleteItem = () => {
    this.setState({ showDeleteAreaConfirm: true });
  };

  confirmDeleteItem = () => {
    this.setState({ showDeleteAreaConfirm: false });
    this.entity.delete().then(() => {
      this.setState({ goBack: true });
    });
  };

  newSpaceName(baseName: string): string {
    const existingNames = new Set(this.state.spaces.map((s) => s.name));
    const match = baseName.match(/^(.+?) \(#\d+\)$/);
    const extractedBase = match ? match[1].trim() : "";
    const trimmedBaseName = baseName.trim();
    const base = extractedBase || trimmedBaseName || this.props.t("unnamed");
    if (!existingNames.has(base)) {
      return base;
    }
    let i = 2;
    while (existingNames.has(`${base} (#${i})`)) {
      i++;
    }
    return `${base} (#${i})`;
  }

  newSpaceState = (e?: Space): SpaceState => {
    const res: SpaceState = {
      id: e ? e.id : "",
      name: e ? e.name : this.newSpaceName(this.props.t("unnamed")),
      x: e ? e.x : 10,
      y: e ? e.y : 10,
      width: e ? e.width + "px" : "100px",
      height: e ? e.height + "px" : "100px",
      orgWidth: e ? e.width : 100,
      orgHeight: e ? e.height : 100,
      orgX: e ? e.x : 10,
      orgY: e ? e.y : 10,
      rotation: e ? e.rotation : 0,
      requireSubject: e
        ? e.requireSubject
        : RuntimeConfig.INFOS.subjectDefault === 3,
      enabled: e ? e.enabled : true,
      kioskEnabled: e ? e.kioskEnabled : false,
      kioskEnabledSaved: e ? e.kioskEnabled : false,
      publicBookingEnabled: e ? e.publicBookingEnabled : false,
      hasImage: e ? e.hasImage : false,
      pendingImage: null,
      removeImage: false,
      shape: e ? e.shape || "rect" : "rect",
      fontSize: e ? e.fontSize || "normal" : "normal",
      blockedFrom: e ? e.blockedFrom : "",
      blockedUntil: e ? e.blockedUntil : "",
      changed: true,
      attributes: new Map<string, string>(),
      enabledAttributes: [],
      approvers:
        e && e.approverGroupIds
          ? this.groups.filter((g) => e.approverGroupIds.includes(g.id))
          : [],
      userApprovers: e ? [...e.approverUsers] : [],
      allowBookers:
        e && e.allowedBookerGroupIds
          ? this.groups.filter((g) => e.allowedBookerGroupIds.includes(g.id))
          : [],
    };
    if (e) {
      e.attributes.forEach((a) => {
        res.attributes.set(a.attributeId, a.value);
        res.enabledAttributes.push(a.attributeId);
      });
    }
    return res;
  };

  addRect = (e?: Space): number => {
    const spaces = this.state.spaces;
    const space = this.newSpaceState(e);
    const i = spaces.push(space);
    if (e) {
      this.setState({ spaces: spaces });
    } else {
      this.setState({
        spaces: spaces,
        changed: true,
        selectedSpace: i - 1,
        selectedSpaceMouseDownTimestamp: 0,
      });
    }
    return i;
  };

  setSpacePosition = (i: number, x: number, y: number) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.x = x;
    space.y = y;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceDimensions = (i: number, width: string, height: string) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.width = width;
    space.height = height;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceShape = (i: number, shape: string) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.shape = shape;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceFontSize = (i: number, fontSize: string) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.fontSize = fontSize;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceRotation = (i: number, rotation: number, x: number, y: number) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.rotation = rotation;
    space.x = x;
    space.y = y;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpacePositionAndDimensions = (
    i: number,
    x: number,
    y: number,
    width: string,
    height: string,
  ) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.x = x;
    space.y = y;
    space.width = width;
    space.height = height;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceName = (i: number, name: string) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.name = name;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceRequireSubject = (i: number, checked: boolean) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.requireSubject = checked;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceEnabled = (i: number, checked: boolean) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.enabled = checked;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  setSpaceBlockedPeriod = (i: number, from: string, until: string) => {
    const spaces = this.state.spaces;
    const space = { ...spaces[i] };
    space.blockedFrom = from;
    space.blockedUntil = until;
    space.changed = true;
    spaces[i] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  renderSpaceBlockedPeriod = () => {
    const t = this.props.t;
    const i = this.state.selectedSpace!;
    const space = this.getSelectedSpace();
    const from = space?.blockedFrom ?? "";
    const until = space?.blockedUntil ?? "";
    const today = Formatting.getISO8601(new Date());
    return (
      <Col xs="12">
        <Form.Label htmlFor="space-blocked-from">
          {t("blockedPeriod")}
          <HintTooltip hint={t("blockedPeriodHintSpace")} />
        </Form.Label>
        <InputGroup>
          <InputGroup.Checkbox
            type="checkbox"
            id="check-space-blocked-from"
            aria-label={t("blockedFrom")}
            checked={from !== ""}
            onChange={(e: any) =>
              this.setSpaceBlockedPeriod(
                i,
                e.target.checked ? until || today : "",
                until,
              )
            }
          />
          <DateTimePicker
            id="space-blocked-from"
            value={from ? this.parseDate(from) : null}
            onChange={(value: Date) => {
              const v = Formatting.getISO8601(value);
              this.setSpaceBlockedPeriod(i, v, until && until < v ? v : until);
            }}
            enableTime={false}
            disabled={from === ""}
          />
          <InputGroup.Text>–</InputGroup.Text>
          <InputGroup.Checkbox
            type="checkbox"
            id="check-space-blocked-until"
            aria-label={t("blockedUntil")}
            checked={until !== ""}
            onChange={(e: any) =>
              this.setSpaceBlockedPeriod(
                i,
                from,
                e.target.checked ? from || today : "",
              )
            }
          />
          <DateTimePicker
            id="space-blocked-until"
            value={until ? this.parseDate(until) : null}
            onChange={(value: Date) => {
              const v = Formatting.getISO8601(value);
              this.setSpaceBlockedPeriod(i, from && from > v ? v : from, v);
            }}
            enableTime={false}
            disabled={until === ""}
          />
        </InputGroup>
      </Col>
    );
  };

  onSpaceSelect = (i: number) => {
    if (this.state.selectedSpace === i) {
      return;
    }
    this.setState({
      selectedSpace: i,
      selectedSpaceMouseDownTimestamp: 0,
    });
  };

  checkDoubleClickSpace = (i: number) => {
    const now: number = new Date().getTime();
    const diff: number = now - this.state.selectedSpaceMouseDownTimestamp;
    if (diff <= 300) {
      this.setState({
        showEditSpaceDetailsModal: true,
      });
      return;
    }
    this.setState({
      selectedSpaceMouseDownTimestamp: now,
    });
  };

  getSelectedSpace = (): SpaceState | null => {
    if (this.state.selectedSpace == null) {
      return null;
    }
    return this.state.spaces[this.state.selectedSpace];
  };

  editSpaceDetails = () => {
    if (this.state.selectedSpace != null) {
      this.setState({
        showEditSpaceDetailsModal: true,
      });
    }
  };

  setSpaceImage = (i: number, file: File | null) => {
    const spaces = this.state.spaces;
    spaces[i] = { ...spaces[i], pendingImage: file, removeImage: !file };
    this.setState({ spaces: spaces, changed: true });
  };

  copySpace = () => {
    if (this.state.selectedSpace != null) {
      const spaces = this.state.spaces;
      const space = { ...spaces[this.state.selectedSpace] };
      const newSpace: SpaceState = Object.assign({}, space);
      newSpace.name = this.newSpaceName(newSpace.name);
      newSpace.id = "";
      newSpace.hasImage = false;
      newSpace.pendingImage = null;
      newSpace.removeImage = false;
      newSpace.x += 20;
      newSpace.y += 20;
      newSpace.changed = true;
      spaces.push(newSpace);
      this.setState({ spaces: spaces });
      this.setState({ selectedSpace: null, changed: true });
    }
  };

  deleteSpace = () => {
    if (this.state.selectedSpace != null) {
      const spaces = this.state.spaces;
      const space = { ...spaces[this.state.selectedSpace] };
      if (space.id) {
        const deleteIds = [...this.state.deleteIds];
        deleteIds.push(space.id);
        this.setState({ deleteIds: deleteIds });
      }
      spaces.splice(this.state.selectedSpace, 1);
      this.setState({ spaces: spaces });
      this.setState({ selectedSpace: null, changed: true });
    }
  };

  onBackButtonClick = (e: any) => {
    if (this.state.changed) {
      e.preventDefault();
      this.setState({ showDiscardConfirm: true });
    }
  };

  renderRect = (i: number) => {
    return (
      <SpaceRect
        key={i}
        space={this.state.spaces[i]}
        index={i}
        isSelected={i === this.state.selectedSpace}
        onSelect={this.onSpaceSelect}
        onDoubleClick={this.checkDoubleClickSpace}
        onDragEnd={this.setSpacePosition}
        onResizeEnd={this.setSpacePositionAndDimensions}
        onRotateEnd={this.setSpaceRotation}
        onNameChange={this.setSpaceName}
        unnamedLabel={this.props.t("unnamed")}
        newSpaceName={this.newSpaceName}
        mapWidth={this.mapData ? this.mapData.width * this.state.mapScale : 0}
        mapHeight={this.mapData ? this.mapData.height * this.state.mapScale : 0}
        snapToGrid={this.state.gridEnabled}
        outline={this.state.outline}
        fontSize={RendererUtils.spaceFontSizePx(this.state.spaces[i].fontSize)}
      />
    );
  };

  setField = (patch: Partial<State>) => {
    this.setState({ ...patch, changed: true } as State);
  };

  renderSectionTitle = (Icon: React.ElementType, label: string) => (
    <h2 className="admin-users-section-title">
      <Icon className="feather" />
      {label}
    </h2>
  );

  renderSwitch = (
    id: string,
    label: React.ReactNode,
    checked: boolean,
    onChange: (checked: boolean) => void,
    disabled?: boolean,
  ) => (
    <div className="edit-location-switch">
      <Form.Check
        type="switch"
        id={id}
        label={label}
        checked={checked}
        disabled={disabled}
        onChange={(e: any) => onChange(e.target.checked)}
      />
    </div>
  );

  renderStateCell = (state: boolean | undefined) => {
    const t = this.props.t;
    return (
      <td className="admin-attributes-scope-cell">
        {state ? (
          <IconCheck className="feather admin-attributes-scope-yes" />
        ) : (
          <IconMinus className="feather admin-attributes-scope-no" />
        )}
        <span className="visually-hidden">{state ? t("yes") : t("no")}</span>
      </td>
    );
  };

  getSaveButton = () => {
    return (
      <Button
        className="btn-sm"
        variant="primary"
        type="submit"
        form="form"
        disabled={this.state.submitting}
      >
        {this.state.submitting ? (
          <IconLoad className="feather loader" />
        ) : (
          <IconSave className="feather" />
        )}{" "}
        {this.props.t("save")}
      </Button>
    );
  };

  renderRow = (space: SpaceState, rowNumber: number) => {
    let bookingLink;
    if (space.id) {
      const bookingLinkUrl = Navigation.spaceAbsolute(this.entity.id, space.id);
      bookingLink = (
        <span
          className="edit-location-link"
          onClick={(e) => e.stopPropagation()}
        >
          <a href={bookingLinkUrl} target="_blank" rel="noopener noreferrer">
            {RendererUtils.shortenLink(bookingLinkUrl, 40)}
          </a>
          <CopyToClipboardButton text={bookingLinkUrl} small={true} />
        </span>
      );
    } else {
      bookingLink = (
        <span className="admin-attributes-secondary">
          {this.props.t("saveAreaToGetLink")}
        </span>
      );
    }
    const openDetails = () =>
      this.setState({
        selectedSpace: rowNumber,
        showEditSpaceDetailsModal: true,
      });

    return (
      <tr
        key={space.id || "new-" + rowNumber}
        tabIndex={0}
        className={
          rowNumber === this.state.selectedSpace
            ? "edit-location-row-selected"
            : undefined
        }
        onClick={openDetails}
        onKeyDown={(e) => {
          if (
            e.target === e.currentTarget &&
            (e.key === "Enter" || e.key === " ")
          ) {
            e.preventDefault();
            openDetails();
          }
        }}
      >
        <td className="text-nowrap">
          <span className="admin-attributes-primary">{space.name}</span>
        </td>
        {this.renderStateCell(space.enabled)}
        {this.renderStateCell(space.requireSubject)}
        {RuntimeConfig.INFOS.featureKioskMode &&
          RuntimeConfig.INFOS.kioskModeEnabled &&
          this.renderStateCell(space.kioskEnabled)}
        {this.renderStateCell(
          (space.approvers?.length ?? 0) > 0 || space.userApprovers.length > 0,
        )}
        {this.renderStateCell(
          space.allowBookers && space.allowBookers?.length > 0,
        )}
        {this.renderStateCell(space.publicBookingEnabled)}
        {RuntimeConfig.INFOS.featureSpaceImages &&
          this.renderStateCell(this.spaceHasImage(space))}
        <td>{bookingLink}</td>
      </tr>
    );
  };

  spaceHasImage = (space: SpaceState): boolean => {
    return !!space.pendingImage || (space.hasImage && !space.removeImage);
  };

  getAvailableAttributeOptions = () => {
    const res: any[] = [];
    this.state.availableAttributes.forEach((a) => {
      let ok = true;
      if (!a.locationApplicable) {
        return;
      }
      this.state.attributeValues.forEach((av) => {
        if (av.attributeId === a.id) {
          ok = false;
        }
      });
      if (!ok) {
        return;
      }
      const option = (
        <Dropdown.Item key={a.id} onClick={(e) => this.setAttribute(a.id)}>
          {a.label}
        </Dropdown.Item>
      );
      res.push(option);
    });
    return res;
  };

  setSpaceAttributeValue = (attributeId: string, value: string) => {
    if (this.state.selectedSpace == null) {
      return;
    }
    const spaces = this.state.spaces;
    const space = { ...spaces[this.state.selectedSpace] };
    space.attributes.set(attributeId, value);
    if (space.enabledAttributes.indexOf(attributeId) === -1) {
      space.enabledAttributes.push(attributeId);
    }
    space.changed = true;
    spaces[this.state.selectedSpace] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  isSpaceAttributeEnabled = (attributeId: string): boolean => {
    if (this.state.selectedSpace == null) {
      return false;
    }
    return (
      this.state.spaces[this.state.selectedSpace].enabledAttributes.indexOf(
        attributeId,
      ) > -1
    );
  };

  setSpaceAttributeEnabled = (attributeId: string, enabled: boolean) => {
    if (this.state.selectedSpace == null) {
      return;
    }
    const spaces = this.state.spaces;
    const space = { ...spaces[this.state.selectedSpace] };
    const index = space.enabledAttributes.indexOf(attributeId);
    if (enabled && index === -1) {
      space.enabledAttributes.push(attributeId);
    }
    if (!enabled && index > -1) {
      space.enabledAttributes.splice(index, 1);
    }
    space.changed = true;
    spaces[this.state.selectedSpace] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  getSpaceAttributeValue = (attributeId: string): string => {
    if (this.state.selectedSpace == null) {
      return "";
    }
    return (
      this.state.spaces[this.state.selectedSpace].attributes.get(attributeId) ||
      ""
    );
  };

  onApproversSearchSelected = (selected: any) => {
    if (this.state.selectedSpace == null) {
      return;
    }
    const spaces = this.state.spaces;
    const space = { ...spaces[this.state.selectedSpace] };
    space.approvers = selected.map((e: any) => e as Group);
    space.changed = true;
    spaces[this.state.selectedSpace] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  onAllowBookersSearchSelected = (selected: any) => {
    if (this.state.selectedSpace == null) {
      return;
    }
    const spaces = this.state.spaces;
    const space = { ...spaces[this.state.selectedSpace] };
    space.allowBookers = selected.map((e: any) => e as Group);
    space.changed = true;
    spaces[this.state.selectedSpace] = space;
    this.setState({ spaces: spaces, changed: true });
  };

  onUserApproversSearchSelected = (selected: SpaceApproverUser[]) => {
    this.updateSelectedSpace({ userApprovers: selected });
  };

  onLocationAllowBookersSearchSelected = (selected: any) => {
    this.setState({
      locationAllowBookers: selected.map((group: any) => group as Group),
      changed: true,
    });
  };

  getSpaceAttributeRows = () => {
    const t = this.props.t;
    const res: React.ReactNode[] = [];
    this.state.availableAttributes.forEach((a) => {
      if (!a.spaceApplicable) {
        return;
      }
      const enabled = this.isSpaceAttributeEnabled(a.id);
      let input = <></>;
      if (a.type === 1) {
        input = (
          <Form.Control
            type="number"
            size="sm"
            id={`space-attr-value-${a.id}`}
            aria-label={a.label}
            disabled={!enabled}
            min={0}
            value={this.getSpaceAttributeValue(a.id)}
            onChange={(e: any) =>
              this.setSpaceAttributeValue(a.id, e.target.value)
            }
          />
        );
      } else if (a.type === 2) {
        input = (
          <Form.Check
            type="switch"
            id={`space-attr-value-${a.id}`}
            disabled={!enabled}
            label={RendererUtils.capitalize(t("yes"))}
            checked={this.getSpaceAttributeValue(a.id) === "1"}
            onChange={(e: any) =>
              this.setSpaceAttributeValue(a.id, e.target.checked ? "1" : "0")
            }
          />
        );
      } else {
        input = (
          <MarkdownTextarea
            id={`space-attr-value-${a.id}`}
            singleLine
            ariaLabel={a.label}
            disabled={!enabled}
            value={this.getSpaceAttributeValue(a.id)}
            onChange={(v) => this.setSpaceAttributeValue(a.id, v)}
          />
        );
      }
      res.push(
        <div
          key={a.id}
          className={
            "edit-location-attr-row" +
            (enabled ? "" : " edit-location-attr-row-off")
          }
        >
          <div className="d-flex align-items-center">
            <Form.Check
              type="checkbox"
              id={`space-attr-${a.id}`}
              label={a.label}
              checked={enabled}
              onChange={(e: any) =>
                this.setSpaceAttributeEnabled(a.id, e.target.checked)
              }
            />
            {a.type !== 1 && a.type !== 2 && (
              <HintTooltip hint={t("markdownSupported")} />
            )}
          </div>
          <div>{input}</div>
        </div>,
      );
    });
    return res;
  };

  updateSelectedSpace = (patch: Partial<SpaceState>) => {
    const idx = this.state.selectedSpace;
    if (idx == null) {
      return;
    }
    const spaces = this.state.spaces;
    spaces[idx] = { ...spaces[idx], ...patch, changed: true };
    this.setState({ spaces: spaces, changed: true });
  };

  renderKioskLinks = (space: SpaceState) => {
    const t = this.props.t;
    const languages = RuntimeConfig.getAvailableLanguages();
    const secret = this.state.kioskSecret;
    const url =
      secret && this.state.kioskSecretValid === true
        ? Navigation.kioskUrl(
            space.id,
            this.state.kioskVariant,
            this.state.kioskLang,
            secret,
          )
        : "";
    return (
      <div className="edit-location-kiosk-links">
        <Row className="g-2">
          <Col sm={6}>
            <Form.Label htmlFor="kiosk-variant" className="small mb-1">
              {t("style")}
            </Form.Label>
            <Form.Select
              id="kiosk-variant"
              size="sm"
              value={this.state.kioskVariant}
              onChange={(e) =>
                this.setState({
                  kioskVariant: e.target.value as "color" | "mono",
                })
              }
            >
              <option value="color">{t("kioskModeColorUrl")}</option>
              <option value="mono">{t("kioskModeMonoUrl")}</option>
            </Form.Select>
          </Col>
          <Col sm={6}>
            <Form.Label htmlFor="kiosk-lang" className="small mb-1">
              {t("language")}
            </Form.Label>
            <Form.Select
              id="kiosk-lang"
              size="sm"
              value={this.state.kioskLang}
              onChange={(e) => this.setState({ kioskLang: e.target.value })}
            >
              {Object.entries(languages).map(([code, name]) => (
                <option key={code} value={code}>
                  {name}
                </option>
              ))}
            </Form.Select>
          </Col>
          <Col sm={12}>
            <Form.Label htmlFor="kiosk-secret" className="small mb-1">
              {t("kioskSecret")}
            </Form.Label>
            <div className="edit-location-kiosk-secret">
              <Form.Control
                id="kiosk-secret"
                type="password"
                size="sm"
                autoComplete="off"
                value={this.state.kioskSecret}
                isValid={this.state.kioskSecretValid === true}
                isInvalid={this.state.kioskSecretValid === false}
                onChange={(e) =>
                  this.onKioskSecretChange(space.id, e.target.value)
                }
              />
              {this.state.kioskSecretChecking && (
                <Spinner animation="border" size="sm" role="status" />
              )}
            </div>
          </Col>
          <Col sm={12}>
            <Form.Label htmlFor="kiosk-url" className="small mb-1">
              {t("kioskModeUrl")}
            </Form.Label>
            <InputGroup size="sm">
              <Form.Control
                id="kiosk-url"
                readOnly
                value={url}
                placeholder={t("kioskModeSecretRequired")}
                className={url ? undefined : "fst-italic"}
                onFocus={(e) => e.target.select()}
              />
              <CopyToClipboardButton
                text={url}
                ariaLabel={t("copyToClipboard")}
              />
              <Button
                variant="outline-secondary"
                href={url || "#"}
                disabled={!url}
                target="_blank"
                rel="noreferrer"
                aria-label={t("openInNewTab")}
                title={t("openInNewTab")}
              >
                <IconExternalLink className="feather" />
              </Button>
            </InputGroup>
          </Col>
        </Row>
      </div>
    );
  };

  getEditSpaceDetailsModal = () => {
    const t = this.props.t;
    const space = this.getSelectedSpace();
    const idx = this.state.selectedSpace!;
    const kioskSaved =
      !!space && !!space.id && space.kioskEnabled && space.kioskEnabledSaved;
    const showKiosk =
      RuntimeConfig.INFOS.featureKioskMode &&
      RuntimeConfig.INFOS.kioskModeEnabled;
    const attributeRows = space ? this.getSpaceAttributeRows() : [];
    const closeModal = () => {
      if (!this.editSpaceFormRef.current?.reportValidity()) return;
      this.resetKioskSecret();
      this.setState({
        showEditSpaceDetailsModal: false,
        kioskLinkOpen: false,
      });
    };
    return (
      <Modal
        size="lg"
        show={this.state.showEditSpaceDetailsModal}
        onHide={closeModal}
        scrollable={true}
      >
        <Modal.Header closeButton={true}>
          <Modal.Title className="edit-location-modal-title">
            <span className="admin-attributes-icon" aria-hidden={true}>
              <IconMap className="feather" />
            </span>
            <span className="admin-attributes-name-text">
              <span className="d-block">{t("editSpace")}</span>
              <span className="admin-attributes-secondary d-block text-break">
                {space?.name}
              </span>
            </span>
          </Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {space && (
            <Form
              ref={this.editSpaceFormRef}
              onSubmit={(e) => {
                e.preventDefault();
                closeModal();
              }}
            >
              <div className="admin-booking-section">
                {this.renderSectionTitle(IconInfo, t("sectionGeneral"))}
                <Row className="g-3">
                  <Col xs="12">
                    <Form.Label htmlFor="space-name">{t("name")}</Form.Label>
                    <Form.Control
                      id="space-name"
                      type="text"
                      value={space.name}
                      onChange={(e: any) =>
                        this.setSpaceName(idx, e.target.value)
                      }
                      required={true}
                      pattern=".*\S.*"
                    />
                  </Col>
                  <Col md="6">
                    {this.renderSwitch(
                      "space-enabled",
                      t("enabled"),
                      space.enabled,
                      (checked) => this.setSpaceEnabled(idx, checked),
                    )}
                  </Col>
                  {RuntimeConfig.INFOS.subjectDefault !== 1 && (
                    <Col md="6">
                      {this.renderSwitch(
                        "check-requireSubject",
                        t("requireSubject"),
                        space.requireSubject,
                        (checked) => this.setSpaceRequireSubject(idx, checked),
                      )}
                    </Col>
                  )}
                  {this.renderSpaceBlockedPeriod()}
                </Row>
              </div>
              <div className="admin-booking-section">
                {this.renderSectionTitle(IconLock, t("sectionAccess"))}
                <Row className="g-3">
                  <Col md="6">
                    <Form.Label htmlFor="search-approvers-input">
                      {t("approverGroups")} <PremiumFeatureIcon />
                      {RuntimeConfig.INFOS.featureGroups && (
                        <HintTooltip hint={t("setApproversHint")} />
                      )}
                    </Form.Label>
                    <GroupSearchTypeahead
                      t={t}
                      disabled={!RuntimeConfig.INFOS.featureGroups}
                      id="search-approvers"
                      inputProps={{ id: "search-approvers-input" }}
                      multiple={true}
                      onChange={this.onApproversSearchSelected}
                      defaultSelected={space.approvers}
                    />
                  </Col>
                  <Col md="6">
                    <Form.Label htmlFor="search-user-approvers-input">
                      {t("approverUsers")} <PremiumFeatureIcon />
                      {RuntimeConfig.INFOS.featureGroups && (
                        <HintTooltip hint={t("setApproversHint")} />
                      )}
                    </Form.Label>
                    <UserSearchTypeahead
                      t={t}
                      disabled={!RuntimeConfig.INFOS.featureGroups}
                      id="search-user-approvers"
                      inputProps={{ id: "search-user-approvers-input" }}
                      multiple={true}
                      onChange={this.onUserApproversSearchSelected}
                      selected={space.userApprovers}
                    />
                  </Col>
                  <Col md="6">
                    <Form.Label htmlFor="search-allowbookers-input">
                      {t("allowBookers")} <PremiumFeatureIcon />
                      {RuntimeConfig.INFOS.featureGroups && (
                        <HintTooltip hint={t("setAllowBookersHint")} />
                      )}
                    </Form.Label>
                    <GroupSearchTypeahead
                      t={t}
                      disabled={!RuntimeConfig.INFOS.featureGroups}
                      id="search-allowbookers"
                      inputProps={{ id: "search-allowbookers-input" }}
                      multiple={true}
                      onChange={this.onAllowBookersSearchSelected}
                      defaultSelected={space.allowBookers}
                    />
                  </Col>
                  {(RuntimeConfig.INFOS.publicBookingEnabled || showKiosk) && (
                    <Col xs="12" className="edit-location-switch-list">
                      {RuntimeConfig.INFOS.publicBookingEnabled &&
                        this.renderSwitch(
                          "space-public-booking-enabled",
                          <>
                            {t("publicBooking")}
                            <HintTooltip
                              hint={t("publicBookingSpaceEnabledHint")}
                            />
                          </>,
                          space.publicBookingEnabled,
                          (checked) =>
                            this.updateSelectedSpace({
                              publicBookingEnabled: checked,
                            }),
                        )}
                      {showKiosk && (
                        <div className="edit-location-switch">
                          <div className="edit-location-switch-row">
                            <Form.Check
                              type="switch"
                              id="space-kiosk-enabled"
                              label={
                                <>
                                  {t("kioskMode")} <PremiumFeatureIcon />
                                </>
                              }
                              checked={space.kioskEnabled}
                              onChange={(e: any) => {
                                this.updateSelectedSpace({
                                  kioskEnabled: e.target.checked,
                                });
                                if (!e.target.checked) {
                                  this.resetKioskSecret();
                                  this.setState({ kioskLinkOpen: false });
                                }
                              }}
                            />
                            {kioskSaved && (
                              <Button
                                variant="outline-secondary"
                                size="sm"
                                className="edit-location-kiosk-toggle"
                                active={this.state.kioskLinkOpen}
                                aria-pressed={this.state.kioskLinkOpen}
                                aria-label={t("kioskModeUrl")}
                                title={t("kioskModeUrl")}
                                onClick={() => {
                                  this.resetKioskSecret();
                                  this.setState({
                                    kioskLinkOpen: !this.state.kioskLinkOpen,
                                  });
                                }}
                              >
                                <IconLink className="feather" />
                              </Button>
                            )}
                          </div>
                          {kioskSaved &&
                            this.state.kioskLinkOpen &&
                            this.renderKioskLinks(space)}
                        </div>
                      )}
                    </Col>
                  )}
                </Row>
              </div>
              {attributeRows.length > 0 && (
                <div className="admin-booking-section">
                  {this.renderSectionTitle(IconTag, t("attributes"))}
                  <div className="edit-location-attr-list">{attributeRows}</div>
                </div>
              )}
              {RuntimeConfig.INFOS.featureSpaceImages && (
                <div className="admin-booking-section">
                  {this.renderSectionTitle(IconImage, t("image"))}
                  <SpaceImageEditor
                    key={idx}
                    locationId={this.entity.id}
                    spaceId={space.id}
                    hasImage={space.hasImage}
                    pendingImage={space.pendingImage}
                    removeImage={space.removeImage}
                    onSelect={(file: File) => this.setSpaceImage(idx, file)}
                    onRemove={() => this.setSpaceImage(idx, null)}
                  />
                </div>
              )}
            </Form>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button variant="primary" onClick={closeModal}>
            {t("ok")}
          </Button>
        </Modal.Footer>
      </Modal>
    );
  };

  setAttribute = (id: string, value?: string) => {
    const newAttributeValues: SpaceAttributeValue[] = [];
    const av = new SpaceAttributeValue();
    av.attributeId = id;
    av.value = value ? value : "";
    let found = false;
    this.state.attributeValues.forEach((e) => {
      if (e.attributeId !== id) {
        newAttributeValues.push(e);
      } else {
        newAttributeValues.push(av);
        found = true;
      }
    });
    if (!found) {
      newAttributeValues.push(av);
    }
    const changedAttributeIds: string[] = Object.assign(
      [],
      this.state.changedAttributeIds,
    );
    if (changedAttributeIds.indexOf(id) === -1) {
      changedAttributeIds.push(id);
    }
    this.setState({
      attributeValues: newAttributeValues,
      changedAttributeIds: changedAttributeIds,
      changed: true,
    });
  };

  deleteAttribute = (id: string) => {
    const newAttributeValues: SpaceAttributeValue[] = [];
    this.state.attributeValues.forEach((e) => {
      if (e.attributeId !== id) {
        newAttributeValues.push(e);
      }
    });
    const deletedAttributeIds: string[] = Object.assign(
      [],
      this.state.deletedAttributeIds,
    );
    if (deletedAttributeIds.indexOf(id) === -1) {
      deletedAttributeIds.push(id);
    }
    this.setState({
      attributeValues: newAttributeValues,
      deletedAttributeIds: deletedAttributeIds,
      changed: true,
    });
  };

  getAttributeById = (id: string): SpaceAttribute | null => {
    let a: SpaceAttribute | null = null;
    this.state.availableAttributes.forEach((cur) => {
      if (cur.id === id) {
        a = cur;
      }
    });
    return a;
  };

  getAttributeRows = () => {
    const t = this.props.t;
    const res: React.ReactNode[] = [];
    this.state.attributeValues.forEach((av, idx) => {
      const a = this.getAttributeById(av.attributeId);
      if (a == null) {
        return;
      }
      const id = `loc-attr-${av.attributeId}`;
      let input = <></>;
      if (a.type === 1) {
        input = (
          <Form.Control
            type="number"
            size="sm"
            id={id}
            min={0}
            value={this.state.attributeValues[idx].value}
            onChange={(e: any) =>
              this.setAttribute(av.attributeId, e.target.value)
            }
          />
        );
      } else if (a.type === 2) {
        input = (
          <Form.Check
            type="switch"
            id={id}
            label={RendererUtils.capitalize(t("yes"))}
            checked={this.state.attributeValues[idx].value === "1"}
            onChange={(e: any) =>
              this.setAttribute(av.attributeId, e.target.checked ? "1" : "0")
            }
          />
        );
      } else {
        input = (
          <MarkdownTextarea
            id={id}
            singleLine
            value={this.state.attributeValues[idx].value}
            onChange={(v) => this.setAttribute(av.attributeId, v)}
          />
        );
      }
      res.push(
        <div key={av.attributeId} className="edit-location-attr-row">
          <Form.Label htmlFor={id} className="mb-0">
            {a.label}
            {a.type !== 1 && a.type !== 2 && (
              <HintTooltip hint={t("markdownSupported")} />
            )}
          </Form.Label>
          <div className="edit-location-attr-input">
            {input}
            <Button
              variant="link"
              size="sm"
              className="edit-location-attr-remove"
              title={t("remove")}
              aria-label={`${t("remove")}: ${a.label}`}
              onClick={() => this.deleteAttribute(av.attributeId)}
            >
              <IconX className="feather" />
            </Button>
          </div>
        </div>,
      );
    });
    return res;
  };

  exportTable = (e: any) => {
    const t = this.props.t;
    const showKioskMode =
      RuntimeConfig.INFOS.featureKioskMode &&
      RuntimeConfig.INFOS.kioskModeEnabled;
    const showImages = RuntimeConfig.INFOS.featureSpaceImages;
    const headers = [
      t("name"),
      t("enabled"),
      t("requireSubject"),
      ...(showKioskMode ? [t("kioskMode")] : []),
      t("approvers"),
      t("allowBookers"),
      t("publicBooking"),
      ...(showImages ? [t("image")] : []),
      t("bookingLink"),
    ];
    const rows = this.state.spaces.map((space) => [
      space.name,
      RendererUtils.stateXls(space.enabled, t),
      RendererUtils.stateXls(space.requireSubject, t),
      ...(showKioskMode ? [RendererUtils.stateXls(space.kioskEnabled, t)] : []),
      RendererUtils.stateXls(
        (space.approvers?.length ?? 0) > 0 || space.userApprovers.length > 0,
        t,
      ),
      RendererUtils.stateXls(
        space.allowBookers && space.allowBookers?.length > 0,
        t,
      ),
      RendererUtils.stateXls(space.publicBookingEnabled, t),
      ...(showImages
        ? [RendererUtils.stateXls(this.spaceHasImage(space), t)]
        : []),
      space.id ? Navigation.spaceAbsolute(this.entity.id, space.id) : "",
    ]);
    return this.ExcellentExport.convert(
      { anchor: e.target, filename: "seatsurfing-spaces", format: "xlsx" },
      [{ name: "Seatsurfing Spaces", from: { array: [headers, ...rows] } }],
    );
  };

  renderButtons = () => {
    const t = this.props.t;
    const isNew = !this.entity.id;
    return (
      <>
        <Link
          href="/admin/locations"
          onClick={this.onBackButtonClick}
          className="btn btn-sm btn-outline-secondary"
        >
          <IconBack className="feather" /> {t("back")}
        </Link>
        {!this.state.loading && (
          <>
            {!isNew &&
              RuntimeConfig.hasPermission(
                Permission.Bookings,
                PermissionLevel.Read,
              ) && (
                <Link
                  href={`/admin/bookings/?filter=current&location=${encodeURIComponent(this.entity.id)}`}
                  className="btn btn-sm btn-outline-secondary"
                >
                  <IconBook className="feather" /> {t("bookings")}
                </Link>
              )}
            {!isNew && (
              <Button
                className="btn-sm"
                variant="outline-danger"
                onClick={this.deleteItem}
              >
                <IconDelete className="feather" /> {t("delete")}
              </Button>
            )}
            {this.getSaveButton()}
          </>
        )}
      </>
    );
  };

  renderError = () => (
    <>
      {this.state.errorSaving && (
        <Alert
          variant="danger"
          dismissible
          onClose={() => this.setState({ errorSaving: false })}
        >
          {this.state.errorSavingText || this.props.t("errorTryAgain")}
        </Alert>
      )}
    </>
  );

  renderGeneralSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconInfo, t("sectionGeneral"))}
        <Row className="g-3">
          <Col md="6">
            <Form.Label htmlFor="location-name">{t("name")}</Form.Label>
            <Form.Control
              id="location-name"
              type="text"
              placeholder={t("name")}
              value={this.state.name}
              onChange={(e: any) => this.setField({ name: e.target.value })}
              required={true}
              pattern=".*\S.*"
              maxLength={128}
              autoFocus={!this.entity.id}
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="location-timezone">{t("timezone")}</Form.Label>
            <Form.Select
              id="location-timezone"
              value={this.state.timezone}
              onChange={(e: any) => this.setField({ timezone: e.target.value })}
            >
              <option value="">
                ({t("default")} - {RuntimeConfig.INFOS.defaultTimezone})
              </option>
              {this.timezones.map((tz) => (
                <option key={tz} value={tz}>
                  {tz}
                </option>
              ))}
            </Form.Select>
          </Col>
          <Col md="6">
            <Form.Label htmlFor="location-description">
              {t("description")}
              <HintTooltip hint={t("markdownSupported")} />
            </Form.Label>
            <MarkdownTextarea
              id="location-description"
              placeholder={t("description")}
              value={this.state.description}
              maxLength={512}
              onChange={(v) => this.setField({ description: v })}
            />
          </Col>
          <Col md="6">
            <Form.Label htmlFor="location-announcement">
              {t("announcement")}
              <HintTooltip hint={t("announcementHint")} />
            </Form.Label>
            <MarkdownTextarea
              id="location-announcement"
              placeholder={t("announcement")}
              value={this.state.announcement}
              maxLength={512}
              onChange={(v) => this.setField({ announcement: v })}
            />
          </Col>
          <Col xs="12">
            {this.renderSwitch(
              "location-enabled",
              t("enabled"),
              this.state.enabled,
              (checked) => this.setField({ enabled: checked }),
            )}
          </Col>
        </Row>
      </div>
    );
  };

  renderBookingRulesSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconCalendar, t("sectionBookingRules"))}
        <Row className="g-3">
          <Col xs="12">
            <Form.Label as="div">{t("bookableDays")}</Form.Label>
            <div>
              <WeekdaySelection
                id="location-bookable-days"
                value={this.state.bookableDays}
                onChange={(bookableDays: number[]) =>
                  this.setField({
                    bookableDays: [...bookableDays].sort((a, b) => a - b),
                  })
                }
                preventEmpty={true}
              />
            </div>
          </Col>
          <Col xl="4">
            <Form.Label htmlFor="input-limitConcurrentBookings">
              {t("maxConcurrentBookings")}
            </Form.Label>
            <InputGroup>
              <InputGroup.Checkbox
                type="checkbox"
                id="check-limitConcurrentBookings"
                aria-label={t("maxConcurrentBookings")}
                checked={this.state.limitConcurrentBookings}
                onChange={(e: any) =>
                  this.setField({ limitConcurrentBookings: e.target.checked })
                }
              />
              <Form.Control
                type="number"
                id="input-limitConcurrentBookings"
                min="0"
                placeholder={t("unlimited")}
                value={
                  this.state.limitConcurrentBookings
                    ? this.state.maxConcurrentBookings
                    : ""
                }
                onChange={(e: any) =>
                  this.setField({
                    maxConcurrentBookings: parseInt(e.target.value),
                  })
                }
                disabled={!this.state.limitConcurrentBookings}
              />
            </InputGroup>
          </Col>
          <Col xl="8">
            <Form.Label htmlFor="location-blocked-from">
              {t("blockedPeriod")}
              <HintTooltip hint={t("blockedPeriodHintLocation")} />
            </Form.Label>
            <InputGroup>
              <InputGroup.Checkbox
                type="checkbox"
                id="check-location-blocked-from"
                aria-label={t("blockedFrom")}
                checked={this.state.blockedFromEnabled}
                onChange={(e: any) =>
                  this.setField({ blockedFromEnabled: e.target.checked })
                }
              />
              <DateTimePicker
                id="location-blocked-from"
                value={
                  this.state.blockedFromEnabled ? this.state.blockedFrom : null
                }
                onChange={(value: Date) =>
                  this.setField({
                    blockedFrom: value,
                    blockedUntil: this.isBeforeDay(
                      this.state.blockedUntil,
                      value,
                    )
                      ? value
                      : this.state.blockedUntil,
                  })
                }
                enableTime={false}
                disabled={!this.state.blockedFromEnabled}
              />
              <InputGroup.Text>–</InputGroup.Text>
              <InputGroup.Checkbox
                type="checkbox"
                id="check-location-blocked-until"
                aria-label={t("blockedUntil")}
                checked={this.state.blockedUntilEnabled}
                onChange={(e: any) =>
                  this.setField({ blockedUntilEnabled: e.target.checked })
                }
              />
              <DateTimePicker
                id="location-blocked-until"
                value={
                  this.state.blockedUntilEnabled
                    ? this.state.blockedUntil
                    : null
                }
                onChange={(value: Date) =>
                  this.setField({
                    blockedUntil: value,
                    blockedFrom: this.isBeforeDay(value, this.state.blockedFrom)
                      ? value
                      : this.state.blockedFrom,
                  })
                }
                enableTime={false}
                disabled={!this.state.blockedUntilEnabled}
              />
            </InputGroup>
          </Col>
          <Col xs="12">
            <Form.Label htmlFor="location-allowed-bookers">
              {t("allowBookers")} <PremiumFeatureIcon />
              {RuntimeConfig.INFOS.featureGroups && (
                <HintTooltip hint={t("setAllowBookersHint")} />
              )}
            </Form.Label>
            <GroupSearchTypeahead
              t={t}
              disabled={!RuntimeConfig.INFOS.featureGroups}
              id="search-allowbookers"
              inputProps={{ id: "location-allowed-bookers" }}
              multiple={true}
              onChange={this.onLocationAllowBookersSearchSelected}
              defaultSelected={this.state.locationAllowBookers}
            />
          </Col>
        </Row>
      </div>
    );
  };

  renderMapTypeOption = (
    type: "upload" | "designed",
    Icon: React.ElementType,
    label: string,
  ) => {
    const id = type === "upload" ? "map-type-upload" : "map-type-designed";
    const checked = this.state.mapType === type;
    return (
      <label
        htmlFor={id}
        className={
          "admin-attribute-type" +
          (checked ? " admin-attribute-type-checked" : "")
        }
      >
        <input
          type="radio"
          id={id}
          name="mapType"
          className="visually-hidden"
          checked={checked}
          onChange={() => {
            if (type === "upload") {
              this.setField({ mapType: "upload" });
            } else {
              this.setField({
                mapType: "designed",
                designData: this.state.designData || EMPTY_FLOOR_PLAN_DESIGN,
                files: null,
                fileLabel: "",
              });
            }
          }}
        />
        <span className="admin-attributes-icon" aria-hidden={true}>
          <Icon className="feather" />
        </span>
        <span className="admin-attribute-type-label">{label}</span>
      </label>
    );
  };

  renderFloorPlanSection = () => {
    const t = this.props.t;
    return (
      <div className="admin-booking-section">
        {this.renderSectionTitle(IconLayers, t("floorplan"))}
        <Row className="g-3">
          <Col xs="12">
            <div
              className="admin-attribute-types"
              role="radiogroup"
              aria-label={t("floorplan")}
            >
              {this.renderMapTypeOption("upload", IconUpload, t("uploadFile"))}
              {this.renderMapTypeOption(
                "designed",
                IconPenTool,
                t("designFloorPlan"),
              )}
            </div>
          </Col>
          <Col xs="12">
            {this.state.mapType === "upload" && (
              <>
                <InputGroup hasValidation={true}>
                  <Form.Control
                    id="location-floorplan"
                    type="file"
                    aria-label={t("uploadFile")}
                    aria-describedby="location-floorplan-help"
                    accept="image/png, image/jpeg, image/gif, image/svg+xml"
                    onChange={(e: any) => {
                      const file = e.target.files?.item(0);
                      if (!file) {
                        return;
                      }
                      if (file.size > MAX_MAP_FILE_SIZE) {
                        e.target.value = "";
                        this.setState({
                          files: null,
                          fileLabel: "",
                          fileTooLarge: true,
                        });
                        return;
                      }
                      this.setField({
                        files: e.target.files,
                        fileLabel: file.name,
                        fileTooLarge: false,
                        mapScale: 1.0,
                      });
                    }}
                    isInvalid={this.state.fileTooLarge}
                    required={
                      !this.entity.id && this.state.mapType === "upload"
                    }
                  />
                  {this.entity.mapType !== "designed" && this.mapData?.data ? (
                    <a
                      className="btn btn-outline-secondary"
                      href={`data:image/${this.mapData.mimeType};base64,${this.mapData.data}`}
                      download={`seatsurfing-${this.entity.name}-map.${this.mapData.mimeType.split("+")[0]}`}
                      title={t("download")}
                      aria-label={t("download")}
                    >
                      <IconDownload className="feather" />
                    </a>
                  ) : (
                    <Button
                      variant="outline-secondary"
                      disabled={true}
                      title={t("download")}
                      aria-label={t("download")}
                    >
                      <IconDownload className="feather" />
                    </Button>
                  )}
                  <Form.Control.Feedback type="invalid">
                    {t("errorMapFileTooLarge")}
                  </Form.Control.Feedback>
                </InputGroup>
                <Form.Text id="location-floorplan-help" muted>
                  {t("mapFileHint")}
                </Form.Text>
              </>
            )}
            {this.state.mapType === "designed" && (
              <>
                <Button
                  variant="outline-primary"
                  onClick={() => this.setState({ showDesignerModal: true })}
                >
                  <IconEdit className="feather" /> {t("editFloorPlan")}
                </Button>
                <Modal
                  show={this.state.showDesignerModal}
                  onHide={() => this.setState({ showDesignerModal: false })}
                  dialogClassName="fpd-modal-dialog"
                  backdrop="static"
                  keyboard={false}
                >
                  <Modal.Header closeButton>
                    <Modal.Title>{t("designFloorPlan")}</Modal.Title>
                  </Modal.Header>
                  <Modal.Body>
                    <FloorPlanDesigner
                      designData={this.state.designData}
                      onChange={(designData: string) =>
                        this.setState({ designData, changed: true })
                      }
                    />
                  </Modal.Body>
                </Modal>
              </>
            )}
          </Col>
          <Col md="6">
            <Form.Label htmlFor="location-scale">{t("scale")}</Form.Label>
            <InputGroup>
              <Form.Control
                id="location-scale"
                type="number"
                disabled={
                  !this.entity.id ||
                  this.state.files !== null ||
                  this.state.mapType === "designed"
                }
                placeholder={t("scale")}
                min={1}
                max={1000}
                value={Math.round(this.state.mapScale * 100)}
                onChange={(e: any) =>
                  this.setMapScale(parseFloat(e.target.value) / 100.0)
                }
              />
              <InputGroup.Text>%</InputGroup.Text>
            </InputGroup>
          </Col>
          <Col md="6" className="d-flex align-items-end">
            {this.renderSwitch(
              "location-map-no-dark-invert",
              t("mapNoDarkInvert"),
              this.state.mapNoDarkInvert,
              (checked) => this.setField({ mapNoDarkInvert: checked }),
            )}
          </Col>
        </Row>
      </div>
    );
  };

  renderAttributesCard = () => {
    const t = this.props.t;
    const availableAttributeOptions = this.getAvailableAttributeOptions();
    const rows = this.getAttributeRows();
    return (
      <Card className="admin-booking-card">
        <Card.Body>
          <div className="edit-location-card-head">
            {this.renderSectionTitle(IconTag, t("attributes"))}
            <Dropdown align="end">
              <Dropdown.Toggle
                className="btn-sm"
                variant="outline-secondary"
                id="dropdown-attributes"
                disabled={availableAttributeOptions.length === 0}
              >
                <IconTag className="feather" /> {t("add")}
              </Dropdown.Toggle>
              <Dropdown.Menu>{availableAttributeOptions}</Dropdown.Menu>
            </Dropdown>
          </div>
          {rows.length > 0 ? (
            <div className="edit-location-attr-list">{rows}</div>
          ) : (
            <p className="admin-attributes-secondary mb-0">
              {t("noAttributesAssigned")}
            </p>
          )}
        </Card.Body>
      </Card>
    );
  };

  renderSummaryItem = (
    Icon: React.ElementType,
    label: string,
    value: React.ReactNode,
  ) => (
    <div className="admin-booking-summary-item">
      <Icon className="feather" />
      <div className="flex-grow-1 min-w-0">
        <dt>{label}</dt>
        <dd>{value}</dd>
      </div>
    </div>
  );

  getBookableDaysText = (): string => {
    const t = this.props.t;
    if (this.state.bookableDays.length === 7) {
      return t("everyDay");
    }
    return [1, 2, 3, 4, 5, 6, 0]
      .filter((d) => this.state.bookableDays.includes(d))
      .map((d) => t("workday-short-" + d))
      .join(", ");
  };

  getBlockedPeriodText = (): string | null => {
    const fmt = Formatting.getFormatterDate(true);
    const from = this.state.blockedFromEnabled
      ? fmt.format(this.state.blockedFrom)
      : "";
    const until = this.state.blockedUntilEnabled
      ? fmt.format(this.state.blockedUntil)
      : "";
    if (!from && !until) {
      return null;
    }
    return `${from || "…"} – ${until || "…"}`;
  };

  renderSummary = () => {
    const t = this.props.t;
    const isNew = !this.entity.id;
    const blocked = this.getBlockedPeriodText();
    const allowBookers = this.state.locationAllowBookers || [];
    const none = <span className="text-body-secondary">–</span>;
    return (
      <Card
        className={
          "admin-booking-card admin-booking-summary" +
          (isNew && !this.state.name ? " admin-booking-summary-pending" : "")
        }
      >
        <Card.Body>
          <div className="admin-attribute-summary-head">
            <span className="admin-attributes-icon" aria-hidden={true}>
              <IconMap className="feather" />
            </span>
            <div className="admin-attributes-name-text flex-grow-1">
              <div className="admin-booking-summary-date text-break">
                {this.state.name || t("addArea")}
              </div>
              <div className="admin-attributes-secondary">
                {this.state.timezone ||
                  `${t("default")} (${RuntimeConfig.INFOS.defaultTimezone})`}
              </div>
            </div>
            {this.state.enabled ? (
              <Badge bg="success-subtle" text="success-emphasis">
                {t("enabled")}
              </Badge>
            ) : (
              <Badge bg="secondary-subtle" text="secondary-emphasis">
                {t("disabled")}
              </Badge>
            )}
          </div>
          <dl className="admin-booking-summary-list mt-3">
            {!isNew &&
              this.renderSummaryItem(
                IconMap,
                t("spaces"),
                this.state.spaces.length,
              )}
            {this.renderSummaryItem(
              IconSliders,
              t("maxConcurrentBookings"),
              this.state.limitConcurrentBookings
                ? this.state.maxConcurrentBookings
                : t("unlimited"),
            )}
            {this.renderSummaryItem(
              IconClock,
              t("bookableDays"),
              this.getBookableDaysText(),
            )}
            {this.renderSummaryItem(
              IconCalendar,
              t("blockedPeriod"),
              blocked ? (
                <Badge bg="warning-subtle" text="warning-emphasis">
                  {blocked}
                </Badge>
              ) : (
                none
              ),
            )}
            {RuntimeConfig.INFOS.featureGroups &&
              this.renderSummaryItem(
                IconUsers,
                t("allowBookers"),
                allowBookers.length > 0 ? (
                  <div className="admin-attributes-scopes mt-1">
                    {allowBookers.map((g: any) => (
                      <Badge
                        key={g.id}
                        bg="primary-subtle"
                        text="primary-emphasis"
                      >
                        {g.name}
                      </Badge>
                    ))}
                  </div>
                ) : (
                  <span className="text-body-secondary">{t("everyone")}</span>
                ),
              )}
          </dl>
        </Card.Body>
      </Card>
    );
  };

  renderShapeDropdown = () => {
    const t = this.props.t;
    const selectedShape = this.getSelectedSpace()?.shape ?? "rect";
    const shapes: [string, React.ElementType, string][] = [
      ["rect", IconSquare, "shapeRect"],
      ["circle", IconCircle, "shapeCircle"],
      ["trapezoid", IconTrapezoid, "shapeTrapezoid"],
    ];
    const current = shapes.find((s) => s[0] === selectedShape) || shapes[0];
    const CurrentIcon = current[1];
    return (
      <Dropdown as="div" className="btn-group">
        <Dropdown.Toggle
          className="btn-sm"
          variant="outline-secondary"
          id="dropdown-shape"
        >
          <CurrentIcon className="feather" /> {t(current[2])}
        </Dropdown.Toggle>
        <Dropdown.Menu>
          {shapes.map(([shape, Icon, label]) => (
            <Dropdown.Item
              key={shape}
              active={selectedShape === shape}
              onClick={() =>
                this.setSpaceShape(this.state.selectedSpace!, shape)
              }
            >
              <Icon className="feather" /> {t(label)}
            </Dropdown.Item>
          ))}
        </Dropdown.Menu>
      </Dropdown>
    );
  };

  renderFontSizeDropdown = () => {
    const t = this.props.t;
    const selectedFontSize = this.getSelectedSpace()?.fontSize ?? "normal";
    return (
      <Dropdown as="div" className="btn-group">
        <Dropdown.Toggle
          className="btn-sm"
          variant="outline-secondary"
          id="dropdown-space-font-size"
        >
          <IconFontSize className="feather" /> {t(selectedFontSize)}
        </Dropdown.Toggle>
        <Dropdown.Menu>
          {RendererUtils.SPACE_FONT_SIZE_OPTIONS.map((size) => (
            <Dropdown.Item
              key={size}
              active={selectedFontSize === size}
              onClick={() =>
                this.setSpaceFontSize(this.state.selectedSpace!, size)
              }
            >
              {t(size)}
            </Dropdown.Item>
          ))}
        </Dropdown.Menu>
      </Dropdown>
    );
  };

  renderSelectionBar = () => {
    const t = this.props.t;
    const selected = this.getSelectedSpace();
    if (!selected) {
      return (
        <div className="edit-location-selection-bar">
          <span className="edit-location-selection-hint">
            <IconInfo className="feather" /> {t("selectOrAddSpaceHint")}
          </span>
        </div>
      );
    }
    return (
      <div className="edit-location-selection-bar edit-location-selection-active">
        <span className="edit-location-selection-name text-truncate">
          <IconMap className="feather" /> {selected.name}
        </span>
        <div className="edit-location-toolbar">
          <Button
            className="btn-sm"
            variant="outline-secondary"
            onClick={this.editSpaceDetails}
          >
            <IconEdit className="feather" /> {t("edit")}
          </Button>
          {this.renderShapeDropdown()}
          {this.renderFontSizeDropdown()}
          <Button
            className="btn-sm"
            variant="outline-secondary"
            onClick={this.copySpace}
          >
            <IconCopy className="feather" /> {t("duplicate")}
          </Button>
          <Button
            className="btn-sm"
            variant="outline-danger"
            onClick={this.deleteSpace}
          >
            <IconDelete className="feather" /> {t("deleteSpace")}
          </Button>
        </div>
      </div>
    );
  };

  renderFloorPlanEditor = () => {
    const t = this.props.t;
    const mapWidth = this.mapData
      ? this.mapData.width * this.state.mapScale
      : 0;
    const mapHeight = this.mapData
      ? this.mapData.height * this.state.mapScale
      : 0;
    // Separate layer so the dark theme can invert the image without
    // inverting the spaces drawn on top of it
    const floorPlanImageStyle: React.CSSProperties = {
      position: "absolute",
      inset: 0,
      pointerEvents: "none",
      backgroundSize: "contain",
      backgroundImage: this.mapData
        ? "url(data:image/" +
          this.mapData.mimeType +
          ";base64," +
          this.mapData.data +
          ")"
        : "",
    };
    return (
      <div className="admin-bookings-results edit-location-panel">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">{t("floorplan")}</span>
          <div className="edit-location-toolbar">
            <Button
              className="btn-sm"
              variant="outline-primary"
              disabled={
                this.state.submitting ||
                this.state.mapScale != this.state.mapScaleOnLoad
              }
              onClick={() => this.addRect()}
            >
              <IconMap className="feather" /> {t("addSpace")}
            </Button>
            <Button
              className="btn-sm"
              variant={
                this.state.gridEnabled ? "secondary" : "outline-secondary"
              }
              aria-pressed={this.state.gridEnabled}
              onClick={() =>
                this.setState((prev) => ({ gridEnabled: !prev.gridEnabled }))
              }
            >
              <IconGrid className="feather" /> {t("showGrid")}
            </Button>
            <Button
              className="btn-sm"
              variant={this.state.outline ? "secondary" : "outline-secondary"}
              aria-pressed={this.state.outline}
              onClick={() =>
                this.setState((prev) => ({ outline: !prev.outline }))
              }
            >
              <IconEye className="feather" /> {t("outline")}
            </Button>
          </div>
        </div>
        {this.renderSelectionBar()}
        <div className="mapScrollContainer edit-location-canvas">
          <div
            style={{
              width: mapWidth + "px",
              height: mapHeight + "px",
              position: "relative",
            }}
            className={this.state.outline ? "spaces-outline" : undefined}
            onClick={(e) => {
              if (e.target === e.currentTarget)
                this.setState({ selectedSpace: null });
            }}
          >
            <div
              className={
                this.state.mapNoDarkInvert
                  ? "floor-plan-bg floor-plan-bg-no-invert"
                  : "floor-plan-bg"
              }
              style={floorPlanImageStyle}
            ></div>
            {this.state.gridEnabled && (
              <div
                className="floorplan-grid-overlay"
                style={{
                  width: mapWidth,
                  height: mapHeight,
                  backgroundSize: `${GRID_SIZE}px ${GRID_SIZE}px`,
                }}
              />
            )}
            {this.state.spaces.map((_item, i) => this.renderRect(i))}
          </div>
        </div>
      </div>
    );
  };

  renderSpacesTable = () => {
    const t = this.props.t;
    const showKiosk =
      RuntimeConfig.INFOS.featureKioskMode &&
      RuntimeConfig.INFOS.kioskModeEnabled;
    return (
      <div className="admin-bookings-results edit-location-panel">
        <div className="admin-bookings-results-header">
          <span className="admin-bookings-results-title">
            {t("spaces")}
            <span className="admin-bookings-count">
              {this.state.spaces.length}
            </span>
          </span>
          {this.state.spaces.length > 0 && (
            // eslint-disable-next-line
            <a
              download={`seatsurfing-${this.state.name}-spaces.xlsx`}
              href="#"
              className="btn btn-sm btn-outline-secondary"
              onClick={this.exportTable}
            >
              <IconDownload className="feather" /> {t("download")}
            </a>
          )}
        </div>
        {this.state.spaces.length === 0 ? (
          <div className="admin-bookings-empty">
            <IconEmpty className="feather" />
            <p>{t("noSpacesYet")}</p>
          </div>
        ) : (
          <div className="table-responsive">
            <table
              id="datatable"
              className="table admin-bookings-table clickable-table"
            >
              <thead>
                <tr>
                  <th>{t("name")}</th>
                  <th className="admin-attributes-scope-cell">
                    {t("enabled")}
                  </th>
                  <th className="admin-attributes-scope-cell">
                    {t("requireSubject")}
                  </th>
                  {showKiosk && (
                    <th className="admin-attributes-scope-cell">
                      {t("kioskMode")} <PremiumFeatureIcon />
                    </th>
                  )}
                  <th className="admin-attributes-scope-cell">
                    {t("approvers")} <PremiumFeatureIcon />
                  </th>
                  <th className="admin-attributes-scope-cell">
                    {t("allowBookers")} <PremiumFeatureIcon />
                  </th>
                  <th className="admin-attributes-scope-cell">
                    {t("publicBooking")}
                  </th>
                  {RuntimeConfig.INFOS.featureSpaceImages && (
                    <th className="admin-attributes-scope-cell">
                      {t("image")}
                    </th>
                  )}
                  <th>{t("bookingLink")}</th>
                </tr>
              </thead>
              <tbody>
                {this.state.spaces.map((item, rowNumber) =>
                  this.renderRow(item, rowNumber),
                )}
              </tbody>
            </table>
          </div>
        )}
      </div>
    );
  };

  render() {
    const t = this.props.t;
    if (this.state.goBack) {
      this.props.router.push(`/admin/locations`);
      return <></>;
    }

    const isNew = !this.entity.id;
    const headline = isNew ? t("addArea") : this.entity.name || t("editArea");

    if (this.state.loading) {
      return (
        <FullLayout headline={t("editArea")} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        {this.renderError()}
        <Row className="g-3">
          <Col lg="8">
            <Form onSubmit={this.onSubmit} id="form">
              <Card className="admin-booking-card">
                <Card.Body>
                  {this.renderGeneralSection()}
                  {this.renderBookingRulesSection()}
                  {this.renderFloorPlanSection()}
                </Card.Body>
              </Card>
              {!isNew && this.renderAttributesCard()}
            </Form>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>
        {isNew ? (
          <></>
        ) : (
          <>
            {this.renderFloorPlanEditor()}
            {this.renderSpacesTable()}
          </>
        )}
        {this.getEditSpaceDetailsModal()}
        <ConfirmModal
          show={this.state.showDeleteAreaConfirm}
          message={t("confirmDeleteArea")}
          onCancel={() => this.setState({ showDeleteAreaConfirm: false })}
          onConfirm={this.confirmDeleteItem}
        />
        <ConfirmModal
          show={this.state.showDiscardConfirm}
          message={t("confirmDiscard")}
          onCancel={() => this.setState({ showDiscardConfirm: false })}
          onConfirm={() =>
            this.setState({ showDiscardConfirm: false, goBack: true })
          }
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
      EditLocation as any,
      Permission.Areas,
      PermissionLevel.Admin,
    ) as any,
  ),
);
