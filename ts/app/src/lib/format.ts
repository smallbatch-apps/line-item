// Costs arrive as integer pico-USD.
export function usd(pusd: number): string {
  const d = pusd / 1e12;
  return d >= 1 || d === 0 ? `$${d.toFixed(2)}` : `$${d.toFixed(4)}`;
}

export function dollars(cents: number): string {
  return `$${(cents / 100).toFixed(2)}`;
}

export function date(iso: string): string {
  return new Date(iso).toLocaleDateString("en", { day: "numeric", month: "short", year: "numeric" });
}
