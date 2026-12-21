import type { ReactNode } from "react";
import styles from "./workspace-layout.module.css";

export function WorkspaceHeading({ title, context, description, tools, compact = false }: {
  title: string;
  context: string;
  description?: string;
  tools?: ReactNode;
  compact?: boolean;
}) {
  return <header className={styles.heading} data-record-heading={compact || undefined}>
    <div className={styles.identity}>
      <p className={styles.context}>{context}</p>
      <h1>{title}</h1>
      {description && <p className={styles.description}>{description}</p>}
    </div>
    {tools && <div className={styles.headingTools}>{tools}</div>}
  </header>;
}

export function WorkspaceRegister({ title, count, countLabel, description, actions, filters, children, compactActions = false, hideTitle = false, inlineTools = false }: {
  title: string;
  count?: number;
  countLabel?: string;
  description?: string;
  actions?: ReactNode;
  filters?: ReactNode;
  children: ReactNode;
  compactActions?: boolean;
  hideTitle?: boolean;
  inlineTools?: boolean;
}) {
  return <section className={styles.register} aria-label={title} data-compact-actions={compactActions || undefined} data-page-heading={hideTitle || undefined}>
    <div className={inlineTools ? styles.registerToolbar : styles.registerHeading}>
      <div className={hideTitle ? styles.visuallyHidden : styles.identity}>
        <h2>{title}{count != null && <span className={styles.count}>{count.toLocaleString("id-ID")}{countLabel && <span className={styles.countLabel}>{countLabel}</span>}</span>}</h2>
        {description && <p className={styles.description}>{description}</p>}
      </div>
      {inlineTools && filters}
      {actions && <div className={styles.actions}>{actions}</div>}
    </div>
    {!inlineTools && filters && <div className={styles.filters}>{filters}</div>}
    <div className={styles.results}>{children}</div>
  </section>;
}
