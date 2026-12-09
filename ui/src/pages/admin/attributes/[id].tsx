import React from "react";
import { Form, Col, Row, Button, Alert } from "react-bootstrap";
import {
  ChevronLeft as IconBack,
  Save as IconSave,
  Trash2 as IconDelete,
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
import ErrorText from "@/types/ErrorText";
import AjaxError from "@/util/AjaxError";

interface State {
  loading: boolean;
  submitting: boolean;
  saved: boolean;
  error: string;
  goBack: boolean;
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

class EditAttribute extends React.Component<Props, State> {
  entity: SpaceAttribute = new SpaceAttribute();

  constructor(props: any) {
    super(props);
    this.state = {
      loading: true,
      submitting: false,
      saved: false,
      error: "",
      goBack: false,
      label: "",
      type: 1,
      spaceApplicable: false,
      locationApplicable: false,
      showDeleteConfirm: false,
    };
  }

  componentDidMount = () => {
    this.loadData();
  };

  loadData = () => {
    const { id } = this.props.router.query;
    if (id && typeof id === "string" && id !== "add") {
      SpaceAttribute.get(id).then((e) => {
        this.entity = e;
        this.setState({
          label: e.label,
          type: Number(e.type),
          spaceApplicable: e.spaceApplicable,
          locationApplicable: e.locationApplicable,
          loading: false,
        });
      });
    } else {
      this.setState({ loading: false });
    }
  };

  onSubmit = async (e: any) => {
    e.preventDefault();
    const form = e.currentTarget;
    const label = this.state.label.trim();
    if (!label) {
      this.setState({ label: "" }, () => form.reportValidity());
      return;
    }
    this.setState({
      label: label,
      error: "",
      saved: false,
    });
    this.entity.label = label;
    this.entity.type = Number(this.state.type);
    this.entity.spaceApplicable = this.state.spaceApplicable;
    this.entity.locationApplicable = this.state.locationApplicable;
    try {
      await this.entity.save();
      this.props.router.push("/admin/attributes/" + this.entity.id);
      this.setState({ saved: true });
    } catch (err) {
      const code = err instanceof AjaxError ? err.appErrorCode : 0;
      this.setState({
        error: code
          ? ErrorText.getTextForAppCode(code, this.props.t)
          : this.props.t("errorSave"),
      });
    }
  };

  deleteItem = () => {
    this.setState({ showDeleteConfirm: true });
  };

  render() {
    if (this.state.goBack) {
      this.props.router.push("/admin/attributes");
      return <></>;
    }

    const backButton = (
      <Link
        href="/admin/attributes"
        className="btn btn-sm btn-outline-secondary"
      >
        <IconBack className="feather" /> {this.props.t("back")}
      </Link>
    );
    let buttons = backButton;

    if (this.state.loading) {
      return (
        <FullLayout headline={this.props.t("editAttribute")} buttons={buttons}>
          <Loading />
        </FullLayout>
      );
    }

    let hint = <></>;
    if (this.state.saved) {
      hint = <Alert variant="success">{this.props.t("entryUpdated")}</Alert>;
    } else if (this.state.error) {
      hint = <Alert variant="danger">{this.state.error}</Alert>;
    }

    const buttonDelete = (
      <Button
        className="btn-sm"
        variant="outline-secondary"
        onClick={this.deleteItem}
        disabled={false}
      >
        <IconDelete className="feather" /> {this.props.t("delete")}
      </Button>
    );
    const buttonSave = (
      <Button
        className="btn-sm"
        variant="outline-secondary"
        type="submit"
        form="form"
      >
        <IconSave className="feather" /> {this.props.t("save")}
      </Button>
    );
    if (this.entity.id) {
      buttons = (
        <>
          {backButton} {buttonDelete} {buttonSave}
        </>
      );
    } else {
      buttons = (
        <>
          {backButton} {buttonSave}
        </>
      );
    }

    return (
      <FullLayout headline={this.props.t("editAttribute")} buttons={buttons}>
        <Form onSubmit={this.onSubmit} id="form">
          {hint}
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("name")}
            </Form.Label>
            <Col sm="4">
              <Form.Control
                type="text"
                value={this.state.label}
                onChange={(e: any) => this.setState({ label: e.target.value })}
                onBlur={() => this.setState({ label: this.state.label.trim() })}
                required={true}
                autoFocus={true}
              />
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("type")}
            </Form.Label>
            <Col sm="4">
              <Form.Select
                value={this.state.type}
                onChange={(e: any) => this.setState({ type: e.target.value })}
              >
                <option value="1">{this.props.t("number")}</option>
                <option value="2">{this.props.t("boolean")}</option>
                <option value="3">{this.props.t("text")}</option>
              </Form.Select>
            </Col>
          </Form.Group>
          <Form.Group as={Row}>
            <Form.Label column sm="2">
              {this.props.t("applicableTo")}
            </Form.Label>
            <Col sm="4">
              <Form.Check
                type="checkbox"
                id="check-locationApplicable"
                label={this.props.t("areas")}
                checked={this.state.locationApplicable}
                onChange={(e: any) =>
                  this.setState({ locationApplicable: e.target.checked })
                }
              />
              <Form.Check
                type="checkbox"
                id="check-spaceApplicable"
                label={this.props.t("spaces")}
                checked={this.state.spaceApplicable}
                onChange={(e: any) =>
                  this.setState({ spaceApplicable: e.target.checked })
                }
              />
            </Col>
          </Form.Group>
        </Form>
        <ConfirmModal
          show={this.state.showDeleteConfirm}
          message={this.props.t("confirmDeleteAttribute")}
          onCancel={() => this.setState({ showDeleteConfirm: false })}
          onConfirm={() => {
            this.setState({ showDeleteConfirm: false });
            this.entity.delete().then(() => {
              this.setState({ goBack: true });
            });
          }}
        />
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
