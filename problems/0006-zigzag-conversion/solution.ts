function convert(s: string, numRows: number): string {
  const rows: string[][] = [...Array(numRows)].map(() => []);

  let currentRow = 0;
  let isZagging = false;

  for (let i = 0; i < s.length; i++) {
    const currentLetter = s[i];
    rows[currentRow].push(currentLetter);

    if (isZagging && currentRow === 0) {
      isZagging = false;
    } else if (!isZagging && currentRow === numRows - 1) {
      isZagging = true;
    }

    const nextRow =  isZagging ? currentRow - 1 : currentRow + 1;

    currentRow = Math.max(Math.min(numRows - 1, nextRow), 0)
  }
  
  return rows.map((arr) => arr.join("")).join("");
}
