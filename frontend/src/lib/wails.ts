// 前端访问 Go 后端的统一出口：组件只依赖这份文件，不直接 import wailsjs 目录。
// Wails 的类型声明不全、错误对象形态不固定，这些差异都在这里抹平。

import {
  CopyText,
  GetBootstrap,
  GetTree,
  MarkUIReady,
  OpenExternal,
  OpenPath,
  OpenURL,
  OpenWorkspace,
  PickWorkspace,
  ReadDoc,
  ReadImage,
  RevealInExplorer,
  Search,
} from '@wails/go/main/App'
import { EventsOff, EventsOn, WindowFullscreen, WindowSetTitle, WindowUnfullscreen } from '@wails/runtime/runtime'

import type {
  Bootstrap,
  DocContent,
  OpenedWorkspace,
  OpenPathResult,
  SearchResults,
} from '@/types'

// Wails 生成的模型里，Go 的指针字段会变成"可能为 undefined"，和前端自己的类型不完全一致；
// 这里在边界上统一断言成本项目定义的类型（见 types.ts），后面的代码只用一套类型
const backend = {
  bootstrap: (): Promise<Bootstrap> => GetBootstrap() as Promise<Bootstrap>,
  pickWorkspace: (): Promise<OpenedWorkspace | null> => PickWorkspace() as Promise<OpenedWorkspace | null>,
  openWorkspace: (dir: string): Promise<OpenedWorkspace> => OpenWorkspace(dir) as Promise<OpenedWorkspace>,
  getTree: (): Promise<OpenedWorkspace> => GetTree() as Promise<OpenedWorkspace>,
  readDoc: (path: string): Promise<DocContent> => ReadDoc(path) as Promise<DocContent>,
  openPath: (path: string): Promise<OpenPathResult> => OpenPath(path) as Promise<OpenPathResult>,
  search: (query: string): Promise<SearchResults> => Search(query) as Promise<SearchResults>,
  readImage: (path: string): Promise<string> => ReadImage(path),
  openExternal: (path: string): Promise<void> => OpenExternal(path),
  revealInExplorer: (path: string): Promise<void> => RevealInExplorer(path),
  openURL: (url: string): Promise<void> => OpenURL(url),
  copyText: (text: string): Promise<void> => CopyText(text),
  /** 告诉 Go 侧首屏内容已经渲染完，可以把窗口显示出来了 */
  markUIReady: (): Promise<void> => MarkUIReady(),
}

/** Wails 的绑定失败时抛出的可能是字符串也可能是 Error，这里统一取出可读信息 */
function errorMessage(error: unknown): string {
  if (error instanceof Error) return error.message
  if (typeof error === 'string') return error
  return String(error)
}

/**
 * 订阅 Go 侧发出的事件，返回取消订阅的函数。
 * Wails 的 EventsOff 会移除该事件名下的全部监听，所以同一个事件名在同一时刻只能有一个订阅方。
 */
function onEvent<T>(name: string, handler: (payload: T) => void): () => void {
  EventsOn(name, handler)
  return () => EventsOff(name)
}

interface FileDropRuntime {
  OnFileDrop(callback: (x: number, y: number, paths: string[]) => void, useDropTarget: boolean): void
  OnFileDropOff(): void
  /**
   * 窗口当前是否处于全屏。Wails v2.17 里这是一个异步查询，返回 Promise<boolean>；
   * 模板的类型声明里没有这个函数，所以这里自己补类型
   */
  WindowIsFullscreen?: () => Promise<unknown> | unknown
}

/**
 * 监听"把文件或文件夹拖进窗口"，返回取消监听的函数。
 * Wails 运行时带有这个函数，但模板里的类型声明没写，所以这里自己补类型。
 */
function onFileDrop(callback: (paths: string[]) => void): () => void {
  const runtime = getRuntime()
  if (!runtime?.OnFileDrop) return () => {}
  runtime.OnFileDrop((_x, _y, paths) => callback(paths ?? []), false)
  return () => runtime.OnFileDropOff()
}

/** 窗口当前是否全屏。拿不到运行时（比如在普通浏览器里调试）时按"不是全屏"处理 */
async function isFullscreen(): Promise<boolean> {
  const query = getRuntime()?.WindowIsFullscreen
  // 必须等查询结果出来再比较：直接对返回值取布尔值会把 Promise 本身当成 true
  return query ? (await query()) === true : false
}

function getRuntime(): FileDropRuntime | undefined {
  return (window as unknown as { runtime?: FileDropRuntime }).runtime
}

const windowApi = {
  setTitle: (title: string): void => WindowSetTitle(title),
  enterFullscreen: (): void => WindowFullscreen(),
  exitFullscreen: (): void => WindowUnfullscreen(),
  isFullscreen,
}

export { backend, errorMessage, isFullscreen, onEvent, onFileDrop, windowApi }
