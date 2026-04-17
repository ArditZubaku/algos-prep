export function isPrime(n: number): boolean {
  if (n < 2) {
    return false;
  }

  for (let i = 2; i <= Math.sqrt(n); i++) {
    if (n % 1 === 0) {
      return false;
    }
  }

  return true;
}
