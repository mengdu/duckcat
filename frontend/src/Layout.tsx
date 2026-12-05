import { useState } from 'react'
import { Group, Panel, usePanelRef } from 'react-resizable-panels'
import { ContextProvider } from './Context'
import Query from './Query'
import * as utils from './utils'
import SiderBar from './SiderBar'
// import { Chat } from './Chat'
// import { AppHeader } from './AppHeader'

export default function QueryLayout() {
  const [initialLayout] = useState(() => utils.loadLayout(['side', 'main']))
  const [collapsed, setCollapsed] = useState(initialLayout.left === 0)
  const sidebar = usePanelRef()

  const toggleSidebar = () => {
    const panel = sidebar.current
    if (!panel) return

    if (panel.isCollapsed()) {
      panel.expand()
      setCollapsed(false)
    } else {
      panel.collapse()
      setCollapsed(true)
    }
  }

  return (
    <div className="h-screen w-screen flex flex-col overflow-hidden [--default-contextmenu:hide]">
      {/* <AppHeader
        toggleSidebar={toggleSidebar}
        collapsed={collapsed}
      /> */}
      <div className="flex-1 overflow-hidden">
        <ContextProvider>
          <Group
            orientation='horizontal'
            defaultLayout={initialLayout}
            onLayoutChanged={utils.onLayoutChanged}
            >
            <Panel
              id="side"
              panelRef={sidebar}
              collapsible
              minSize="180px"
              onResize={({ inPixels }) => setCollapsed(sidebar.current?.isCollapsed() ?? inPixels < 1)}
            >
              <SiderBar />
            </Panel>
            <Panel id="main" className="min-w-0">
              <Query
                sidebarCollapsed={collapsed}
                onToggleSidebar={toggleSidebar}
              />
            </Panel>
            {/* <Panel id="chat" className="min-w-0">
              <Chat />
            </Panel> */}
          </Group>
        </ContextProvider>
      </div>
    </div>
  )
}
