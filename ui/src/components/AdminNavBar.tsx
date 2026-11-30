import React from "react";
import { Nav, Form } from "react-bootstrap";
import { NextRouter } from "next/router";
import Link from "next/link";
import { TranslationFunc, withTranslation } from "./withTranslation";
import withReadyRouter from "./withReadyRouter";
import ThemeSelector from "./ThemeSelector";
import LanguageSelector from "./LanguageSelector";
import LogoutButton from "./LogoutButton";

interface State {
  search: string;
  redirect: string | null;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class AdminNavBar extends React.Component<Props, State> {
  constructor(props: any) {
    super(props);
    this.state = {
      search: "",
      redirect: null,
    };
  }

  submitSearchForm = (e: any) => {
    e.preventDefault();
    window.sessionStorage.setItem("searchKeyword", this.state.search);
    this.setState({
      redirect: "/admin/search/" + window.encodeURIComponent(this.state.search),
    });
  };

  componentDidMount = () => {
    const isSearchPage = window.location.href.indexOf("/admin/search/") > -1;
    const keyword = window.sessionStorage.getItem("searchKeyword");
    if (isSearchPage && keyword) {
      this.setState({ search: keyword });
    } else {
      window.sessionStorage.removeItem("searchKeyword");
    }
  };

  render() {
    if (this.state.redirect != null) {
      const target = this.state.redirect;
      this.setState({ redirect: null });
      this.props.router.push(target);
      return <></>;
    }

    return (
      <Nav className="admin-navbar navbar navbar-dark sticky-top bg-dark flex-nowrap p-0 shadow">
        <Link
          className="navbar-brand col-1 col-md-3 col-lg-2 me-0 px-3"
          href="/admin/dashboard"
        >
          <img
            src="/ui/seatsurfing_white.svg"
            alt="Seatsurfing"
            className="d-none d-md-block"
          />
          <img
            src="/ui/seatsurfing_white_logo.svg"
            alt="Seatsurfing"
            className="d-block d-md-none"
          />
        </Link>
        <Form onSubmit={this.submitSearchForm} className="w-100">
          <Form.Control
            type="text"
            data-bs-theme="light"
            className="form-control form-control-dark w-100"
            placeholder={this.props.t("search")}
            aria-label={this.props.t("search")}
            value={this.state.search}
            onChange={(e: any) => this.setState({ search: e.target.value })}
            required={true}
            maxLength={64}
          />
        </Form>
        <ul className="navbar-nav flex-row align-items-center gap-3 px-3">
          <ThemeSelector inNavbar={true} iconOnly={true} align="end" />
          <LanguageSelector inNavbar={true} iconOnly={true} align="end" />
          <li className="nav-item text-nowrap">
            <LogoutButton />
          </li>
        </ul>
      </Nav>
    );
  }
}

export default withTranslation(withReadyRouter(AdminNavBar as any));
