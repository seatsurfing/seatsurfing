import React, { useRef, useState } from "react";
import { Button, Form, InputGroup } from "react-bootstrap";
import { useTranslation } from "next-export-i18n";
import MarkdownRenderer from "./MarkdownRenderer";

interface Props {
  id: string;
  value: string;
  placeholder?: string;
  rows?: number;
  maxLength?: number;
  singleLine?: boolean;
  disabled?: boolean;
  ariaLabel?: string;
  onChange: (value: string) => void;
}

const MarkdownTextarea: React.FC<Props> = ({
  id,
  value,
  placeholder,
  rows = 3,
  maxLength,
  singleLine = false,
  disabled = false,
  ariaLabel,
  onChange,
}) => {
  const { t } = useTranslation();
  const [preview, setPreview] = useState(false);
  const [height, setHeight] = useState<number | undefined>(undefined);
  const inputRef = useRef<HTMLInputElement & HTMLTextAreaElement>(null);
  const previewRef = useRef<HTMLDivElement>(null);

  const toggle = () => {
    const h = (preview ? previewRef.current : inputRef.current)?.offsetHeight;
    if (h && !singleLine) {
      setHeight(h);
    }
    setPreview(!preview);
  };

  const field = preview ? (
    <div
      id={id}
      ref={previewRef}
      aria-label={ariaLabel}
      aria-disabled={disabled}
      className={
        "form-control markdown-preview" +
        (singleLine ? " form-control-sm markdown-preview-single" : "")
      }
      style={
        singleLine
          ? undefined
          : height
            ? { height }
            : { minHeight: `${rows * 1.5 + 0.75}em` }
      }
    >
      {value.trim() ? (
        <MarkdownRenderer inline={singleLine}>{value}</MarkdownRenderer>
      ) : (
        <span className="text-muted">{placeholder}</span>
      )}
    </div>
  ) : (
    <Form.Control
      id={id}
      ref={inputRef}
      {...(singleLine
        ? { type: "text", size: "sm" as const }
        : { as: "textarea" as const, rows })}
      placeholder={placeholder}
      aria-label={ariaLabel}
      disabled={disabled}
      value={value}
      maxLength={maxLength}
      style={height ? { height } : undefined}
      onChange={(e: any) => onChange(e.target.value)}
    />
  );

  const button = (
    <Button
      variant="link"
      size="sm"
      className="markdown-textarea-toggle"
      aria-pressed={preview}
      onClick={toggle}
    >
      <span className={preview ? "invisible" : undefined}>{t("preview")}</span>
      <span className={preview ? undefined : "invisible"}>{t("edit")}</span>
    </Button>
  );

  if (singleLine) {
    return (
      <InputGroup size="sm" className="markdown-textarea-single">
        {field}
        {button}
      </InputGroup>
    );
  }
  return (
    <div className="markdown-textarea">
      {field}
      {button}
    </div>
  );
};

export default MarkdownTextarea;
