// markdown-it 官方插件没有附带类型声明（镜像源上也没有对应的 @types 包），这里补最小的声明。
// 插件类型从 MarkdownIt.use 的参数推导，跟着 markdown-it 自带的类型走。

declare module 'markdown-it-task-lists' {
  type MarkdownPlugin = Parameters<import('markdown-it').default['use']>[0]

  const taskLists: MarkdownPlugin
  export default taskLists
}

declare module 'markdown-it-footnote' {
  type MarkdownPlugin = Parameters<import('markdown-it').default['use']>[0]

  const footnote: MarkdownPlugin
  export default footnote
}
