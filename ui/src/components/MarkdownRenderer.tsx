import React from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
import Validation from "@/util/Validation";

interface Props {
  children: string;
  inline?: boolean;
  relativeLinksSameTab?: boolean;
  /** Render links as plain text, e.g. when the output is nested inside another link */
  linksAsText?: boolean;
}

const MarkdownRenderer: React.FC<Props> = ({
  children,
  inline,
  relativeLinksSameTab = false,
  linksAsText = false,
}) => (
  <Markdown
    remarkPlugins={[remarkGfm]}
    skipHtml={true}
    components={{
      a: ({ href, children }) =>
        href && !linksAsText ? (
          !relativeLinksSameTab || !Validation.isRelativeUrl(href) ? (
            <a href={href} target="_blank" rel="noopener noreferrer">
              {children}
            </a>
          ) : (
            <a href={href}>{children}</a>
          )
        ) : (
          <>{children}</>
        ),
      img: () => null,
      ...(inline
        ? {
            p: ({ children }) => <>{children}</>,
            ul: ({ children }) => <>{children}</>,
            ol: ({ children }) => <>{children}</>,
            li: ({ children }) => <>{children} </>,
            h1: ({ children }) => <>{children} </>,
            h2: ({ children }) => <>{children} </>,
            h3: ({ children }) => <>{children} </>,
            h4: ({ children }) => <>{children} </>,
            h5: ({ children }) => <>{children} </>,
            h6: ({ children }) => <>{children} </>,
            blockquote: ({ children }) => <>{children}</>,
            pre: ({ children }) => <>{children} </>,
            table: ({ children }) => <>{children}</>,
            thead: ({ children }) => <>{children}</>,
            tbody: ({ children }) => <>{children}</>,
            tfoot: ({ children }) => <>{children}</>,
            tr: ({ children }) => <>{children} </>,
            th: ({ children }) => <>{children} </>,
            td: ({ children }) => <>{children} </>,
          }
        : {}),
    }}
  >
    {children}
  </Markdown>
);

export default MarkdownRenderer;
