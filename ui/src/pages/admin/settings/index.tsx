import React from "react";
import {
  Form,
  Col,
  Row,
  Table,
  Button,
  Alert,
  InputGroup,
  Badge,
  Dropdown,
  OverlayTrigger,
  Tooltip,
  Card,
  Nav,
  Tab,
} from "react-bootstrap";
import {
  Plus as IconPlus,
  Save as IconSave,
  AlertTriangle as IconAlert,
  Check as IconCheck,
  HelpCircle as IconHelp,
  RefreshCw as IconRefresh,
  MoreVertical as IconMore,
  ExternalLink as IconExternalLink,
  Edit2 as IconEdit,
  Eye as IconEye,
  Sliders as IconGeneral,
  Users as IconUsers,
  Calendar as IconBookings,
  BarChart2 as IconReports,
  Monitor as IconKiosk,
  Globe as IconPublicBooking,
  Key as IconAuthProviders,
  AlertOctagon as IconDangerZone,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Link from "next/link";
import Loading from "@/components/Loading";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import RuntimeConfig from "@/components/RuntimeConfig";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import PremiumFeatureIcon from "@/components/PremiumFeatureIcon";
import CloudFeatureHint from "@/components/CloudFeatureHint";
import UrlInput from "@/components/form/UrlInput";
import Domain from "@/types/Domain";
import Organization from "@/types/Organization";
import AuthProvider from "@/types/AuthProvider";
import Ajax from "@/util/Ajax";
import User from "@/types/User";
import OrgSettings from "@/types/Settings";

import CopyToClipboardButton from "@/components/CopyToClipboardButton";
import ReloadModal from "@/components/ReloadModal";
import Validation from "@/util/Validation";
import RendererUtils from "@/util/RendererUtils";
import UpdateChecker from "@/util/UpdateChecker";
import Navigation from "@/util/Navigation";
import ConfirmModal from "@/components/ConfirmModal";
import AlertModal from "@/components/AlertModal";
import LogoPreviewModal from "@/components/LogoPreviewModal";
import HintTooltip from "@/components/HintTooltip";
import Location from "@/types/Location";
import BookingAttributesEditor from "@/components/BookingAttributesEditor";

interface State {
  allowAnyUser: boolean;
  defaultTimezone: string;
  default24HourTime: boolean;
  defaultDateFormat: string;
  customLogoUrl: string;
  showLogoPreview: boolean;
  maxBookingsPerUser: number;
  maxConcurrentBookingsPerUser: number;
  maxDaysInAdvance: number;
  bookingRetentionEnabled: boolean;
  bookingRetentionDays: number;
  subjectDefault: number;
  defaultBookingView: string;
  defaultLocationId: string;
  enableMaxHoursBeforeDelete: boolean;
  maxHoursBeforeDelete: number;
  maxHoursPartiallyBooked: number;
  maxHoursPartiallyBookedEnabled: boolean;
  maxBookingDuration: number;
  minBookingDuration: number;
  targetUtilizationHoursPerWeek: number;
  dailyBasisBooking: boolean;
  noAdminRestrictions: boolean;
  showNames: boolean;
  allowBookingNonExistUsers: boolean;
  allowOrgDelete: boolean;
  selectedAuthProvider: string;
  disableBuddies: boolean;
  hideDisallowedLocations: boolean;
  loading: boolean;
  submitting: boolean;
  showSavedModal: boolean;
  error: boolean;
  newDomain: string;
  domains: Domain[];
  latestVersion: any;
  featureNoUserLimit: boolean;
  featureCustomDomains: boolean;
  allowRecurringBookings: boolean;
  newUserDefaultMailNotification: boolean;
  enforceTOTP: number;
  kioskSecret: string;
  kioskModeEnabled: boolean;
  publicBookingEnabled: boolean;
  publicBookingEnabledSaved: boolean;
  publicBookingShowMap: boolean;
  publicBookingShowAvailability: boolean;
  publicBookingMinDurationEnabled: boolean;
  publicBookingMinDurationHours: number;
  publicBookingMaxDurationEnabled: boolean;
  publicBookingMaxDurationHours: number;
  publicBookingSpaceId: string;
  hideReports: boolean;
  hideStats: boolean;
  installId: string;
  removeDomainName: string | null;
  verifyDomainName: string | null;
  deleteOrgConfirmStep: 0 | 1 | 2;
  alertMessage: string | null;
  activeTab: string;
}

interface SettingsTab {
  key: string;
  title: string;
  icon: React.JSX.Element;
}

interface PublicBookableSpace {
  spaceId: string;
  spaceName: string;
  locationId: string;
  locationName: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class Settings extends React.Component<Props, State> {
  org: Organization | null;
  authProviders: AuthProvider[];
  publicBookingSpaces: PublicBookableSpace[] = [];
  locations: Location[] = [];
  timezones: string[];
  maxConcurrentBookingsPerUserLastValue: number;

  constructor(props: any) {
    super(props);
    this.org = null;
    this.authProviders = [];
    this.maxConcurrentBookingsPerUserLastValue = 1;
    this.timezones = [];
    this.state = {
      allowAnyUser: true,
      defaultTimezone: "",
      default24HourTime: true,
      defaultDateFormat: "Y-m-d",
      customLogoUrl: "",
      showLogoPreview: false,
      maxBookingsPerUser: 0,
      maxConcurrentBookingsPerUser: 0,
      maxBookingDuration: 0,
      minBookingDuration: 0,
      targetUtilizationHoursPerWeek: 0,
      maxDaysInAdvance: 0,
      bookingRetentionEnabled: false,
      bookingRetentionDays: 0,
      subjectDefault: 0,
      defaultBookingView: "map",
      defaultLocationId: "",
      enableMaxHoursBeforeDelete: false,
      maxHoursBeforeDelete: 0,
      maxHoursPartiallyBooked: 0,
      maxHoursPartiallyBookedEnabled: false,
      dailyBasisBooking: false,
      noAdminRestrictions: false,
      showNames: false,
      allowBookingNonExistUsers: false,
      allowOrgDelete: false,
      selectedAuthProvider: "",
      disableBuddies: false,
      hideDisallowedLocations: false,
      loading: true,
      submitting: false,
      showSavedModal: false,
      error: false,
      newDomain: "",
      domains: [],
      latestVersion: null,
      featureNoUserLimit: false,
      featureCustomDomains: false,
      allowRecurringBookings: true,
      newUserDefaultMailNotification: false,
      enforceTOTP: Organization.ENFORCE_TOTP_DISABLED,
      kioskSecret: "",
      kioskModeEnabled: false,
      publicBookingEnabled: false,
      publicBookingEnabledSaved: false,
      publicBookingShowMap: false,
      publicBookingShowAvailability: false,
      publicBookingMinDurationEnabled: false,
      publicBookingMinDurationHours: 1,
      publicBookingMaxDurationEnabled: false,
      publicBookingMaxDurationHours: 8,
      publicBookingSpaceId: "",
      hideReports: false,
      hideStats: false,
      installId: "",
      removeDomainName: null,
      verifyDomainName: null,
      deleteOrgConfirmStep: 0,
      alertMessage: null,
      activeTab: "general",
    };
  }

  componentDidMount = () => {
    const hash = window.location.hash.replace("#", "");
    if (hash) {
      this.setState({ activeTab: hash });
    }
    const promises = [
      this.loadSettings(),
      this.loadItems(),
      this.loadAuthProviders(),
      this.loadTimezones(),
      this.loadLocations(),
      this.checkUpdates(),
    ];
    Promise.all(promises).then(() => {
      this.setState({ loading: false });
    });
  };

  loadItems = async (): Promise<void> => {
    return User.getSelf().then((user) => {
      return Organization.get(user.organizationId).then((org) => {
        this.org = org;
        return Promise.all([
          Domain.list(org.id),
          this.loadPublicBookingSpaces(org.id),
        ]).then(([domains]) => {
          this.setState({
            domains: domains,
          });
        });
      });
    });
  };

  loadPublicBookingSpaces = async (orgId: string): Promise<void> => {
    try {
      const res = await Ajax.get(
        Ajax.path`/public-booking/${orgId}/spaces`,
        () => true,
      );
      this.publicBookingSpaces = res.json.spaces || [];
    } catch {
      this.publicBookingSpaces = [];
    }
  };

  getPublicBookingLocations = (): { id: string; name: string }[] => {
    const locations: { id: string; name: string }[] = [];
    this.publicBookingSpaces.forEach((s) => {
      if (!locations.find((l) => l.id === s.locationId)) {
        locations.push({ id: s.locationId, name: s.locationName });
      }
    });
    return locations;
  };

  getPublicBookingUrl = (): string => {
    return Navigation.publicBookingUrl(
      this.state.publicBookingSpaceId || undefined,
    );
  };

  checkUpdates = async (): Promise<void> => {
    if (RuntimeConfig.INFOS.cloudHosted) return;
    this.setState({ latestVersion: await UpdateChecker.check() });
  };

  loadAuthProviders = async (): Promise<void> => {
    if (!this.canManageAuthProviders()) {
      return;
    }
    return AuthProvider.list().then((list) => {
      this.authProviders = list;
    });
  };

  loadSettings = async (): Promise<void> => {
    return OrgSettings.list().then((settings) => {
      const state: any = {};
      settings.forEach((s) => {
        if (s.name === Organization.PREF_ALLOW_ANY_USER)
          state.allowAnyUser = s.value === "1";
        if (s.name === Organization.PREF_DEFAULT_TIMEZONE)
          state.defaultTimezone = s.value;
        if (s.name === Organization.PREF_DEFAULT_24_HOUR_TIME)
          state.default24HourTime = s.value === "1";
        if (s.name === Organization.PREF_DEFAULT_DATE_FORMAT)
          state.defaultDateFormat = s.value;
        if (s.name === Organization.PREF_CUSTOM_LOGO_URL)
          state.customLogoUrl = s.value;
        if (s.name === Organization.PREF_MAX_BOOKINGS_PER_USER)
          state.maxBookingsPerUser = window.parseInt(s.value);
        if (s.name === Organization.PREF_MAX_CONCURRENT_BOOKINGS_PER_USER)
          state.maxConcurrentBookingsPerUser = window.parseInt(s.value);
        if (s.name === Organization.PREF_MAX_DAYS_IN_ADVANCE)
          state.maxDaysInAdvance = window.parseInt(s.value);
        if (s.name === Organization.PREF_BOOKING_RETENTION_ENABLED)
          state.bookingRetentionEnabled = window.parseInt(s.value);
        if (s.name === Organization.PREF_BOOKING_RETENTION_DAYS)
          state.bookingRetentionDays = window.parseInt(s.value);
        if (s.name === Organization.PREF_ENABLE_MAX_HOURS_BEFORE_DELETE)
          state.enableMaxHoursBeforeDelete = window.parseInt(s.value);
        if (s.name === Organization.PREF_MAX_HOURS_BEFORE_DELETE)
          state.maxHoursBeforeDelete = window.parseInt(s.value);
        if (s.name === Organization.PREF_DAILY_BASIS_BOOKING)
          state.dailyBasisBooking = s.value === "1";
        if (s.name === Organization.PREF_MAX_BOOKING_DURATION_HOURS)
          state.maxBookingDuration = window.parseInt(s.value);
        if (s.name === Organization.PREF_MIN_BOOKING_DURATION_HOURS)
          state.minBookingDuration = window.parseInt(s.value);
        if (s.name === Organization.PREF_TARGET_UTILIZATION_HOURS_PER_WEEK)
          state.targetUtilizationHoursPerWeek = window.parseInt(s.value);
        if (s.name === Organization.PREF_SUBJECT_DEFAULT)
          state.subjectDefault = window.parseInt(s.value);
        if (s.name === Organization.PREF_DEFAULT_BOOKING_VIEW)
          state.defaultBookingView = s.value;
        if (s.name === Organization.PREF_DEFAULT_LOCATION_ID)
          state.defaultLocationId = s.value;
        if (s.name === Organization.PREF_NO_ADMIN_RESTRICTIONS)
          state.noAdminRestrictions = s.value === "1";
        if (s.name === Organization.PREF_SHOW_NAMES)
          state.showNames = s.value === "1";
        if (s.name === Organization.PREF_ALLOW_BOOKING_NONEXIST_USERS)
          state.allowBookingNonExistUsers = s.value === "1";
        if (s.name === Organization.PREF_DISABLE_BUDDIES)
          state.disableBuddies = s.value === "1";
        if (s.name === Organization.PREF_HIDE_DISALLOWED_LOCATIONS)
          state.hideDisallowedLocations = s.value === "1";
        if (s.name === Organization.PREF_MAX_HOURS_PARTIALLY_BOOKED_ENABLED)
          state.maxHoursPartiallyBookedEnabled = s.value === "1";
        if (s.name === Organization.PREF_MAX_HOURS_PARTIALLY_BOOKED)
          state.maxHoursPartiallyBooked = window.parseInt(s.value);
        if (s.name === Organization.PREF_FEATURE_NO_USER_LIMIT)
          state.featureNoUserLimit = s.value === "1";
        if (s.name === Organization.PREF_FEATURE_CUSTOM_DOMAINS)
          state.featureCustomDomains = s.value === "1";
        if (s.name === Organization.PREF_ALLOW_RECURRING_BOOKINGS)
          state.allowRecurringBookings = s.value === "1";
        if (s.name === Organization.PREF_NEW_USER_DEFAULT_MAIL_NOTIFICATION)
          state.newUserDefaultMailNotification = s.value === "1";
        if (s.name === Organization.PREF_ENFORCE_TOTP)
          state.enforceTOTP = window.parseInt(s.value);
        if (s.name === Organization.PREF_KIOSK_MODE_ENABLED)
          state.kioskModeEnabled = s.value === "1";
        if (s.name === Organization.PREF_PUBLIC_BOOKING_ENABLED) {
          state.publicBookingEnabled = s.value === "1";
          state.publicBookingEnabledSaved = s.value === "1";
        }
        if (s.name === Organization.PREF_PUBLIC_BOOKING_SHOW_MAP)
          state.publicBookingShowMap = s.value === "1";
        if (s.name === Organization.PREF_PUBLIC_BOOKING_SHOW_AVAILABILITY)
          state.publicBookingShowAvailability = s.value === "1";
        if (s.name === Organization.PREF_PUBLIC_BOOKING_MIN_DURATION_HOURS) {
          const value = window.parseInt(s.value) || 0;
          state.publicBookingMinDurationEnabled = value > 0;
          if (value > 0) state.publicBookingMinDurationHours = value;
        }
        if (s.name === Organization.PREF_PUBLIC_BOOKING_MAX_DURATION_HOURS) {
          const value = window.parseInt(s.value) || 0;
          state.publicBookingMaxDurationEnabled = value > 0;
          if (value > 0) state.publicBookingMaxDurationHours = value;
        }
        if (s.name === Organization.PREF_KIOSK_ACCESS_SECRET)
          state.kioskSecret =
            s.value === "1" ? RendererUtils.SECRET_PLACEHOLDER : "";
        if (s.name === Organization.PREF_SYS_ORG_SIGNUP_DELETE)
          state.allowOrgDelete = s.value === "1";
        if (s.name === Organization.PREF_HIDE_REPORTS)
          state.hideReports = s.value === "1";
        if (s.name === Organization.PREF_HIDE_STATS)
          state.hideStats = s.value === "1";
        if (s.name === Organization.PREF_SYS_INSTALL_ID)
          state.installId = s.value;
      });

      if (state.maxConcurrentBookingsPerUser > 0) {
        this.maxConcurrentBookingsPerUserLastValue =
          state.maxConcurrentBookingsPerUser;
      }

      const convert = (value: number): number => {
        return state.dailyBasisBooking ? value / 24 : value;
      };
      state.minBookingDuration = convert(state.minBookingDuration);
      state.maxBookingDuration = convert(state.maxBookingDuration);
      state.targetUtilizationHoursPerWeek = convert(
        state.targetUtilizationHoursPerWeek,
      );

      this.setState({
        ...this.state,
        ...state,
      });
    });
  };

  generateKioskSecret = () => {
    this.setState({ kioskSecret: Validation.generatePassword(32, true) });
  };

  saveKioskSecret = (e: any) => {
    e.preventDefault();
    OrgSettings.setOne(
      Organization.PREF_KIOSK_ACCESS_SECRET,
      this.state.kioskSecret,
    )
      .then(() => {
        this.setState({
          kioskSecret: RendererUtils.SECRET_PLACEHOLDER,
        });
      })
      .catch(() => {
        this.setState({ error: true });
      });
  };

  loadLocations = async (): Promise<void> => {
    try {
      this.locations = await Location.list();
    } catch {
      this.locations = [];
    }
  };

  loadTimezones = async (): Promise<void> => {
    return Ajax.get("/setting/timezones").then((res) => {
      this.timezones = res.json;
    });
  };

  getTabs = (): SettingsTab[] => {
    const tabs: SettingsTab[] = [
      {
        key: "general",
        title: this.props.t("settingsTabGeneral"),
        icon: <IconGeneral className="feather" />,
      },
      {
        key: "users",
        title: this.props.t("users"),
        icon: <IconUsers className="feather" />,
      },
      {
        key: "bookings",
        title: this.props.t("bookings"),
        icon: <IconBookings className="feather" />,
      },
      {
        key: "reports",
        title: this.props.t("settingsTabReports"),
        icon: <IconReports className="feather" />,
      },
      {
        key: "kiosk",
        title: this.props.t("kioskMode"),
        icon: <IconKiosk className="feather" />,
      },
      {
        key: "publicBooking",
        title: this.props.t("publicBooking"),
        icon: <IconPublicBooking className="feather" />,
      },
    ];
    if (this.canManageAuthProviders()) {
      tabs.push({
        key: "authProviders",
        title: this.props.t("authProviders"),
        icon: <IconAuthProviders className="feather" />,
      });
    }
    if (this.state.allowOrgDelete) {
      tabs.push({
        key: "dangerZone",
        title: this.props.t("dangerZone"),
        icon: <IconDangerZone className="feather" />,
      });
    }
    return tabs;
  };

  canManageAuthProviders = (): boolean => {
    return RuntimeConfig.hasPermission(
      Permission.OrgSettings,
      PermissionLevel.Admin,
    );
  };

  selectTab = (key: string) => {
    this.setState({ activeTab: key });
    window.history.replaceState(
      window.history.state,
      "",
      window.location.pathname + window.location.search + "#" + key,
    );
  };

  // The form spans all tabs, but the browser can't focus an invalid field in a
  // hidden tab. Validate manually and switch to the tab of the first invalid
  // field before reporting it.
  validateForm = (form: HTMLFormElement): boolean => {
    if (form.checkValidity()) {
      return true;
    }
    const invalid = form.querySelector(":invalid");
    const tab = invalid
      ?.closest("[data-settings-tab]")
      ?.getAttribute("data-settings-tab");
    if (tab && tab !== this.state.activeTab) {
      this.selectTab(tab);
      window.setTimeout(() => form.reportValidity(), 0);
    } else {
      form.reportValidity();
    }
    return false;
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    if (!this.validateForm(e.currentTarget)) {
      return;
    }
    this.setState({
      submitting: true,
      error: false,
    });
    const payload = [
      new OrgSettings(
        Organization.PREF_ALLOW_ANY_USER,
        this.state.allowAnyUser ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_DEFAULT_TIMEZONE,
        this.state.defaultTimezone,
      ),
      new OrgSettings(
        Organization.PREF_DEFAULT_24_HOUR_TIME,
        this.state.default24HourTime ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_DEFAULT_DATE_FORMAT,
        this.state.defaultDateFormat,
      ),
      new OrgSettings(
        Organization.PREF_CUSTOM_LOGO_URL,
        this.state.customLogoUrl,
      ),
      new OrgSettings(
        Organization.PREF_DAILY_BASIS_BOOKING,
        this.state.dailyBasisBooking ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_NO_ADMIN_RESTRICTIONS,
        this.state.noAdminRestrictions ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_SHOW_NAMES,
        this.state.showNames ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_ALLOW_BOOKING_NONEXIST_USERS,
        this.state.allowBookingNonExistUsers ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_DISABLE_BUDDIES,
        this.state.disableBuddies ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_HIDE_DISALLOWED_LOCATIONS,
        this.state.hideDisallowedLocations ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_MAX_BOOKINGS_PER_USER,
        this.state.maxBookingsPerUser.toString(),
      ),
      new OrgSettings(
        Organization.PREF_MAX_CONCURRENT_BOOKINGS_PER_USER,
        this.state.maxConcurrentBookingsPerUser.toString(),
      ),
      new OrgSettings(
        Organization.PREF_MAX_DAYS_IN_ADVANCE,
        this.state.maxDaysInAdvance.toString(),
      ),
      new OrgSettings(
        Organization.PREF_BOOKING_RETENTION_ENABLED,
        this.state.bookingRetentionEnabled ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_BOOKING_RETENTION_DAYS,
        this.state.bookingRetentionDays.toString(),
      ),
      new OrgSettings(
        Organization.PREF_ENABLE_MAX_HOURS_BEFORE_DELETE,
        this.state.enableMaxHoursBeforeDelete ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_MAX_HOURS_BEFORE_DELETE,
        this.state.maxHoursBeforeDelete.toString(),
      ),
      new OrgSettings(
        Organization.PREF_MAX_BOOKING_DURATION_HOURS,
        (
          Math.max(Math.round(this.state.maxBookingDuration), 1) *
          (this.state.dailyBasisBooking ? 24 : 1)
        ).toString(),
      ),
      new OrgSettings(
        Organization.PREF_MAX_HOURS_PARTIALLY_BOOKED_ENABLED,
        this.state.maxHoursPartiallyBookedEnabled ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_MAX_HOURS_PARTIALLY_BOOKED,
        this.state.maxHoursPartiallyBooked.toString(),
      ),
      new OrgSettings(
        Organization.PREF_MIN_BOOKING_DURATION_HOURS,
        (
          Math.round(this.state.minBookingDuration) *
          (this.state.dailyBasisBooking ? 24 : 1)
        ).toString(),
      ),
      new OrgSettings(
        Organization.PREF_TARGET_UTILIZATION_HOURS_PER_WEEK,
        (
          Math.max(Math.round(this.state.targetUtilizationHoursPerWeek), 1) *
          (this.state.dailyBasisBooking ? 24 : 1)
        ).toString(),
      ),
      new OrgSettings(
        Organization.PREF_ALLOW_RECURRING_BOOKINGS,
        this.state.allowRecurringBookings ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_NEW_USER_DEFAULT_MAIL_NOTIFICATION,
        this.state.newUserDefaultMailNotification ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_ENFORCE_TOTP,
        this.state.enforceTOTP.toString(),
      ),
      new OrgSettings(
        Organization.PREF_SUBJECT_DEFAULT,
        this.state.subjectDefault.toString(),
      ),
      new OrgSettings(
        Organization.PREF_DEFAULT_BOOKING_VIEW,
        this.state.defaultBookingView,
      ),
      new OrgSettings(
        Organization.PREF_DEFAULT_LOCATION_ID,
        this.state.defaultLocationId,
      ),
      new OrgSettings(
        Organization.PREF_KIOSK_MODE_ENABLED,
        this.state.kioskModeEnabled ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_PUBLIC_BOOKING_ENABLED,
        this.state.publicBookingEnabled ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_PUBLIC_BOOKING_SHOW_MAP,
        this.state.publicBookingShowMap ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_PUBLIC_BOOKING_SHOW_AVAILABILITY,
        this.state.publicBookingShowAvailability ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_PUBLIC_BOOKING_MIN_DURATION_HOURS,
        this.state.publicBookingMinDurationEnabled
          ? (this.state.publicBookingMinDurationHours || 0).toString()
          : "0",
      ),
      new OrgSettings(
        Organization.PREF_PUBLIC_BOOKING_MAX_DURATION_HOURS,
        this.state.publicBookingMaxDurationEnabled
          ? (this.state.publicBookingMaxDurationHours || 0).toString()
          : "0",
      ),
      new OrgSettings(
        Organization.PREF_HIDE_REPORTS,
        this.state.hideReports ? "1" : "0",
      ),
      new OrgSettings(
        Organization.PREF_HIDE_STATS,
        this.state.hideStats ? "1" : "0",
      ),
    ];
    try {
      await OrgSettings.setAll(payload);
      if (this.org) {
        await this.loadPublicBookingSpaces(this.org.id);
      }
      this.setState({
        submitting: false,
        showSavedModal: true,
        publicBookingEnabledSaved: this.state.publicBookingEnabled,
      });
    } catch {
      this.setState({
        submitting: false,
        error: true,
      });
    }
  };

  onAuthProviderSelect = (e: AuthProvider) => {
    if (e.readOnly) {
      return;
    }
    this.setState({ selectedAuthProvider: e.id });
  };

  getAuthProviderTypeLabel = (providerType: number): string => {
    switch (providerType) {
      case 1:
        return "OAuth 2";
      default:
        return "Unknown";
    }
  };

  renderAuthProviderItem = (e: AuthProvider) => {
    return (
      <tr key={e.id} onClick={() => this.onAuthProviderSelect(e)}>
        <td>{e.name}</td>
        <td>{this.getAuthProviderTypeLabel(e.providerType)}</td>
      </tr>
    );
  };

  verifyDomain = async (domainName: string) => {
    const domain = this.state.domains.find((d) => d.domain === domainName);
    if (!domain) {
      return;
    }
    try {
      await domain.verify();
      const domains = await Domain.list(domain.organizationId);
      this.setState({ domains: domains });
    } catch (e) {
      this.setState({
        alertMessage: this.props.t("errorValidateDomain", {
          domain: domainName,
        }),
      });
    }
  };

  isValidDomain = () => {
    return (
      Validation.isValidDomain(this.state.newDomain) && !this.domainExists()
    );
  };

  domainExists = () => {
    const newDomain = this.state.newDomain.trim().toLowerCase();
    return this.state.domains.some(
      (domain) => domain.domain.toLowerCase() === newDomain,
    );
  };

  addDomain = async () => {
    if (!this.isValidDomain() || !this.org) {
      return;
    }
    try {
      await Domain.add(this.org.id, this.state.newDomain);
      const domains = await Domain.list(this.org.id);
      this.setState({ domains: domains, newDomain: "" });
    } catch (e) {
      this.setState({ alertMessage: this.props.t("errorAddDomain") });
    }
  };

  setPrimaryDomain = (domainName: string) => {
    this.state.domains.forEach((domain) => {
      if (domain.domain === domainName) {
        domain.setPrimary().then(() => {
          Domain.list(this.org ? this.org.id : "").then((domains) =>
            this.setState({ domains: domains }),
          );
        });
      }
    });
  };

  removeDomain = (domainName: string) => {
    this.setState({ removeDomainName: domainName });
  };

  confirmRemoveDomain = async () => {
    const domainName = this.state.removeDomainName;
    this.setState({ removeDomainName: null });
    const domain = this.state.domains.find((d) => d.domain === domainName);
    if (!domain) {
      return;
    }
    try {
      await domain.delete();
      const domains = await Domain.list(this.org ? this.org.id : "");
      this.setState({ domains: domains });
    } catch {
      this.setState({ alertMessage: this.props.t("errorDeleteDomain") });
    }
  };

  confirmVerifyDomain = async () => {
    const domainName = this.state.verifyDomainName;
    this.setState({ verifyDomainName: null });
    if (!domainName) {
      return;
    }
    await this.verifyDomain(domainName);
  };

  handleNewDomainKeyDown = (target: any) => {
    if (target.key === "Enter") {
      target.preventDefault();
      this.addDomain();
    }
  };

  deleteOrg = () => {
    this.setState({ deleteOrgConfirmStep: 1 });
  };

  confirmDeleteOrgStep1 = () => {
    this.setState({ deleteOrgConfirmStep: 2 });
  };

  confirmDeleteOrgStep2 = () => {
    this.setState({ deleteOrgConfirmStep: 0 });
    this.org?.delete().then((code) => {
      this.setState({
        alertMessage: this.props.t("confirmDeleteOrgConfirmMailSent", {
          code,
        }),
      });
    });
  };

  onDailyBasisBookingChange = (enabled: boolean) => {
    const convert = (value: number): number => {
      return enabled ? value / 24 : value * 24;
    };
    this.setState({
      minBookingDuration: convert(this.state.minBookingDuration),
      maxBookingDuration: convert(this.state.maxBookingDuration),
      targetUtilizationHoursPerWeek: convert(
        this.state.targetUtilizationHoursPerWeek,
      ),
      dailyBasisBooking: enabled,
    });
  };

  render() {
    if (this.state.selectedAuthProvider) {
      this.props.router.push(
        `/admin/settings/auth-providers/${this.state.selectedAuthProvider}`,
      );
      return <></>;
    }

    if (this.state.loading) {
      return (
        <FullLayout headline={this.props.t("settings")}>
          <Loading />
        </FullLayout>
      );
    }

    const domains = [...this.state.domains]
      .sort((a, b) => a.domain.localeCompare(b.domain))
      .map((domain) => {
        let verify = <></>;
        if (!domain.active) {
          verify = (
            <Button
              variant="primary"
              size="sm"
              className="domain-action-btn"
              onClick={() => this.setState({ verifyDomainName: domain.domain })}
            >
              {this.props.t("verify")}
            </Button>
          );
        }
        let domainCheckmark = (
          <OverlayTrigger
            placement="top"
            overlay={
              <Tooltip>{this.props.t("domainNotVerifiedTooltip")}</Tooltip>
            }
          >
            <IconHelp className="feather" color="gray" />
          </OverlayTrigger>
        );
        if (domain.active) {
          domainCheckmark = (
            <OverlayTrigger
              placement="top"
              overlay={
                <Tooltip>{this.props.t("domainAccessibleTooltip")}</Tooltip>
              }
            >
              <IconAlert className="feather" color="orange" />
            </OverlayTrigger>
          );
          if (domain.accessible) {
            domainCheckmark = <IconCheck className="feather" color="green" />;
          }
        }
        const key = "domain-" + domain.domain;
        const canMakePrimary = !domain.primary;
        const canRemove = !domain.domain.endsWith(".seatsurfing.app");
        return (
          <tr key={key}>
            <td className="align-middle domain-name-cell">
              {domain.domain}
              &nbsp;
              {domainCheckmark}
              {domain.primary && (
                <>
                  &nbsp;
                  <Badge bg="success">{this.props.t("primary")}</Badge>
                </>
              )}
            </td>
            <td className="align-middle">{verify}</td>
            <td className="align-middle text-end">
              {(canMakePrimary || canRemove) && (
                <Dropdown align="end">
                  <Dropdown.Toggle
                    variant="outline-secondary"
                    size="sm"
                    className="domain-actions-toggle domain-action-btn"
                  >
                    <IconMore className="feather" />
                  </Dropdown.Toggle>
                  <Dropdown.Menu>
                    {canMakePrimary && (
                      <span
                        className="d-block"
                        title={
                          !domain.active
                            ? this.props.t("makePrimaryVerifyTooltip")
                            : undefined
                        }
                      >
                        <Dropdown.Item
                          disabled={!domain.active}
                          onClick={() => this.setPrimaryDomain(domain.domain)}
                        >
                          {this.props.t("makePrimary")}
                        </Dropdown.Item>
                      </span>
                    )}
                    {canRemove && (
                      <span
                        className="d-block"
                        title={
                          this.state.domains.length <= 1
                            ? this.props.t("removeDomainLastTooltip")
                            : undefined
                        }
                      >
                        <Dropdown.Item
                          className={
                            this.state.domains.length <= 1
                              ? undefined
                              : "text-danger"
                          }
                          disabled={this.state.domains.length <= 1}
                          onClick={() => this.removeDomain(domain.domain)}
                        >
                          {this.props.t("remove")}
                        </Dropdown.Item>
                      </span>
                    )}
                  </Dropdown.Menu>
                </Dropdown>
              )}
            </td>
          </tr>
        );
      });
    const authProviderRows = [...this.authProviders]
      .sort((a, b) => a.name.localeCompare(b.name))
      .map((item) => this.renderAuthProviderItem(item));
    let authProviderTable = <p>{this.props.t("noRecords")}</p>;
    if (
      RuntimeConfig.INFOS.cloudHosted &&
      !RuntimeConfig.INFOS.subscriptionActive
    ) {
      authProviderTable = <CloudFeatureHint />;
    } else if (authProviderRows.length > 0) {
      authProviderTable = (
        <Table striped={true} hover={true} className="clickable-table">
          <thead>
            <tr>
              <th>{this.props.t("name")}</th>
              <th>{this.props.t("type")}</th>
            </tr>
          </thead>
          <tbody>{authProviderRows}</tbody>
        </Table>
      );
    } else if (!RuntimeConfig.INFOS.featureAuthProviders) {
      authProviderTable = <p>{this.props.t("featureNotEnabled")}</p>;
    }

    let publicBookingHint: React.JSX.Element | null = null;
    if (
      RuntimeConfig.INFOS.cloudHosted &&
      !RuntimeConfig.INFOS.subscriptionActive
    ) {
      publicBookingHint = <CloudFeatureHint />;
    } else if (!RuntimeConfig.INFOS.featurePublicBooking) {
      publicBookingHint = <p>{this.props.t("featureNotEnabled")}</p>;
    }

    const tabs = this.getTabs();
    const activeTab = tabs.some((tab) => tab.key === this.state.activeTab)
      ? this.state.activeTab
      : "general";
    const canManageAuthProviders = this.canManageAuthProviders();

    const hint = this.state.error ? (
      <Alert variant="danger">{this.props.t("errorSave")}</Alert>
    ) : (
      <></>
    );

    const buttonSave = (
      <Button
        className="btn-sm"
        variant="outline-secondary"
        type="submit"
        form="form"
      >
        <IconSave className="feather" /> {this.props.t("save")}
      </Button>
    );

    let updateHint = (
      <span className="form-control-plaintext">
        {process.env.NEXT_PUBLIC_PRODUCT_VERSION}
      </span>
    );
    if (this.state.latestVersion?.updateAvailable) {
      updateHint = (
        <span className="form-control-plaintext">
          {process.env.NEXT_PUBLIC_PRODUCT_VERSION}
          &nbsp;(
          <a
            href="https://github.com/seatsurfing/seatsurfing/releases"
            target="_blank"
            rel="noopener noreferrer"
          >
            upgrade to {this.state.latestVersion.version}
          </a>
          )
        </span>
      );
    } else if (this.state.latestVersion) {
      updateHint = (
        <span className="form-control-plaintext">
          {process.env.NEXT_PUBLIC_PRODUCT_VERSION} (up to date)
        </span>
      );
    }

    return (
      <FullLayout headline={this.props.t("settings")} buttons={buttonSave}>
        <Form onSubmit={this.onSubmit} id="form" noValidate={true}>
          {hint}
          <Tab.Container
            id="settings-tabs"
            activeKey={activeTab}
            onSelect={(key) => key && this.selectTab(key)}
            transition={false}
          >
            <Row className="settings-layout">
              <Col xs="12" md="auto" className="settings-nav-col">
                <Nav variant="pills" className="flex-column settings-nav">
                  {tabs.map((tab) => (
                    <Nav.Item key={tab.key}>
                      <Nav.Link
                        eventKey={tab.key}
                        className={
                          tab.key === "dangerZone" ? "settings-nav-danger" : ""
                        }
                      >
                        {tab.icon}
                        <span>{tab.title}</span>
                      </Nav.Link>
                    </Nav.Item>
                  ))}
                </Nav>
              </Col>
              <Col xs="12" md className="settings-content-col">
                <Tab.Content>
                  <Tab.Pane eventKey="general" data-settings-tab="general">
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>{this.props.t("org")}</span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label column md="4" xl="3">
                            {this.props.t("name")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <div className="d-flex align-items-start">
                              <p className="form-control-plaintext flex-grow-1">
                                {this.org?.name} (
                                {this.org?.language
                                  ? this.props.t(
                                      "language-" + this.org.language,
                                    )
                                  : "—"}
                                )
                                <br />
                                {this.org?.contactFirstname}{" "}
                                {this.org?.contactLastname} (
                                {this.org?.contactEmail})
                              </p>
                              <Button
                                as={Link as any}
                                href="/admin/settings/org"
                                variant="outline-secondary"
                                size="sm"
                                title={this.props.t("edit")}
                                aria-label={this.props.t("edit")}
                                className="settings-org-edit-btn"
                              >
                                <IconEdit className="feather" />
                              </Button>
                            </div>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label column md="4" xl="3">
                            {this.props.t("orgId")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <div className="d-flex align-items-center">
                              <Form.Control
                                plaintext={true}
                                readOnly={true}
                                value={
                                  RuntimeConfig.INFOS.cloudHosted ||
                                  !this.state.installId
                                    ? this.org?.id
                                    : this.state.installId
                                }
                                className="flex-grow-1"
                              />
                              <CopyToClipboardButton
                                text={
                                  RuntimeConfig.INFOS.cloudHosted ||
                                  !this.state.installId
                                    ? this.org
                                      ? this.org.id
                                      : ""
                                    : this.state.installId
                                }
                                small={true}
                              />
                            </div>
                          </Col>
                        </Form.Group>
                        <Form.Group
                          as={Row}
                          hidden={RuntimeConfig.INFOS.cloudHosted}
                        >
                          <Form.Label column md="4" xl="3">
                            Version
                          </Form.Label>
                          <Col md="8" xl="6">
                            {updateHint}
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>{this.props.t("settingsSectionBranding")}</span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-customLogoUrl"
                          >
                            {this.props.t("customLogoUrl")}
                            <HintTooltip
                              hint={this.props.t("customLogoUrlHint")}
                            />
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <UrlInput
                                id="input-customLogoUrl"
                                placeholder="https://…"
                                value={this.state.customLogoUrl}
                                onChange={(e: any) =>
                                  this.setState({
                                    customLogoUrl: e.target.value,
                                  })
                                }
                              />
                              <Button
                                variant="outline-secondary"
                                title={this.props.t("preview")}
                                aria-label={this.props.t("preview")}
                                disabled={
                                  !Validation.isHttpsUrl(
                                    this.state.customLogoUrl.trim(),
                                  )
                                }
                                onClick={() =>
                                  this.setState({ showLogoPreview: true })
                                }
                              >
                                <IconEye className="feather" />
                              </Button>
                              <Button
                                variant="outline-secondary"
                                title={this.props.t("openInNewTab")}
                                aria-label={this.props.t("openInNewTab")}
                                href={this.state.customLogoUrl.trim() || "#"}
                                target="_blank"
                                rel="noopener noreferrer"
                                disabled={
                                  !Validation.isHttpsUrl(
                                    this.state.customLogoUrl.trim(),
                                  )
                                }
                              >
                                <IconExternalLink className="feather" />
                              </Button>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("domains")}
                          <PremiumFeatureIcon />
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-newDomain"
                          >
                            {this.props.t("domains")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Table
                              borderless
                              size="sm"
                              className="domain-table mb-2"
                            >
                              <tbody>{domains}</tbody>
                            </Table>
                            <InputGroup
                              size="sm"
                              hidden={!this.state.featureCustomDomains}
                            >
                              <Form.Control
                                id="input-newDomain"
                                type="text"
                                value={this.state.newDomain}
                                onChange={(e: any) =>
                                  this.setState({ newDomain: e.target.value })
                                }
                                placeholder={this.props.t(
                                  "yourDomainPlaceholder",
                                )}
                                onKeyDown={this.handleNewDomainKeyDown}
                              />
                              <Button
                                variant="outline-secondary"
                                onClick={this.addDomain}
                                disabled={!this.isValidDomain()}
                              >
                                {this.props.t("addDomain")}
                              </Button>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>{this.props.t("settingsSectionDateTime")}</span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-defaultTimezone"
                          >
                            {this.props.t("defaultTimezone")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="input-defaultTimezone"
                              value={this.state.defaultTimezone}
                              onChange={(e: any) =>
                                this.setState({
                                  defaultTimezone: e.target.value,
                                })
                              }
                            >
                              {this.timezones.map((tz) => (
                                <option key={tz}>{tz}</option>
                              ))}
                            </Form.Select>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-defaultTimeFormat"
                          >
                            {this.props.t("defaultTimeFormat")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="input-defaultTimeFormat"
                              value={this.state.default24HourTime ? "1" : "0"}
                              onChange={(e: any) =>
                                this.setState({
                                  default24HourTime: e.target.value === "1",
                                })
                              }
                            >
                              <option value="1">
                                {this.props.t("timeFormat24h")}
                              </option>
                              <option value="0">
                                {this.props.t("timeFormat12h")}
                              </option>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-defaultDateFormat"
                          >
                            {this.props.t("defaultDateFormat")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="input-defaultDateFormat"
                              value={this.state.defaultDateFormat}
                              onChange={(e: any) =>
                                this.setState({
                                  defaultDateFormat: e.target.value,
                                })
                              }
                            >
                              <option value="Y-m-d">Y-m-d</option>
                              <option value="d.m.Y">d.m.Y</option>
                              <option value="m/d/Y">m/d/Y</option>
                              <option value="d/m/Y">d/m/Y</option>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  <Tab.Pane eventKey="users" data-settings-tab="users">
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>{this.props.t("security")}</span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-enforceTOTP"
                          >
                            {this.props.t("enforceTOTP")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="input-enforceTOTP"
                              value={this.state.enforceTOTP}
                              onChange={(e: any) =>
                                this.setState({
                                  enforceTOTP: window.parseInt(e.target.value),
                                })
                              }
                            >
                              <option
                                value={Organization.ENFORCE_TOTP_DISABLED}
                              >
                                {this.props.t("disabled")}
                              </option>
                              <option
                                value={Organization.ENFORCE_TOTP_ALL_USERS}
                              >
                                {this.props.t("enforceTOTPAllUsers")}
                              </option>
                              <option
                                value={Organization.ENFORCE_TOTP_ADMINS_ONLY}
                              >
                                {this.props.t("enforceTOTPAdminsOnly")}
                              </option>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("settingsSectionNotifications")}
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-newUserDefaultMailNotification"
                              label={this.props.t(
                                "newUserDefaultMailNotification",
                              )}
                              checked={
                                this.state.newUserDefaultMailNotification
                              }
                              onChange={(e: any) =>
                                this.setState({
                                  newUserDefaultMailNotification:
                                    e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  <Tab.Pane eventKey="bookings" data-settings-tab="bookings">
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("settingsSectionBookingDisplay")}
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="select-bookerNames"
                          >
                            {this.props.t("bookerNames")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="select-bookerNames"
                              value={
                                !this.state.showNames
                                  ? "hide"
                                  : this.state.disableBuddies
                                    ? "showWithoutBuddies"
                                    : "showWithBuddies"
                              }
                              onChange={(e: any) =>
                                this.setState({
                                  showNames: e.target.value !== "hide",
                                  disableBuddies:
                                    e.target.value === "hide"
                                      ? this.state.disableBuddies
                                      : e.target.value === "showWithoutBuddies",
                                })
                              }
                            >
                              <option value="hide">
                                {this.props.t("bookerNamesHide")}
                              </option>
                              <optgroup
                                label={this.props.t("bookerNamesPrivacyHint")}
                              >
                                <option value="showWithBuddies">
                                  {this.props.t("bookerNamesShowWithBuddies")}
                                </option>
                                <option value="showWithoutBuddies">
                                  {this.props.t(
                                    "bookerNamesShowWithoutBuddies",
                                  )}
                                </option>
                              </optgroup>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="select-defaultBookingView"
                          >
                            {this.props.t("defaultBookingView")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="select-defaultBookingView"
                              value={this.state.defaultBookingView}
                              onChange={(e: any) =>
                                this.setState({
                                  defaultBookingView: e.target.value,
                                })
                              }
                            >
                              <option value="map">{this.props.t("map")}</option>
                              <option value="list">
                                {this.props.t("list")}
                              </option>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="select-defaultLocation"
                          >
                            {this.props.t("defaultLocation")}
                            <HintTooltip
                              hint={this.props.t("defaultLocationHint")}
                            />
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="select-defaultLocation"
                              value={this.state.defaultLocationId}
                              onChange={(e: any) =>
                                this.setState({
                                  defaultLocationId: e.target.value,
                                })
                              }
                            >
                              <option value="">
                                ({this.props.t("defaultLocationAutomatic")})
                              </option>
                              {this.locations.map((location) => (
                                <option key={location.id} value={location.id}>
                                  {location.name}
                                </option>
                              ))}
                            </Form.Select>
                          </Col>
                        </Form.Group>
                        <Form.Group
                          as={Row}
                          hidden={!RuntimeConfig.INFOS.featureGroups}
                        >
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-hideDisallowedLocations"
                              label={this.props.t("hideDisallowedLocations")}
                              checked={this.state.hideDisallowedLocations}
                              onChange={(e: any) =>
                                this.setState({
                                  hideDisallowedLocations: e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-subjectDefault"
                          >
                            {this.props.t("subjectDefault")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Select
                              id="input-subjectDefault"
                              value={this.state.subjectDefault}
                              onChange={(e: any) =>
                                this.setState({
                                  subjectDefault: e.target.value,
                                })
                              }
                            >
                              <option value="1">
                                {this.props.t("disabled")}
                              </option>
                              <option value="2">
                                {this.props.t("optional")}
                              </option>
                              <option value="3">
                                {this.props.t("required")}
                              </option>
                            </Form.Select>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("settingsSectionBookingLimits")}
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxBookingsPerUser"
                          >
                            {this.props.t("maxBookingsPerUser")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <Form.Control
                              id="input-maxBookingsPerUser"
                              type="number"
                              value={this.state.maxBookingsPerUser}
                              onChange={(e: any) =>
                                this.setState({
                                  maxBookingsPerUser: e.target.value,
                                })
                              }
                              required={true}
                              min="1"
                              max="9999"
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxConcurrentBookingsPerUser"
                          >
                            {this.props.t("maxConcurrentBookingsPerUser")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <InputGroup.Text>
                                <Form.Check.Input
                                  type="checkbox"
                                  id="check-maxConcurrentBookingsPerUserUnlimited"
                                  checked={
                                    this.state.maxConcurrentBookingsPerUser ===
                                    0
                                  }
                                  onChange={(e: any) => {
                                    if (!e.target.checked) {
                                      this.setState({
                                        maxConcurrentBookingsPerUser:
                                          this
                                            .maxConcurrentBookingsPerUserLastValue,
                                      });
                                      return;
                                    }
                                    if (
                                      this.state.maxConcurrentBookingsPerUser >
                                      0
                                    ) {
                                      this.maxConcurrentBookingsPerUserLastValue =
                                        this.state.maxConcurrentBookingsPerUser;
                                    }
                                    this.setState({
                                      maxConcurrentBookingsPerUser: 0,
                                    });
                                  }}
                                  className="mt-0 me-2"
                                />
                                <Form.Check.Label htmlFor="check-maxConcurrentBookingsPerUserUnlimited">
                                  {this.props.t("unlimited")}
                                </Form.Check.Label>
                              </InputGroup.Text>
                              <Form.Control
                                id="input-maxConcurrentBookingsPerUser"
                                type="number"
                                value={
                                  this.state.maxConcurrentBookingsPerUser === 0
                                    ? ""
                                    : this.state.maxConcurrentBookingsPerUser
                                }
                                onChange={(e: any) => {
                                  const value = window.parseInt(e.target.value);
                                  if (value > 0) {
                                    this.maxConcurrentBookingsPerUserLastValue =
                                      value;
                                  }
                                  this.setState({
                                    maxConcurrentBookingsPerUser:
                                      window.parseInt(e.target.value),
                                  });
                                }}
                                min="1"
                                max="9999"
                                disabled={
                                  this.state.maxConcurrentBookingsPerUser === 0
                                }
                              />
                            </InputGroup>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxDaysInAdvance"
                          >
                            {this.props.t("maxDaysInAdvance")}
                            <HintTooltip
                              hint={this.props.t("maxDaysInAdvanceHint")}
                            />
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <Form.Control
                                id="input-maxDaysInAdvance"
                                type="number"
                                value={this.state.maxDaysInAdvance}
                                onChange={(e: any) =>
                                  this.setState({
                                    maxDaysInAdvance: e.target.value,
                                  })
                                }
                                required={true}
                                min="0"
                                max="9999"
                              />
                              <InputGroup.Text>
                                {this.props.t("days")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-dailyBasisBooking"
                              label={this.props.t("dailyBasisBooking")}
                              checked={this.state.dailyBasisBooking}
                              onChange={(e: any) =>
                                this.onDailyBasisBookingChange(e.target.checked)
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-minBookingDuration"
                          >
                            {this.props.t("minBookingDuration")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <Form.Control
                                id="input-minBookingDuration"
                                type="number"
                                value={Math.round(
                                  this.state.minBookingDuration,
                                )}
                                onChange={(e: any) =>
                                  this.setState({
                                    minBookingDuration: e.target.value,
                                  })
                                }
                                required={true}
                                min="0"
                                max="9999"
                              />
                              <InputGroup.Text>
                                {this.state.dailyBasisBooking
                                  ? this.props.t("days")
                                  : this.props.t("hours")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxBookingDuration"
                          >
                            {this.props.t("maxBookingDuration")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <Form.Control
                                id="input-maxBookingDuration"
                                type="number"
                                value={Math.max(
                                  Math.round(this.state.maxBookingDuration),
                                  1,
                                )}
                                onChange={(e: any) =>
                                  this.setState({
                                    maxBookingDuration: e.target.value,
                                  })
                                }
                                required={true}
                                min="0"
                                max="9999"
                              />
                              <InputGroup.Text>
                                {this.state.dailyBasisBooking
                                  ? this.props.t("days")
                                  : this.props.t("hours")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxHoursPartiallyBooked"
                          >
                            {this.props.t("maxHoursPartiallyBooked")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <InputGroup.Checkbox
                                checked={
                                  this.state.maxHoursPartiallyBookedEnabled
                                }
                                onChange={(e: any) =>
                                  this.setState({
                                    maxHoursPartiallyBookedEnabled:
                                      e.target.checked,
                                  })
                                }
                              />
                              <Form.Control
                                id="input-maxHoursPartiallyBooked"
                                type="number"
                                value={this.state.maxHoursPartiallyBooked}
                                onChange={(e: any) =>
                                  this.setState({
                                    maxHoursPartiallyBooked: e.target.value,
                                  })
                                }
                                min="0"
                                max="9999"
                                disabled={
                                  !this.state.maxHoursPartiallyBookedEnabled
                                }
                              />
                              <InputGroup.Text>
                                {this.props.t("hours")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("settingsSectionBookingRules")}
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-allowRecurringBookings"
                              label={
                                <>
                                  {this.props.t("allowRecurringBookings")}
                                  <PremiumFeatureIcon />
                                </>
                              }
                              checked={
                                this.state.allowRecurringBookings &&
                                RuntimeConfig.INFOS.featureRecurringBookings
                              }
                              disabled={
                                !RuntimeConfig.INFOS.featureRecurringBookings
                              }
                              onChange={(e: any) =>
                                this.setState({
                                  allowRecurringBookings: e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-allowBookingNonExistUsers"
                              label={this.props.t("allowBookingNonExistUsers")}
                              checked={this.state.allowBookingNonExistUsers}
                              onChange={(e: any) =>
                                this.setState({
                                  allowBookingNonExistUsers: e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-noAdminRestrictions"
                              label={this.props.t("noAdminRestrictions")}
                              checked={this.state.noAdminRestrictions}
                              onChange={(e: any) =>
                                this.setState({
                                  noAdminRestrictions: e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-maxHoursBeforeDelete"
                          >
                            {this.props.t("maxHoursBeforeDelete")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <InputGroup.Checkbox
                                id="check-maxHoursBeforeDelete"
                                checked={this.state.enableMaxHoursBeforeDelete}
                                onChange={(e: any) =>
                                  this.setState({
                                    enableMaxHoursBeforeDelete:
                                      e.target.checked,
                                  })
                                }
                              />
                              <Form.Control
                                id="input-maxHoursBeforeDelete"
                                type="number"
                                value={this.state.maxHoursBeforeDelete}
                                onChange={(e: any) =>
                                  this.setState({
                                    maxHoursBeforeDelete: e.target.value,
                                  })
                                }
                                min="0"
                                max="9999"
                                disabled={
                                  !this.state.enableMaxHoursBeforeDelete
                                }
                              />
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("settingsSectionBookingData")}
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-bookingRetentionDays"
                          >
                            {this.props.t("bookingRetention")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <InputGroup.Checkbox
                                id="check-bookingRetentionDays"
                                checked={this.state.bookingRetentionEnabled}
                                onChange={(e: any) =>
                                  this.setState({
                                    bookingRetentionEnabled: e.target.checked,
                                  })
                                }
                              />
                              <Form.Control
                                id="input-bookingRetentionDays"
                                type="number"
                                value={this.state.bookingRetentionDays}
                                onChange={(e: any) =>
                                  this.setState({
                                    bookingRetentionDays: e.target.value,
                                  })
                                }
                                min="30"
                                max="999"
                                disabled={!this.state.bookingRetentionEnabled}
                              />
                              <InputGroup.Text>
                                {this.props.t("days")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-targetUtilizationHoursPerWeek"
                          >
                            {this.props.t("targetUtilizationHoursPerWeek")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <Form.Control
                                id="input-targetUtilizationHoursPerWeek"
                                type="number"
                                value={Math.max(
                                  Math.round(
                                    this.state.targetUtilizationHoursPerWeek,
                                  ),
                                  1,
                                )}
                                onChange={(e: any) =>
                                  this.setState({
                                    targetUtilizationHoursPerWeek:
                                      e.target.value,
                                  })
                                }
                                min="0"
                                max="168"
                              />
                              <InputGroup.Text>
                                {this.state.dailyBasisBooking
                                  ? this.props.t("days")
                                  : this.props.t("hours")}
                              </InputGroup.Text>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  <Tab.Pane eventKey="reports" data-settings-tab="reports">
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>{this.props.t("reportSettings")}</span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-hideReports"
                              label={this.props.t("hideReports")}
                              checked={this.state.hideReports}
                              onChange={(e: any) =>
                                this.setState({ hideReports: e.target.checked })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-hideStats"
                              label={this.props.t("hideStats")}
                              checked={this.state.hideStats}
                              onChange={(e: any) =>
                                this.setState({ hideStats: e.target.checked })
                              }
                            />
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  <Tab.Pane eventKey="kiosk" data-settings-tab="kiosk">
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("kioskMode")}
                          <PremiumFeatureIcon />
                        </span>
                      </Card.Header>
                      <Card.Body>
                        <Form.Group as={Row}>
                          <Col xs="12">
                            <Form.Check
                              type="checkbox"
                              id="check-kioskModeEnabled"
                              label={
                                <>
                                  {this.props.t("kioskModeAvailable")}
                                  <HintTooltip
                                    hint={this.props.t(
                                      "kioskModeAvailableHint",
                                    )}
                                  />
                                </>
                              }
                              checked={
                                this.state.kioskModeEnabled &&
                                RuntimeConfig.INFOS.featureKioskMode
                              }
                              disabled={!RuntimeConfig.INFOS.featureKioskMode}
                              onChange={(e: any) =>
                                this.setState({
                                  kioskModeEnabled: e.target.checked,
                                })
                              }
                            />
                          </Col>
                        </Form.Group>
                        <Form.Group as={Row}>
                          <Form.Label
                            column
                            md="4"
                            xl="3"
                            htmlFor="input-kioskSecret"
                          >
                            {this.props.t("kioskSecret")}
                          </Form.Label>
                          <Col md="8" xl="6">
                            <InputGroup>
                              <Form.Control
                                id="input-kioskSecret"
                                type="text"
                                value={this.state.kioskSecret}
                                disabled={true}
                              />
                              <Button
                                variant="outline-secondary"
                                onClick={this.generateKioskSecret}
                                title={this.props.t("generatePassword")}
                                disabled={!RuntimeConfig.INFOS.featureKioskMode}
                              >
                                <IconRefresh className="feather" />
                              </Button>
                              <CopyToClipboardButton
                                text={this.state.kioskSecret}
                                disabled={
                                  !this.state.kioskSecret ||
                                  this.state.kioskSecret ===
                                    RendererUtils.SECRET_PLACEHOLDER
                                }
                              />
                              <Button
                                variant="outline-primary"
                                onClick={this.saveKioskSecret}
                                disabled={
                                  !RuntimeConfig.INFOS.featureKioskMode ||
                                  !this.state.kioskSecret ||
                                  this.state.kioskSecret ===
                                    RendererUtils.SECRET_PLACEHOLDER
                                }
                              >
                                {this.props.t("save")}
                              </Button>
                            </InputGroup>
                          </Col>
                        </Form.Group>
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  <Tab.Pane
                    eventKey="publicBooking"
                    data-settings-tab="publicBooking"
                  >
                    <Card className="settings-card mb-4">
                      <Card.Header className="settings-card-header">
                        <span>
                          {this.props.t("publicBooking")}
                          <PremiumFeatureIcon />
                        </span>
                      </Card.Header>
                      <Card.Body>
                        {publicBookingHint ?? (
                          <>
                            <Form.Group as={Row}>
                              <Col xs="12">
                                <Form.Check
                                  type="checkbox"
                                  id="check-publicBookingEnabled"
                                  label={
                                    <>
                                      {this.props.t("publicBookingAvailable")}
                                      <HintTooltip
                                        hint={this.props.t(
                                          "publicBookingAvailableHint",
                                        )}
                                      />
                                    </>
                                  }
                                  checked={
                                    this.state.publicBookingEnabled &&
                                    RuntimeConfig.INFOS.featurePublicBooking
                                  }
                                  disabled={
                                    !RuntimeConfig.INFOS.featurePublicBooking
                                  }
                                  onChange={(e: any) =>
                                    this.setState({
                                      publicBookingEnabled: e.target.checked,
                                    })
                                  }
                                />
                              </Col>
                            </Form.Group>
                            <Form.Group as={Row}>
                              <Col xs="12">
                                <Form.Check
                                  type="checkbox"
                                  id="check-publicBookingShowMap"
                                  label={
                                    <>
                                      {this.props.t("publicBookingShowMap")}
                                      <HintTooltip
                                        hint={this.props.t(
                                          "publicBookingShowMapHint",
                                        )}
                                      />
                                    </>
                                  }
                                  checked={
                                    this.state.publicBookingShowMap &&
                                    RuntimeConfig.INFOS.featurePublicBooking
                                  }
                                  disabled={
                                    !RuntimeConfig.INFOS.featurePublicBooking ||
                                    !this.state.publicBookingEnabled
                                  }
                                  onChange={(e: any) =>
                                    this.setState({
                                      publicBookingShowMap: e.target.checked,
                                    })
                                  }
                                />
                              </Col>
                            </Form.Group>
                            <Form.Group as={Row}>
                              <Col xs="12">
                                <Form.Check
                                  type="checkbox"
                                  id="check-publicBookingShowAvailability"
                                  label={
                                    <>
                                      {this.props.t(
                                        "publicBookingShowAvailability",
                                      )}
                                      <HintTooltip
                                        hint={this.props.t(
                                          "publicBookingShowAvailabilityHint",
                                        )}
                                      />
                                    </>
                                  }
                                  checked={
                                    this.state.publicBookingShowAvailability &&
                                    RuntimeConfig.INFOS.featurePublicBooking
                                  }
                                  disabled={
                                    !RuntimeConfig.INFOS.featurePublicBooking ||
                                    !this.state.publicBookingEnabled
                                  }
                                  onChange={(e: any) =>
                                    this.setState({
                                      publicBookingShowAvailability:
                                        e.target.checked,
                                    })
                                  }
                                />
                              </Col>
                            </Form.Group>
                            <Form.Group as={Row}>
                              <Form.Label
                                column
                                md="4"
                                xl="3"
                                htmlFor="input-publicBookingMinDurationHours"
                              >
                                {this.props.t("minBookingDuration")}
                                <HintTooltip
                                  hint={this.props.t(
                                    "publicBookingDurationHint",
                                  )}
                                />
                              </Form.Label>
                              <Col md="8" xl="6">
                                <InputGroup>
                                  <InputGroup.Checkbox
                                    id="check-publicBookingMinDurationHours"
                                    checked={
                                      this.state.publicBookingMinDurationEnabled
                                    }
                                    onChange={(e: any) =>
                                      this.setState({
                                        publicBookingMinDurationEnabled:
                                          e.target.checked,
                                      })
                                    }
                                    disabled={
                                      !RuntimeConfig.INFOS
                                        .featurePublicBooking ||
                                      !this.state.publicBookingEnabled
                                    }
                                  />
                                  <Form.Control
                                    id="input-publicBookingMinDurationHours"
                                    type="number"
                                    value={
                                      Number.isNaN(
                                        this.state
                                          .publicBookingMinDurationHours,
                                      )
                                        ? ""
                                        : this.state
                                            .publicBookingMinDurationHours
                                    }
                                    onChange={(e: any) =>
                                      this.setState({
                                        publicBookingMinDurationHours:
                                          window.parseInt(e.target.value),
                                      })
                                    }
                                    required={
                                      this.state.publicBookingMinDurationEnabled
                                    }
                                    min="1"
                                    max={
                                      this.state.publicBookingMaxDurationEnabled
                                        ? this.state
                                            .publicBookingMaxDurationHours
                                        : 24
                                    }
                                    disabled={
                                      !RuntimeConfig.INFOS
                                        .featurePublicBooking ||
                                      !this.state.publicBookingEnabled ||
                                      !this.state
                                        .publicBookingMinDurationEnabled
                                    }
                                  />
                                  <InputGroup.Text>
                                    {this.props.t("hours")}
                                  </InputGroup.Text>
                                </InputGroup>
                              </Col>
                            </Form.Group>
                            <Form.Group as={Row}>
                              <Form.Label
                                column
                                md="4"
                                xl="3"
                                htmlFor="input-publicBookingMaxDurationHours"
                              >
                                {this.props.t("maxBookingDuration")}
                                <HintTooltip
                                  hint={this.props.t(
                                    "publicBookingDurationHint",
                                  )}
                                />
                              </Form.Label>
                              <Col md="8" xl="6">
                                <InputGroup>
                                  <InputGroup.Checkbox
                                    id="check-publicBookingMaxDurationHours"
                                    checked={
                                      this.state.publicBookingMaxDurationEnabled
                                    }
                                    onChange={(e: any) =>
                                      this.setState({
                                        publicBookingMaxDurationEnabled:
                                          e.target.checked,
                                      })
                                    }
                                    disabled={
                                      !RuntimeConfig.INFOS
                                        .featurePublicBooking ||
                                      !this.state.publicBookingEnabled
                                    }
                                  />
                                  <Form.Control
                                    id="input-publicBookingMaxDurationHours"
                                    type="number"
                                    value={
                                      Number.isNaN(
                                        this.state
                                          .publicBookingMaxDurationHours,
                                      )
                                        ? ""
                                        : this.state
                                            .publicBookingMaxDurationHours
                                    }
                                    onChange={(e: any) =>
                                      this.setState({
                                        publicBookingMaxDurationHours:
                                          window.parseInt(e.target.value),
                                      })
                                    }
                                    required={
                                      this.state.publicBookingMaxDurationEnabled
                                    }
                                    min={
                                      this.state.publicBookingMinDurationEnabled
                                        ? this.state
                                            .publicBookingMinDurationHours
                                        : 1
                                    }
                                    max="24"
                                    disabled={
                                      !RuntimeConfig.INFOS
                                        .featurePublicBooking ||
                                      !this.state.publicBookingEnabled ||
                                      !this.state
                                        .publicBookingMaxDurationEnabled
                                    }
                                  />
                                  <InputGroup.Text>
                                    {this.props.t("hours")}
                                  </InputGroup.Text>
                                </InputGroup>
                              </Col>
                            </Form.Group>
                            <BookingAttributesEditor
                              disabled={
                                !RuntimeConfig.INFOS.featurePublicBooking
                              }
                            />
                            {this.state.publicBookingEnabled && (
                              <Form.Group as={Row}>
                                <Form.Label
                                  column
                                  md="4"
                                  xl="3"
                                  htmlFor="input-publicBookingUrl"
                                >
                                  {this.props.t("publicBookingUrl")}
                                </Form.Label>
                                <Col md="8" xl="6">
                                  <InputGroup>
                                    <Form.Select
                                      id="select-publicBookingSpace"
                                      aria-label={this.props.t("space")}
                                      className="flex-grow-0 w-25"
                                      value={this.state.publicBookingSpaceId}
                                      disabled={
                                        !this.state.publicBookingEnabledSaved ||
                                        !RuntimeConfig.INFOS
                                          .featurePublicBooking
                                      }
                                      onChange={(e: any) =>
                                        this.setState({
                                          publicBookingSpaceId: e.target.value,
                                        })
                                      }
                                    >
                                      <option value="">
                                        {this.props.t("publicBookingAllSpaces")}
                                      </option>
                                      {this.getPublicBookingLocations().flatMap(
                                        (l) =>
                                          this.publicBookingSpaces
                                            .filter(
                                              (s) => s.locationId === l.id,
                                            )
                                            .map((s) => (
                                              <option
                                                key={s.spaceId}
                                                value={s.spaceId}
                                              >
                                                {l.name} / {s.spaceName}
                                              </option>
                                            )),
                                      )}
                                    </Form.Select>
                                    <Form.Control
                                      id="input-publicBookingUrl"
                                      type="text"
                                      value={
                                        this.getPublicBookingUrl() +
                                        (this.state.publicBookingEnabledSaved
                                          ? ""
                                          : " (" +
                                            this.props.t(
                                              "availableAfterSaving",
                                            ) +
                                            ")")
                                      }
                                      readOnly={true}
                                      disabled={
                                        !this.state.publicBookingEnabledSaved ||
                                        !RuntimeConfig.INFOS
                                          .featurePublicBooking
                                      }
                                      className={
                                        this.state.publicBookingEnabledSaved
                                          ? ""
                                          : "fst-italic"
                                      }
                                    />
                                    <CopyToClipboardButton
                                      text={this.getPublicBookingUrl()}
                                      disabled={
                                        !this.state.publicBookingEnabledSaved ||
                                        !RuntimeConfig.INFOS
                                          .featurePublicBooking
                                      }
                                    />
                                    <Button
                                      title={this.props.t("openInNewTab")}
                                      aria-label={this.props.t("openInNewTab")}
                                      variant="outline-secondary"
                                      href={this.getPublicBookingUrl()}
                                      target="_blank"
                                      rel="noopener noreferrer"
                                      disabled={
                                        !this.state.publicBookingEnabledSaved ||
                                        !RuntimeConfig.INFOS
                                          .featurePublicBooking
                                      }
                                    >
                                      <IconExternalLink className="feather" />
                                    </Button>
                                  </InputGroup>
                                </Col>
                              </Form.Group>
                            )}
                          </>
                        )}
                      </Card.Body>
                    </Card>
                  </Tab.Pane>
                  {canManageAuthProviders && (
                    <Tab.Pane
                      eventKey="authProviders"
                      data-settings-tab="authProviders"
                    >
                      <Card className="settings-card mb-4">
                        <Card.Header className="settings-card-header">
                          <span>
                            {this.props.t("authProviders")}
                            <PremiumFeatureIcon />
                          </span>
                          <Link
                            href="/admin/settings/auth-providers/add"
                            className={
                              "btn btn-sm btn-outline-secondary" +
                              (RuntimeConfig.INFOS.featureAuthProviders
                                ? ""
                                : " disabled")
                            }
                          >
                            <IconPlus className="feather" />{" "}
                            {this.props.t("add")}
                          </Link>
                        </Card.Header>
                        <Card.Body>
                          <Form.Group as={Row}>
                            <Col xs="12">
                              <Form.Check
                                type="checkbox"
                                id="check-allowAnyUser"
                                label={
                                  <>
                                    {this.props.t("allowAnyUser")}
                                    <HintTooltip
                                      hint={this.props.t("allowAnyUserTooltip")}
                                    />
                                  </>
                                }
                                checked={this.state.allowAnyUser}
                                disabled={this.authProviders.length === 0}
                                onChange={(e: any) =>
                                  this.setState({
                                    allowAnyUser: e.target.checked,
                                  })
                                }
                              />
                            </Col>
                          </Form.Group>
                          {authProviderTable}
                        </Card.Body>
                      </Card>
                    </Tab.Pane>
                  )}
                  {this.state.allowOrgDelete && (
                    <Tab.Pane
                      eventKey="dangerZone"
                      data-settings-tab="dangerZone"
                    >
                      <Card className="settings-card settings-card-danger mb-4">
                        <Card.Header className="settings-card-header">
                          <span>{this.props.t("dangerZone")}</span>
                        </Card.Header>
                        <Card.Body className="d-flex justify-content-between align-items-center flex-wrap gap-2">
                          <span>{this.props.t("deleteOrgHint")}</span>
                          <Button variant="danger" onClick={this.deleteOrg}>
                            {this.props.t("deleteOrg")}
                          </Button>
                        </Card.Body>
                      </Card>
                    </Tab.Pane>
                  )}
                </Tab.Content>
              </Col>
            </Row>
          </Tab.Container>
        </Form>
        <LogoPreviewModal
          show={this.state.showLogoPreview}
          url={this.state.customLogoUrl.trim()}
          onHide={() => this.setState({ showLogoPreview: false })}
        />
        <ReloadModal
          show={this.state.showSavedModal}
          title={this.props.t("settings")}
        />
        <ConfirmModal
          show={this.state.removeDomainName !== null}
          message={this.props.t("confirmDeleteDomain", {
            domain: this.state.removeDomainName || "",
          })}
          onCancel={() => this.setState({ removeDomainName: null })}
          onConfirm={this.confirmRemoveDomain}
        />
        <ConfirmModal
          show={this.state.verifyDomainName !== null}
          title={this.props.t("verifyDomain")}
          message={
            <>
              <p>
                {this.props.t("verifyDomainHowto", {
                  domain: this.state.verifyDomainName || "",
                })}
              </p>
              <p>
                <strong>
                  seatsurfing-verification=
                  {this.state.domains.find(
                    (d) => d.domain === this.state.verifyDomainName,
                  )?.verifyToken || ""}
                </strong>
              </p>
            </>
          }
          confirmLabel={this.props.t("verifyNow")}
          onCancel={() => this.setState({ verifyDomainName: null })}
          onConfirm={this.confirmVerifyDomain}
        />
        <ConfirmModal
          show={this.state.deleteOrgConfirmStep === 1}
          message={this.props.t("confirmDeleteOrgQuestion1")}
          onCancel={() => this.setState({ deleteOrgConfirmStep: 0 })}
          onConfirm={this.confirmDeleteOrgStep1}
        />
        <ConfirmModal
          show={this.state.deleteOrgConfirmStep === 2}
          message={this.props.t("confirmDeleteOrgQuestion2")}
          onCancel={() => this.setState({ deleteOrgConfirmStep: 0 })}
          onConfirm={this.confirmDeleteOrgStep2}
        />
        <AlertModal
          show={this.state.alertMessage !== null}
          message={this.state.alertMessage || ""}
          onConfirm={() => this.setState({ alertMessage: null })}
        />
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      Settings as any,
      Permission.OrgSettings,
      PermissionLevel.Admin,
    ) as any,
  ),
);
