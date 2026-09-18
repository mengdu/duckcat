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

function escapeCsvValue(value: string | number | null | undefined) {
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