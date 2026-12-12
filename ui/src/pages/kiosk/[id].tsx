import { useRouter } from "next/router";
import Head from "next/head";
import { useCallback, useEffect, useRef, useState } from "react";
import { useTranslation } from "next-export-i18n";
import {
  AlertTriangle as IconError,
  CheckCircle as IconAvailable,
  Loader as IconLoad,
  RefreshCw as IconRefresh,
  User as IconOwner,
  XCircle as IconOccupied,
} from "react-feather";
import Ajax from "@/util/Ajax";
import CONSTANT from "@/util/Constant";
import Formatting from "@/util/Formatting";
import BrowserUtil from "@/util/BrowserUtil";

interface KioskBooking {
  id: string;
  subject: string;
  owner: string;
  ownerVisible: boolean;
  enter: string;
  leave: string;
}

interface KioskData {
  spaceId: string;
  spaceName: string;
  locationId: string;
  locationName: string;
  timezone: string;
  status: "available" | "occupied";
  currentBooking: KioskBooking | null;
  nextBooking: KioskBooking | null;
  refreshedAt: string;
}

const KIOSK_SECRET_KEY = "kioskSecret";
const REFRESH_INTERVAL_MS = 60 * 1000;
const CLOCK_INTERVAL_MS = 15 * 1000;

const formatTime = (iso: string | Date, timezone?: string): string => {
  try {
    return new Date(iso).toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      timeZone: timezone || undefined,
    });
  } catch {
    return String(iso);
  }
};

const getProgress = (booking: KioskBooking, now: Date): number => {
  const enter = new Date(booking.enter).getTime();
  const leave = new Date(booking.leave).getTime();
  if (!(leave > enter)) return 0;
  const ratio = (now.getTime() - enter) / (leave - enter);
  return Math.min(100, Math.max(0, Math.round(ratio * 100)));
};

export default function KioskPage() {
  const router = useRouter();

  // Pre-seed localStorage synchronously from ?lang= before the i18n library
  // initializes its hook state — this ensures the first effect run picks up
  // the correct language without needing a page reload.
  useState(() => BrowserUtil.applyLanguageFromQuery(false));

  const getSecretCacheKey = (): string => {
    return `${KIOSK_SECRET_KEY}_${spaceId ?? ""}`;
  };

  const getSecretFromUrl = (): string => {
    return router.query.secret as string;
  };

  const { t } = useTranslation();

  const [data, setData] = useState<KioskData | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [lastRefresh, setLastRefresh] = useState<Date | null>(null);
  const [now, setNow] = useState<Date>(() => new Date());

  const spaceId = router.query.id as string | undefined;
  const variant =
    (router.query.variant as string | undefined) === "mono" ? "mono" : "color";
  const isMono = variant === "mono";

  // Apply ?lang= URL param — dispatch the library's event so already-mounted
  // hook instances also update (runs once on mount, uses window.location directly).
  useEffect(() => {
    BrowserUtil.applyLanguageFromQuery();
  }, []);

  // Store kiosk secret from URL param into localStorage, then strip from URL.
  // If the URL still contains the placeholder value, leave it in place and show
  // an instruction instead so the admin knows to substitute the real secret.
  useEffect(() => {
    if (!router.isReady) return;
    const secretFromUrl = getSecretFromUrl();
    if (secretFromUrl) {
      if (secretFromUrl === CONSTANT.KIOSK_MODE_SECRET_PLACEHOLDER) {
        return;
      }

      BrowserUtil.tryLocalStorageSetItem(getSecretCacheKey(), secretFromUrl);

      // Remove secret from URL without reloading
      const { secret, ...rest } = router.query;
      void secret; // intentionally consumed
      router.replace({ pathname: router.pathname, query: rest }, undefined, {
        shallow: true,
      });
    }
  }, [router.isReady, router.query.secret]);

  const getSecret = useCallback((): string => {
    // do not use secret from local storage if placeholder is present in URL
    if (getSecretFromUrl() === CONSTANT.KIOSK_MODE_SECRET_PLACEHOLDER) {
      return "";
    }

    return BrowserUtil.tryLocalStorageGetItem(getSecretCacheKey(), "");
  }, [spaceId]);

  const fetchData = useCallback(async () => {
    if (!spaceId) return;
    if (!/^[a-z0-9-]+$/.test(spaceId)) {
      setError(t("kioskNotFound"));
      return;
    }
    const secret = getSecret();
    if (!secret) {
      setError(t("kioskSecretMissing"));
      return;
    }
    const backendUrl = Ajax.URL ?? "";
    const url = backendUrl + Ajax.path`/kiosk/${spaceId}/status`;

    let res;
    try {
      res = await fetch(url, {
        headers: { Authorization: "Bearer " + secret },
      });
    } catch {
      setError(t("kioskFetchError"));
      return;
    }
    if (res.status === 401) {
      setError(t("kioskAuthError"));
      return;
    }
    if (res.status === 404) {
      setError(t("kioskNotFound"));
      return;
    }
    if (!res.ok) {
      setError(t("kioskFetchError"));
      return;
    }
    const json: KioskData = await res.json();
    setData(json);
    setLastRefresh(new Date());
    setNow(new Date());
    setError(null);
  }, [spaceId, getSecret, t]);

  // Initial load and periodic refresh
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const fetchDataRef = useRef(fetchData);
  useEffect(() => {
    fetchDataRef.current = fetchData;
  }, [fetchData]);
  useEffect(() => {
    if (!router.isReady || !spaceId) return;
    fetchDataRef.current();
    intervalRef.current = setInterval(
      () => fetchDataRef.current(),
      REFRESH_INTERVAL_MS,
    );
    return () => {
      if (intervalRef.current) clearInterval(intervalRef.current);
    };
  }, [router.isReady, spaceId]);

  // E-ink displays (mono) redraw on every change, so only tick in color mode.
  useEffect(() => {
    if (isMono) return;
    const clock = setInterval(() => setNow(new Date()), CLOCK_INTERVAL_MS);
    return () => clearInterval(clock);
  }, [isMono]);

  const isOccupied = data?.status === "occupied";
  const timezone = data?.timezone;

  const renderBooking = (
    booking: KioskBooking,
    label: string,
    kind: "current" | "next",
  ) => {
    const offset =
      kind === "next"
        ? Formatting.getDateOffsetText(
            new Date(booking.enter),
            new Date(booking.leave),
          )
        : "";
    return (
      <section
        className={`kiosk-card kiosk-card-${kind}`}
        aria-label={label}
        data-testid={`kiosk-${kind}`}
      >
        <div className="kiosk-card-header">
          <span className="kiosk-card-label">{label}</span>
          {offset && <span className="kiosk-card-pill">{offset}</span>}
        </div>
        <div className="kiosk-card-time">
          {formatTime(booking.enter, timezone)}
          <span className="kiosk-card-dash">&ndash;</span>
          {formatTime(booking.leave, timezone)}
        </div>
        {booking.subject && (
          <div className="kiosk-card-subject">{booking.subject}</div>
        )}
        {booking.ownerVisible && booking.owner && (
          <div className="kiosk-card-owner">
            <IconOwner className="feather" aria-hidden="true" />
            <span>{booking.owner}</span>
          </div>
        )}
        {kind === "current" && (
          <div
            className="kiosk-progress"
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={getProgress(booking, now)}
          >
            <div
              className="kiosk-progress-bar"
              style={{ width: `${getProgress(booking, now)}%` }}
            />
          </div>
        )}
      </section>
    );
  };

  const renderContent = () => {
    if (error) {
      return (
        <div className="kiosk-message" role="alert">
          <IconError className="kiosk-message-icon" aria-hidden="true" />
          <p>{error}</p>
        </div>
      );
    }
    if (!data) {
      return (
        <div className="kiosk-message">
          <IconLoad className="kiosk-message-icon loader" aria-hidden="true" />
        </div>
      );
    }
    const StatusIcon = isOccupied ? IconOccupied : IconAvailable;
    return (
      <>
        <header className="kiosk-header">
          <div className="kiosk-header-text">
            <div className="kiosk-location">{data.locationName}</div>
            <h1 className="kiosk-space">{data.spaceName}</h1>
          </div>
          {!isMono && (
            <div className="kiosk-clock" aria-hidden="true">
              {formatTime(now, timezone)}
            </div>
          )}
        </header>

        <main className="kiosk-main">
          <div className="kiosk-status" role="status">
            <StatusIcon className="kiosk-status-icon" aria-hidden="true" />
            <span>{isOccupied ? t("kioskOccupied") : t("kioskAvailable")}</span>
          </div>
        </main>

        {(data.currentBooking || data.nextBooking) && (
          <div className="kiosk-cards">
            {data.currentBooking &&
              renderBooking(data.currentBooking, t("kioskNow"), "current")}
            {data.nextBooking &&
              renderBooking(data.nextBooking, t("kioskNext"), "next")}
          </div>
        )}

        {lastRefresh && !isMono && (
          <footer className="kiosk-footer">
            <IconRefresh className="feather" aria-hidden="true" />
            {t("kioskLastRefreshed")}: {formatTime(lastRefresh)}
          </footer>
        )}
      </>
    );
  };

  let stateClass = "kiosk-neutral";
  if (!error && data) {
    stateClass = isOccupied ? "kiosk-occupied" : "kiosk-available";
  }

  return (
    <>
      <Head>
        <title>
          {data?.locationName ? `${data?.locationName} > ` : ""}
          {data?.spaceName ?? t("kioskMode")}
        </title>
        <meta name="viewport" content="width=device-width, initial-scale=1" />
      </Head>
      <div
        className={`kiosk-root ${isMono ? "kiosk-mono" : "kiosk-color"} ${stateClass}`}
      >
        {renderContent()}
      </div>
    </>
  );
}
