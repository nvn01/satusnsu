"use client";

import type { ComponentProps } from "react";
import PostponementExplorer from "./PostponementExplorer";

export default function TurnaroundOverview(props: ComponentProps<typeof PostponementExplorer>) {
  return <PostponementExplorer {...props} />;
}
