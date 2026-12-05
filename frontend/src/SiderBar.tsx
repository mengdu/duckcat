import { SiderBarPanels } from './SiderBarPanels'
import { SiderBarDatabases } from './SiderBarDatabases'
import { SiderBarAttachs } from './SiderBarAttachs'
import { SiderBarSettings } from './SiderBarSettings'

export default function SiderBar() {
  return (
    <div className="siderbar flex flex-col h-full pt-1.5 [background:var(--sider-bar-bg)] border-r-(length:--border-width) border-(--sider-bar-border)">
      <div className="flex-1 overflow-auto">
        <SiderBarPanels />
        <SiderBarDatabases />
        <SiderBarAttachs />
      </div>
      <div className="h-8 text-sm border-t-(length:--border-width) border-(--sider-bar-border)">
        <SiderBarSettings />
      </div>
    </div>
  )
}
