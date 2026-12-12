import React from "react";
import {
  Form,
  Col,
  Row,
  Button,
  Alert,
  Card,
  Toast,
  ToastContainer,
} from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Loader as IconLoad,
  Check as IconCheck,
  X as IconCancel,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { Permission, PermissionLevel } from "@/types/Permission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import RuntimeConfig from "@/components/RuntimeConfig";
import Organization from "@/types/Organization";
import Ajax from "@/util/Ajax";
import Validation from "@/util/Validation";

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  error: boolean;
  name: string;
  firstname: string;
  lastname: string;
  email: string;
  language: string;
  verifyUuid: string;
  code: string;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

const LANGUAGES = ["de", "en"];

class EditOrg extends React.Component<Props, State> {
  entity: Organization = new Organization();

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      error: false,
      name: "",
      firstname: "",
      lastname: "",
      email: "",
      language: "de",
      verifyUuid: "",
      code: "",
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  loadData = async () => {
    const org = await Organization.get(RuntimeConfig.INFOS.organizationId);
    this.entity = org;
    this.setState({
      name: org.name,
      firstname: org.contactFirstname,
      lastname: org.contactLastname,
      email: org.contactEmail,
      language: org.language,
      loading: false,
    });
  };

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    this.setState({ error: false, saved: false, submitting: true });
    const persistedEmail = this.entity.contactEmail;
    this.entity.name = this.state.name;
    this.entity.language = this.state.language;
    this.entity.contactFirstname = this.state.firstname;
    this.entity.contactLastname = this.state.lastname;
    this.entity.contactEmail = this.state.email;
    try {
      const res = await Ajax.saveEntity(
        this.entity,
        this.entity.getBackendUrl(),
      );
      const verifyUuid = res.json?.verifyUuid || "";
      if (verifyUuid) {
        this.entity.contactEmail = persistedEmail;
      }
      this.setState({ saved: !verifyUuid, verifyUuid, code: "" });
    } catch {
      this.setState({ error: true });
    } finally {
      this.setState({ submitting: false });
    }
  };

  onSubmitVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    this.setState({ error: false, saved: false, submitting: true });
    try {
      await Ajax.postData(
        this.entity.getBackendUrl() +
          Ajax.path`${this.entity.id}/verifyemail/${this.state.verifyUuid}`,
        { code: this.state.code },
      );
      this.entity.contactEmail = this.state.email;
      this.setState({ saved: true, verifyUuid: "", code: "" });
    } catch {
      this.setState({ error: true });
    } finally {
      this.setState({ submitting: false });
    }
  };

  onCancelVerify = () => {
    this.setState({
      verifyUuid: "",
      code: "",
      error: false,
      email: this.entity.contactEmail,
    });
  };

  renderButtons = () => {
    const t = this.props.t;
    const backButton = (
      <Link
        href="/admin/settings/"
        className="btn btn-sm btn-outline-secondary"
      >
        <IconBack className="feather" /> {t("back")}
      </Link>
    );
    if (this.state.loading) {
      return backButton;
    }
    const submitIcon = this.state.submitting ? (
      <IconLoad className="feather loader" />
    ) : this.state.verifyUuid ? (
      <IconCheck className="feather" />
    ) : (
      <IconSave className="feather" />
    );
    return (
      <>
        {backButton}
        {this.state.verifyUuid && (
          <Button
            className="btn-sm"
            variant="outline-secondary"
            onClick={this.onCancelVerify}
            disabled={this.state.submitting}
          >
            <IconCancel className="feather" /> {t("cancel")}
          </Button>
        )}
        <Button
          className="btn-sm"
          variant="primary"
          type="submit"
          form={this.state.verifyUuid ? "formVerify" : "form"}
          disabled={this.state.submitting}
        >
          {submitIcon} {t(this.state.verifyUuid ? "verify" : "save")}
        </Button>
      </>
    );
  };

  renderField = (
    id: string,
    label: string,
    control: React.ReactNode,
    last = false,
  ) => (
    <Form.Group as={Row} className={last ? "" : "mb-3"}>
      <Form.Label column md="4" htmlFor={id}>
        {label}
      </Form.Label>
      <Col md="8">{control}</Col>
    </Form.Group>
  );

  renderEditForm = () => {
    const t = this.props.t;
    return (
      <Form onSubmit={this.onSubmit} id="form">
        <Card className="settings-card mb-4">
          <Card.Header className="settings-card-header">
            <span>{t("org")}</span>
          </Card.Header>
          <Card.Body>
            {this.renderField(
              "org-name",
              t("name"),
              <Form.Control
                id="org-name"
                type="text"
                value={this.state.name}
                onChange={(e) => this.setState({ name: e.target.value })}
                required={true}
                minLength={2}
                maxLength={64}
                autoFocus={true}
              />,
            )}
            {this.renderField(
              "org-language",
              t("language"),
              <Form.Select
                id="org-language"
                value={this.state.language}
                onChange={(e) => this.setState({ language: e.target.value })}
                required={true}
              >
                {LANGUAGES.map((lc) => (
                  <option key={lc} value={lc}>
                    {t("language-" + lc)}
                  </option>
                ))}
              </Form.Select>,
              true,
            )}
          </Card.Body>
        </Card>
        <Card className="settings-card mb-4">
          <Card.Header className="settings-card-header">
            <span>{t("primaryContact")}</span>
          </Card.Header>
          <Card.Body>
            {this.renderField(
              "org-firstname",
              t("firstname"),
              <Form.Control
                id="org-firstname"
                type="text"
                value={this.state.firstname}
                onChange={(e) => this.setState({ firstname: e.target.value })}
                required={true}
                minLength={2}
                maxLength={64}
                pattern={Validation.HUMAN_NAME_PATTERN}
                title={t("nameRequirements")}
              />,
            )}
            {this.renderField(
              "org-lastname",
              t("lastname"),
              <Form.Control
                id="org-lastname"
                type="text"
                value={this.state.lastname}
                onChange={(e) => this.setState({ lastname: e.target.value })}
                required={true}
                minLength={2}
                maxLength={64}
                pattern={Validation.HUMAN_NAME_PATTERN}
                title={t("nameRequirements")}
              />,
            )}
            {this.renderField(
              "org-email",
              t("emailAddress"),
              <Form.Control
                id="org-email"
                type="email"
                value={this.state.email}
                onChange={(e) => this.setState({ email: e.target.value })}
                required={true}
                pattern={Validation.EMAIL_PATTERN}
              />,
              true,
            )}
          </Card.Body>
        </Card>
      </Form>
    );
  };

  renderVerifyForm = () => {
    const t = this.props.t;
    return (
      <Form onSubmit={this.onSubmitVerify} id="formVerify">
        <Card className="settings-card mb-4">
          <Card.Header className="settings-card-header">
            <span>{t("verification")}</span>
          </Card.Header>
          <Card.Body>
            <p className="text-body-secondary">{t("verifyEmailHint")}</p>
            {this.renderField(
              "org-verify-code",
              t("code"),
              <Form.Control
                id="org-verify-code"
                type="text"
                inputMode="numeric"
                autoComplete="one-time-code"
                minLength={6}
                maxLength={6}
                value={this.state.code}
                onChange={(e) => this.setState({ code: e.target.value })}
                required={true}
                autoFocus={true}
              />,
              true,
            )}
          </Card.Body>
        </Card>
      </Form>
    );
  };

  render() {
    const t = this.props.t;
    const headline = t("editOrg");

    if (this.state.loading) {
      return (
        <FullLayout headline={headline} buttons={this.renderButtons()}>
          <Loading />
        </FullLayout>
      );
    }

    return (
      <FullLayout headline={headline} buttons={this.renderButtons()}>
        <Row>
          <Col xl="8">
            {this.state.error && (
              <Alert variant="danger">{t("errorSave")}</Alert>
            )}
            {this.state.verifyUuid
              ? this.renderVerifyForm()
              : this.renderEditForm()}
          </Col>
        </Row>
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
              {t("entryUpdated")}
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
      EditOrg as any,
      Permission.OrgSettings,
      PermissionLevel.Admin,
    ) as any,
  ),
);
