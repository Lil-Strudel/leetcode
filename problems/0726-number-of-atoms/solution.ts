const getTypeofCharacter = (token: string | undefined) => {
  if (!token) {
    return "EOF";
  }

  if (token === "(" || token === ")") {
    return "parentheses";
  }

  if (!isNaN(Number(token))) {
    return "number";
  }

  if (token === token.toUpperCase()) {
    return "capital";
  }

  if (token === token.toLowerCase()) {
    return "lowercase";
  }

  throw new Error("Invalid Character");
};

function lexFormula(formula: string): string[] {
  const tokens: string[] = [];
  let buffer = "";
  for (let i = 0; i < formula.length; i++) {
    const currentChar = formula[i];
    const nextChar = formula?.[i + 1];

    const currentType = getTypeofCharacter(currentChar);

    if (currentType === "EOF") {
      break;
    }

    if (currentType === "parentheses") {
      tokens.push(currentChar);
      continue;
    }

    const nextType = getTypeofCharacter(nextChar);

    if (currentType === "number") {
      if (nextType === "number") {
        buffer += currentChar;
        continue;
      }

      tokens.push(buffer + currentChar);
      buffer = "";
      continue;
    }

    if (currentType === "capital") {
      if (buffer.length > 0) {
        tokens.push(buffer);
        buffer = "";
      }

      if (nextType === "lowercase") {
        buffer += currentChar;
        continue;
      }

      tokens.push(currentChar);
      continue;
    }

    if (currentType === "lowercase") {
      if (nextType === "lowercase") {
        buffer += currentChar;
        continue;
      }

      tokens.push(buffer + currentChar);
      buffer = "";
      continue;
    }
  }

  return tokens;
}

type GroupedTokenArray = (string | GroupedTokenArray)[];

function groupTokens(tokens: string[]) {
  const groupedTokens: GroupedTokenArray = [];
  for (let i = 0; i < tokens.length; i++) {
    const currentToken = tokens[i];

    if (currentToken === "(") {
      let openParanthesesCount = 1;
      let closingParanthesesCount = 0;
      let closingParanthesesIndex = -1;

      // Find the closing parantheses
      for (let j = i + 1; j < tokens.length; j++) {
        const searchingToken = tokens[j];
        if (searchingToken === "(") {
          openParanthesesCount++;
        }

        if (searchingToken === ")") {
          closingParanthesesCount++;
        }

        if (openParanthesesCount === closingParanthesesCount) {
          closingParanthesesIndex = j;
          break;
        }
      }

      if (closingParanthesesIndex === -1) {
        throw new Error("Invalid Formula");
      }

      const subTokens = tokens.slice(i + 1, closingParanthesesIndex);
      const subGroupedTokens = groupTokens(subTokens);

      groupedTokens.push(subGroupedTokens);
      i = closingParanthesesIndex;
    } else {
      groupedTokens.push(currentToken);
    }
  }
  return groupedTokens;
}

function doTheCount(groupedTokens: GroupedTokenArray) {
  const symbolCount: Record<string, number> = {};

  for (let i = 0; i < groupedTokens.length; i++) {
    const currentTokenGroup = groupedTokens[i];

    // Ignore numbers. They get handled by nextToken / count
    if (!isNaN(Number(currentTokenGroup))) {
      continue;
    }

    const nextToken = groupedTokens[i + 1];
    const count = !isNaN(Number(nextToken)) ? Number(nextToken) : 1;

    if (Array.isArray(currentTokenGroup)) {
      const subCount = doTheCount(currentTokenGroup);

      Object.entries(subCount).forEach(([key, value]) => {
        if (symbolCount[key]) {
          symbolCount[key] += value * count;
        } else {
          symbolCount[key] = value * count;
        }
      });

      continue;
    }

    if (symbolCount[currentTokenGroup]) {
      symbolCount[currentTokenGroup] += count;
    } else {
      symbolCount[currentTokenGroup] = count;
    }
  }
  return symbolCount;
}

function countOfAtoms(formula: string): string {
  const tokens = lexFormula(formula);

  const groupedTokens = groupTokens(tokens);

  const count = doTheCount(groupedTokens);

  const keys = Object.keys(count).sort();
  const result = keys.reduce(
    (acc, key) => `${acc}${key}${count[key] > 1 ? count[key] : ""}`,
    "",
  );

  return result;
}
