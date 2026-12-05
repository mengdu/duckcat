import { useCallback, useMemo, useRef } from 'react'
import type { QueryState } from './Context'
import { CopyIcon } from 'lucide-react'
import { ObjectViewer, ObjectViewLabel } from '@lanyue/react-object-viewer'
import { toast } from 'sonner'
import { useVirtualizer } from '@tanstack/react-virtual'

function Line(props: {
  index: number
  value: any
}) {
  return (
    <ObjectViewer
      className="[&+&]:mt-0! p-0!"
      name={String(props.index + 1)}
      value={props.value}
      showInlineMax={10}
      showIcon
      showIndentLine
      canClickLabelExpand
      nodeRenderer={(name, key, type, descriptor, level, expand) => {
        return (
          <>
            <ObjectViewLabel showIcon={level > 0} name={name} keyName={key} type={type} descriptor={descriptor} expend={level > 0 ? expand : false} />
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

export function QueryResultJSONView(props: {
  query: QueryState
}) {
  const parentRef = useRef<HTMLDivElement>(null)
  const getScrollElement = useCallback(() => {
    return parentRef.current
  }, [])
  const estimateSize = useCallback(() => 16, [])

  const rows = useMemo(() => {
    const fields = props.query?.result?.Fields || []
    return props.query?.result?.Data?.map(e => {
      const o: Record<string, any> = {}
      for (let i = 0; i < fields.length; i++) {
        o[fields[i].Name] = e![i]
      }
      return o
    }) || []
  }, [props.query])

  const rowVirtualizer = useVirtualizer({
    horizontal: false,
    count: props.query?.result?.Data?.length ?? 0,
    getScrollElement: getScrollElement,
    estimateSize: estimateSize,
    overscan: 5,
  })
  const rowItems = rowVirtualizer.getVirtualItems()

  return (
    <div className="json-view h-full p-2 text-sm overflow-auto dark:bg-[#1F232B]" ref={parentRef}>
      {!props?.query?.loading && props?.query?.result && (
        <div
          className="relative"
          style={{
            height: `${rowVirtualizer.getTotalSize()}px`,
          }}
        >
          {rowItems.map(e => (
            <div
              key={e.index}
              ref={rowVirtualizer.measureElement}
              data-index={e.index}
              className="absolute w-full pr-1.5 rounded-sm hover:bg-gray-100 dark:hover:bg-black/10"
              style={{
                transform: `translateY(${e.start}px)`,
              }}
            >
              <Line index={e.index} value={rows[e.index]} />
            </div>
          ))}
        </div>
      )}
      {props?.query?.errmsg && (
        <div className="h-full overflow-auto break-after-all">
          <pre className="text-sm text-red-500"><code>{props?.query?.errmsg}</code></pre>
        </div>
      )}
    </div>
  )
}
