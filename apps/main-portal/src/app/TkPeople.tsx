"use client";

import { tkPeople, visibleGroups, type WidgetGroup } from "../lib/dashboard-layout";
import DashboardSettings, { WidgetTile } from "./DashboardSettings";
import { usePortalAccount } from "./PortalAccount";
import styles from "./executive-dashboard.module.css";

export function TkPeopleCards({ group }: { group: WidgetGroup }) {
  return <div className={styles.grid}>
    {group.items.map(item => <WidgetTile id={item.id} key={item.id}>
      <article className={styles.chart} data-chart={"tk-" + item.id} data-visual-type="empty">
        <h3>{item.label}</h3>
        <p className={styles.noData}>Data TK belum tersedia</p>
      </article>
    </WidgetTile>)}
  </div>;
}

const area = "view.qms.human-resources";
const groups = [tkPeople];
export function TkPeoplePage() {
  const { user } = usePortalAccount();
  const [visible] = visibleGroups(groups, user?.dashboard?.panels ?? {}, area);
  return <section className={styles.page} aria-label="Human Resources SNSU TK">
    <DashboardSettings area={area} groups={groups} title="Komposisi SDM">
      {visible && <TkPeopleCards group={visible} />}
    </DashboardSettings>
  </section>;
}
