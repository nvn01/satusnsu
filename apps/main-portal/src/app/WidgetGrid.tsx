"use client";

import { Children, isValidElement, type ReactElement } from "react";
import { arrange, type Panel } from "../lib/dashboard-layout";
import { usePortalAccount } from "./PortalAccount";
import DashboardSettings, { WidgetTile } from "./DashboardSettings";

type Slot = ReactElement<{ title: string; chart: string }> | false | null;

export function useWidgetPanel(area: string): Panel | undefined {
  const { user } = usePortalAccount();
  return user?.profile === "mrb" || user?.profile === "tk" ? user.dashboard?.panels[area] : undefined;
}

// Each direct child supplies its own display title and stable chart ID.
// Shared notes, scope controls and evidence belong outside this grid.
export default function WidgetGrid({ area, className, children }: { area: string; className: string; children: Slot[] }) {
  const panel = useWidgetPanel(area);
  const cards = Children.toArray(children).flatMap(child =>
    isValidElement<{ title: string; chart: string }>(child)
      ? [{ id: child.props.chart, label: child.props.title, items: [], element: child }]
      : []);
  const visible = arrange(cards, panel, item => item.id);
  return <DashboardSettings groups={cards} area={area} flat>
    {visible.length > 0 && <div className={className}>{visible.map(item =>
      <WidgetTile key={item.id} id={item.id} wide={item.id === "terms"}>{item.element}</WidgetTile>)}</div>}
  </DashboardSettings>;
}
