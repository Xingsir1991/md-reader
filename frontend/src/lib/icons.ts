// 内置图标：统一 24×24 描边风格（取自 Lucide），十几个图标没必要引入一整个图标库

export const ICON_PATHS = {
  search: ['<circle cx="11" cy="11" r="8"/>', '<path d="m21 21-4.3-4.3"/>'],
  'text-search': [
    '<path d="M3 5h9"/>',
    '<path d="M3 10h6"/>',
    '<path d="M3 15h6"/>',
    '<circle cx="17" cy="15" r="4"/>',
    '<path d="m21 19-1.5-1.5"/>',
  ],
  zap: [
    '<path d="M4 14a1 1 0 0 1-.78-1.63l9.9-10.2a.5.5 0 0 1 .86.46l-1.92 6.02A1 1 0 0 0 13 10h7a1 1 0 0 1 .78 1.63l-9.9 10.2a.5.5 0 0 1-.86-.46l1.92-6.02A1 1 0 0 0 11 14z"/>',
  ],
  list: [
    '<path d="M3 12h.01"/>',
    '<path d="M3 18h.01"/>',
    '<path d="M3 6h.01"/>',
    '<path d="M8 12h13"/>',
    '<path d="M8 18h13"/>',
    '<path d="M8 6h13"/>',
  ],
  sun: [
    '<circle cx="12" cy="12" r="4"/>',
    '<path d="M12 2v2"/>',
    '<path d="M12 20v2"/>',
    '<path d="m4.93 4.93 1.41 1.41"/>',
    '<path d="m17.66 17.66 1.41 1.41"/>',
    '<path d="M2 12h2"/>',
    '<path d="M20 12h2"/>',
    '<path d="m6.34 17.66-1.41 1.41"/>',
    '<path d="m19.07 4.93-1.41 1.41"/>',
  ],
  moon: ['<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>'],
  plus: ['<path d="M5 12h14"/>', '<path d="M12 5v14"/>'],
  minus: ['<path d="M5 12h14"/>'],
  'arrow-left': ['<path d="m12 19-7-7 7-7"/>', '<path d="M19 12H5"/>'],
  'arrow-right': ['<path d="M5 12h14"/>', '<path d="m12 5 7 7-7 7"/>'],
  'chevron-down': ['<path d="m6 9 6 6 6-6"/>'],
  'chevron-up': ['<path d="m18 15-6-6-6 6"/>'],
  'chevron-right': ['<path d="m9 18 6-6-6-6"/>'],
  folder: [
    '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  ],
  'folder-open': [
    '<path d="m6 14 1.45-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.55 6a2 2 0 0 1-1.94 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.93a2 2 0 0 1 1.66.9l.82 1.2a2 2 0 0 0 1.66.9H18a2 2 0 0 1 2 2v2"/>',
  ],
  'folder-plus': [
    '<path d="M12 10v6"/>',
    '<path d="M9 13h6"/>',
    '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  ],
  'file-text': [
    '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/>',
    '<path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    '<path d="M10 9H8"/>',
    '<path d="M16 13H8"/>',
    '<path d="M16 17H8"/>',
  ],
  x: ['<path d="M18 6 6 18"/>', '<path d="m6 6 12 12"/>'],
  copy: [
    '<rect width="14" height="14" x="8" y="8" rx="2" ry="2"/>',
    '<path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
  ],
  'external-link': [
    '<path d="M15 3h6v6"/>',
    '<path d="M10 14 21 3"/>',
    '<path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
  ],
  refresh: [
    '<path d="M21 12a9 9 0 1 1-9-9c2.52 0 4.93 1 6.74 2.74L21 8"/>',
    '<path d="M21 3v5h-5"/>',
  ],
  'panel-left': ['<rect width="18" height="18" x="3" y="3" rx="2"/>', '<path d="M9 3v18"/>'],
  'panel-right': ['<rect width="18" height="18" x="3" y="3" rx="2"/>', '<path d="M15 3v18"/>'],
  maximize: [
    '<path d="M8 3H5a2 2 0 0 0-2 2v3"/>',
    '<path d="M21 8V5a2 2 0 0 0-2-2h-3"/>',
    '<path d="M3 16v3a2 2 0 0 0 2 2h3"/>',
    '<path d="M16 21h3a2 2 0 0 0 2-2v-3"/>',
  ],
  history: [
    '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/>',
    '<path d="M3 3v5h5"/>',
    '<path d="M12 7v5l4 2"/>',
  ],
  type: ['<polyline points="4 7 4 4 20 4 20 7"/>', '<line x1="9" x2="15" y1="20" y2="20"/>', '<line x1="12" x2="12" y1="4" y2="20"/>'],
  'move-horizontal': [
    '<polyline points="18 8 22 12 18 16"/>',
    '<polyline points="6 8 2 12 6 16"/>',
    '<line x1="2" x2="22" y1="12" y2="12"/>',
  ],
  sliders: [
    '<line x1="21" x2="14" y1="4" y2="4"/>',
    '<line x1="10" x2="3" y1="4" y2="4"/>',
    '<line x1="21" x2="12" y1="12" y2="12"/>',
    '<line x1="8" x2="3" y1="12" y2="12"/>',
    '<line x1="21" x2="16" y1="20" y2="20"/>',
    '<line x1="12" x2="3" y1="20" y2="20"/>',
    '<line x1="14" x2="14" y1="2" y2="6"/>',
    '<line x1="8" x2="8" y1="10" y2="14"/>',
    '<line x1="16" x2="16" y1="18" y2="22"/>',
  ],
  'book-open': [
    '<path d="M12 7v14"/>',
    '<path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/>',
  ],
} as const

export type IconName = keyof typeof ICON_PATHS
