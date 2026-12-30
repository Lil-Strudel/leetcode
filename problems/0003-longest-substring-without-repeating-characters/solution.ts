function lengthOfLongestSubstring(s: string): number {
  let max = 0;
  for (let start = 0; start < s.length; start++) {
    for (let end = start + 1; end <= s.length; end++) {
      if (end - start <= max) continue;

      let sub = s.slice(start, end);
      let set = new Set(sub);
      if (sub.length === set.size) {
        max = Math.max(max, sub.length);
      } else {
        break;
      }
    }
  }

  return max;
}
