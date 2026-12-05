import { useViewState } from './Context'
import * as service from '../bindings/changeme/service'
import { XIcon } from 'lucide-react'
import { useConfirm } from './ConfirmProvider'
import { toast } from 'sonner'
import { DotFilledIcon } from '@radix-ui/react-icons'
import { useState, type DragEvent } from 'react'

function isDirty(old?: {
  content?: string
  dbname?: string
  schema?: string
}, panel?: service.Panel) {
  if (!old && !panel) return false
  if (!old || !panel) return true

  return panel.Content !== old.content
    || panel.DBName !== old.dbname
    || panel.Schema !== old.schema
}

export function QueryPanelTabs() {
  const [state, setState] = useViewState()
  const confirmed = useConfirm()
  const [draggedId, setDraggedId] = useState<string>()
  const [dropTarget, setDropTarget] = useState<{ id: string, after: boolean }>()

  const updateDropTarget = (event: DragEvent<HTMLDivElement>, id: string) => {
    event.preventDefault()
    event.dataTransfer.dropEffect = 'move'
    if (draggedId === id) {
      setDropTarget(undefined)
      return
    }

    const rect = event.currentTarget.getBoundingClientRect()
    setDropTarget({
      id,
      after: event.clientX >= rect.left + rect.width / 2,
    })
  }

  const reorderPanels = (targetId: string, after: boolean) => {
    if (!draggedId || draggedId === targetId) return

    setState(prev => {
      const panels = prev.activePanels
      if (!panels) return

      const sourceIndex = panels.findIndex(panel => panel.id === draggedId)
      if (sourceIndex < 0) return

      const [source] = panels.splice(sourceIndex, 1)
      const targetIndex = panels.findIndex(panel => panel.id === targetId)
      if (targetIndex < 0) {
        panels.splice(sourceIndex, 0, source)
        return
      }

      panels.splice(targetIndex + (after ? 1 : 0), 0, source)
    })
  }

  return (
    <div className="w-full flex overflow-x-auto scrollbar-sm">
      {state.activePanels?.map(e => (
        <div key={e.id}
          draggable
          className={`max-w-40 min-w-25 shrink-0 text-[13px] flex items-center cursor-pointer active:cursor-grabbing select-none px-1.5 py-1 hover:bg-(--hover-bg) ${e.active && 'border-b-2 border-b-blue-500 bg-gray-100 dark:bg-gray-300/10'} ${e.isTemp && 'italic'} ${draggedId === e.id && 'opacity-50'}`}
          style={dropTarget?.id === e.id ? {
            boxShadow: dropTarget.after
              ? 'inset -2px 0 0 #3b82f6'
              : 'inset 2px 0 0 #3b82f6',
          } : undefined}
          onDragStart={event => {
            event.dataTransfer.effectAllowed = 'move'
            event.dataTransfer.setData('text/plain', e.id)
            setDraggedId(e.id)
          }}
          onDragOver={event => updateDropTarget(event, e.id)}
          onDrop={event => {
            event.preventDefault()
            const rect = event.currentTarget.getBoundingClientRect()
            reorderPanels(e.id, event.clientX >= rect.left + rect.width / 2)
            setDraggedId(undefined)
            setDropTarget(undefined)
          }}
          onDragEnd={() => {
            setDraggedId(undefined)
            setDropTarget(undefined)
          }}
          onClick={() => {
            setState(prev => {
              prev.activePanels?.forEach(f => {
                f.active = e.id === f.id
              })
              return prev
            })
          }}
          onDoubleClick={async () => {
            setState(prev => {
              const index = prev.activePanels?.findIndex(f => f.id === e.id)
              if (index !== undefined) {
                delete prev.activePanels?.[index].isTemp
              }
              return prev
            })
          }}
        >
          <div className="flex-1 truncate pr-1">{e.title}</div>
          <div className="flex items-center">
            <button className="rounded-sm p-0.5 group cursor-pointer opacity-50 hover:bg-gray-300 hover:opacity-100 dark:hover:bg-black/10"
              onClick={async (event) => {
                event.stopPropagation()
                if (isDirty(e.old, e.detail)) {
                  const ok = await confirmed({
                    title: `Do you want to save the changes you made to ${e.title}?`,
                    content: <p>Your changes will be lost if you don't save them.</p>,
                    confirmText: 'Save',
                    extraText: 'Don’t Save',
                    cancelText: 'Cancel',
                  })
                  if (!ok) return

                  if (ok === true) {
                    await service.PanelService.SavePanel({
                      Id: e.id,
                      Title: e.title,
                      DBName: e.detail?.DBName || '',
                      Schema: e.detail?.Schema || '',
                      Content: e.detail?.Content || '',
                    }).catch(err => {
                      toast.error('SavePanel failed:', {
                        description: (err as Error).message
                      })
                    })
                  }
                }
                setState(prev => {
                  const index = prev.activePanels?.findIndex(f => f.id === e.id)
                  if (index !== undefined) {
                    if (prev.activePanels?.[index]?.active) {
                      const i = index > 0 ? index - 1 : index + 1
                      if (prev.activePanels[i]) {
                        prev.activePanels[i].active = true
                      }
                    }
                    prev.activePanels?.splice(index, 1)
                  }
                  
                  return prev
                })
                service.QueryService.ReleaseQuery(e.id || '')
              }}
            >{isDirty(e.old, e.detail)
              ? <><DotFilledIcon className="group-hover:hidden" /><XIcon className="hidden group-hover:block" size={12}/></> 
              : <XIcon size={12} />
              }
            </button>
          </div>
        </div>
      ))}
    </div>
  )
}
