import React from "react";
import { TranslationFunc, withTranslation } from "@/components/withTranslation";
import AuthLayout from "@/components/AuthLayout";

interface Props {
  t: TranslationFunc;
}

class Error404 extends React.Component<Props> {
  constructor(props: any) {
    super(props);
  }

  render() {
    return (
      <AuthLayout subtitle={<a href="/ui/">{this.props.t("error404")}</a>} />
    );
  }
}

export default withTranslation(Error404 as any);
