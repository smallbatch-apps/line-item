// An illustration of a ticket's cost, clearly marked as a sample.
const split = [
  { name: "Development", amount: "$18.22", bar: "grow-58 bg-accent-on-dark", dot: "bg-accent-on-dark" },
  { name: "Testing", amount: "$6.91", bar: "grow-22 bg-tracker-on-dark", dot: "bg-tracker-on-dark" },
  { name: "Planning / research", amount: "$4.40", bar: "grow-14 bg-cat-planning", dot: "bg-cat-planning" },
  { name: "Code review", amount: "$1.87", bar: "grow-6 bg-on-dark", dot: "bg-on-dark" },
];

export function SampleCost() {
  return (
    <div className="flex min-w-0 grow basis-105 flex-col gap-4 rounded-panel border border-ink-panel-line bg-ink-panel p-6">
      <div className="flex flex-wrap justify-between gap-2 text-fine text-on-dark">
        <span>
          <span className="num">PROJ-214</span> · In Progress → QA
        </span>
        <span>Sample ticket</span>
      </div>
      <div className="num text-stat font-medium">
        $31.40 <span className="font-sans text-sm font-normal text-on-dark">so far</span>
      </div>
      <div role="img" aria-label="Development 58%, testing 22%, planning and research 14%, code review 6%" className="flex h-2.5 gap-0.5 overflow-hidden rounded-full">
        {split.map((s) => (
          <div key={s.name} className={`basis-0 ${s.bar}`} />
        ))}
      </div>
      <div className="grid grid-cols-2 gap-x-6 gap-y-2.5 text-sm">
        {split.map((s) => (
          <div key={s.name} className="flex justify-between gap-2">
            <span className="inline-flex items-center gap-2 text-on-dark-soft">
              <span aria-hidden="true" className={`size-2 flex-none rounded-xs ${s.dot}`} />
              {s.name}
            </span>
            <span className="num">{s.amount}</span>
          </div>
        ))}
      </div>
      <p className="text-xs text-fine-print">Sample. An update is posted each time the ticket moves, so it keeps a running cost history.</p>
    </div>
  );
}
