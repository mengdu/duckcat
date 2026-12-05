import { forwardRef, useEffect, useImperativeHandle, useMemo, useRef, useState } from 'react'
import { DataGrid, type BaseVirtualizerOptions, type DataGridInstance, type SelectionRange } from '@lanyue/react-data-grid'
import {
  CaretSortIcon,
  TriangleDownIcon,
  TriangleUpIcon,
} from '@radix-ui/react-icons'
import '@lanyue/react-data-grid/dist/index.css'
import { escapeCsvValue, getTextWidth } from './utils'
import { type QueryState } from './Context'
import { getDuckDBTypeIcon, baseType } from './DataTypeIcons'
import { useConfirm } from './ConfirmProvider'
import { ObjectViewer } from '@lanyue/react-object-viewer'
import { formatGeometry } from './geometry'

interface Column {
  type: string
  name: string
  baseType: string
  width?: number
}

type CellValue = any

type SortState = {
  index: number
  direction: 'asc' | 'desc'
} | null

const sortCollator = new Intl.Collator(undefined, {
  numeric: true,
  sensitivity: 'base',
})

function compareCellValues(left: CellValue | undefined, right: CellValue | undefined) {
  return typeof left === 'number' && typeof right === 'number'
    ? left - right
    : sortCollator.compare(String(left), String(right))
}

function sortRows(rows: CellValue[][], columns: Column[], columnIndex: number) {
  const column = columns[columnIndex]
  if (!column) return rows

  return [...rows].sort((leftRow, rightRow) => {
    return compareCellValues(leftRow[columnIndex], rightRow[columnIndex])
  })
}

function reverseSortRows(rows: CellValue[][], columnIndex: number) {
  const result: CellValue[][] = []

  for (let end = rows.length; end > 0;) {
    let start = end - 1
    const value = rows[start][columnIndex]
    while (start > 0 && compareCellValues(rows[start - 1][columnIndex], value) === 0) {
      start--
    }
    for (let i = start; i < end; i++) {
      result.push(rows[i])
    }
    end = start
  }

  return result
}

const NUMERIC_TYPES = new Set([
  'TINYINT', 'SMALLINT', 'INTEGER', 'BIGINT', 'HUGEINT',
  'UTINYINT', 'USMALLINT', 'UINTEGER', 'UBIGINT', 'UHUGEINT',
  'BIGNUM', 'DECIMAL', 'NUMERIC', 'REAL', 'FLOAT', 'FLOAT4', 'FLOAT8',
  'DOUBLE', 'DOUBLE PRECISION',
])

const TIME_TYPES = new Set([
  'DATE',
  'TIME', 'TIME_NS', 'TIMETZ',
  'TIMESTAMP', 'TIMESTAMP_S', 'TIMESTAMP_MS', 'TIMESTAMP_NS', 'TIMESTAMPTZ',
  'INTERVAL'
])

function formatSize(size: number) {
  if (!Number.isFinite(size) || size < 0) return 'unknown size'
  if (size < 1024) return `${size} bytes`

  const units = ['KB', 'MB', 'GB', 'TB']
  let value = size
  let unit = units[0]
  for (let i = 0; i < units.length && value >= 1024; i++) {
    value /= 1024
    unit = units[i]
  }
  return `${value.toFixed(2)} ${unit}`
}

function decodeBase64(value: string) {
  try {
    return Uint8Array.from(atob(value), character => character.charCodeAt(0))
  } catch {
    return null
  }
}

function formatUUID(value: string) {
  const bytes = decodeBase64(value)
  if (!bytes || bytes.length !== 16) return value
  const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

function formatBlob(value: string) {
  // Go's JSON encoding uses padded Base64 for []byte; its length gives the
  // original byte count without decoding or allocating another large buffer.
  const size = Math.floor(value.length * 3 / 4) - (value.endsWith('==') ? 2 : value.endsWith('=') ? 1 : 0)
  return `(BLOB)${formatSize(size)}`
}

function formatInterval(value: Record<string, unknown>) {
  const months = Number(value.months || 0)
  const days = Number(value.days || 0)
  const micros = Number(value.micros || 0)
  const parts: string[] = []
  if (months) parts.push(`${months} month${Math.abs(months) === 1 ? '' : 's'}`)
  if (days) parts.push(`${days} day${Math.abs(days) === 1 ? '' : 's'}`)
  if (micros || parts.length === 0) {
    const sign = micros < 0 ? '-' : ''
    const absolute = Math.abs(micros)
    const hours = Math.floor(absolute / 3_600_000_000)
    const minutes = Math.floor(absolute / 60_000_000) % 60
    const seconds = Math.floor(absolute / 1_000_000) % 60
    const fraction = absolute % 1_000_000
    parts.push(`${sign}${String(hours).padStart(2, '0')}:${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}${fraction ? `.${String(fraction).padStart(6, '0').replace(/0+$/, '')}` : ''}`)
  }
  return parts.join(' ')
}

function formatTemporalValue(type: string, value: any) {
  if (type === 'INTERVAL') {
    return formatInterval(value)
  }

  if (type === 'DATE') return value.slice(0, 10)
  if (type === 'TIME' || type === 'TIMETZ' || type === 'TIME WITH TIME ZONE') {
    const formatted = value.includes('T') ? value.slice(value.indexOf('T') + 1) : value
    return type === 'TIME' ? formatted.replace(/Z$/, '') : formatted
  }
  if (type.startsWith('TIMESTAMP')) {
    const formatted = value.replace('T', ' ')
    return type === 'TIMESTAMPTZ' || type.includes('WITH TIME ZONE') ? formatted : formatted.replace(/Z$/, '')
  }
  return value
}

function formatDecimal(value: number, scale: number) {
  let n = BigInt(value);
  const negative = n < 0n;
  if (negative) n = -n;

  let digits = n.toString().padStart(scale + 1, "0");

  if (scale > 0) {
    digits = `${digits.slice(0, -scale)}.${digits.slice(-scale)}`;
  }

  return negative ? `-${digits}` : digits;
}

function formatDuckDBValue(column: Column, value: any): string {
  if (value === null || value === undefined) return 'null'

  if (column.baseType === 'VARCHAR') {
    return value
  }

  if (column.baseType === 'DECIMAL') {
    return formatDecimal(value.Value, value.Scale)
  }

  if (NUMERIC_TYPES.has(column.baseType)) {
    return String(value)
  }

  if (TIME_TYPES.has(column.baseType)) {
    return formatTemporalValue(column.baseType, value)
  }

  if (column.baseType === 'UUID') {
    return formatUUID(value)
  }

  if (column.baseType === 'BIT') {
    return value
  }

  if (column.baseType === 'BLOB') {
    return formatBlob(value)
  }

  if (column.baseType === 'GEOMETRY') {
    return formatGeometry(value)
  }

  if (column.baseType === 'UNION') {
    return String(value.value)
  }

  if (column.baseType === 'ENUM') {
    return String(value)
  }

  return JSON.stringify(value)
}

function renderValueInCell(column: Column, value: any) {
  if (value === null || value === undefined) return <span className="text-gray-400">(NULL)</span>
  
  if (column.baseType === 'BOOLEAN') {
    return value ? <span className="font-medium">true</span> : <span className="opacity-70">false</span>
  }

  if (column.baseType === 'BLOB') {
    return <span className="text-gray-400">{formatDuckDBValue(column, value)}</span>
  }

  if (column.baseType === 'GEOMETRY') {
    return <span className="text-gray-400">{formatDuckDBValue(column, value)}</span>
  }

  return formatDuckDBValue(column, value)
}

function renderValueInPreview(column: Column, value: any) {
  const toValue = () => {
    if (value === null || value === undefined) {
      return <span className="text-gray-400">(NULL)</span>
    }
    
    if (column.baseType === 'BOOLEAN') {
      return value ? <span className="font-medium">true</span> : <span className="opacity-70">false</span>
    }

    if (typeof value === 'object') {
      return <ObjectViewer value={value} showIndentLine expandLevel={3} />
    }

    return formatDuckDBValue(column, value)
  }

  return (
    <div>
      <div>{column.name}</div>
      <div className="text-sm text-gray-400">{column.type}</div>
      <div className="text-sm p-1.5 mt-1.5 border border-(--border-color) rounded-sm">{toValue()}</div>
    </div>
  )
}

export interface GridDataView {
  getSelectionText: () => string
  getResultText: () => string
  getResultCsvText: () => string
}

export const QueryResultDataGridView = forwardRef<
  GridDataView,
  {
    query: QueryState
    className?: string
    onSelection?: (v: SelectionRange | null) => void
  }
>((props, ref) => {
  const grid = useRef<DataGridInstance | null>(null)
  const [sort, setSort] = useState<SortState>(null)
  const confirm = useConfirm()

  const {columns, rows: rawRows} = useMemo(() => {
    const columns: Column[] = (props.query?.result?.Fields || []).map(e => ({
      type: e.Type,
      name: e.Name,
      baseType: baseType(e.Type),
    }))
    const rows: CellValue[][] = (props.query?.result?.Data || []).filter(e => Boolean(e)).map(e => [...e as any])
    columns.forEach(e => {
      e.width =  Math.max(getTextWidth(e.name) + 13 + 15 + 25, 80)
    })

    return {columns, rows}
  }, [props.query])

  const sortIndex = sort?.index
  const sortedRows = useMemo(() => {
    if (sortIndex === undefined) return null

    const ascending = sortRows(rawRows, columns, sortIndex)
    return {
      asc: ascending,
      desc: reverseSortRows(ascending, sortIndex),
    }
  }, [rawRows, columns, sortIndex])
  const rows = sort ? sortedRows?.[sort.direction] ?? rawRows : rawRows

  const row = useMemo<BaseVirtualizerOptions>(() => {
    return {
      count: rows.length,
      overscan: 5,
    }
  }, [rows])
  const column = useMemo<BaseVirtualizerOptions>(() => {
    return {
      count: columns.length,
      estimateSize: (i) => columns[i].width || 80,
      overscan: 5,
    }
  }, [columns])

  const toggleSort = (i: number) => {
    setSort(current => {
      if (!current || current.index !== i) {
        return { index: i, direction: 'desc' }
      }

      if (current.direction === 'desc') {
        return { index: i, direction: 'asc' }
      }

      return null
    })
  }

  const getSelectionText = () => {
    if (!grid.current?.selection) return ''
    const lines: string[] = []
    for (let rowIndex = grid.current.selection.ty; rowIndex <= grid.current.selection.by; rowIndex++) {
      const cells: string[] = []
      for (let columnIndex = grid.current.selection.tx; columnIndex <= grid.current.selection.bx; columnIndex++) {
        cells.push(formatDuckDBValue(columns[columnIndex], rows[rowIndex][columnIndex]))
      }
      lines.push(cells.join('\t'))
    }
    return lines.join('\n')
  }

  const getResultText = () => {
    const lines: string[] = []
    for (let rowIndex = 0; rowIndex < rawRows.length; rowIndex++) {
      const cells: string[] = []
      for (let columnIndex = 0; columnIndex < columns.length; columnIndex++) {
        cells.push(formatDuckDBValue(columns[columnIndex], rows[rowIndex][columnIndex]))
      }
      lines.push(cells.join('\t'))
    }
    return lines.join('\n')
  }

  const getResultCsvText = () => {
    const lines: string[] = []
    const cells: string[] = []
    for (let columnIndex = 0; columnIndex < columns.length; columnIndex++) {
      cells.push(escapeCsvValue(String(columns[columnIndex].name)))
    }
    lines.push(cells.join(','))
    
    for (let rowIndex = 0; rowIndex < rawRows.length; rowIndex++) {
      const cells: string[] = []
      for (let columnIndex = 0; columnIndex < columns.length; columnIndex++) {
        cells.push(escapeCsvValue(formatDuckDBValue(columns[columnIndex], rows[rowIndex][columnIndex])))
      }
      lines.push(cells.join(','))
    }
    return lines.join('\r\n')
  }

  useEffect(() => {
    setSort(current => {
      if (!current) return current
      return columns.some((_, i) => i === current.index) ? current : null
    })
  }, [columns])

  useEffect(() => {
    const handleCopy = (e: ClipboardEvent) => {
      if (!grid.current?.selection) return
      if (!grid.current.active()) return

      e.preventDefault()
      const text = getSelectionText()
      e.clipboardData?.setData('text/plain', text)
    }

    document.addEventListener('copy', handleCopy, false)

    return () => {
      document.removeEventListener('copy', handleCopy, false)
    }
  }, [rows])

  useImperativeHandle(ref, () => {
    return {
      getSelectionText,
      getResultText,
      getResultCsvText,
    }
  }, [])

  return (
    <div className="h-full overflow-hidden">
      {!props?.query?.loading && props?.query?.result && (
        <DataGrid
          ref={grid}
          className="h-full text-sm"
          row={row}
          column={column}
          columnResize
          rowResize
          borderWidth={0.5}
          onSelection={props.onSelection}
          render={(r, c, type) => {
            if (type === 'column') {
              const SortIcon = sort?.index === c && sort?.direction === 'asc'
                ? TriangleUpIcon
                : sort?.index === c && sort?.direction === 'desc'
                  ? TriangleDownIcon
                  : CaretSortIcon
              const TypeIcon = getDuckDBTypeIcon(columns[c].type)
              return (
                <div className="w-full h-full px-1.5 flex items-center"
                  style={{
                    '--custom-contextmenu': 'col-header',
                    '--custom-contextmenu-data': columns[c].name,
                  } as React.CSSProperties}
                >
                  <div className="flex-1 truncate font-medium">{columns[c].name}</div>
                  {TypeIcon && <TypeIcon className="text-gray-400 mr-1.5" size={13} title={columns[c].type} />}
                  <button className="cursor-pointer"
                    onPointerDown={e => e.stopPropagation()}
                    onClick={(e) => {
                      toggleSort(c)
                      e.stopPropagation()
                    }}
                  >
                    <SortIcon className={sort?.index === c ? 'shrink-0 text-slate-900' : 'shrink-0 text-slate-300'} />
                  </button>
                </div>
              )
            }

            if (type === 'row') return r + 1

            return (
              <div className={`w-full h-full px-1.5 flex items-center ${NUMERIC_TYPES.has(columns[c].baseType) ? 'justify-end' : ''}`}
                onDoubleClick={() => {
                  confirm({
                    title: 'Cell Value',
                    content: renderValueInPreview(columns[c], rows[r][c]),
                    hideCancelButton: true,
                    confirmText: 'Ok'
                  })
                }}  
              >
                <div className="truncate">{renderValueInCell(columns[c], rows[r][c])}</div>
              </div>
            )
          }}
        />
      )}
    </div>
  )
})
