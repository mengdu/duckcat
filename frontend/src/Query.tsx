import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Editor from '@monaco-editor/react'
import { type editor } from 'monaco-editor'
import { DataGrid, type Instance } from '@lanyue/react-data-grid'
import { Group, Panel, type Layout } from 'react-resizable-panels'
import {
  CaretSortIcon,
  TriangleDownIcon,
  TriangleUpIcon,
  PlayIcon,
} from '@radix-ui/react-icons'
import { QueryService } from '../bindings/changeme'
import * as models from '../bindings/changeme/models'
import '@lanyue/react-data-grid/dist/index.css'
import { getTextWidth } from './utils'

const LAYOUT_KEY = 'editor.layout'
const DEFAULT_LAYOUT: Layout = { editor: 30, result: 70 }

interface Column {
  type: string
  name: string
  width?: number
}

type CellValue = any

type SortState = {
  index: number
  direction: 'asc' | 'desc'
} | null

function loadLayout(): Layout {
  try {
    const raw = localStorage.getItem(LAYOUT_KEY)
    if (raw) return JSON.parse(raw) as Layout
  } catch { /* ignore corrupt data */ }
  return DEFAULT_LAYOUT
}

function compareCellValues(_: Column, left: CellValue | undefined, right: CellValue | undefined) {
  if (typeof left === 'number' && typeof right === 'number') {
    return left - right
  }

  return String(left).localeCompare(String(right), undefined, {
    numeric: true,
    sensitivity: 'base',
  })
}

function sortRows(rows: CellValue[][], columns: Column[], sort: SortState) {
  if (!sort) return rows

  const column = columns[sort.index]
  if (!column) return rows

  return rows
    .map((row, index) => ({ row, index }))
    .sort((a, b) => {
      const result = compareCellValues(column, a.row[sort.index], b.row[sort.index])
      const direction = sort.direction === 'asc' ? 1 : -1
      return result === 0 ? a.index - b.index : result * direction
    })
    .map(item => item.row)
}

export default function Query() {
  const grid = useRef<Instance | null>(null)
  const [sql, setSql] = useState(localStorage.getItem('sql') || '')
  const [loading, setLoading] = useState(false)
  const [queryResult, setQueryResult] = useState<models.QueryResult | null>(null)
  const [queryErrorMessage, setQueryErrorMessage] = useState('')
  const [editor, setEditor] = useState<editor.IStandaloneCodeEditor | null>(null)
  const [sort, setSort] = useState<SortState>(null)

  const result = useMemo(() => {
    let columns: Column[]
    let rows: CellValue[][]
    const used = ((queryResult?.Used || 0) / 1000).toFixed(3) + 's'

    if (queryErrorMessage) {
      columns = [{type: 'string', name: 'message'}]
      rows = [[queryErrorMessage]]
    } else {
      columns = (queryResult?.Fields || []).map(e => ({type: e.Type, name: e.Name}))
      rows = (queryResult?.Data || []).filter(e => Boolean(e)).map(e => [...e as any])
    }

    columns.forEach(e => {
      e.width =  Math.max(getTextWidth(e.name) + 15 + 25, 80)
    })
    return {columns, rows, used}
  }, [queryResult, queryErrorMessage])

  const columns = useMemo(() => {
    return result.columns
  }, [result.columns])

  const rows = useMemo(() => {
    return sortRows(result.rows, columns, sort)
  }, [result.rows, sort])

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

  const onLayoutChanged = useCallback((layout: Layout) => {
    localStorage.setItem(LAYOUT_KEY, JSON.stringify(layout))
  }, [])

  // const download = () => {
  //   downloadCsv(`Query-${Date.now()}.csv`, rows)
  // }

  const handleQuery = () => {
    if (!editor) return

    let text
    const selecttion = editor.getSelection()
    if (selecttion && !selecttion.isEmpty()) {
      text = editor.getModel()?.getValueInRange(selecttion) || ''
    } else {
      text = editor.getModel()?.getValue() || ''
    }

    if (!text) return
    setLoading(true)
    QueryService.Query(text).then(res => {
      console.log(res)
      setQueryErrorMessage('')
      setQueryResult(res)
    }).catch(err => {
      setQueryErrorMessage((err as Error).message)
      console.error(err)
      setQueryResult(null)
    }).finally(() => {
      setLoading(false)
    })
  }

  useEffect(() => {
    setSort(current => {
      if (!current) return current
      return columns.some((_, i) => i === current.index) ? current : null
    })
  }, [result.columns])

  useEffect(() => {
    const handleCopy = (e: ClipboardEvent) => {
      if (!grid.current?.range) return
      if (!grid.current.active()) return

      e.preventDefault()

      const lines: string[] = []
      for (let rowIndex = grid.current.range.ty; rowIndex <= grid.current.range.by; rowIndex++) {
        const cells: string[] = []
        for (let columnIndex = grid.current.range.tx; columnIndex <= grid.current.range.bx; columnIndex++) {
          cells.push(rows[rowIndex][columnIndex])
        }
        lines.push(cells.join('\t'))
      }

      e.clipboardData?.setData('text/plain', lines.join('\n'))
    }

    document.addEventListener('copy', handleCopy, false)

    return () => {
      document.removeEventListener('copy', handleCopy, false)
    }
  }, [rows])

  return (
    <div className="w-screen h-screen flex flex-col">
      <Group
        orientation="vertical"
        defaultLayout={loadLayout()}
        onLayoutChanged={onLayoutChanged}
      >
        <Panel className="flex flex-col" id="editor" minSize={'10%'} maxSize={'80%'}>
          <div className="px-1.5 py-1 bg-[#F5F9FC] border-b border-slate-200">
            <div className="flex items-center">
              <button className="bg-green-500 rounded-sm border border-green-500 text-white px-4 py-1 cursor-pointer"
                disabled={loading}
                onClick={handleQuery}
              ><PlayIcon /></button>
              {loading && <span className="ml-1.5">Runing...</span>}
            </div>
          </div>
          <div className="flex-1 overflow-hidden">
            <Editor
              defaultLanguage="sql"
              options={{
                folding: true,
                minimap: {
                  enabled: false
                },
                tabSize: 2,
                insertSpaces: true,
                automaticLayout: true,
                roundedSelection: false,
                scrollBeyondLastLine: true,
              }}
              height={'100%'}
              onMount={(editor) => {
                setEditor(editor)
              }}
              value={sql}
              onChange={(v) => {
                setSql(v || '')
                localStorage.setItem('sql', v || '')
              }}
            />
          </div>
        </Panel>
        <Panel id="result">
          <div className="flex flex-col h-full">
            <div className="flex text-sm bg-[#F5F9FC] border-t border-slate-200 px-1.5 py-1">
              <div className="flex-1 flex items-center">
                <div>Results</div>
                <div className="flex items-center ml-1.5 text-sm">
                  <span className="mr-1.5">
                    <strong className="text-gray-700">{rows.length || 0}</strong> rows,&nbsp;
                    <strong className="text-gray-700">{columns.length || 0}</strong> columns&nbsp;
                    in <strong className="text-blue-500">{result.used || '0ms'}</strong>
                  </span>
                  {/* {rows.length && (
                    <button
                      className="text-sm cursor-pointer"
                      onClick={download}
                      type="button"
                      title="Export CSV"
                    >
                      <DownloadIcon className="h-4" />
                    </button>
                  )} */}
                </div>
              </div>
            </div>
            <DataGrid
              ref={grid}
              className="flex-1 overflow-hidden border-t border-slate-200 text-sm"
              row={{
                count: rows.length,
                overscan: 5,
              }}
              column={{
                count: columns.length,
                estimateSize: (i) => columns[i].width || 80,
                overscan: 5,
              }}
              columnResize
              rowResize
              render={(r, c, type) => {
                if (type === 'column') {
                  const SortIcon = sort?.index === c && sort?.direction === 'asc'
                    ? TriangleUpIcon
                    : sort?.index === c && sort?.direction === 'desc'
                      ? TriangleDownIcon
                      : CaretSortIcon
                  return (
                    <div className="w-full h-full px-1.5 flex items-center">
                      <div className="flex-1 truncate text-center font-bold">{columns[c].name}</div>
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
                  <div className="w-full h-full px-1.5 flex items-center">
                    <span className="truncate">{
                    typeof rows[r][c] === 'object'
                      ? rows[r][c] === null
                        ? 'null'
                        : <i>object</i> 
                      : rows[r][c]}</span>
                  </div>
                )
              }}
            />
            <div className="flex bg-[#F5F9FC] border-t border-slate-200 px-2 py-0.5 text-sm">
              <div className="flex-1 truncate px-1.5 font-bold text-gray-600 text-center">{queryResult?.SQL}</div>
            </div>
          </div>
        </Panel>
      </Group>
    </div>
  )
}
