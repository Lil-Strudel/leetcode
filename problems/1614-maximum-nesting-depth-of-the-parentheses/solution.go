package solution

func maxDepth(s string) int {
    counter := 0
    max := 0
    for _, letter := range s {
        if letter == '(' {
            counter += 1
        }
        if letter == ')' {
            counter -= 1
        }
        if counter > max {
            max = counter
        }
    }

    return max
}
