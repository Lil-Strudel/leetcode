# leetcode

My LeetCode solutions in TypeScript and Go, and `lc`, the terminal app I solve them with.

## Build

Needs Go, Node 24 or newer, and `wl-clipboard` for clipboard support on Wayland.

    make

This puts `lc` in the repo root.

## Use

- `./lc` browses problems. Open one and its cases rerun whenever a file is saved.
- `./lc new` adds a problem. Copy the whole problem page, pick TypeScript, Go or both, then copy the
  starter code for each. It opens as soon as it has everything.
- `./lc import` adds many solved problems in a row. Copy a page, then its solutions, then the next page.
- `./lc run 61` runs one problem's cases once.

`lc` makes no requests to LeetCode. Everything goes through the clipboard.

## Cases

Both languages share `cases.txt`: one argument per line, then the expected value. A blank line
separates cases, and several `=>` lines mean any of them is accepted.

    [2,7,11,15]
    9
    => [0,1]
