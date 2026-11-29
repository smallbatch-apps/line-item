import type { ReactNode, TdHTMLAttributes, ThHTMLAttributes } from "react";

export function Table({ children }: { children: ReactNode }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse">{children}</table>
    </div>
  );
}

export function Th({ className = "", ...props }: ThHTMLAttributes<HTMLTableCellElement>) {
  return <th className={`border-b border-line px-4 py-2.5 text-left text-xs font-semibold whitespace-nowrap text-muted first:pl-6 last:pr-6 ${className}`} {...props} />;
}

export function Td({ className = "", ...props }: TdHTMLAttributes<HTMLTableCellElement>) {
  return <td className={`border-b border-line-row px-4 py-3.5 text-sm whitespace-nowrap first:pl-6 last:pr-6 ${className}`} {...props} />;
}
