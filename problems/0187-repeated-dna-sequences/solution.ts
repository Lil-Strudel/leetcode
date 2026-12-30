function findRepeatedDnaSequences(s: string): string[] {
  const values = new Map<string, number>();

  for (let startNumber = 0; startNumber < s.length - 9; startNumber++) {
    const substring = s.substring(startNumber, startNumber + 10);

    if (values.has(substring)) {
      values.set(substring, 2);
    } else {
      values.set(substring, 1);
    }
  }

  const iterator = values.entries();

  const result: string[] = [];
  for (const [key, value] of iterator) {
    if (value === 2) {
      result.push(key);
    }
  }

  return result;
}
