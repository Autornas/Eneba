export type Part = { text: string; match: boolean };

/**
 * Splits `name` into parts, marking what the search text matched, for the dropdown's bold text.
 *
 * Matching is case-insensitive and literal (no regex built from user input):
 * - the whole query where it occurs ("witcher 3" in "The Witcher 3: …");
 * - each word of 2+ characters where it occurs, because the search is typo-tolerant:
 *   "eldn ring" finds "Elden Ring" and only "Ring" is literally there, so only "Ring" is bold.
 *   Single letters are skipped, or "a" would bold half the name.
 * Overlapping matches are merged. Joining the parts' text always gives back `name`.
 */
export function highlightParts(name: string, query: string): Part[] {
  const hay = name.toLowerCase();
  const q = query.trim().toLowerCase().replace(/\s+/g, " ");
  const needles = [q, ...q.split(" ")].filter((n, i, all) => n.length >= 2 && all.indexOf(n) === i);

  const ranges: [number, number][] = [];
  for (const n of needles) {
    for (let at = hay.indexOf(n); at !== -1; at = hay.indexOf(n, at + n.length)) {
      ranges.push([at, at + n.length]);
    }
  }
  if (ranges.length === 0) return [{ text: name, match: false }];

  ranges.sort((a, b) => a[0] - b[0]);
  const merged: [number, number][] = [];
  for (const [start, end] of ranges) {
    const last = merged[merged.length - 1];
    if (last && start <= last[1]) last[1] = Math.max(last[1], end);
    else merged.push([start, end]);
  }

  const parts: Part[] = [];
  let pos = 0;
  for (const [start, end] of merged) {
    if (start > pos) parts.push({ text: name.slice(pos, start), match: false });
    parts.push({ text: name.slice(start, end), match: true });
    pos = end;
  }
  if (pos < name.length) parts.push({ text: name.slice(pos), match: false });
  return parts;
}
