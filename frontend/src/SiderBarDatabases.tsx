import * as service from '../bindings/changeme/service'
import { useEffect } from 'react'
import { useLoadDatabase, useViewState } from './Context'
import { LockClosedIcon, TrashIcon, UpdateIcon } from '@radix-ui/react-icons'
import { useConfirm } from './ConfirmProvider'
import { toast } from 'sonner'
import { DatabaseIcon } from 'lucide-react'

function dbIcon(type: string) {
  switch (type) {
    case 'memory':
      return (
        <svg width="16" viewBox="0 0 16 16" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M8 12C10.2091 12 12 10.2091 12 8C12 5.79086 10.2091 4 8 4C5.79086 4 4 5.79086 4 8C4 10.2091 5.79086 12 8 12Z" stroke="currentColor"></path>
          <path d="M8 14C11.3137 14 14 11.3137 14 8C14 4.68629 11.3137 2 8 2C4.68629 2 2 4.68629 2 8C2 11.3137 4.68629 14 8 14Z" stroke="currentColor" strokeDasharray="2 1"></path>
        </svg>
      )
    default:
      return <DatabaseIcon size={16} />
  }
}

export function SiderBarDatabases() {
  const [state] = useViewState()
  const confirm = useConfirm()
  const load = useLoadDatabase()

  useEffect(() => {
    load()
  }, [])
  return (
    <div className="px-2">
      <div className="flex px-2">
        <div className="flex-1 text-sm text-(--sider-bar-section-text-color) truncate">Databases</div>
        <div className="flex gap-1.5 items-center">
          <button className="px-1 py-1 rounded-sm cursor-pointer text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150"
            onClick={() => load()}
          ><UpdateIcon className="w-4 h-4"/></button>
        </div>
      </div>
      <div>
        {state.databases?.map(e => (
          <div key={e.Name} className="px-2 py-1 group mb-0.5 flex items-center rounded-sm cursor-pointer hover:bg-(--sider-bar-hover-bg)">
            <div className="flex-1 flex items-center min-w-0">
              <span className="mr-1.5 text-(--sider-bar-icon-color)">{dbIcon(e.Type === 'duckdb' && e.Path === null ? 'memory' : e.Type)}</span>
              <span className="truncate">{e.Name}</span>
              {e.Readonly && (<span className="ml-1.5 text-(--sider-bar-muted-text-color)"><LockClosedIcon /></span>)}
            </div>
            <div className="flex items-center">
              <button className="px-1 py-1 rounded-sm cursor-pointer hidden group-hover:block text-(--sider-bar-delete-btn-text-color) hover:text-(--sider-bar-delete-btn-text-hover-color) hover:bg-(--sider-bar-delete-btn-hover-bg-color) transition-colors duration-150"
                onClick={async () => {
                  const confirmed = await confirm({
                    title: 'Confirm',
                    confirmText: 'Detach',
                    content: <div>Are you sure detach database "<span className="font-bold">{e.Name}</span>"?</div>
                  })
                  if (!confirmed) return

                  service.QueryService.DetachDatabase(e.Name).then(() => {
                    toast.success('Database has been detached')
                    load()
                  }).catch(err => {
                    toast.error('Detach database failed:', {
                      description: (err as Error).message
                    })
                  })
                }}
              ><TrashIcon /></button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
