function isPalindromic(str: string): boolean {
  const reversed = str.split("").reverse().join("");
  return str === reversed;
}

function convertToBase(n: number, base: number): string {
  let result = "";
  while (n > 0) {
    result = (n % base) + result;
    n = Math.floor(n / base);
  }
  return result;
}

function isStrictlyPalindromic(n: number): boolean {
  let isPalindrome = true;

  for (let i = 2; i <= n - 2; i++) {
    const newBase = convertToBase(n, i);
    if (!isPalindromic(newBase)) {
      isPalindrome = false;
      break;
    }
  }

  return isPalindrome;
}
