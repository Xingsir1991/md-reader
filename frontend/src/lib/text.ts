// 文本相关的展示工具：字数统计、时间格式化

const CJK_PATTERN = /[\u3400-\u9fff\uf900-\ufaff]/g
// 中文阅读速度按每分钟 350 字估算
const CJK_CHARS_PER_MINUTE = 350
const WORDS_PER_MINUTE = 220

/** 字数：每个汉字/日文假名/韩文计 1，连续的英文字母数字计 1 个单词 */
export function countWords(text: string): number {
  const cjkChars = text.match(CJK_PATTERN)?.length ?? 0
  const latinWords = text.replace(CJK_PATTERN, ' ').match(/[A-Za-z\d_]+/g)?.length ?? 0
  return cjkChars + latinWords
}

/** 预计阅读分钟数；空文档返回 0 */
export function estimateMinutes(words: number): number {
  if (words === 0) return 0
  return Math.max(1, Math.round(words / CJK_CHARS_PER_MINUTE + words / WORDS_PER_MINUTE))
}

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

/** 把 Unix 毫秒时间戳格式化成"2026-11-04 17:40" */
export function formatDateTime(ms: number): string {
  const date = new Date(ms)
  if (Number.isNaN(date.getTime())) return ''
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}
