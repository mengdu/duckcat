import { useCallback, useEffect, useMemo, useState } from 'react'
import { Badge, Button, Dialog, Switch, TextField } from '@radix-ui/themes'
import {
  DownloadIcon,
  MagnifyingGlassIcon,
  PlusIcon,
} from '@radix-ui/react-icons'
import * as service from '../bindings/changeme/service'
import { toast } from 'sonner'

export function ExtensionsManager(props: {
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const [extensions, setExtensions] = useState<service.Extension[]>([])
  const [filter, setFilter] = useState('')
  const [loading, setLoading] = useState(true)
  const [busyAction, setBusyAction] = useState('')
  const [installOpen, setInstallOpen] = useState(false)
  const [extensionName, setExtensionName] = useState('')
  const [repository, setRepository] = useState('core')

  const loadExtensions = useCallback(async () => {
    setLoading(true)
    try {
      setExtensions(await service.QueryService.GetExtensions() || [])
    } catch (err) {
      toast.error('Load extensions failed', { description: (err as Error).message })
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!props.open) return
    loadExtensions()
  }, [props.open])

  const filteredExtensions = useMemo(() => {
    const value = filter.trim().toLowerCase()
    if (!value) return extensions
    return extensions.filter(extension => [
      extension.Name,
    ].some(item => item.toLowerCase().includes(value)))
  }, [extensions, filter])

  const openInstall = () => {
    setExtensionName('')
    setRepository('core')
    setInstallOpen(true)
  }

  const installExtension = async () => {
    if (busyAction) return

    const name = extensionName.trim()
    if (!name) {
      toast.warning('Extension name required')
      return
    }

    setBusyAction('install:'+name)
    try {
      await service.QueryService.InstallExtension(name, repository)
      setInstallOpen(false)
      await loadExtensions()
      toast.success(`Extension ${name} installed`)
    } catch (err) {
      toast.error('Install extension failed', { description: (err as Error).message })
    } finally {
      setBusyAction('')
    }
  }

  const loadExtension = async (extension: service.Extension) => {
    setBusyAction(`load:${extension.Name}`)
    try {
      await service.QueryService.LoadExtension(extension.Name)
      await loadExtensions()
      toast.success(`Extension ${extension.Name} loaded`)
    } catch (err) {
      toast.error('Load extension failed', { description: (err as Error).message })
    } finally {
      setBusyAction('')
    }
  }

  const setAutoLoad = async (extension: service.Extension, enabled: boolean) => {
    setBusyAction(`auto:${extension.Name}`)
    try {
      await service.QueryService.SetExtensionAutoLoad(extension.Name, enabled)
      setExtensions(current => current.map(item => item.Name === extension.Name
        ? { ...item, AutoLoad: enabled }
        : item))
    } catch (err) {
      toast.error('Update startup setting failed', { description: (err as Error).message })
    } finally {
      setBusyAction('')
    }
  }

  const handleOpenChange = (open: boolean) => {
    if (!open) {
      setFilter('')
      setLoading(true)
    }
    props.onOpenChange(open)
  }

  return (
    <>
      <Dialog.Root open={props.open} onOpenChange={handleOpenChange}>
        <Dialog.Content maxWidth="760px">
          <Dialog.Title>Extensions</Dialog.Title>

          <div className="flex gap-2 mb-4">
            <TextField.Root
              className="flex-1"
              placeholder="Filter extensions"
              value={filter}
              size={"1"}
              onChange={event => setFilter(event.target.value)}
            >
              <TextField.Slot><MagnifyingGlassIcon /></TextField.Slot>
            </TextField.Root>
            <Button
              onClick={loadExtensions}
              loading={loading}
              variant="soft"
              color="gray"
              size={"1"}
            >
              Refresh
            </Button>
            <Button onClick={openInstall} size={"1"}>
              <PlusIcon /> Install extension
            </Button>
          </div>
          <div className="text-sm text-gray-500 py-1.5"><span className="font-bold">{extensions.length}</span> count</div>
          <div className="max-h-[55vh] overflow-auto border-(length:--border-width) border-(--border-color)">
            <div>
              <div className="sticky top-0 z-10 grid grid-cols-[minmax(220px,1fr)_170px_100px_76px] gap-3 px-3 py-2 text-xs text-gray-500 border-b-(length:--border-width) border-(--border-color) bg-gray-100 dark:bg-gray-950">
                <div>Extension</div>
                <div>Status</div>
                <div>On startup</div>
                <div></div>
              </div>
              {filteredExtensions.map(extension => (
                <div key={extension.Name} className="grid grid-cols-[minmax(220px,1fr)_170px_100px_76px] gap-3 items-center px-3 py-2.5 border-b-(length:--border-width) last:border-b-0 border-(--border-color)">
                  <div className="min-w-0">
                    <div className="font-medium truncate">{extension.Name}</div>
                    <div className="text-xs text-gray-400 truncate" title={extension.Description}>
                      {extension.Description || extension.Version || extension.InstalledFrom}
                    </div>
                  </div>
                  <div className="flex gap-1.5 items-center">
                    <Badge color={extension.Installed ? 'gray' : 'red'} variant="soft">
                      {extension.Installed ? 'Installed' : 'Not installed'}
                    </Badge>
                    {extension.Loaded && <Badge color="green" variant="soft">Loaded</Badge>}
                  </div>
                  <div>
                    <Switch
                      size="1"
                      aria-label={`Load ${extension.Name} on startup`}
                      checked={extension.AutoLoad}
                      disabled={busyAction !== ''}
                      onCheckedChange={checked => setAutoLoad(extension, checked)}
                    />
                  </div>
                  <div className="text-right">
                    {extension.InstallMode === 'NOT_INSTALLED' ? (
                      <Button
                        size="1"
                        disabled={extension.Loaded || busyAction !== ''}
                        loading={busyAction === `install:${extension.Name}`}
                        onClick={() => {
                          setExtensionName(extension.Name)
                          setRepository('core')
                          installExtension()
                        }}
                      >
                        Install
                      </Button>
                    ) : (
                      <Button
                        size="1"
                        disabled={extension.Loaded || busyAction !== ''}
                        onClick={() => loadExtension(extension)}
                        loading={busyAction === `load:${extension.Name}`}
                      >
                        Load
                      </Button>
                    )
                  }
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="flex justify-end mt-4">
            <Dialog.Close>
              <Button variant="soft" color="gray" size={"1"}>Close</Button>
            </Dialog.Close>
          </div>
        </Dialog.Content>
      </Dialog.Root>

      <Dialog.Root open={installOpen} onOpenChange={setInstallOpen}>
        <Dialog.Content maxWidth="420px">
          <Dialog.Title>Install extension</Dialog.Title>
          <div className="flex flex-col gap-3">
            <label className="text-sm">
              <span className="block mb-1">Name</span>
              <TextField.Root
                autoFocus
                placeholder="e.g. spatial"
                value={extensionName}
                onChange={event => setExtensionName(event.target.value)}
                onKeyDown={event => {
                  if (event.key === 'Enter') installExtension()
                }}
              />
            </label>
            <label className="text-sm">
              <span className="block mb-1">Repository</span>
              <select
                className="select w-full h-10 px-2"
                value={repository}
                onChange={event => setRepository(event.target.value)}
              >
                <option value="core">Core</option>
                <option value="community">Community</option>
              </select>
            </label>
          </div>
          <div className="flex gap-3 justify-end mt-4">
            <Button variant="soft" color="gray" disabled={busyAction !== ''} onClick={() => setInstallOpen(false)}>
              Cancel
            </Button>
            <Button
              disabled={busyAction !== '' || !extensionName.trim()}
              onClick={installExtension}
              loading={busyAction === 'install'}
            >
              <DownloadIcon /> Install
            </Button>
          </div>
        </Dialog.Content>
      </Dialog.Root>
    </>
  )
}
