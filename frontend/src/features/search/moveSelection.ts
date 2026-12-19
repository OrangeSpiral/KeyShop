// Which suggestion is selected after an arrow key: 1 for down, -1 for up.
// undefined means none, which is the search box itself, so moving past either
// end goes back to the text and then starts again from the other side.
export function moveSelection(
  slugs: string[],
  selected: string | undefined,
  step: 1 | -1,
): string | undefined {
  const stops = [undefined, ...slugs]
  const from = Math.max(stops.indexOf(selected), 0) // a suggestion that is gone counts as none
  return stops[(from + step + stops.length) % stops.length]
}
