export function mostFreqChar(s: string): string | null {
  const count = charCount(s);

  let best: string | null = null;

  for (const ch of s) {
    if (best != null) {
      const n = count[ch];
      const m = count[best];
      if (n && m) {
        if (n > m) {
          best = ch;
        }
      }
    }
  }

  return best;
}

function charCount(s: string): Record<string, number> {
  const count: Record<string, number> = {};

  for (const ch of s) {
    if (!count[ch]) {
      count[ch] = 0;
    }

    count[ch]++;
  }

  return count;
}
