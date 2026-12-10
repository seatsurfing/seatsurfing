import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  Card,
  Badge,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
  Check as IconCheck,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import SpaceAttribute from "@/types/SpaceAttribute";
import ConfirmModal from "@/components/ConfirmModal";
import AttributeTypeIcon, {
  attributeTypeLabelKey,
} from "@/components/AttributeTypeIcon";
import AjaxError from "@/util/AjaxError";
import ErrorText from "@/types/ErrorText";

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  wasCreated: boolean;
  error: boolean;
  errorText: string;
  label: string;
  type: number;
  spaceApplicable: boolean;
  locationApplicable: boolean;
  showDeleteConfirm: boolean;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

const TYPES = [
  SpaceAttribute.TYPE_INT,
  SpaceAttribute.TYPE_BOOL,
  SpaceAttribute.TYPE_STRING,
];

class EditAttribute extends React.Component<Props, State> {
  entity: SpaceAttribute = new SpaceAttribute();

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      wasCreated: false,
      error: false,
      errorText: "",
      label: "",
      type: SpaceAttribute.TYPE_INT,
      spaceApplicable: true,
      locationApplicable: false,
      showDeleteConfirm: false,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  loadData = async () => {
    const { id } = this.props.router.query;
    if (id && typeof id === "string" && id !== "add") {
      const e = await SpaceAttribute.get(id);
      this.entity = e;
      this.setState({
        label: e.label,
        type: Number(e.type),
        spaceApplicable: e.spaceApplicable,
        locationApplicable: e.locationApplicable,
      });
    }
    this.setState({ loading: false });
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    const isNew = !this.entity.id;
    this.setState({ error: false, saved: false, submitting: true });
    this.entity.label = this.state.label.trim();
    this.entity.type = Number(this.state.type);
    this.entity.spaceApplicable = this.state.spaceApplicable;
    this.entity.locationApplicable = this.state.locationApplicable;
    try {
      await this.entity.save();
      this.setState({ saved: true, wasCreated: isNew, submitting: false });
      if (isNew) {
        this.props.router.push(
          `/admin/attributes/${encodeURIComponent(this.entity.id)}`,
        );
      }
    } catch (e) {
      this.setState({
        error: true,
        submitting: false,
        errorText: this.getErrorText(e, "errorSave"),
      });
    }
  };

  onDelete = async () => {
    this.setState({ showDeleteConfirm: false });
    try {
      await this.entity.delete();
      this.props.router.push("/admin/attributes");
    } catch (e) {
      this.setState({
        error: true,
        errorText: this.getErrorText(e, "errorDelete"),
      });
    }
  };

  getErrorText = (e: unknown, fallbackKey: string): string => {
    const code = e instanceof AjaxError ? e.appErrorCode : 0;
    return code
      ? ErrorText.getTextForAppCode(code, this.props.t)
      : this.props.t(fallbackKey);
  };

  renderTypeOptions = () => {
    const t = this.props.t;
    return (
      <div
        className="admin-attribute-types"
        role="radiogroup"
        aria-label={t("type")}
      >
        {TYPES.map((type) => {
          const id = "attribute-type-" + type;
          const checked = this.state.type === type;
          return (
            <label
              key={type}
              htmlFor={id}
              className={
                "admin-attribute-type" +
                (checked ? " admin-attribute-type-checked" : "")
              }
            >
              <input
                type="radio"
                id={id}
                name="type"
                className="visually-hidden"
                value={type}
                checked={checked}
                onChange={() => this.setState({ type: type })}
              />
              <span className="admin-attributes-icon" aria-hidden={true}>
                <AttributeTypeIcon type={type} />
              </span>
              <span className="admin-attribute-type-label">
                {t(attributeTypeLabelKey(type))}
              </span>
            </label>
          );
        })}
      </div>
    );
  };

  renderApplicableSwitch = (
    id: string,
    label: string,
    checked: boolean,
    onChange: (checked: boolean) => void,
  ) => (
    <div className="admin-attribute-scope">
      <Form.Check
        type="switch"
        id={id}
        label={label}
        checked={checked}
        onChange={(e: any) => onChange(e.target.checked)}
      />
    </div>
  );

  renderSummary = () => {
    const t = this.props.t;
    const scopes = [
      this.state.locationApplicable ? t("areas") : null,
      this.state.spaceApplicable ? t("spaces") : null,
    ].filter((s) => s !== null);
    return (
      <Card className="admin-booking-card admin-booking-summary">
        <Card.Body>
          <div className="admin-attribute-summary-head">
            <span className="admin-attributes-icon" aria-hidden={true}>
              <AttributeTypeIcon type={this.state.type} />
            </span>
            <div className="admin-attributes-name-text">
              <div className="admin-booking-summary-date text-break">
                {this.state.label || t("addAttribute")}
              </div>
              <div className="admin-attributes-secondary">
                {t(attributeTypeLabelKey(this.state.type))}
              </div>
            </div>
          </div>
          <div className="admin-attribute-summary-scopes">
            <span className="admin-attributes-secondary">
              {t("applicableTo")}
            </span>
            {scopes.length === 0 ? (
              <span className="admin-attributes-secondary">–</span>
            ) : (
              <div className="admin-attributes-scopes">
                {scopes.map((s) => (
                  <Badge key={s} bg="primary-subtle" text="primary-emphasis">
                    {s}
                  </Badge>
                ))}
              </div>
            )}
          </div>
        </Card.Body>
      </Card>
    );
  };

  renderError = () => (
    <>
      {this.state.error && (
        <Alert
          variant="danger"
          dismissible
          onClose={() => this.setState({ error: false })}
        >
          {this.state.errorText}
        </Alert>
      )}
    </>
  );

  renderButtons = () => {
    const t = this.props.t;
    return (
      <>
        <Link
          href="/admin/attributes"
          className="btn btn-sm btn-outline-secondary"
        >
          <IconBack className="feather" /> {t("back")}
        </Link>
        {!this.state.loading && (
          <>
            {this.entity.id && (
              <Button
                className="btn-sm"
                variant="outline-danger"
                onClick={() => this.setState({ showDeleteConfirm: true })}
              >
                <IconDelete className="feather" /> {t("delete")}
              </Button>
            )}
            <Button
              className="btn-sm"
              variant="primary"
              type="submit"
              form="form"
              disabled={this.state.submitting}
            >
              <IconSave className="feather" /> {t("save")}
            </Button>
          </>
        )}
      </>
    );
  };

  render() {
    const t = this.props.t;
    const headline = this.entity.id ? this.entity.label : t("addAttribute");

    if (this.state.loading) {
      return (
        <FullLayout headline={t("attributes")} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        {this.renderError()}
        <Row className="g-3">
          <Col lg="8">
            <Form onSubmit={this.onSubmit} id="form">
              <Card className="admin-booking-card">
                <Card.Body>
                  <Form.Group>
                    <Form.Label htmlFor="label">{t("name")}</Form.Label>
                    <Form.Control
                      id="label"
                      type="text"
                      value={this.state.label}
                      onChange={(e: any) =>
                        this.setState({ label: e.target.value })
                      }
                      required={true}
                      pattern="\S(.*\S)?"
                      maxLength={256}
                      autoFocus={!this.entity.id}
                    />
                  </Form.Group>
                </Card.Body>
              </Card>
              <Card className="admin-booking-card">
                <Card.Body>
                  <h2 className="admin-attribute-card-title">{t("type")}</h2>
                  {this.renderTypeOptions()}
                </Card.Body>
              </Card>
              <Card className="admin-booking-card">
                <Card.Body>
                  <h2 className="admin-attribute-card-title">
                    {t("applicableTo")}
                  </h2>
                  {this.renderApplicableSwitch(
                    "check-locationApplicable",
                    t("areas"),
                    this.state.locationApplicable,
                    (checked) => this.setState({ locationApplicable: checked }),
                  )}
                  {this.renderApplicableSwitch(
                    "check-spaceApplicable",
                    t("spaces"),
                    this.state.spaceApplicable,
                    (checked) => this.setState({ spaceApplicable: checked }),
                  )}
                </Card.Body>
              </Card>
            </Form>
          </Col>
          <Col lg="4">{this.renderSummary()}</Col>
        </Row>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={t("confirmDeleteAttribute")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={this.onDelete}
        />
        <ToastContainer
          position="bottom-end"
          containerPosition="fixed"
          className="p-3"
        >
          <Toast
            show={this.state.saved}
            onClose={() => this.setState({ saved: false })}
            delay={3000}
            autohide
            bg="success"
          >
            <Toast.Body className="text-white d-flex align-items-center gap-2">
              <IconCheck className="feather" />
              {t(this.state.wasCreated ? "entryCreated" : "entryUpdated")}
            </Toast.Body>
          </Toast>
        </ToastContainer>
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(
    withPermission(
      EditAttribute as any,
      Permission.SpaceAttributes,
      PermissionLevel.Admin,
    ) as any,
  ),
);
