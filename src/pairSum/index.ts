export function pairSum(numbers: Array<number>, target: number): Array<number> {
  // value: index
  // const previousNums: Record<number, number> = {};
  const previousNums = new Map<number, number>();

  for (let i = 0; i < numbers.length; i++) {
    const num = numbers[i];
    if (num) {
      const sub = target - num;

      const match = previousNums.get(sub);
      if (match) {
        return [match, i];
      }

      previousNums.set(num, i);
    }
  }

  return [];
}
