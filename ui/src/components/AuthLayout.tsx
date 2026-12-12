import React from "react";
import {
  AlertCircle as IconError,
  CheckCircle as IconSuccess,
  Mail as IconMail,
} from "react-feather";
import SeatsurfingAppLogo from "@/components/SeatsurfingAppLogo";
import CopyrightFooter from "@/components/CopyrightFooter";

export type AuthStatus = "success" | "error" | "mail";

interface HeaderProps {
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  status?: AuthStatus;
}

export const AuthHeader: React.FC<HeaderProps> = ({
  title,
  subtitle,
  status,
}) => {
  let icon = null;
  if (status === "success") icon = <IconSuccess size={28} />;
  if (status === "error") icon = <IconError size={28} />;
  if (status === "mail") icon = <IconMail size={28} />;
  return (
    <div className="login-header">
      <SeatsurfingAppLogo />
      {icon && (
        <div className={`login-status login-status-${status}`}>{icon}</div>
      )}
      {title && <h1 className="login-title">{title}</h1>}
      {subtitle && <p className="login-subtitle">{subtitle}</p>}
    </div>
  );
};

interface Props extends HeaderProps {
  children?: React.ReactNode;
  wide?: boolean;
}

const AuthLayout: React.FC<Props> = ({ children, wide, ...header }) => {
  return (
    <div className="container-signin login-page">
      <div className={`login-card${wide ? " login-card-wide" : ""}`}>
        <AuthHeader {...header} />
        {children}
      </div>
      <CopyrightFooter />
    </div>
  );
};

export default AuthLayout;
