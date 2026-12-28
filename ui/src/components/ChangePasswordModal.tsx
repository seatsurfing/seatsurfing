import React from "react";
import { Alert, Button, Form, Modal } from "react-bootstrap";
import { TranslationFunc, withTranslation } from "./withTranslation";
import User from "@/types/User";
import { ResponseCode } from "@/types/ErrorText";
import AjaxError from "@/util/AjaxError";
import Validation from "@/util/Validation";

interface State {
  currentPassword: string;
  newPassword: string;
  submitting: boolean;
  currentPasswordInvalid: boolean;
  error: boolean;
}

interface Props {
  t: TranslationFunc;
  show: boolean;
  onHide: () => void;
  onSuccess: () => void;
}

class ChangePasswordModal extends React.Component<Props, State> {
  constructor(props: Props) {
    super(props);
    this.state = this.getInitialState();
  }

  getInitialState = (): State => ({
    currentPassword: "",
    newPassword: "",
    submitting: false,
    currentPasswordInvalid: false,
    error: false,
  });

  componentDidUpdate = (prevProps: Props) => {
    if (this.props.show !== prevProps.show) {
      this.setState(this.getInitialState());
    }
  };

  onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (this.state.submitting) {
      return;
    }
    this.setState({
      submitting: true,
      currentPasswordInvalid: false,
      error: false,
    });
    try {
      await User.changeOwnPassword(
        this.state.currentPassword,
        this.state.newPassword,
      );
      this.props.onSuccess();
    } catch (err) {
      const currentPasswordInvalid =
        AjaxError.getAppErrorCode(err as Error) ===
        ResponseCode.CurrentPasswordIncorrect;
      this.setState({
        submitting: false,
        currentPasswordInvalid,
        error: !currentPasswordInvalid,
      });
    }
  };

  render() {
    return (
      <Modal
        show={this.props.show}
        onHide={this.props.onHide}
        aria-labelledby="change-password-modal-title"
      >
        <Form onSubmit={this.onSubmit}>
          <Modal.Header closeButton={true}>
            <Modal.Title id="change-password-modal-title">
              {this.props.t("passwordChange")}
            </Modal.Title>
          </Modal.Header>
          <Modal.Body>
            {this.state.error && (
              <Alert variant="danger">{this.props.t("errorSave")}</Alert>
            )}
            <Form.Group className="mb-3">
              <Form.Label htmlFor="currentPassword">
                {this.props.t("currentPassword")}
              </Form.Label>
              <Form.Control
                id="currentPassword"
                type="password"
                autoComplete="current-password"
                autoFocus={true}
                required={true}
                maxLength={Validation.PASSWORD_MAX_LENGTH}
                value={this.state.currentPassword}
                onChange={(e: any) =>
                  this.setState({
                    currentPassword: e.target.value,
                    currentPasswordInvalid: false,
                  })
                }
                isInvalid={this.state.currentPasswordInvalid}
              />
              <Form.Control.Feedback type="invalid">
                {this.props.t("errorCurrentPasswordIncorrect")}
              </Form.Control.Feedback>
            </Form.Group>
            <Form.Group>
              <Form.Label htmlFor="newPassword">
                {this.props.t("newPassword")}
              </Form.Label>
              <Form.Control
                id="newPassword"
                type="password"
                autoComplete="new-password"
                required={true}
                minLength={Validation.PASSWORD_MIN_LENGTH}
                maxLength={Validation.PASSWORD_MAX_LENGTH}
                pattern={Validation.PASSWORD_PATTERN}
                title={this.props.t("passwordRequirements")}
                value={this.state.newPassword}
                onChange={(e: any) =>
                  this.setState({ newPassword: e.target.value })
                }
              />
              <Form.Text>{this.props.t("passwordRequirements")}</Form.Text>
            </Form.Group>
          </Modal.Body>
          <Modal.Footer>
            <Button variant="secondary" onClick={this.props.onHide}>
              {this.props.t("cancel")}
            </Button>
            <Button type="submit" disabled={this.state.submitting}>
              {this.props.t("passwordChange")}
            </Button>
          </Modal.Footer>
        </Form>
      </Modal>
    );
  }
}

export default withTranslation(ChangePasswordModal as any);
