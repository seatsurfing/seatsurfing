import React from "react";
import { Button } from "react-bootstrap";
import { useTranslation } from "next-export-i18n";

interface Props {
  submitting: boolean;
  className?: string;
  disabled?: boolean;
  onClick?: () => void;
}

const SaveButton: React.FC<Props> = ({
  submitting,
  className,
  disabled,
  onClick,
}) => {
  const { t } = useTranslation();
  return (
    <Button
      type={onClick ? "button" : "submit"}
      onClick={onClick}
      disabled={submitting || disabled}
      className={className}
    >
      {submitting && (
        <span
          className="spinner-border spinner-border-sm me-2"
          role="status"
          aria-hidden="true"
        />
      )}
      {t("save")}
    </Button>
  );
};

export default SaveButton;
