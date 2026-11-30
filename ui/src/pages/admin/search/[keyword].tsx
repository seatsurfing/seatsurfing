import React from "react";
import { Badge, Card, ListGroup, Nav } from "react-bootstrap";
import {
  ChevronRight as IconChevron,
  Icon,
  Map as IconMap,
  MapPin as IconSpace,
  Search as IconSearch,
  User as IconUser,
  Users as IconGroup,
} from "react-feather";
import { NextRouter } from "next/router";
import FullLayout from "@/components/FullLayout";
import Loading from "@/components/Loading";
import Link from "next/link";
import withReadyRouter from "@/components/withReadyRouter";
import withPermission from "@/components/withPermission";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import MarkdownRenderer from "@/components/MarkdownRenderer";
import RuntimeConfig from "@/components/RuntimeConfig";
import { Permission, PermissionLevel } from "@/types/Permission";
import Search, { SearchOptions } from "@/types/Search";

import Navigation from "@/util/Navigation";
import RendererUtils from "@/util/RendererUtils";

type CategoryKey = "users" | "groups" | "areas" | "spaces";
type Filter = CategoryKey | "all";

interface ResultItem {
  id: string;
  title: string;
  subtitle: string;
  subtitleMarkdown?: boolean;
  link: string;
}

interface Category {
  key: CategoryKey;
  icon: Icon;
  items: ResultItem[];
}

interface State {
  loading: boolean;
  filter: Filter;
}

interface Props {
  router: NextRouter;
  t: TranslationFunc;
}

class SearchResult extends React.Component<Props, State> {
  data: Search;

  constructor(props: any) {
    super(props);
    this.data = new Search();
    this.state = {
      loading: true,
      filter: "all",
    };
  }

  componentDidMount = () => {
    this.loadItems();
  };

  componentDidUpdate = (prevProps: Props) => {
    const { keyword } = this.props.router.query;
    if (keyword !== prevProps.router.query["keyword"]) {
      this.setState({ loading: true, filter: "all" });
      this.loadItems();
    }
  };

  getKeyword = (): string => {
    const { keyword } = this.props.router.query;
    return typeof keyword === "string" ? keyword : "";
  };

  loadItems = async () => {
    const keyword = this.getKeyword();
    if (!keyword) {
      this.data = new Search();
      this.setState({ loading: false });
      return;
    }

    const options = new SearchOptions();
    options.includeUsers = true;
    options.includeLocations = true;
    options.includeSpaces = true;
    options.includeGroups = true;
    options.expandLocations = true;
    options.keyword = keyword;
    try {
      this.data = await Search.search(options);
    } catch {
      this.data = new Search();
    }
    this.setState({ loading: false });
  };

  // Mirrors the permission checks of the search endpoint
  // (server/router/search-router.go) so that only categories the user is
  // allowed to search are shown.
  getCategories = (): Category[] => {
    const categories: Category[] = [];
    if (
      RuntimeConfig.hasPermission(Permission.Users, PermissionLevel.Read) ||
      RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Write)
    ) {
      categories.push({
        key: "users",
        icon: IconUser,
        items: this.data.users.map((user) => {
          const fullname = RendererUtils.fullname(
            user.firstname,
            user.lastname,
          ).trim();
          return {
            id: user.id,
            title: fullname || user.email,
            subtitle: fullname ? user.email : "",
            link: Navigation.adminUserDetails(user.id),
          };
        }),
      });
    }
    if (RuntimeConfig.hasPermission(Permission.Groups, PermissionLevel.Read)) {
      categories.push({
        key: "groups",
        icon: IconGroup,
        items: this.data.groups.map((group) => ({
          id: group.id,
          title: group.name,
          subtitle: "",
          link: Navigation.adminGroupDetails(group.id),
        })),
      });
    }
    if (RuntimeConfig.hasPermission(Permission.Areas, PermissionLevel.Admin)) {
      categories.push({
        key: "areas",
        icon: IconMap,
        items: this.data.locations.map((location) => ({
          id: location.id,
          title: location.name,
          subtitle: location.description,
          subtitleMarkdown: true,
          link: Navigation.adminLocationDetails(location.id),
        })),
      });
      categories.push({
        key: "spaces",
        icon: IconSpace,
        items: this.data.spaces.map((space) => ({
          id: space.id,
          title: space.name,
          subtitle: space.location?.name ?? "",
          link: space.location
            ? Navigation.adminLocationDetails(space.location.id)
            : "",
        })),
      });
    }
    return categories;
  };

  highlight = (text: string): React.ReactNode => {
    const keyword = this.getKeyword().trim();
    if (!keyword || !text) {
      return text;
    }
    const escaped = keyword.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    const parts = text.split(new RegExp(`(${escaped})`, "gi"));
    return parts.map((part, i) =>
      part.toLowerCase() === keyword.toLowerCase() ? (
        <mark key={i} className="admin-search-mark">
          {part}
        </mark>
      ) : (
        <React.Fragment key={i}>{part}</React.Fragment>
      ),
    );
  };

  renderFilter = (categories: Category[], total: number) => {
    const options: { key: Filter; label: string; count: number }[] = [
      { key: "all", label: this.props.t("all"), count: total },
      ...categories.map((c) => ({
        key: c.key as Filter,
        label: this.props.t(c.key),
        count: c.items.length,
      })),
    ];
    return (
      <Nav
        variant="pills"
        className="admin-search-filter mb-4"
        activeKey={this.state.filter}
        onSelect={(key) => key && this.setState({ filter: key as Filter })}
        role="tablist"
      >
        {options.map((o) => (
          <Nav.Item key={o.key}>
            <Nav.Link
              eventKey={o.key}
              role="tab"
              aria-selected={this.state.filter === o.key}
              disabled={o.key !== "all" && o.count === 0}
            >
              {o.label}
              <Badge
                pill
                bg={this.state.filter === o.key ? "light" : "secondary"}
                text={this.state.filter === o.key ? "dark" : undefined}
                className="ms-2"
              >
                {o.count}
              </Badge>
            </Nav.Link>
          </Nav.Item>
        ))}
      </Nav>
    );
  };

  renderCategory = (category: Category) => {
    const CategoryIcon = category.icon;
    const title = this.props.t(category.key);
    return (
      <Card
        key={category.key}
        as="section"
        className="admin-search-section mb-4"
        aria-label={title}
      >
        <Card.Header className="d-flex align-items-center gap-2">
          <CategoryIcon className="feather" />
          <span className="fw-semibold">{title}</span>
          <Badge pill bg="secondary" className="ms-auto">
            {category.items.length}
          </Badge>
        </Card.Header>
        <ListGroup variant="flush">
          {category.items.length === 0 ? (
            <ListGroup.Item className="text-body-secondary">
              {this.props.t("noResults")}
            </ListGroup.Item>
          ) : (
            category.items.map((item) => (
              <ListGroup.Item
                key={item.id}
                action
                as={Link}
                href={item.link}
                className="admin-search-item d-flex align-items-center gap-3"
              >
                <span className="admin-search-icon" aria-hidden="true">
                  <CategoryIcon />
                </span>
                <span className="flex-grow-1 text-truncate">
                  <span className="d-block text-truncate fw-medium">
                    {this.highlight(item.title)}
                  </span>
                  {item.subtitle && (
                    <small className="d-block text-truncate text-body-secondary">
                      {item.subtitleMarkdown ? (
                        <MarkdownRenderer inline linksAsText>
                          {item.subtitle}
                        </MarkdownRenderer>
                      ) : (
                        this.highlight(item.subtitle)
                      )}
                    </small>
                  )}
                </span>
                <IconChevron
                  className="admin-search-chevron flex-shrink-0"
                  aria-hidden="true"
                />
              </ListGroup.Item>
            ))
          )}
        </ListGroup>
      </Card>
    );
  };

  renderEmptyState = () => (
    <div className="admin-search-empty text-center py-5">
      <span className="admin-search-empty-icon mb-3" aria-hidden="true">
        <IconSearch />
      </span>
      <h5 className="mb-2">{this.props.t("noResults")}</h5>
      <p className="text-body-secondary mb-0">
        {this.props.t("searchNoResultsHint")}
      </p>
    </div>
  );

  render() {
    const keyword = this.getKeyword();
    const headline = RendererUtils.decodeHtmlEntities(
      this.props.t("searchForX", { keyword }),
    );

    if (this.state.loading) {
      return (
        <FullLayout headline={headline}>
          <Loading />
        </FullLayout>
      );
    }

    const categories = this.getCategories();
    const total = categories.reduce((sum, c) => sum + c.items.length, 0);

    if (total === 0) {
      return (
        <FullLayout headline={headline}>
          <div className="admin-search">{this.renderEmptyState()}</div>
        </FullLayout>
      );
    }

    const visible =
      this.state.filter === "all"
        ? categories.filter((c) => c.items.length > 0)
        : categories.filter((c) => c.key === this.state.filter);

    return (
      <FullLayout headline={headline}>
        <div className="admin-search">
          {this.renderFilter(categories, total)}
          {visible.map((c) => this.renderCategory(c))}
        </div>
      </FullLayout>
    );
  }
}

export default withTranslation(
  withReadyRouter(withPermission(SearchResult as any) as any),
);
