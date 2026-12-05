import type { Layout } from 'react-resizable-panels'

const style = getComputedStyle(document.body)
const canvas = document.createElement('canvas')
const ctx = canvas.getContext('2d')
if (ctx) {
  ctx.font = [
    style.fontStyle,
    style.fontVariant,
    style.fontWeight,
    style.fontSize,
    style.fontFamily
  ].join(' ')
}

export function getTextWidth(text: string, defaultWidth = 80) {
  return ctx!.measureText(text).width || defaultWidth
}

export function escapeCsvValue(value: string | number | null | undefined) {
  const text = String(value ?? '')

  if (!/[",\n\r]/.test(text)) return text
  return `"${text.replaceAll('"', '""')}"`
}

export function downloadCsv(filename: string, rows: Array<Array<string | number | null | undefined>>) {
  const csv = rows.map(row => row.map(escapeCsvValue).join(',')).join('\r\n')
  const blob = new Blob([`\uFEFF${csv}`], {
    type: 'text/csv;charset=utf-8',
  })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')

  link.href = url
  link.download = filename
  document.body.append(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

const LAYOUT_KEY = 'editor.layout'
const DEFAULT_LAYOUT: Layout = {
  side: 30,
  main: 60,
  // chat: 30
}

export const loadLayout = (keys: string[]) => {
  return keys.map(e => {
    const saved = localStorage.getItem(`${LAYOUT_KEY}:${e}`)
    return {
      key: e,
      value: saved === null ? DEFAULT_LAYOUT[e] : Number(saved)
    }
  }).reduce<Layout>((p, e) => {
    p[e.key] = e.value
    return p
  }, {})
}

export const onLayoutChanged = (layout: Layout) => {
  for (const k in layout) {
    localStorage.setItem(`${LAYOUT_KEY}:${k}`, String(layout[k]))
  }
}
