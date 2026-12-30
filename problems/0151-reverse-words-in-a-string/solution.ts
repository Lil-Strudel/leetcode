function reverseWords(s: string): string {
  const parts = s.split(" ");
  const filtered = parts.filter((part) => part !== "");
  const reverse = filtered.reverse();

  return reverse.join(" ");
}
