export function maxValue(numbers: Array<number>) {
  let max = Number.MIN_VALUE;

  for (const num of numbers) {
    if (num > max) {
      max = num;
    }
  }

  return max;
}
