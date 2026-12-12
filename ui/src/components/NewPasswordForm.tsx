import React, { useState } from "react";
import { Button, Form, InputGroup, Spinner } from "react-bootstrap";
import { Eye as IconEye, EyeOff as IconEyeOff } from "react-feather";
import { useTranslation } from "next-export-i18n";
import Validation from "@/util/Validation";

interface Props {
  value: string;
  onChange: (value: string) => void;
  onSubmit: (e: any) => void;
  loading: boolean;
  invalid: boolean;
  submitLabel: string;
  name?: string;
  username?: string;
  children?: React.ReactNode;
  visibilityToggle?: boolean;
}

const NewPasswordForm: React.FC<Props> = ({
  value,
  onChange,
  onSubmit,
  loading,
  invalid,
  submitLabel,
  name,
  username,
  children,
  visibilityToggle,
}) => {
  const { t } = useTranslation();
  const [visible, setVisible] = useState(false);
  return (
    <Form onSubmit={onSubmit} name={name}>
      {username !== undefined && (
        <input
          type="email"
          name="username"
          autoComplete="username"
          value={username}
          readOnly={true}
          hidden={true}
        />
      )}
      <Form.Group className="mb-4" controlId="newPassword">
        <Form.Label>{t("newPassword")}</Form.Label>
        <InputGroup hasValidation>
          <Form.Control
            type={visible ? "text" : "password"}
            autoComplete="new-password"
            value={value}
            onChange={(e: any) => onChange(e.target.value)}
            required={true}
            autoFocus={true}
            minLength={Validation.PASSWORD_MIN_LENGTH}
            maxLength={Validation.PASSWORD_MAX_LENGTH}
            pattern={Validation.PASSWORD_PATTERN}
            title={t("passwordRequirements")}
            readOnly={loading}
            isInvalid={invalid}
          />
          {visibilityToggle && (
            <Button
              variant="outline-secondary"
              className="login-password-toggle"
              type="button"
              onClick={() => setVisible(!visible)}
              aria-pressed={visible}
            >
              {visible ? <IconEyeOff size={18} /> : <IconEye size={18} />}
            </Button>
          )}
          <Form.Control.Feedback type="invalid">
            {t("errorInvalidPassword")}
          </Form.Control.Feedback>
        </InputGroup>
        <Form.Text className="text-body-secondary">
          {t("passwordRequirements")}
        </Form.Text>
      </Form.Group>
      <Button
        className="login-submit"
        variant="primary"
        type="submit"
        disabled={loading}
      >
        {loading ? <Spinner animation="border" size="sm" /> : submitLabel}
      </Button>
      {children}
    </Form>
  );
};

export default NewPasswordForm;
