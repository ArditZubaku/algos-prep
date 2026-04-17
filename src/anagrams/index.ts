export function anagram(s1: string, s2: string): boolean {
  return false;
}

export function charCount(s: string): Record<string, number> {
  const count: Record<string, number> = {};

  for (const ch of s) {
    if (!count[ch]) {
      count[ch] = 0;
    }

    count[ch]++;
  }

  return count;
}
