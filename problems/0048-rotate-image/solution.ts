/**
 Do not return anything, modify matrix in-place instead.
 */
function rotate(matrix: number[][]): void {
  const cornerCount = Math.ceil(matrix.length / 2);
  const edgeIndex = matrix.length - 1;

  const hasCenter = matrix.length % 2 == 1;
  const yRowsToLoop = hasCenter ? cornerCount - 1 : cornerCount;

  for (let x1 = 0; x1 < cornerCount; x1++) {
    for (let y1 = 0; y1 < yRowsToLoop; y1++) {
      const x2 = edgeIndex - y1;
      const y2 = x1;

      const x3 = edgeIndex - y2;
      const y3 = x2;

      const x4 = edgeIndex - y3;
      const y4 = x3;

      [matrix[y1][x1], matrix[y2][x2], matrix[y3][x3], matrix[y4][x4]] = [
        matrix[y4][x4],
        matrix[y1][x1],
        matrix[y2][x2],
        matrix[y3][x3],
      ];
    }
  }
}
