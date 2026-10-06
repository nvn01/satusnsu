import type { SVGProps } from "react";

export function chartLabelLines(label: string, maxWidth: number, fontSize: number, maxLines = 4): string[] {
  const capacity = Math.max(3, Math.floor(maxWidth / (fontSize * .6)));
  const lines: string[] = [];
  for (const word of label.trim().split(/\s+/)) {
    // Source titles and identifiers can also contain long unbroken words.
    for (let start = 0; start < word.length; start += capacity) {
      const fragment = word.slice(start, start + capacity);
      const last = lines.length - 1;
      if (last >= 0 && `${lines[last]} ${fragment}`.length <= capacity) lines[last] += ` ${fragment}`;
      else lines.push(fragment);
    }
  }
  if (lines.length > maxLines) return [...lines.slice(0, maxLines - 1), `${lines[maxLines - 1].slice(0, capacity - 1)}…`];
  return lines;
}

type Props = Omit<SVGProps<SVGTextElement>, "fontSize" | "x" | "y"> & { label: string; maxWidth: number; x: number; y: number; fontSize?: number; lineHeight?: number; maxLines?: number; centerY?: boolean };

export default function ChartLabel({ label, maxWidth, x, y, fontSize = 13, lineHeight = 18, maxLines = 4, centerY = false, ...props }: Props) {
  const lines = chartLabelLines(label, maxWidth, fontSize, maxLines);
  return <text {...props} x={x} y={centerY ? y - (lines.length - 1) * lineHeight / 2 : y} fontSize={fontSize} data-chart-label={label}>
    <title>{label}</title>{lines.map((line, index) => <tspan key={index} x={x} dy={index ? lineHeight : 0}>{line}</tspan>)}
  </text>;
}
