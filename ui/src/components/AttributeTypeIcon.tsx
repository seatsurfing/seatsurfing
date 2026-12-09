import React from "react";
import {
  Hash as IconNumber,
  ToggleRight as IconBoolean,
  Type as IconText,
} from "react-feather";
import SpaceAttribute from "@/types/SpaceAttribute";

export function attributeTypeLabelKey(type: number): string {
  switch (Number(type)) {
    case SpaceAttribute.TYPE_INT:
      return "number";
    case SpaceAttribute.TYPE_BOOL:
      return "boolean";
    default:
      return "text";
  }
}

export default function AttributeTypeIcon({ type }: { type: number }) {
  switch (Number(type)) {
    case SpaceAttribute.TYPE_INT:
      return <IconNumber className="feather" />;
    case SpaceAttribute.TYPE_BOOL:
      return <IconBoolean className="feather" />;
    default:
      return <IconText className="feather" />;
  }
}
