function findTheWinner(n: number, k: number): number {
    let result = 0;

    for (let i = 2; i <= n; i++){
        result = (result + k) % i;
    }

    return result + 1;
}
