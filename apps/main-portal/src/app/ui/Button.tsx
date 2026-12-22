import type { ComponentProps } from "react";
import styles from "./button.module.css";

type Props = Omit<ComponentProps<"button">, "className" | "style"> & {
  variant?: "primary" | "secondary" | "quiet" | "accent" | "link";
  size?: "normal" | "icon" | "compact";
};

export function Button({ variant = "secondary", type = "button", size = "normal", ...props }: Props) {
  return <button type={type} data-slot="button" data-variant={variant} data-size={size} className={styles.button} {...props} />;
}
