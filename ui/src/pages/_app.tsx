import "bootstrap/dist/css/bootstrap.min.css";
import "@/styles/App.css";
import "@/styles/AdminNavBar.css";
import "@/styles/AdminSearch.css";
import "@/styles/NavBar.css";
import "@/styles/CenterContent.css";
import "@/styles/Dashboard.css";
import "@/styles/EditLocation.css";
import "@/styles/Login.css";
import "@/styles/Search.css";
import "@/styles/PublicBooking.css";
import "@/styles/Calendar.css";
import "@/styles/DateTimePicker.css";
import "@/styles/Settings.css";
import "@/styles/SideBar.css";
import "@/styles/FullLayout.css";
import "@/styles/Booking.css";
import "@/styles/BookingModal.css";
import "@/styles/CardList.css";
import "@/styles/MyBookings.css";
import "@/styles/Buddies.css";
import "@/styles/Analysis.css";
import "@/styles/Audit.css";
import "@/styles/AdminBookings.css";
import "@/styles/AdminUsers.css";
import "@/styles/AdminRoles.css";
import "@/styles/AdminAttributes.css";
import "@/styles/Approvals.css";
import "@/styles/AdminGroups.css";
import "@/styles/FloorPlanDesigner.css";
import "@/styles/SpaceImage.css";
import "@/styles/Locations.css";
import "@/styles/PublicBookingDetails.css";
import "@/styles/Kiosk.css";
import "@/styles/Theme.css";
import type { AppProps } from "next/app";
import RuntimeConfig from "@/components/RuntimeConfig";
import React from "react";
import Loading from "@/components/Loading";
import Head from "next/head";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import Ajax from "@/util/Ajax";
import Navigation from "@/util/Navigation";
import Formatting from "@/util/Formatting";
import TotpSetupModal from "@/components/TotpSetupModal";
import MfaEncouragementModal from "@/components/MfaEncouragementModal";
import SessionExpiredModal from "@/components/SessionExpiredModal";
import ForbiddenModal from "@/components/ForbiddenModal";
import ServerErrorModal from "@/components/ServerErrorModal";
import NotFoundModal from "@/components/NotFoundModal";
import BadRequestModal from "@/components/BadRequestModal";
import ConflictModal from "@/components/ConflictModal";
import TooManyRequestsModal from "@/components/TooManyRequestsModal";
import User from "@/types/User";
import Router from "next/router";
// Registers the listener that follows OS color scheme changes
import "@/util/Theme";
import FrameProtection from "@/util/FrameProtection";
import FrameBlocked from "@/components/FrameBlocked";
import { Inter } from "next/font/google";

const inter = Inter({ subsets: ["latin", "latin-ext"], display: "swap" });

interface State {
  isLoading: boolean;
  showTotpEnforcement: boolean;
  showMfaEncouragement: boolean;
  showSessionExpired: boolean;
  showForbidden: boolean;
  showServerError: boolean;
  showNotFound: boolean;
  showBadRequest: boolean;
  showConflict: boolean;
  showTooManyRequests: boolean;
  totpQrCode: string;
  totpStateId: string;
  enforceTOTP: boolean;
  totpEnabled: boolean;
  idpLogin: boolean;
  hasPasskeys: boolean;
}

interface Props extends AppProps {
  t: TranslationFunc;
}

class App extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = {
      isLoading: true,
      showTotpEnforcement: false,
      showMfaEncouragement: false,
      showSessionExpired: false,
      showForbidden: false,
      showServerError: false,
      showNotFound: false,
      showBadRequest: false,
      showConflict: false,
      showTooManyRequests: false,
      totpQrCode: "",
      totpStateId: "",
      enforceTOTP: false,
      totpEnabled: false,
      idpLogin: false,
      hasPasskeys: false,
    };
    if (typeof window !== "undefined") {
      if (process.env.NODE_ENV.toLowerCase() === "development") {
        Ajax.URL =
          "http://" + window.location.host.split(":").shift() + ":8080";
      }
    }
  }

  componentDidMount() {
    Ajax.onUnauthorized = () => this.setState({ showSessionExpired: true });
    Ajax.onForbidden = () => this.setState({ showForbidden: true });
    Ajax.onServerError = () => this.setState({ showServerError: true });
    Ajax.onNotFound = () => this.setState({ showNotFound: true });
    Ajax.onBadRequest = () => this.setState({ showBadRequest: true });
    Ajax.onConflict = () => this.setState({ showConflict: true });
    Ajax.onTooManyRequests = () => this.setState({ showTooManyRequests: true });

    setTimeout(() => {
      RuntimeConfig.verifyToken(() => {
        this.setState(
          {
            isLoading: false,
            enforceTOTP: RuntimeConfig.INFOS.enforceTOTP,
            totpEnabled: RuntimeConfig.INFOS.totpEnabled,
            idpLogin: RuntimeConfig.INFOS.idpLogin,
            hasPasskeys: RuntimeConfig.INFOS.hasPasskeys,
          },
          () => {
            this.checkTotpEnforcement();
          },
        );
      });
    }, 10);

    Router.events.on("routeChangeComplete", this.onRouteChangeComplete);
    document.addEventListener("localStorageLangChange", this.onLanguageChange);
  }

  componentWillUnmount() {
    Ajax.onUnauthorized = null;
    Ajax.onForbidden = null;
    Ajax.onServerError = null;
    Ajax.onNotFound = null;
    Ajax.onBadRequest = null;
    Ajax.onConflict = null;
    Ajax.onTooManyRequests = null;
    Router.events.off("routeChangeComplete", this.onRouteChangeComplete);
    document.removeEventListener(
      "localStorageLangChange",
      this.onLanguageChange,
    );
  }

  // Fired by next-export-i18n's LanguageSwitcher (and BrowserUtil.
  // applyLanguageFromQuery) after the UI language in localStorage changed.
  // Sync it to the server so e-mails follow the UI language. Public pages
  // (e.g. login) also offer a language selector, but have no session to
  // store a preference for - the next authenticated page load syncs then.
  onLanguageChange = () => {
    if (Ajax.hasAccessToken()) {
      RuntimeConfig.syncUILanguage();
    }
  };

  onRouteChangeComplete = () => {
    if (
      !this.state.isLoading &&
      !this.state.showTotpEnforcement &&
      !this.state.showMfaEncouragement
    ) {
      this.checkTotpEnforcement();
    }
  };

  componentDidUpdate(prevProps: Props, prevState: State) {
    // Sync state with RuntimeConfig.INFOS to detect changes
    const configChanged =
      RuntimeConfig.INFOS.enforceTOTP !== this.state.enforceTOTP ||
      RuntimeConfig.INFOS.totpEnabled !== this.state.totpEnabled ||
      RuntimeConfig.INFOS.idpLogin !== this.state.idpLogin ||
      RuntimeConfig.INFOS.hasPasskeys !== this.state.hasPasskeys;

    if (configChanged) {
      this.setState({
        enforceTOTP: RuntimeConfig.INFOS.enforceTOTP,
        totpEnabled: RuntimeConfig.INFOS.totpEnabled,
        idpLogin: RuntimeConfig.INFOS.idpLogin,
        hasPasskeys: RuntimeConfig.INFOS.hasPasskeys,
      });
    }

    // Check enforcement when loading completes
    if (prevState.isLoading && !this.state.isLoading) {
      this.checkTotpEnforcement();
      return;
    }

    // Check when any of the enforcement-related config values change
    if (
      prevState.enforceTOTP !== this.state.enforceTOTP ||
      prevState.totpEnabled !== this.state.totpEnabled ||
      prevState.idpLogin !== this.state.idpLogin ||
      prevState.hasPasskeys !== this.state.hasPasskeys
    ) {
      this.checkTotpEnforcement();
      return;
    }

    // Also check when enforcement modal is dismissed (in case user refreshed or navigated away)
    if (
      prevState.showTotpEnforcement &&
      !this.state.showTotpEnforcement &&
      !this.state.totpEnabled
    ) {
      // User dismissed modal somehow without completing setup, check again
      this.checkTotpEnforcement();
    }
  }

  checkTotpEnforcement = () => {
    // Only check on client side
    if (typeof window === "undefined") {
      return;
    }

    // Only check if user is logged in
    if (!Ajax.hasAccessToken()) {
      return;
    }

    const currentPath = window.location.pathname;
    // Don't show on login/auth pages
    if (currentPath.includes("/login") || currentPath.includes("/resetpw")) {
      return;
    }

    // Check if TOTP is enforced and user doesn't have it enabled
    // Skip enforcement for IdP users and users who already have a passkey
    if (
      RuntimeConfig.INFOS.enforceTOTP &&
      !RuntimeConfig.INFOS.totpEnabled &&
      !RuntimeConfig.INFOS.hasPasskeys &&
      !RuntimeConfig.INFOS.idpLogin
    ) {
      // Generate TOTP setup for the user
      User.generateTotp()
        .then((result) => {
          this.setState({
            showTotpEnforcement: true,
            totpQrCode: result.qrCode,
            totpStateId: result.stateId,
          });
        })
        .catch((err) => {
          console.error("Failed to generate TOTP:", err);
        });
    } else {
      this.checkMfaEncouragement();
    }
  };

  checkMfaEncouragement = () => {
    // Only check on client side
    if (typeof window === "undefined") {
      return;
    }

    // Only check if user is logged in
    if (!Ajax.hasAccessToken()) {
      return;
    }

    const currentPath = window.location.pathname;
    // Don't show on login/auth pages
    if (currentPath.includes("/login") || currentPath.includes("/resetpw")) {
      return;
    }

    // Only show outside of frames for non-IdP users without enforcement and without any second factor
    if (
      RuntimeConfig.EMBEDDED ||
      RuntimeConfig.INFOS.idpLogin ||
      RuntimeConfig.INFOS.enforceTOTP ||
      RuntimeConfig.INFOS.totpEnabled ||
      RuntimeConfig.INFOS.hasPasskeys
    ) {
      return;
    }

    try {
      if (window.localStorage.getItem("mfaEncouragementDismissed") === "1") {
        return;
      }
    } catch (e) {
      // localStorage not available; proceed to show modal
    }

    this.setState({ showMfaEncouragement: true });
  };

  onMfaEncouragementDismiss = () => {
    try {
      window.localStorage.setItem("mfaEncouragementDismissed", "1");
    } catch (e) {
      // ignore
    }
    this.setState({ showMfaEncouragement: false });
  };

  onMfaEncouragementSetup = () => {
    try {
      window.localStorage.setItem("mfaEncouragementDismissed", "1");
    } catch (e) {
      // ignore
    }
    this.setState({ showMfaEncouragement: false });
    Router.push(Navigation.preferences("security"));
  };

  onTotpEnforcementSuccess = () => {
    RuntimeConfig.INFOS.totpEnabled = true;
    this.setState({
      showTotpEnforcement: false,
      totpEnabled: true,
    });
  };

  // Rendered during initialization too: a request failing in
  // RuntimeConfig.verifyToken() is handled globally by Ajax and never
  // settles, so isLoading stays true and the error modal is the only
  // feedback the user gets.
  renderGlobalErrorModals() {
    return (
      <>
        <SessionExpiredModal show={this.state.showSessionExpired} />
        <ForbiddenModal show={this.state.showForbidden} />
        <ServerErrorModal show={this.state.showServerError} />
        <NotFoundModal show={this.state.showNotFound} />
        <BadRequestModal show={this.state.showBadRequest} />
        <ConflictModal show={this.state.showConflict} />
        <TooManyRequestsModal show={this.state.showTooManyRequests} />
      </>
    );
  }

  render() {
    if (typeof window !== "undefined") {
      if (window !== window.parent) {
        RuntimeConfig.EMBEDDED = true;
      }
    }

    if (
      FrameProtection.isFramed() &&
      FrameProtection.isNonFramablePath(this.props.router.pathname)
    ) {
      return <FrameBlocked />;
    }

    if (this.state.isLoading) {
      return (
        <>
          <Loading />
          {this.renderGlobalErrorModals()}
        </>
      );
    }

    const { Component, pageProps } = this.props;
    Formatting.Language = RuntimeConfig.getLanguage();
    Formatting.t = this.props.t;
    return (
      <>
        <Head>
          <link rel="icon" href="/ui/favicon.ico" />
          <meta name="viewport" content="width=device-width, initial-scale=1" />
          <meta name="theme-color" content="#343a40" />
          <link rel="manifest" href="/ui/manifest.json" />
          <meta name="mobile-web-app-capable" content="yes" />
          <meta
            name="apple-mobile-web-app-status-bar-style"
            content="default"
          />
          <link rel="shortcut icon" href="/ui/favicon-192.png" />
          <link rel="apple-touch-icon" href="/ui/favicon-192.png" />
          <link rel="apple-touch-startup-image" href="/ui/favicon-1024.png" />
          <title>
            Seatsurfing{" "}
            {RuntimeConfig.INFOS?.orgName
              ? ` – ${RuntimeConfig.INFOS.orgName}`
              : ""}
          </title>
          <style>{`:root{--font-inter:${inter.style.fontFamily};}`}</style>
        </Head>
        {this.state.showTotpEnforcement && (
          <TotpSetupModal
            show={true}
            qrCode={this.state.totpQrCode}
            stateId={this.state.totpStateId}
            onHide={() => {}} // Cannot close
            onSuccess={this.onTotpEnforcementSuccess}
            canClose={false}
          />
        )}
        {this.state.showMfaEncouragement && (
          <MfaEncouragementModal
            show={true}
            onHide={this.onMfaEncouragementDismiss}
            onSetup={this.onMfaEncouragementSetup}
          />
        )}
        {this.renderGlobalErrorModals()}
        <Component {...pageProps} />
      </>
    );
  }
}

export default withTranslation(App as any);
