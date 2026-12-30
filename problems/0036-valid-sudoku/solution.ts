function hasDuplicate(arr: string[]): boolean {
  const set = new Set<string>();
  for (const item of arr) {
    if (item === ".") {
      continue;
    }
    if (set.has(item)) {
      return true;
    }
    set.add(item);
  }

  return false;
}

// TODO: Make this not stupid
function splitIntoBoxes(board: string[][]): string[][] {
  // prettier-ignore
  const box1 = [
    board[0][0], board[0][1], board[0][2],
    board[1][0], board[1][1], board[1][2],
    board[2][0], board[2][1], board[2][2],
  ];

  // prettier-ignore
  const box2 = [
    board[0][3], board[0][4], board[0][5],
    board[1][3], board[1][4], board[1][5],
    board[2][3], board[2][4], board[2][5],
  ];

  // prettier-ignore
  const box3 = [
    board[0][6], board[0][7], board[0][8],
    board[1][6], board[1][7], board[1][8],
    board[2][6], board[2][7], board[2][8],
  ];

  // prettier-ignore
  const box4 = [
    board[3][0], board[3][1], board[3][2],
    board[4][0], board[4][1], board[4][2],
    board[5][0], board[5][1], board[5][2],
  ];

  // prettier-ignore
  const box5 = [
    board[3][3], board[3][4], board[3][5],
    board[4][3], board[4][4], board[4][5],
    board[5][3], board[5][4], board[5][5],
  ];

  // prettier-ignore
  const box6 = [
    board[3][6], board[3][7], board[3][8],
    board[4][6], board[4][7], board[4][8],
    board[5][6], board[5][7], board[5][8],
  ];

  // prettier-ignore
  const box7 = [
    board[6][0], board[6][1], board[6][2],
    board[7][0], board[7][1], board[7][2],
    board[8][0], board[8][1], board[8][2],
  ];

  // prettier-ignore
  const box8 = [
    board[6][3], board[6][4], board[6][5],
    board[7][3], board[7][4], board[7][5],
    board[8][3], board[8][4], board[8][5],
  ];

  // prettier-ignore
  const box9 = [
    board[6][6], board[6][7], board[6][8],
    board[7][6], board[7][7], board[7][8],
    board[8][6], board[8][7], board[8][8],
  ];

  return [box1, box2, box3, box4, box5, box6, box7, box8, box9];
}

function isValidSudoku(board: string[][]): boolean {
  const rows = board;
  const columns = board.map((_, i) => board.map((row) => row[i]));
  const boxes = splitIntoBoxes(board);

  for (const row of rows) {
    if (hasDuplicate(row)) {
      return false;
    }
  }

  for (const column of columns) {
    if (hasDuplicate(column)) {
      return false;
    }
  }

  for (const box of boxes) {
    if (hasDuplicate(box)) {
      return false;
    }
  }

  return true;
}
