import { useEffect, useMemo, useState } from 'react'
import { useViewState } from './Context'
import * as service from '../bindings/changeme/service'
import { PlusIcon, TrashIcon, UpdateIcon } from '@radix-ui/react-icons'
import { Button, Dialog, Flex, TextField } from '@radix-ui/themes'
import { useConfirm } from './ConfirmProvider'

export function SiderBarPanels() {
  const [state, setState] = useViewState()
  const activeId = useMemo(() => {
    return state.activePanels?.find(e => e.active)?.id
  }, [state.activePanels])
  const confirm = useConfirm()
  const [newPanelTitle, setNewPanelTitle] = useState('')
  const [createDialogOpen, setCreateDialogOpen] = useState(false)

  const load = () => {
    service.PanelService.GetPanels().then(arr => {
      setState(prev => {
        prev.panels = arr || []
        return prev
      })
    })
  }

  useEffect(() => {
    load()
  }, [])
  return (
    <div className="px-2">
      <div className="flex px-2">
        <div className="flex-1 text-sm text-(--sider-bar-section-text-color) truncate">Panels</div>
        <div className="flex gap-1.5 items-center">
          <button className="px-1 py-1 rounded-sm cursor-pointer text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150"
            onClick={() => load()}
          ><UpdateIcon className="w-4 h-4"/></button>
          <Dialog.Root open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
            <Dialog.Trigger
              onClick={() => setNewPanelTitle('')}
            >
              <button className="px-1 py-1 rounded-sm cursor-pointer text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150"
              ><PlusIcon className="w-4 h-4"/></button>
            </Dialog.Trigger>
            <Dialog.Content maxWidth="450px">
              <Dialog.Title>New Panel</Dialog.Title>
              <TextField.Root
                autoFocus
                placeholder="Panel title"
                value={newPanelTitle}
                onChange={event => setNewPanelTitle(event.target.value)}
              />
              <Flex gap="3" mt="4" justify="end">
                <Button variant="soft" color="gray" onClick={() => setCreateDialogOpen(false)}>Cancel</Button>
                <Button
                  onClick={async () => {
                    const name = newPanelTitle.trim()
                    if (!name) return

                    await service.PanelService.SavePanel({
                      Id: '',
                      Title: name,
                      DBName: '',
                      Schema: '',
                      Content: ''
                    })
                    setCreateDialogOpen(false)
                    await load()
                  }}
                >Create</Button>
              </Flex>
            </Dialog.Content>
          </Dialog.Root>
        </div>
      </div>
      <div>
        {state.panels?.map(e => (
          <div key={e.Id} className={`px-2 py-1 mb-0.5 group flex items-center rounded-sm cursor-pointer select-none hover:bg-(--sider-bar-hover-bg) ${e.Id === activeId && 'bg-(--active-bg)'}`}
            onClick={() => {
              setState(prev => {
                if (!prev.activePanels) prev.activePanels = []
                let exists = false
                prev.activePanels.forEach(f => {
                  if (f.id === e.Id) {
                    f.active = true
                    exists = true
                  } else {
                    f.active = false
                  }
                })

                if (!exists) {
                  const last = prev.activePanels.at(-1)
                  if (!last || !last.isTemp) {
                    prev.activePanels.push({
                      id: e.Id,
                      title: e.Title,
                      active: true,
                      isTemp: true,
                    })
                  } else {
                    prev.activePanels[prev.activePanels.length - 1] = {
                      id: e.Id,
                      title: e.Title,
                      active: true,
                      isTemp: true,
                    }
                  }
                }
                return prev
              })
            }}
            onDoubleClick={() => {
              setState(prev => {
                if (!prev.activePanels) prev.activePanels = []
                let exists = false
                prev.activePanels.forEach(f => {
                  if (f.id === e.Id) {
                    f.active = true
                    delete f.isTemp
                    exists = true
                  } else {
                    f.active = false
                  }
                })

                if (!exists) {
                  const last = prev.activePanels.at(-1)
                  if (!last || !last.isTemp) {
                    prev.activePanels.push({
                      id: e.Id,
                      title: e.Title,
                      active: true,
                    })
                  } else {
                    prev.activePanels[prev.activePanels.length - 1] = {
                      id: e.Id,
                      title: e.Title,
                      active: true,
                    }
                  }
                }
                return prev
              })
            }}
          >
            <div className="flex-1 truncate">{e.Title}</div>
            <div className="flex items-center">
              <button className="px-1 py-1 rounded-sm cursor-pointer hidden group-hover:block text-(--sider-bar-delete-btn-text-color) hover:text-(--sider-bar-delete-btn-text-hover-color) hover:bg-(--sider-bar-delete-btn-hover-bg-color) transition-colors duration-150"
                onClick={async (event) => {
                  event.stopPropagation()
                  const confirmed = await confirm({
                    title: 'Confirm',
                    content: <div>Are you sure delete panel "<span className="font-bold">{e.Title}</span>"? Once permanently deleted, it cannot be restored.</div>
                  })
                  if (!confirmed) return

                  await service.PanelService.DeletePanel(e.Id)
                  setState(prev => {
                    const index = prev.activePanels?.findIndex(f => f.id === e.Id)
                    if (index !== undefined && index > -1) {
                      if (prev.activePanels?.[index]?.active) {
                      const i = index > 0 ? index - 1 : index + 1
                      if (prev.activePanels[i]) {
                        prev.activePanels[i].active = true
                      }
                    }
                    prev.activePanels?.splice(index, 1)
                    }
                  })
                  load()
                }}
              ><TrashIcon /></button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
