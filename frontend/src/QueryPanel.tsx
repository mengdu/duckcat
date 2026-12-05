import { useState } from 'react'
import { Group, Panel, type Layout } from 'react-resizable-panels'
import '@lanyue/react-data-grid/dist/index.css'
import { QueryEditor } from './QueryEditor'
import { QueryResult } from './QueryResult'
import { type ActivePanel, type QueryState } from './Context'

const LAYOUT_KEY = 'editor.layout'
const DEFAULT_LAYOUT: Layout = { editor: 50, result: 50 }

export function QueryPanel(props: {
  show: boolean
  panel: ActivePanel
}) {
  const [query, setQuery] = useState<QueryState>({})

  function loadLayout(id: string): Layout {
    try {
      const raw = localStorage.getItem(LAYOUT_KEY + ':' + id)
      if (raw) return JSON.parse(raw) as Layout
    } catch { /* ignore corrupt data */ }
    return DEFAULT_LAYOUT
  }

  const onLayoutChanged = (layout: Layout) => {
    localStorage.setItem(LAYOUT_KEY + ':' + props.panel.id, JSON.stringify(layout))
  }

  return (
    <div className={`h-full ${props.show ? '' : 'hidden'}`}>
      <Group
        orientation="vertical"
        defaultLayout={loadLayout(props.panel.id)}
        onLayoutChanged={onLayoutChanged}
      >
        <Panel className="flex flex-col" id="editor" minSize={'10%'} maxSize={'80%'}>
          <QueryEditor panel={props.panel} query={query} onQueryChange={setQuery} />
        </Panel>
        <Panel id="result">
          <QueryResult query={query} />
        </Panel>
      </Group>
    </div>
  )
}
