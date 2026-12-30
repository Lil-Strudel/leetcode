const lettermap = [
  ["a", "b", "c"],
  ["d", "e", "f"],
  ["g", "h", "i"],
  ["j", "k", "l"],
  ["m", "n", "o"],
  ["p", "q", "r", "s"],
  ["t", "u", "v"],
  ["w", "x", "y", "z"],
];
function letterCombinations(digits: string): string[] {
  const split = digits.split("");

  const lastNumber = split.pop();
  const lastNumberMap = lettermap[Number(lastNumber) - 2];

  split.reverse();

  let prevSufixi: string[] = lastNumberMap || [];

  split.forEach((number) => {
    const letters = lettermap[Number(number) - 2];

    const newSufixi: string[] = [];

    letters.forEach((letter) => {
      prevSufixi.forEach((sufix) => {
        newSufixi.push(`${letter}${sufix}`);
      });
    });

    prevSufixi = newSufixi;
  });

  return prevSufixi.sort();
}
