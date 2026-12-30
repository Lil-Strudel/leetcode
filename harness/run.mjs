import { appendFileSync, readFileSync } from "node:fs"
import { registerHooks } from "node:module"
import { pathToFileURL } from "node:url"

const MAX_OUTPUT = 64 * 1024
const [, , solutionPath, entry] = process.argv
const cases = JSON.parse(readFileSync(0, "utf8"))
const source = readFileSync(solutionPath, "utf8")
const solutionUrl = pathToFileURL(solutionPath).href

globalThis.ListNode = class ListNode {
  constructor(val = 0, next = null) {
    this.val = val
    this.next = next
  }
}

globalThis.TreeNode = class TreeNode {
  constructor(val = 0, left = null, right = null) {
    this.val = val
    this.left = left
    this.right = right
  }
}

// LeetCode solutions don't export anything, and solution.ts must stay pasteable as is.
registerHooks({
  load(url, context, nextLoad) {
    if (url !== solutionUrl) return nextLoad(url, context)
    return {
      format: "module-typescript",
      source: `${source}\nexport { ${entry} as __entry }\n`,
      shortCircuit: true,
    }
  },
})

function closingIndex(text, open) {
  let depth = 0
  for (let i = open; i < text.length; i++) {
    if ("([{".includes(text[i])) depth++
    if (")]}".includes(text[i]) && --depth === 0) return i
  }
  return text.length
}

function splitTopLevel(text) {
  const parts = []
  let depth = 0
  let start = 0
  for (let i = 0; i < text.length; i++) {
    if ("([{<".includes(text[i])) depth++
    if (")]}".includes(text[i]) || (text[i] === ">" && text[i - 1] !== "=")) depth--
    if (text[i] === "," && depth === 0) {
      parts.push(text.slice(start, i))
      start = i + 1
    }
  }
  parts.push(text.slice(start))
  return parts.filter((part) => part.trim() !== "")
}

function signature(name, isMethod) {
  const pattern = isMethod
    ? new RegExp(`^[ \\t]+(?:(?:public|async)\\s+)*${name}\\s*\\(`, "m")
    : new RegExp(`(?:function\\s+${name}|${name}\\s*(?::[^=]+)?=\\s*(?:async\\s*)?(?:function\\s*\\w*)?)\\s*\\(`)
  const match = pattern.exec(source)
  if (!match) return { params: [], returns: "" }
  const open = match.index + match[0].length - 1
  const close = closingIndex(source, open)
  const params = splitTopLevel(source.slice(open + 1, close)).map((param) => param.split(/:(.*)/s)[1] ?? "")
  const returns = /^\s*:\s*([^{=]+)/.exec(source.slice(close + 1))?.[1].trim() ?? ""
  return { params, returns }
}

function buildList(values) {
  return values.reduceRight((next, val) => new ListNode(val, next), null)
}

function buildTree(values) {
  if (values.length === 0 || values[0] === null) return null
  const nodes = [new TreeNode(values[0])]
  for (let i = 1; i < values.length; i++) {
    if (values[i] === null) continue
    const node = new TreeNode(values[i])
    nodes[(i - 1) >> 1][i % 2 === 1 ? "left" : "right"] = node
    nodes.push(node)
  }
  return nodes[0]
}

function decode(raw, type = "") {
  const value = JSON.parse(raw)
  const build = type.includes("ListNode") ? buildList : type.includes("TreeNode") ? buildTree : null
  if (!build || value === null) return value
  return /\[\]|Array</.test(type) ? value.map(build) : build(value)
}

function listValues(head) {
  const seen = new Set()
  for (let node = head; node; node = node.next) {
    if (seen.has(node)) throw new Error("the returned list has a cycle")
    seen.add(node)
  }
  return [...seen].map((node) => node.val)
}

function treeValues(root) {
  const values = []
  const seen = new Set()
  const queue = [root]
  for (const node of queue) {
    values.push(node ? node.val : null)
    if (!node) continue
    if (seen.has(node)) throw new Error("the returned tree has a cycle")
    seen.add(node)
    queue.push(node.left, node.right)
  }
  while (values.at(-1) === null) values.pop()
  return values
}

function plain(value) {
  if (Array.isArray(value)) return value.map(plain)
  if (value && typeof value === "object") {
    if ("left" in value && "right" in value) return treeValues(value)
    if ("next" in value) return listValues(value)
  }
  return value ?? null
}

function encode(value, type = "") {
  const isEmptyNode = value == null && /^(ListNode|TreeNode)\b/.test(type)
  return JSON.stringify(isEmptyNode ? [] : plain(value))
}

function solveFunction(solution, args) {
  const { params, returns } = signature(entry, false)
  const values = args.map((arg, i) => decode(arg, params[i]))
  const start = process.hrtime.bigint()
  const returned = solution(...values)
  const nanos = Number(process.hrtime.bigint() - start)
  const isInPlace = returns === "void" || (returns === "" && returned === undefined)
  return { got: isInPlace ? encode(values[0], params[0]) : encode(returned, returns), nanos }
}

function solveClass(Solution, args) {
  const names = JSON.parse(args[0])
  const calls = JSON.parse(args[1]).map((call) => call.map((arg) => JSON.stringify(arg)))
  const decodeCall = (call, { params }) => call.map((arg, i) => decode(arg, params[i]))
  const start = process.hrtime.bigint()
  const object = new Solution(...decodeCall(calls[0], signature("constructor", true)))
  const results = names.slice(1).map((name, i) => {
    const method = signature(name, true)
    return encode(object[name](...decodeCall(calls[i + 1], method)), method.returns)
  })
  const nanos = Number(process.hrtime.bigint() - start)
  return { got: `[${["null", ...results].join(",")}]`, nanos }
}

function describe(error) {
  if (!(error instanceof Error)) return `thrown: ${error}`
  const frames = (error.stack ?? "")
    .split("\n")
    .map((line) => /solution\.ts:\d+:\d+/.exec(line)?.[0])
    .filter(Boolean)
    .slice(0, 8)
  return [`${error.name}: ${error.message}`, ...frames.map((frame) => `  at ${frame}`)].join("\n")
}

function captureOutput(run) {
  const streams = [process.stdout, process.stderr]
  const originals = streams.map((stream) => stream.write)
  let output = ""
  for (const stream of streams) {
    stream.write = (chunk) => {
      if (output.length < MAX_OUTPUT) output += chunk
      return true
    }
  }
  try {
    return { got: "", nanos: 0, error: "", ...run(), output }
  } catch (error) {
    return { got: "", nanos: 0, error: describe(error), output }
  } finally {
    streams.forEach((stream, i) => (stream.write = originals[i]))
  }
}

const { __entry: solution } = await import(solutionUrl)
const isClass = /^class\s/.test(Function.prototype.toString.call(solution))
const solve = isClass ? solveClass : solveFunction

for (const args of cases) {
  const result = captureOutput(() => solve(solution, args))
  appendFileSync(process.env.LC_RESULTS, JSON.stringify(result) + "\n")
}
