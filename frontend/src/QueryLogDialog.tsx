import { useCallback, useEffect, useRef, useState } from 'react'
import { Button, Dialog, Spinner, TextField } from '@radix-ui/themes'
import { XIcon } from 'lucide-react'
import { CopyIcon } from 'lucide-react'
import { ObjectViewer, ObjectViewLabel } from '@lanyue/react-object-viewer'
import { toast } from 'sonner'
import { useVirtualizer } from '@tanstack/react-virtual'
import * as service from '../bindings/changeme/service'

function CopyButton(props: {
  text: () => string
}) {
  return (
    <button
      className="opacity-70 cursor-pointer hover:opacity-100"
      onClick={e => {
        e.stopPropagation()
        navigator.clipboard.writeText(props.text())
        toast.success('Copied result ok')
      }}
    ><CopyIcon size={13}/></button>
  )
}

function Line(props: {
  index: number
  value: service.QueryLog
}) {
  return (
    <ObjectViewer
      className="[&+&]:mt-0! p-0!"
      value={props.value}
      showInlineMax={10}
      showIcon
      showIndentLine
      canClickLabelExpand
      nodeRenderer={(name, key, type, descriptor, level, expand) => {
        if (level === 0) {
          return (
            <div className="flex truncate gap-1.5">
              <div className="text-gray-400">{props.value.Ts}</div>
              <div className={`w-12 text-center ${props.value.Level === 'error' ? 'text-red-500' : ''}`}>{props.value.Level}</div>
              <div className={`flex-1 truncate min-w-0`}>{props.value.SQL}</div>
              <div>
                <CopyButton
                  text={() => {
                    return props.value.SQL
                  }}
                />
              </div>
            </div>
          )
        }
        return (
          <>
            <ObjectViewLabel name={name} keyName={key} type={type} descriptor={descriptor} expend={expand} />
            {(
              <button
                className="hidden [.object-viewer-label:hover_&]:block ml-1 opacity-70 cursor-pointer hover:opacity-100"
                onClick={e => {
                  e.stopPropagation()
                  navigator.clipboard.writeText(typeof descriptor.value === 'object' ? JSON.stringify(descriptor.value) : descriptor.value)
                  toast.success('Copied result ok')
                }}
              ><CopyIcon size={13}/></button>
            )}
          </>
        )
      }}
    />
  )
}

function LogView(props: {
  logs: service.QueryLog[]
}) {
  const parentRef = useRef<HTMLDivElement>(null)
  const getScrollElement = useCallback(() => {
    return parentRef.current
  }, [])
  const estimateSize = useCallback(() => 19, [])

  const rowVirtualizer = useVirtualizer({
    horizontal: false,
    count: props.logs.length,
    getScrollElement: getScrollElement,
    estimateSize: estimateSize,
    overscan: 15,
  })
  const rowItems = rowVirtualizer.getVirtualItems()

  return (
    <div className="json-view h-full p-2 text-sm overflow-auto dark:bg-[#1F232B]" ref={parentRef}>
      <div
        className="relative"
        style={{
          height: `${rowVirtualizer.getTotalSize()}px`,
        }}
      >
        {rowItems.map((e) => (
          <div
            key={e.index}
            ref={rowVirtualizer.measureElement}
            data-index={e.index}
            className="absolute w-full pr-1.5 rounded-sm hover:bg-gray-100 dark:hover:bg-black/10"
            style={{
              transform: `translateY(${e.start}px)`,
            }}
          >
            <Line index={e.index} value={props.logs[e.index]} />
          </div>
        ))}
      </div>
    </div>
  )
}

export function QueryLogDialog(props: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const [level, setLevel] = useState('')
  const [keyword, setKeyword] = useState('')
  const [logs, setLogs] = useState<service.QueryLog[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSearch = () => {
    setLoading(true)
    setError('')
    service.QueryService.GetQueryLogs({
      Level: level,
      Keyword: keyword,
      Limit: 2000,
    }).then(res => {
      setLogs(res || [])
    }).catch(err => {
      setError((err as Error).message || String(err))
    }).finally(() => {
      setLoading(false)
    })
  }

  useEffect(() => {
    if (!props.open) return
    handleSearch()
  }, [props.open])

  return (
    <Dialog.Root open={props.open} onOpenChange={props.onOpenChange}>
      <Dialog.Content
        maxWidth="920px"
        className="flex flex-col overflow-hidden"
      >
        <Dialog.Title>Query logs</Dialog.Title>
        <Dialog.Close>
          <button
            className="absolute right-4 top-4 flex size-7 cursor-pointer items-center justify-center rounded text-gray-400 hover:bg-black/5 hover:text-gray-700 dark:hover:bg-white/10 dark:hover:text-gray-200"
            title="Close"
          >
            <XIcon size={16} />
          </button>
        </Dialog.Close>
        <div className="flex gap-1.5">
          <select
            className="select h-[25px] rounded border border-gray-300 bg-white px-2 text-sm text-gray-700 outline-none focus:border-blue-500 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200"
            value={level}
            onChange={e => setLevel(e.target.value)}
          >
            <option value="">All levels</option>
            <option value="info">Info</option>
            <option value="error">Error</option>
            <option value="warn">Warn</option>
            <option value="debug">Debug</option>
          </select>
          <div className="flex-1">
            <TextField.Root
              className="h-7"
              size="1"
              value={keyword}
              placeholder="querylog"
              onChange={e => setKeyword(e.target.value)}
            />
          </div>
          <Button type="submit" size="1" disabled={loading} className="cursor-pointer!"
            onClick={handleSearch}
          >
            Search
          </Button>
        </div>

        <div className="h-[55vh] overflow-auto flex-1 mt-1.5 border border-(--border-color) rounded-sm">
          {error ? (
            <div className="text-red-500">{error}</div>
          ) : <LogView logs={logs} />}
        </div>

        <div className="mt-2 flex shrink-0 items-center justify-between text-xs text-gray-400">
          <span><span className="font-bold">{logs.length}</span> logs, newest first</span>
          {loading && logs.length > 0 && <Spinner loading />}
        </div>
      </Dialog.Content>
    </Dialog.Root>
  )
}
