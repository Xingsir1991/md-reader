// 与 Go 后端 JSON 结构一一对应的类型，字段名以后端的 struct tag 为准

export interface TreeNode {
  name: string
  /** 相对工作区根目录的路径，统一用 / 分隔 */
  path: string
  isDir: boolean
  size: number
  /** 修改时间，Unix 毫秒 */
  modTime: number
  children?: TreeNode[]
}

export interface DocContent {
  path: string
  name: string
  content: string
  size: number
  modTime: number
}

export interface OpenedWorkspace {
  root: string
  tree: TreeNode
  docCount: number
  /** 上次在这个工作区读到的文档；没读过或已不存在则为空 */
  lastDoc: string
  scanMs: number
}

export interface OpenPathResult {
  workspace: OpenedWorkspace | null
  doc: DocContent | null
}

export interface SearchMatch {
  /** 行号，从 1 开始 */
  line: number
  text: string
}

export interface SearchFileResult {
  path: string
  name: string
  matches: SearchMatch[]
  total: number
}

export interface SearchResults {
  files: SearchFileResult[]
  truncated: boolean
  timeMs: number
}

export interface RecentItem {
  path: string
  lastDoc: string
  openedAt: number
}

export interface Bootstrap {
  workspace: string
  recent: RecentItem[]
  startupPath: string
}

/** 渲染后得到的标题：id 是标题元素的 id，line 是标题在源文件里的行号 */
export interface Heading {
  id: string
  level: number
  text: string
  line: number
}

/**
 * 阅读区的定位请求。每次需要定位时换一个新的 token，
 * 同一篇文档里连续跳转也能被正确识别。四种定位方式的优先级：行号 > 锚点 > 记忆的滚动位置 > 顶部
 */
export interface JumpTarget {
  token: number
  line?: number
  anchor?: string
  scroll?: number
  /** 定位后是否让目标段落闪烁一下（全文搜索跳转时用） */
  flash?: boolean
}

/**
 * 一段文本及其是否命中，用于高亮显示搜索结果。
 * start 是这段文字在原文里的起始下标，可作为列表渲染的稳定 key
 */
export interface TextSegment {
  start: number
  text: string
  hit: boolean
}

/** 侧边栏文件列表用：扁平化后的文档 */
export interface FlatDoc {
  path: string
  name: string
  dir: string
}
