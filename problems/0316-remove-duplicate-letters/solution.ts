function getLetterCount(s: string): Record<string, number> {
  const letters: Record<string, number> = {};
  for (let i = 0; i < s.length; i++) {
    if (!letters[s[i]]) {
      letters[s[i]] = 1;
    } else {
      letters[s[i]] = letters[s[i]] + 1;
    }
  }

  return letters;
}

function getIndicies(s: string, letter: string) {
  const indices: number[] = [];
  for (let i = 0; i < s.length; i++) {
    if (s[i] === letter) indices.push(i);
  }

  return indices;
}

function allNumbersSmaller(a: number[], b: number[]): boolean {
  const minA = Math.min(...a);
  const maxB = Math.max(...b);

  return maxB < minA;
}

function removeDuplicateLetters(s: string): string {
  const letters = getLetterCount(s);
  const letterIndicies: { letter: string; indicies: number[] }[] = [];

  Object.keys(letters).forEach((letter) => {
    letterIndicies.push({ letter, indicies: getIndicies(s, letter) });
  });

  letterIndicies.sort((a, b) => {
    const letterA = a.letter;
    const letterB = b.letter;
    if (letterA < letterB) {
      return -1;
    }
    if (letterA > letterB) {
      return 1;
    }
    return 0;
  });

  let finalString = "";
  while (letterIndicies.length !== 0) {
    for (let i = 0; i < letterIndicies.length; i++) {
      const item = letterIndicies[i];

      let worseLetterForcedBefore = false;
      for (let j = i; j < letterIndicies.length; j++) {
        if (allNumbersSmaller(item.indicies, letterIndicies[j].indicies)) {
          worseLetterForcedBefore = true;
        }
      }

      if (!worseLetterForcedBefore) {
        finalString = finalString + item.letter;
        letterIndicies.splice(i, 1);

        letterIndicies.forEach((item2, index) => {
          const newIndicies = item2.indicies.filter(
            (index) => index > Math.min(...item.indicies),
          );
          letterIndicies[index].indicies = newIndicies;
        });

        break;
      }
    }
  }

  return finalString;
}
