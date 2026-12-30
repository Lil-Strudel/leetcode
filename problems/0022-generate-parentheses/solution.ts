function generateParenthesis(n: number): string[] {
  const variants: string[] = [];

  function pickDigit(digits: number[], sum: number) {
    if (digits.length === n) {
      variants.push(candidateToString(digits));
      return;
    }

    const pos = digits.length + 1;
    const biggest = pos - sum;
    const smallest = pos === n ? n - sum : 0;

    for (let digit = smallest; digit <= biggest; digit++) {
      pickDigit([...digits, digit], sum + digit);
    }
  }

  pickDigit([], 0);
  return variants;
}

function candidateToString(digits: number[]): string {
  return digits.map((digit) => "(" + ")".repeat(digit)).join("");
}
