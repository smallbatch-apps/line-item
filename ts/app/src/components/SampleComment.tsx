// The sign-in page's illustration of a cost comment. Sample data only.
const split = [
  { name: "Development", pct: 58, bar: "grow-58 bg-cat-development" },
  { name: "Tests", pct: 22, bar: "grow-22 bg-cat-test" },
  { name: "Planning", pct: 14, bar: "grow-14 bg-cat-planning" },
  { name: "Other", pct: 6, bar: "grow-6 bg-cat-lint" },
];

export function SampleComment() {
  return (
    <div className="flex flex-col gap-3 rounded-xl border border-hero-line bg-hero-card p-5 text-sm">
      <div className="flex justify-between text-hero-text">
        <span>PROJ-214 · In Progress → QA</span>
        <span className="num">line-item</span>
      </div>
      <div className="num text-2xl font-semibold">
        $31.40 <span className="font-sans text-sm font-normal text-hero-text">so far</span>
      </div>
      <div className="flex h-2 overflow-hidden rounded">
        {split.map((s) => (
          <div key={s.name} className={`basis-0 ${s.bar}`} />
        ))}
      </div>
      <div className="flex flex-wrap gap-4 text-caption text-hero-text">
        {split.map((s) => (
          <span key={s.name}>
            {s.name} {s.pct}%
          </span>
        ))}
      </div>
    </div>
  );
}
