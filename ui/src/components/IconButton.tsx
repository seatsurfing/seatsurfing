import React, { useState } from "react";
import { IconType } from "react-icons";

interface Props {
  icon: IconType;
  active: boolean;
  title: string;
  onClick: () => void;
  disabled?: boolean;
}

const IconButton: React.FC<Props> = ({
  icon: Icon,
  active,
  title,
  onClick,
  disabled,
}) => {
  const [hover, setHover] = useState(false);
  const hovered = hover && !disabled && !active;
  return (
    <button
      type="button"
      className={`ms-2 btn d-flex align-items-center ${
        active ? "btn-primary" : "btn-light"
      }`}
      style={{
        padding: "4px 8px",
        borderColor: hovered ? "#6c757d" : "var(--bs-border-color)",
        backgroundColor: disabled
          ? "var(--bs-secondary-bg)"
          : active
            ? undefined
            : hovered
              ? "#6c757d"
              : "var(--bs-body-bg)",
        // The icon inherits this color (currentColor) instead of using a
        // hardcoded fill, so stylesheet overrides - e.g. the floating
        // controls' hover rule in Search.css - keep icon and background
        // contrasting. A hardcoded white fill was practically invisible
        // on the light hover background in light mode.
        color:
          active || disabled
            ? undefined
            : hovered
              ? "#fff"
              : "var(--bs-body-color)",
        opacity: disabled ? 1 : undefined,
      }}
      disabled={disabled}
      onClick={onClick}
      onMouseEnter={() => setHover(true)}
      onMouseLeave={() => setHover(false)}
      title={title}
    >
      <Icon
        title={title}
        color={disabled ? "var(--bs-body-color)" : active ? "#fff" : undefined}
        height="20px"
        width="20px"
      />
    </button>
  );
};

export default IconButton;
