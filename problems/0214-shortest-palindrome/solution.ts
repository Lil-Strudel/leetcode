function isPalindrome(s: string) {
  if (s.length <= 1) return true;

  return false;
}

function isPalindromeCandidate(s: string, i: number) {
  let isCandidate = true;
  for (
    let distance = 1;
    distance <= Math.min(i, s.length - 1 - i);
    distance++
  ) {
    const charBefore = s.charAt(i - distance);
    const charAfter = s.charAt(i + distance);

    if (charBefore !== charAfter) {
      isCandidate = false;
      break;
    }
  }
  return isCandidate;
}

function isNewCloserToCenter(
  oldIndex: number,
  newIndex: number,
  center: number,
) {
  const oldDistance = Math.abs(oldIndex - center);
  const newDistance = Math.abs(newIndex - center);

  if (newDistance < oldDistance) return true;

  return false;
}

function findCenterOfPalindrome(s: string) {
  const sCenter = s.length / 2;

  let indexOfPalindromeCenter = 0;
  let isSingleCandidate = s.charAt(0) !== s.charAt(1);

  for (let i = Math.floor((s.length - 1) / 2); i !== -1; i--) {
    const isIndexCloser = isNewCloserToCenter(
      indexOfPalindromeCenter,
      i,
      sCenter,
    );

    if (!isIndexCloser) continue;

    const isCandidate = isPalindromeCandidate(s, i);

    if (isCandidate) {
      indexOfPalindromeCenter = i;
      isSingleCandidate = true;
    }

    // Solving for double chars next to eachother :barf:
    if (i === (s.length - 1) / 2) continue;

    const thisChar = s.charAt(i);
    const nextChar = s.charAt(i + 1);

    if (thisChar !== nextChar) continue;

    const newS = s.substring(0, i) + s.substring(i + 1, s.length);

    if (i === newS.length - 1) continue;

    const isDoubleCandidate = isPalindromeCandidate(newS, i);

    if (isDoubleCandidate) {
      indexOfPalindromeCenter = i;
      isSingleCandidate = false;
    }
  }

  return [indexOfPalindromeCenter, isSingleCandidate] as const;
}

function shortestPalindrome(s: string): string {
  if (isPalindrome(s)) return s;

  const [center, isSingleCandidate] = findCenterOfPalindrome(s);

  const half = s.substring(center);
  const reversedHalf = half
    .split("")
    .reverse()
    .join("")
    .slice(0, isSingleCandidate ? -1 : -2);

  return reversedHalf + half;
}
