function maxCount(banned: number[], n: number, maxSum: number): number {
  const used = new Set(banned);

  let sum = 0;
  let count = 0;
  for (let i = 1; i <= n; i++) {
    if (used.has(i)) continue;

    if (sum + i <= maxSum) {
      sum += i;
      count++;
      used.add(i);
    }
  }

  return count;
}
