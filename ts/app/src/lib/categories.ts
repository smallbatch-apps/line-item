// Display names and colours for cost categories, in a stable order. The
// colours differ in lightness as well as hue so the bar reads without them.
export const categories: Record<string, { label: string; colour: string }> = {
  development: { label: "Development", colour: "bg-cat-development" },
  test_execution: { label: "Test execution", colour: "bg-cat-test" },
  exploration: { label: "Exploration", colour: "bg-cat-exploration" },
  planning: { label: "Planning / research", colour: "bg-cat-planning" },
  code_review: { label: "Code review", colour: "bg-cat-review" },
  lint: { label: "Lint", colour: "bg-cat-lint" },
};

export function category(name: string) {
  return categories[name] ?? { label: name.replaceAll("_", " "), colour: "bg-cat-lint" };
}
