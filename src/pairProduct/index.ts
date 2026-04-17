export function pairProduct(
  numbers: Array<number>,
  target: number,
): Array<number> {
  const previousNums = new Map<number, number>();

  for (let i = 0; i < numbers.length; i++) {
    const num = numbers[i];
    if (num) {
      const res = target / num;

      const match = previousNums.get(res);
      if (match) {
        return [match, i];
      }

      previousNums.set(num, i);
    }
  }

  return [];
}
