function verifyLegalPart(s: string): boolean {
  if (s[0] === "0" && s !== "0") return false;
  if (Number(s) > 255) return false;

  return true;
}

function restoreIpAddresses(s: string): string[] {
  const addresses: string[] = [];

  const len = s.length;
  if (len < 4 || len > 12) return addresses;

  for (let i = 3; i !== len; i++) {
    const part4 = s.slice(i, len);
    if (!verifyLegalPart(part4)) continue;

    for (let j = 2; j !== i; j++) {
      const part3 = s.slice(j, i);
      if (!verifyLegalPart(part3)) continue;

      for (let k = 1; k !== j; k++) {
        const part2 = s.slice(k, j);
        if (!verifyLegalPart(part2)) continue;

        const part1 = s.slice(0, k);
        if (!verifyLegalPart(part1)) continue;

        addresses.push([part1, part2, part3, part4].join("."));
      }
    }
  }

  return addresses;
}
