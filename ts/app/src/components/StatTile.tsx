export function StatTile({ label, value, hero = false }: { label: string; value: string; hero?: boolean }) {
  const tone = hero ? "bg-hero text-white" : "border border-line bg-surface";
  return (
    <div className={`flex flex-col gap-2 rounded-xl p-5 ${tone}`}>
      <span className={`text-caption font-medium ${hero ? "text-hero-text" : "text-muted"}`}>{label}</span>
      <span className="num text-3xl font-medium">{value}</span>
    </div>
  );
}
