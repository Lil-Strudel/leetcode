function sortColors(nums: number[]): void {

    const map = new Map()
    for (let i = 0; i < nums.length; i++) {
        const val = map.get(nums[i])
        if (!val) {
            map.set(nums[i], 1)
        } else {
            map.set(nums[i], val + 1)
        }

    }

    const items = Array.from(map.entries()).sort(([a], [b]) => a - b)

    let total = 0;
    for (let i = 0; i < nums.length; i++) {
        if (items[0][1] <= (i - total)) {
            total += items[0][1]
            items.shift()
        }
        nums[i] = items[0][0]
    }
}
