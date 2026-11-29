import React, { useState } from "react";
import { Button } from "react-bootstrap";
import { Clipboard as IconCopy, Check as IconCheck } from "react-feather";

interface Props {
  text: string;
  disabled?: boolean;
  hidden?: boolean;
  small?: boolean;
  /** Icon component shown instead of the default clipboard icon */
  icon?: React.ElementType;
  /** Accessible label for icon-only usage */
  ariaLabel?: string;
  /** Called after the text has been copied successfully */
  onCopied?: () => void;
}

const CopyToClipboardButton: React.FC<Props> = ({
  text,
  disabled,
  hidden,
  small,
  icon,
  ariaLabel,
  onCopied,
}) => {
  const [copied, setCopied] = useState(false);

  const handleClick = async (e: React.MouseEvent) => {
    e.stopPropagation();
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      return;
    }
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
    onCopied?.();
  };

  const iconStyle = small ? { width: "14px", height: "14px" } : undefined;
  const buttonStyle = small
    ? { marginLeft: "5px", padding: "4px 4px", lineHeight: 1 }
    : undefined;
  // Both states use the same class and size so the button doesn't jump
  const Icon = copied ? IconCheck : (icon ?? IconCopy);

  return (
    <Button
      onClick={handleClick}
      disabled={disabled ?? text === ""}
      hidden={hidden}
      variant="outline-secondary"
      size={small ? "sm" : undefined}
      style={buttonStyle}
      aria-label={ariaLabel}
    >
      <Icon className="feather" style={iconStyle} />
    </Button>
  );
};

export default CopyToClipboardButton;
