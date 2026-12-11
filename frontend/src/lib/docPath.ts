// 工作区内的路径处理。后端传来传去的都是"相对工作区根目录、用 / 分隔"的路径

const DOC_EXTENSIONS = ['.md', '.markdown']
const IMAGE_EXTENSIONS = ['.png', '.jpg', '.jpeg', '.gif', '.webp', '.svg', '.bmp', '.avif']

export function isDocPath(path: string): boolean {
  const lower = path.toLowerCase()
  return DOC_EXTENSIONS.some((extension) => lower.endsWith(extension))
}

/** 工作区里的图片文件：文档里指向图片的链接在阅读器里放大查看，不交给外部程序 */
export function isImagePath(path: string): boolean {
  const lower = path.toLowerCase()
  return IMAGE_EXTENSIONS.some((extension) => lower.endsWith(extension))
}

/** 含扩展名的文件名 */
export function fileName(path: string): string {
  return path.slice(path.lastIndexOf('/') + 1)
}

/** 所在目录；根目录下的文件返回空串 */
export function parentDir(path: string): string {
  const separator = path.lastIndexOf('/')
  return separator === -1 ? '' : path.slice(0, separator)
}

/** 去掉扩展名的文件名，用作文档标题 */
export function baseName(path: string): string {
  const name = fileName(path)
  const dot = name.lastIndexOf('.')
  return dot > 0 ? name.slice(0, dot) : name
}

/** 操作系统绝对路径（可能是 \ 分隔，比如工作区根目录）的最后一段，用作文件夹名 */
export function folderName(path: string): string {
  return path.split(/[\\/]/).filter(Boolean).at(-1) ?? path
}

function joinPath(dir: string, relative: string): string {
  return normalizePath(dir ? `${dir}/${relative}` : relative)
}

/** 处理 ./ 和 ../；向上的步数超过已有层级时停在根目录，不会逃出工作区 */
export function normalizePath(path: string): string {
  const parts: string[] = []
  for (const part of path.split('/')) {
    if (!part || part === '.') continue
    if (part === '..') {
      parts.pop()
      continue
    }
    parts.push(part)
  }
  return parts.join('/')
}

function decodeSafe(value: string): string {
  try {
    return decodeURIComponent(value)
  } catch {
    return value
  }
}

/**
 * 解析文档里的相对地址（链接或图片），得到工作区内的路径与锚点。
 * 以 / 开头的地址按"工作区根目录"理解；带协议头的地址（http:、data:、file:）不属于工作区，路径返回空串。
 */
export function resolveHref(href: string, docDir: string): { path: string; anchor: string } {
  const hashAt = href.indexOf('#')
  const queryAt = href.indexOf('?')
  const cutAt = queryAt === -1 ? hashAt : hashAt === -1 ? queryAt : Math.min(hashAt, queryAt)
  const raw = cutAt === -1 ? href : href.slice(0, cutAt)
  const anchor = hashAt === -1 ? '' : decodeSafe(href.slice(hashAt + 1))
  if (!raw) return { path: '', anchor }

  const decoded = decodeSafe(raw).replace(/\\/g, '/')
  if (/^[a-zA-Z][a-zA-Z\d+.-]*:/.test(decoded) || decoded.startsWith('//')) return { path: '', anchor }
  return { path: decoded.startsWith('/') ? normalizePath(decoded) : joinPath(docDir, decoded), anchor }
}

export { joinPath }
