// 模糊匹配与命中片段：快速打开（文件名模糊搜索）和全文搜索（高亮关键词）共用

import type { TextSegment } from '@/types'

/** 文件名里常见的分隔符，紧跟其后的字符命中会更优先（比如输入 "bg" 想要 "README_BG.md" 里的 B 和 G） */
const SEPARATORS = new Set([' ', '_', '-', '.', '/', '(', ')', '[', ']', '（', '）', '【', '】', '、', '：', ':'])

export interface FuzzyMatch {
  /** 得分越高越靠前 */
  score: number
  /** 与被匹配文本逐字符对应的标记，true 表示该字符被命中 */
  marks: boolean[]
}

/**
 * 判断关键词是否按顺序出现在文本里（不区分大小写）。
 * 不匹配返回 null；关键词为空时视为全部匹配且不标记任何字符。
 */
export function fuzzyMatch(query: string, text: string): FuzzyMatch | null {
  const haystack = text.toLowerCase()
  const marks = new Array<boolean>(haystack.length).fill(false)
  const keyword = query.toLowerCase()
  if (!keyword) return { score: 0, marks }

  let score = 0
  let searchFrom = 0
  let previousHit = -2
  for (const char of keyword) {
    const at = haystack.indexOf(char, searchFrom)
    if (at === -1) return null
    marks[at] = true
    score += 1
    // 连续命中加分
    if (at === previousHit + 1) score += 8
    // 命中在开头或分隔符之后加分
    if (at === 0 || SEPARATORS.has(haystack[at - 1])) score += 10
    // 跳过的字符越多、位置越靠后，越不优先
    score -= Math.min(at - searchFrom, 20) * 0.1
    previousHit = at
    searchFrom = at + 1
  }
  return { score, marks }
}

/** 把"文本 + 逐字符命中标记"切成连续的片段，供模板渲染成普通文字和高亮文字 */
export function toSegments(text: string, marks: boolean[]): TextSegment[] {
  const segments: TextSegment[] = []
  let start = 0
  for (let index = 1; index <= text.length; index++) {
    // 片段在结尾处，或者命中状态发生变化处结束
    if (index === text.length || marks[index] !== marks[start]) {
      segments.push({ start, text: text.slice(start, index), hit: marks[start] })
      start = index
    }
  }
  return segments
}

/** 把文本里所有（不区分大小写的）关键词命中切成片段 */
export function markAll(text: string, query: string): TextSegment[] {
  if (!query) return [{ start: 0, text, hit: false }]
  const haystack = text.toLowerCase()
  const needle = query.toLowerCase()
  const marks = new Array<boolean>(text.length).fill(false)
  let from = 0
  for (let at = haystack.indexOf(needle, from); at !== -1; at = haystack.indexOf(needle, from)) {
    marks.fill(true, at, at + needle.length)
    from = at + needle.length
  }
  return toSegments(text, marks)
}
