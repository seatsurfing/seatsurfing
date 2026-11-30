import React, { useEffect, useRef, useState } from "react";
import { Map as IconMap } from "react-feather";
import Location from "@/types/Location";

interface Props {
  location: Location;
  /** Shown below the placeholder icon if the location has no floor plan */
  noMapLabel?: string;
}

/**
 * Shows a thumbnail of a location's floor plan. The map is only fetched once
 * the preview scrolls into view, so long area lists don't download every
 * floor plan up front.
 */
const LocationMapPreview: React.FC<Props> = ({ location, noMapLabel }) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);
  const [src, setSrc] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const hasMap = location.mapWidth > 0 && location.mapHeight > 0;

  useEffect(() => {
    if (!hasMap || visible) return;
    const el = containerRef.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) {
          setVisible(true);
          observer.disconnect();
        }
      },
      { rootMargin: "200px" },
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, [hasMap, visible]);

  useEffect(() => {
    if (!visible) return;
    let cancelled = false;
    const load = async () => {
      try {
        // A broken thumbnail should show the placeholder rather than a global
        // error modal (whose promise would never settle). 401 is left to the
        // global handler so an expired session still logs the user out.
        const map = await location.getMap((status) => status !== 401);
        if (cancelled) return;
        if (map.data) {
          setSrc(`data:image/${map.mimeType};base64,${map.data}`);
        } else {
          setFailed(true);
        }
      } catch {
        if (!cancelled) setFailed(true);
      }
    };
    load();
    return () => {
      cancelled = true;
    };
  }, [visible, location]);

  const showPlaceholder = !hasMap || failed;
  return (
    <div
      ref={containerRef}
      className={
        "location-map-preview" +
        (showPlaceholder ? " placeholder-map" : "") +
        (!showPlaceholder && !src ? " loading" : "")
      }
      data-testid="location-map-preview"
    >
      {src && !failed && <img src={src} alt="" draggable={false} />}
      {showPlaceholder && (
        <div className="location-map-preview-placeholder">
          <IconMap className="location-map-preview-icon" />
          {!hasMap && noMapLabel && (
            <div className="small mt-1">{noMapLabel}</div>
          )}
        </div>
      )}
      {hasMap && (
        <span className="location-map-preview-size">
          {location.mapWidth}&nbsp;&times;&nbsp;{location.mapHeight}&nbsp;px
        </span>
      )}
    </div>
  );
};

export default LocationMapPreview;
