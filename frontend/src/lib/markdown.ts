// Markdown 渲染管线：markdown-it 解析 → 代码高亮、表格与代码块的外层包装 → DOMPurify 净化。
// 同时负责两件"阅读器才有"的事：给标题生成锚点（大纲与页内跳转要用），给块级元素标记源文件行号（全文搜索跳转要用）。

import DOMPurify, { type Config as DomPurifyConfig } from 'dompurify'
import hljs from 'highlight.js/lib/common'
import powershell from 'highlight.js/lib/languages/powershell'
import MarkdownIt, { type Token } from 'markdown-it'
import footnote from 'markdown-it-footnote'
import taskLists from 'markdown-it-task-lists'

import type { Heading } from '@/types'

// 默认的"常用语言"包里没有 PowerShell，单独注册
hljs.registerLanguage('powershell', powershell)

// 超过这个长度的代码块不再高亮，避免一篇超长文档把界面卡住
const MAX_HIGHLIGHT_CHARS = 200_000
// 表格单元格内容不超过这么多个字符时整格不换行
const NOWRAP_CELL_MAX_CHARS = 16
// 中日韩文字：用于判断软换行两侧是否都是中文
const CJK_CHAR = /[\u2e80-\u9fff\uf900-\ufaff\uff00-\uffef\u3000-\u303f]/

export interface RenderedDoc {
  html: string
  headings: Heading[]
}

const md = new MarkdownIt({
  // 允许文档里写内嵌 HTML（Typora 也支持），安全性由后面的 DOMPurify 负责
  html: true,
  linkify: true,
  // 软换行不转成 <br>：保持标准 Markdown 的段落语义
  breaks: false,
})

const escapeHtml = md.utils.escapeHtml

md.use(taskLists, { enabled: true, label: true })
md.use(footnote)

/** 从软换行位置向某个方向找到最近的文字，用来判断换行两侧是什么字符 */
function nearestText(tokens: Token[], from: number, step: 1 | -1): string {
  for (let index = from; index >= 0 && index < tokens.length; index += step) {
    const token = tokens[index]
    if (token.type === 'text' || token.type === 'code_inline') return token.content
  }
  return ''
}

md.renderer.rules.softbreak = (tokens, index) => {
  // 标准行为会把换行折叠成一个空格，中文之间因此会多出一道缝。
  // 换行两侧都是中文时直接拼接，其余情况保持标准行为。
  const before = nearestText(tokens, index - 1, -1)
  const after = nearestText(tokens, index + 1, 1)
  if (CJK_CHAR.test(before.at(-1) ?? '') && CJK_CHAR.test(after.at(0) ?? '')) return ''
  return '\n'
}

/** 块级元素的源文件起始行号（从 1 开始），用于生成 data-ln 属性 */
function sourceLine(token: Token): string {
  return token.map ? ` data-ln="${token.map[0] + 1}"` : ''
}

md.renderer.rules.fence = (tokens, index) => {
  const token = tokens[index]
  const lang = token.info.trim().split(/\s+/)[0] ?? ''
  const highlighted =
    lang && token.content.length <= MAX_HIGHLIGHT_CHARS && hljs.getLanguage(lang)
      ? hljs.highlight(token.content, { language: lang, ignoreIllegals: true }).value
      : ''
  const code = highlighted || escapeHtml(token.content)
  return (
    `<div class="mdr-code"${sourceLine(token)}>` +
    `<div class="mdr-code__bar"><span class="mdr-code__lang">${escapeHtml(lang || '文本')}</span>` +
    `<button type="button" class="mdr-code__copy" data-copy>复制</button></div>` +
    `<pre><code class="hljs">${code}</code></pre></div>\n`
  )
}

md.renderer.rules.table_open = () => '<div class="mdr-table-wrap">\n<table>\n'
md.renderer.rules.table_close = () => '</table>\n</div>\n'

// 渲染进行中的那篇文档的标题列表；renderMarkdown 每次调用前重置
let headingSink: Heading[] = []

/** 标题的文字内容：去掉强调、链接等格式标记，只留可读文本 */
function headingText(children: Token[] | null): string {
  if (!children) return ''
  return children
    .map((child) => {
      if (child.type === 'text' || child.type === 'code_inline') return child.content
      if (child.type === 'softbreak' || child.type === 'hardbreak') return ' '
      return ''
    })
    .join('')
}

/** 生成与 GitHub 一致的标题锚点：小写、去掉标点、空白换成连字符，中文原样保留 */
function slugify(text: string): string {
  const slug = text
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, '')
    .trim()
    .replace(/\s+/g, '-')
  return slug || 'section'
}

md.core.ruler.after('inline', 'mdr_headings', (state) => {
  headingSink = []
  const slugCounts = new Map<string, number>()
  for (let index = 0; index < state.tokens.length; index++) {
    const open = state.tokens[index]
    if (open.type !== 'heading_open') continue
    const text = headingText(state.tokens[index + 1]?.children ?? null)
    // 同名标题依次追加 -1、-2，保证锚点唯一
    const base = slugify(text)
    const count = slugCounts.get(base) ?? 0
    slugCounts.set(base, count + 1)
    const id = count === 0 ? base : `${base}-${count}`
    open.attrSet('id', id)
    headingSink.push({
      id,
      level: Number(open.tag.slice(1)),
      text,
      line: (open.map?.[0] ?? 0) + 1,
    })
  }
})

// 给每个块级元素标记它在源文件里的起始行号，全文搜索跳转时按行号找到对应的位置
md.core.ruler.after('block', 'mdr_source_line', (state) => {
  for (const token of state.tokens) {
    if (token.block && token.map && token.nesting !== -1) {
      token.attrSet('data-ln', String(token.map[0] + 1))
    }
  }
})

// 表格里内容较短的单元格不换行。中文可以在任意两个字符之间断行，
// 列宽按内容自动分配时，"横扫千军"这类短词很容易被拆成"横扫千 / 军"，很难读。
md.core.ruler.after('inline', 'mdr_table_nowrap', (state) => {
  for (let index = 0; index < state.tokens.length; index++) {
    const cell = state.tokens[index]
    if (cell.type !== 'td_open' && cell.type !== 'th_open') continue
    const content = state.tokens[index + 1]?.content ?? ''
    // 含换行（多行列表、<br>）的单元格内容较长，照常换行
    if (content.length <= NOWRAP_CELL_MAX_CHARS && !content.includes('\n')) {
      cell.attrJoin('class', 'mdr-nowrap')
    }
  }
})

const PURIFY_OPTIONS: DomPurifyConfig = {
  // 文档里内嵌 <style> 会污染整个应用的界面，一律去掉
  FORBID_TAGS: ['style'],
}

/** 把一篇 Markdown 渲染成可直接写入页面的 HTML，并附带标题列表 */
export function renderMarkdown(source: string): RenderedDoc {
  const html = DOMPurify.sanitize(md.render(source), PURIFY_OPTIONS)
  return { html, headings: headingSink }
}
