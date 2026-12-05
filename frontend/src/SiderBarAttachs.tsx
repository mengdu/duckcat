import { useEffect, useState } from 'react'
import * as service from '../bindings/changeme/service'
import { useLoadDatabase, useViewState } from './Context'
import { FrameIcon, Link2Icon, Pencil2Icon, PlusIcon, TrashIcon, UpdateIcon } from '@radix-ui/react-icons'
import { Button, Dialog, Flex, TextField } from '@radix-ui/themes'
import { useConfirm } from './ConfirmProvider'
import { toast } from 'sonner'
import { useImmer } from 'use-immer'

const attachTypes = [
  {type: 'duckdb', label: 'Duckdb', comment: 'eg: /path/to/my.duckdb or :memory:'},
  {type: 'mysql', label: 'MySQL', comment: 'eg: host=localhost port=3306 user=root password= database=test'},
  {type: 'postgres', label: 'PostgreSQL', comment: 'eg: host=127.0.0.1 port=5432 dbname=test user=postgres password='},
  {type: 'sqlite', label: 'SQLite', comment: 'eg: /path/to/my.db'},
]

export function SiderBarAttachs() {
  const [state, setState] = useViewState()
  const confirm = useConfirm()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editAttach, setEditAttach] = useImmer<Partial<service.Attach>>({})
  const loadDatabase = useLoadDatabase()

  const load = () => {
    service.QueryService.GetAttachList().then(arr => {
      setState(prev => {
        prev.attachs = arr || []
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
        <div className="flex-1 text-sm text-(--sider-bar-section-text-color) truncate">Attachs</div>
        <div className="flex gap-1.5 items-center">
          <button className="px-1 py-1 rounded-sm cursor-pointer text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150" onClick={() => load()}>
            <UpdateIcon className="w-4 h-4" />
          </button>
          <Dialog.Root open={dialogOpen} onOpenChange={setDialogOpen}>
            <Dialog.Trigger
              onClick={() => {
                setEditAttach({
                  Type: 'duckdb'
                })
              }}
            >
              <button className="px-1 py-1 rounded-sm cursor-pointer text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150">
                <PlusIcon className="w-4 h-4" />
              </button>
            </Dialog.Trigger>
            <Dialog.Content maxWidth="450px">
              <Dialog.Title>{editAttach.Id ? 'Edit attach' : 'Add attach'}</Dialog.Title>
              <Flex direction="column" gap="3">
                <label className="text-sm">
                  <span className="block mb-1">Title</span>
                  <TextField.Root autoFocus
                    value={editAttach.Title}
                    onChange={e => {
                      setEditAttach(prev => {
                        prev.Title = e.target.value
                        return prev
                      })
                    }}
                    placeholder="Display name"
                  />
                </label>
                <label className="text-sm">
                  <span className="block mb-1">Type</span>
                  <select className="select w-full h-10 px-2"
                    value={editAttach.Type} 
                    onChange={e => {
                      setEditAttach(prev => {
                        prev.Type = e.target.value
                        return prev
                      })
                    }}
                  >
                    {attachTypes.map(item => (
                      <option key={item.type} value={item.type}>{item.label}</option>
                    ))}
                  </select>
                </label>
                <label className="text-sm">
                  <span className="block mb-1">Path</span>
                  <TextField.Root
                    value={editAttach.Path}
                    onChange={e => {
                      setEditAttach(prev => {
                        prev.Path = e.target.value
                        return prev
                      })
                    }}
                    placeholder={attachTypes.find(e => e.type === editAttach.Type)?.comment}
                  />
                </label>
                <label className="text-sm">
                  <span className="block mb-1">Alias{editAttach.Type !== 'duckdb' && ' *'}</span>
                  <TextField.Root
                    value={editAttach.Alias}
                    onChange={e => {
                      setEditAttach(prev => {
                        prev.Alias = e.target.value
                      })
                    }}
                    placeholder={editAttach.Type === 'duckdb' ? 'Optional' : 'Required'}
                  />
                </label>
                <div className="flex items-center gap-2 text-sm cursor-pointer">
                  <label>
                    <input type="checkbox"
                      checked={editAttach.Readonly}
                      onChange={e => setEditAttach(prev => {
                        prev.Readonly = e.target.checked
                      })}
                    />&nbsp;Read only
                  </label>
                  <label>
                    <input type="checkbox"
                      checked={editAttach.Manual}
                      onChange={e => setEditAttach(prev => {
                        prev.Manual = e.target.checked
                      })}
                    />&nbsp;Manual attach
                  </label>
                </div>
              </Flex>
              <Flex gap="3" mt="4" justify="end">
                <Button variant="soft" color="gray" onClick={() => setDialogOpen(false)}>Cancel</Button>
                <Button onClick={async () => {
                  console.log(editAttach)
                  if (!editAttach.Title) {
                    toast.warning('Title required')
                    return
                  }
                  if (!editAttach.Type) {
                    toast.warning('Type required')
                    return
                  }
                  if (editAttach.Type !== 'duckdb' && !editAttach.Path) {
                    toast.warning('Path required')
                    return
                  }
                  if (editAttach.Type !== 'duckdb' && !editAttach.Alias) {
                    toast.warning('Alias required')
                    return
                  }

                  service.QueryService.SaveAttach({
                    Id: editAttach.Id || 0,
                    Title: editAttach.Title!,
                    Type: editAttach.Type,
                    Path: editAttach.Path || ':memory:',
                    Alias: editAttach.Alias || '',
                    Readonly: editAttach.Readonly ?? false,
                    Manual: editAttach.Manual ?? false,
                  }).then(() => {
                    setDialogOpen(false)
                    load()
                  }).catch(err => {
                    toast.error('Attach database failed', { description: (err as Error).message })
                  })
                }}>Save</Button>
              </Flex>
            </Dialog.Content>
          </Dialog.Root>
        </div>
      </div>
      <div>
        {state.attachs?.map(e => (
          <div key={e.Id} className="px-2 py-1 group mb-0.5 flex items-center rounded-sm cursor-pointer hover:bg-(--sider-bar-hover-bg)">
            <div className="flex-1 flex items-center truncate">
              <span className="mr-1.5 text-(--sider-bar-icon-color)"><FrameIcon width={14} height={14} /></span>
              <span className="truncate">{e.Title}</span>
              {e.Manual && <span className="ml-1 text-xs text-(--sider-bar-muted-text-color)">manual</span>}
            </div>
            <div className="flex gap-1 items-center">
              <button className="px-1 py-1 rounded-sm cursor-pointer hidden group-hover:block text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150"
                onClick={() => {
                  service.QueryService.Attach(e).then(() => {
                    toast.success(<div>Attach <span className="font-bold">{e.Title}</span> successful</div>)
                    loadDatabase()
                  }).catch(err => {
                    toast.error('Attach failed', { description: (err as Error).message })
                  })
                }}
              ><Link2Icon /></button>
              <button className="px-1 py-1 rounded-sm cursor-pointer hidden group-hover:block text-(--sider-bar-icon-color) hover:text-(--sider-bar-icon-hover-color) hover:bg-(--sider-bar-control-hover-bg) transition-colors duration-150"
                onClick={async () => {
                  setEditAttach(e)
                  setDialogOpen(true)
                }}
              ><Pencil2Icon /></button>
              <button className="px-1 py-1 rounded-sm cursor-pointer hidden group-hover:block text-(--sider-bar-delete-btn-text-color) hover:text-(--sider-bar-delete-btn-text-hover-color) hover:bg-(--sider-bar-delete-btn-hover-bg-color) transition-colors duration-150"
                onClick={async () => {
                  const confirmed = await confirm({
                    title: 'Confirm',
                    confirmText: 'Delete',
                    content: <div>Are you sure delete attach "<span className="font-bold">{e.Title}</span>"?</div>
                  })
                  if (!confirmed) return
                  try {
                    await service.QueryService.RemoveAttach(e.Id)
                    await load()
                    const databases = await service.QueryService.GetDatabases()
                    setState(prev => {
                      prev.databases = databases || []
                    })
                    toast.success(<div>Delete attach <span className="font-bold">{e.Title}</span> successful</div>)
                  } catch (err) {
                    toast.error('Remove attach failed', { description: (err as Error).message })
                  }
                }}
              ><TrashIcon /></button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
