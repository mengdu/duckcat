import '@lanyue/react-data-grid/dist/index.css'
import { QueryPanelTabs } from './QueryPanelTabs'
import { useViewState } from './Context'
import { QueryPanel } from './QueryPanel'

export default function (props: {
  sidebarCollapsed: boolean
  onToggleSidebar: () => void
  className?: string
}) {
  const [state] = useViewState()
  return (
    <div className={`h-full flex flex-col overflow-hidden bg-(--content-bg) ${props.className ?? ''}`}>
      <div className="shrink-0">
        <QueryPanelTabs />
      </div>
      {state.activePanels?.map(e => (
        <QueryPanel
          key={e.id}
          show={Boolean(e.active)}
          panel={e}
        />
      ))}
    </div>
  )
}
