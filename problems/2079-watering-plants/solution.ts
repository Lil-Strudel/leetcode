function wateringPlants(plants: number[], capacity: number): number {
  let steps = 0;
  let water = capacity;
  let pos = -1;
  let latestWatered: null | number = null;

  let done = false;
  while (!done) {
    if (latestWatered !== null && pos === -1) {
      pos = latestWatered;
      steps = steps + pos + 1;
    }

    if (pos + 1 === plants.length) {
      done = true;
      break;
    }

    if (water >= plants[pos + 1]) {
      pos = pos + 1;
      steps = steps + 1;
      water = water - plants[pos];
      latestWatered = pos;
    } else {
      steps = steps + pos + 1;
      pos = -1;
      water = capacity;
    }
  }

  return steps;
}
