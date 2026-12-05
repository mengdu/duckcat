import { useEffect, useMemo, useRef, useState } from 'react'
import { type SelectionRange } from '@lanyue/react-data-grid'
import '@lanyue/react-data-grid/dist/index.css'
import { type QueryState } from './Context'
import { EllipsisIcon } from 'lucide-react'
import { DropdownMenu } from '@radix-ui/themes'
import { toast } from 'sonner'
import { useConfirm } from './ConfirmProvider'
import * as service from '../bindings/changeme/service'
import { QueryResultDataGridView, type GridDataView } from './QueryResultDataGridView'
import { QueryResultJSONView } from './QueryResultJSONView'

export function QueryResult(props: {
  query: QueryState
  className?: string
}) {
  const [viewType, setViewType] = useState<'grid' | 'json' | 'log'>('grid')
  const [selection, setSelection] = useState<SelectionRange | null>(null)
  const grid = useRef<GridDataView>(null)
  const result = useMemo(() => {
    return {
      rowTotal: props.query.result?.Data?.length || 0,
      columnTotal: props.query.result?.Fields?.length || 0,
      used: ((props.query.result?.Used || 0) / 1000).toFixed(3) + 's',
      sql: props.query.result?.SQL || '',
      hasMore: props.query.result?.HasMore || false
    }
  }, [props.query.result])
  const confirm = useConfirm()

  useEffect(() => {
    setSelection(null)
  }, [props.query.result])

  return (
    <div className={`flex flex-col h-full ${props.className}`}>
      <div className="h-8 flex text-sm px-1.5 py-2 border-t-(length:--border-width) border-b-(length:--border-width) border-(--border-color)">
        <div className="flex-1 flex items-center">
          <div>Results</div>
          <div className="flex-1 min-w-0 truncate items-center ml-1.5 text-sm">
            {props.query.result && (
              <span className="mr-1.5 text-gray-500">
                {result.hasMore ? 'First ' : ''}
                {String(result.rowTotal).replace(/(?<=\d+)(?=(\d{3})+$)/g, ',')}&nbsp;rows,&nbsp;
                {String(result.columnTotal).replace(/(?<=\d+)(?=(\d{3})+$)/g, ',')}&nbsp;columns&nbsp;
                returned in {result.used}
              </span>
            )}
          </div>
          {props.query.result && (
            <div className="flex items-center gap-1.5">
              <DropdownMenu.Root>
                <DropdownMenu.Trigger>
                  <button className="w-6 h-6 flex items-center justify-center cursor-pointer rounded-sm text-gray-400 hover:text-gray-600 hover:bg-black/10"><EllipsisIcon size={15} /></button>
                </DropdownMenu.Trigger>
                <DropdownMenu.Content size={"1"}>
                  {selection && (
                    <DropdownMenu.Item shortcut="Cmd/Ctrl + C" onClick={() => {
                      if (!grid.current) return
                      const text = grid.current.getSelectionText()
                      navigator.clipboard.writeText(text)
                      toast.success('Copied selected ok')
                    }}>Copy selection</DropdownMenu.Item>
                  )}
                  <DropdownMenu.Item onClick={() => {
                    if (!grid.current) return
                    const text = grid.current.getResultText()
                    navigator.clipboard.writeText(text)
                    toast.success('Copied result ok')
                  }}>Copy all result</DropdownMenu.Item>
                  <DropdownMenu.Item onClick={async () => {
                    const ok = await confirm({
                      title: 'Export confirm',
                      content: 'Export result to csv file?'
                    })
                    if (!ok) return
                    if (!grid.current) return

                    const text = grid.current.getResultCsvText()
                    const promise = service.QueryService.ExporResultToCsv(text)
                    toast.promise(promise, {
                      loading: 'Exporting...',
                      success: (file) => {
                        return `Export successful to ${file}`
                      },
                      error: err => {
                        return 'Export failed: ' + (err as Error).message
                      },
                    })
                  }}>Export to csv file</DropdownMenu.Item>
                </DropdownMenu.Content>
              </DropdownMenu.Root>
              <div className="px-0.5 py-0.5 bg-gray-200 flex gap-1 rounded-sm dark:bg-black">
                {[['grid', 'GRID'], ['json', 'JSON']].map(e => (
                  <button className={`px-1 rounded-sm cursor-pointer hover:bg-gray-300 dark:hover:bg-gray-900 ${e[0] === viewType && 'bg-white! dark:bg-gray-800!'}`}
                    key={e[0]}
                    onClick={() => {
                      setViewType(e[0] as any)
                    }}
                    >{e[1]}</button>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>
      <div className="flex-1 min-h-0">
        {props.query.result && (
          viewType === 'grid'
            ? (
              <QueryResultDataGridView
                ref={grid}
                query={props.query}
                onSelection={setSelection}
              />
            )
            : viewType === 'json'
              ? (
                <QueryResultJSONView
                  query={props.query}
                />
              ) : (
                <div className="p-1.5">TODO</div>
              )
        )}
        {props.query.errmsg && (
          <div className="h-full overflow-auto p-1.5 break-after-all">
            <pre className="text-sm text-red-500"><code>{props.query.errmsg}</code></pre>
          </div>
        )}
      </div>
      <div className="flex h-8 px-2 py-0.5 text-sm items-center border-t-(length:--border-width) border-(--border-color) bg-(--query-bottom-bar-bg)">
        <div className="flex-1 truncate overflow-hidden px-1.5 font-medium text-gray-500 text-center">{result.sql}</div>
      </div>
    </div>
  )
}
