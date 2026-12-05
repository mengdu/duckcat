import { useEffect, useMemo, useRef, useState } from 'react'
import * as monaco from 'monaco-editor'
import {type editor} from 'monaco-editor'
import { useViewState, type ActivePanel, type QueryState } from './Context'
import { MonacoEditor } from './MonacoEditor'
import * as service from '../bindings/changeme/service'
import { EllipsisIcon, HistoryIcon, PlayIcon, Settings2Icon, SquareIcon } from 'lucide-react'
import { useTheme } from './ThemeProvider'
import { toast } from 'sonner'
import { Button, Dialog, DropdownMenu, Spinner, TextField } from '@radix-ui/themes'
import { QueryLogDialog } from './QueryLogDialog'

const QUERY_MAX_COUNT_KEY = 'QUERY_MAX_COUNT'
const DEFAULT_QUERY_MAX_COUNT = 50000

let autocomplete: service.AutocompleteData | null = null
// let suggestions: monaco.languages.CompletionItem[] | undefined

monaco.languages.registerCompletionItemProvider('sql', {
  provideCompletionItems: (model, position) => {
    console.log('provideCompletionItems', model.uri.path)
    const word = model.getWordUntilPosition(position)
    // console.log(word)
    const range = {
			startLineNumber: position.lineNumber,
			endLineNumber: position.lineNumber,
			startColumn: word.startColumn,
			endColumn: word.endColumn,
		}
    
    const suggestions: monaco.languages.CompletionItem[] = []
    if (autocomplete) {
      if (autocomplete.Keywords) {
        suggestions.push(...autocomplete.Keywords.map(e => {
          return {
            label: e.Name,
            detail: e.Category,
            kind: monaco.languages.CompletionItemKind.Keyword,
            range: range,
            insertText: e.Name,
          }
        }))
      }

      if (autocomplete.Databases) {
        suggestions.push(...autocomplete.Databases.map(e => {
          return {
            label: e,
            detail: 'database',
            kind: monaco.languages.CompletionItemKind.Module,
            range: range,
            insertText: e,
          }
        }))
      }

      if (autocomplete.Schemas) {
        suggestions.push(...autocomplete.Schemas.map(e => {
          return {
            label: e.Name,
            detail: 'schema',
            kind: monaco.languages.CompletionItemKind.Module,
            range: range,
            insertText: e.Name,
          }
        }))
      }

      if (autocomplete.Relations) {
        suggestions.push(...autocomplete.Relations.map(e => {
          return {
            label: e.Name,
            kind: e.Type === 'view'
              ? monaco.languages.CompletionItemKind.Interface
              : monaco.languages.CompletionItemKind.Struct,
            insertText: e.Name,
            detail: `${e.Type}  ${e.Database}.${e.Schema}`,
            sortText: e.Name.toLowerCase(),
            range,
          }
        }))
      }

      if (autocomplete.Columns) {
        suggestions.push(...autocomplete.Columns.map(e => {
          return {
            label: e.Name,
            kind: monaco.languages.CompletionItemKind.Field,
            insertText: e.Name + ' ',
            detail: `${e.Database}.${e.Schema}.${e.Table}  ${e.DataType}`,
            sortText: e.Name.toLowerCase(),
            range,
          }
        }))
      }

      if (autocomplete.Functions) {
        suggestions.push(...autocomplete.Functions.map(e => {
          return {
            label: e.Name,
            kind: monaco.languages.CompletionItemKind.Function,
            insertText: `${e.Name}(\${1})`,
            insertTextRules: monaco.languages.CompletionItemInsertTextRule.InsertAsSnippet,
            detail: `${e.Type} function(${e.Parameters})${e.ReturnType ? ` -> ${e.ReturnType}` : ''}`,
            documentation: e.Description || undefined,
            sortText: e.Name.toLowerCase(),
            range,
          }
        }))
      }
    }

    return {
      suggestions: suggestions
    }
  }
})

export function QueryEditor(props: {
  panel: ActivePanel
  query: QueryState
  onQueryChange: (query: QueryState) => void
}) {
  const [theme] = useTheme()
  const [state, setState] = useViewState()
  const [editor, setEditor] = useState<editor.IStandaloneCodeEditor | null>(null)
  const [selectionText, setSelectionText] = useState('')
  const [queryMaxCountOpen, setQueryMaxCountOpen] = useState(false)
  const [queryLogsOpen, setQueryLogsOpen] = useState(false)
  const [queryMaxCount, setQueryMaxCount] = useState('')
  const cache = useRef('')
  const queryPromise = useRef<{cancel: () => void}>(null)
  const currentDBName = useMemo(() => {
    return props.panel.detail?.DBName || state.databases?.[0].Name
  }, [state.databases, props.panel.detail?.DBName])

  const panel = props.panel
  
  const handleQuery = () => {
    if (!editor) return

    let text
    const selecttion = editor.getSelection()
    if (selecttion && !selecttion.isEmpty()) {
      text = editor.getModel()?.getValueInRange(selecttion) || ''
    } else {
      text = editor.getModel()?.getValue() || ''
    }

    if (!text) return

    props.onQueryChange({
      loading: true,
    })

    queryPromise.current = service.QueryService.Query({
      Sql: text,
      PanelId: panel.id || '',
      DBName: currentDBName || '',
      Schema: panel.detail?.Schema || '',
      MaxCount: Number(localStorage.getItem(QUERY_MAX_COUNT_KEY) || 0),
    }).then(res => {
      props.onQueryChange({
        loading: false,
        errmsg: '',
        result: res || undefined,
      })
    }).catch(err => {
      console.error(err)
      props.onQueryChange({
        loading: false,
        errmsg: (err as Error).message,
      })
    })
  }

  const openQueryMaxCount = () => {
    setQueryMaxCount(localStorage.getItem(QUERY_MAX_COUNT_KEY) || String(DEFAULT_QUERY_MAX_COUNT))
    setQueryMaxCountOpen(true)
  }

  const saveQueryMaxCount = () => {
    const value = Number(queryMaxCount)
    if (!Number.isSafeInteger(value) || value <= 0) {
      toast.warning('Query row limit must be a positive integer')
      return
    }

    localStorage.setItem(QUERY_MAX_COUNT_KEY, String(value))
    setQueryMaxCountOpen(false)
    toast.success('Query row limit saved')
  }

  const onChange = (v: string) => {
    if (cache.current === v) return

    setState(prev => {
      prev.activePanels?.forEach(e => {
        if (e.id === panel.id) {
          e.detail!.Content = v || ''
          delete e.isTemp
        }
      })
    })
    cache.current = v
  }

  useEffect(() => {
    if (!panel) return
    const onSave = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        if (!panel.active) return

        const dbname = panel.detail?.DBName || ''
        const schema = panel.detail?.Schema || ''
        const content = panel.detail?.Content || ''
        service.PanelService.SavePanel({
          Id: panel.id,
          Title: panel.title,
          DBName: dbname,
          Schema: schema,
          Content: content,
        }).then(() => {
          setState(prev => {
            const index = prev.activePanels?.findIndex(e => e.id === panel?.id)
            if(index !== undefined && index > -1) {
              prev.activePanels![index].old = {
                content: content,
                dbname: dbname,
                schema: schema,
              }
              delete prev.activePanels![index].isTemp
            }
          })
        })
      }
    }
    
    document.addEventListener('keydown', onSave, false)
    return () => {
      document.removeEventListener('keydown', onSave, false)
    }
  }, [panel, setState])

  useEffect(() => {
    console.log('GetAutocomplete', panel.id)
    service.QueryService.GetAutocomplete(panel.id).then(res => {
      console.log(res)
      autocomplete = res
    }).catch(err => {
      toast.error('GetAutocomplete failed:', {
        description: (err as Error).message
      })
    })
  }, [panel.detail?.DBName, panel.detail?.Schema])

  useEffect(() => {
    if (!editor) return
    console.log('editor change', panel.id)
    cache.current = panel.detail?.Content || ''
    const model = monaco.editor.createModel(
      panel.detail?.Content || '',
      'sql',
      monaco.Uri.parse(`inmemory://tabs/query-${panel.id}.sql`)
    )
    editor.setModel(model)

    if (panel.detail && panel.old) {
      return () => {
        model.dispose()
      }
    }

    service.PanelService.GetPanel(panel.id).then(res => {
      const content = res?.Content || ''
      setState(prev => {
        const index = prev.activePanels?.findIndex(e => e.id === panel.id)
        if (index !== undefined && index > -1 && prev.activePanels?.[index]) {
          prev.activePanels[index].detail = res || undefined
          prev.activePanels[index].old = {
            content: res?.Content || '',
            dbname: res?.DBName || '',
            schema: res?.Schema || '',
          }
        }
      })
      cache.current = content
      model.setValue(content)
    }).catch(err => {
      toast.error('Get panel failed', {
        description: (err as Error).message
      })
    })

    return () => {
      model.dispose()
    }
  }, [editor])

  useEffect(() => {
    if (!editor) return
    const onSelection = (e: monaco.editor.ICursorSelectionChangedEvent) => {
      // if (e.selection.isEmpty()) return
      const text = editor.getModel()?.getValueInRange(e.selection) || ''
      setSelectionText(text)
    }
    
    const disposable = editor.onDidChangeCursorSelection(onSelection)
    return () => {
      disposable.dispose()
    }
  }, [editor])

  useEffect(() => {
    if (!currentDBName) return
    if (!panel.detail) return

    service.QueryService.GetSchemas(currentDBName).then(res => {
      const schemas = res || []
      setState(prev => {
        const index = prev.activePanels?.findIndex(e => e.id === panel?.id)
        if (index !== undefined) {
          if (prev.activePanels?.[index]) {
            prev.activePanels[index].schemas = schemas
            if (!prev.activePanels![index].detail?.Schema || !schemas.find(f => f.Name === prev.activePanels![index].detail?.Schema)) {
              prev.activePanels![index].detail!.Schema = (res || []).find(e => e.Internal)?.Name || ''
            }
          }
        }
      })
    }).catch(err => {
      toast.error('Get schemas failed', {
        description: (err as Error).message
      })
    })
  }, [currentDBName, panel.detail])

  return (
    <div className="flex flex-col h-full">
      <div className="flex px-1.5 py-1 border-t-(length:--border-width) border-b-(length:--border-width) border-(--border-color)">
        <div className="flex-1 flex items-center gap-1.5">
          <select className="select h-7 max-w-30 px-1.5 py-0 outline-0 dark:text-white/70! dark:dark:bg-gray-300/10! dark:border-gray-400/10!"
            value={panel.detail?.DBName}
            onChange={(e) => {
              setState(prev => {
                const index = prev.activePanels?.findIndex(e => e.id === panel.id)
                if (index !== undefined && index > -1) {
                  prev.activePanels![index].detail!.DBName = e.target.value
                }
              })
            }}
          >
            {state.databases?.map(e => (
              <option key={e.Name} value={e.Name}>{e.Name}</option>
            ))}
          </select>
          <select className="select h-7 max-w-30 px-1.5 py-0 outline-0 dark:text-white/70! dark:dark:bg-gray-300/10! dark:border-gray-400/10!"
            value={panel.detail?.Schema}
            onChange={(e) => {
              setState(prev => {
                const index = prev.activePanels?.findIndex(item => item.id === panel.id)
                if (index !== undefined && index > -1) {
                  prev.activePanels![index].detail!.Schema = e.target.value
                }
              })
            }}
          >
            {(panel.schemas || []).map(e => (
              <option key={e.Name} value={e.Name}>{e.Name}</option>
            ))}
          </select>
          <Button className="h-7! cursor-pointer!"
            size={'1'}
            disabled={props.query.loading}
            onClick={handleQuery}
            title={selectionText ? 'Run selection' : 'Run'}
          >
            <Spinner size={'1'} loading={Boolean(props.query.loading)}>
              <PlayIcon size={10} />
            </Spinner>
            Run
          </Button>
          <Button className="h-7! cursor-pointer"
            size={'1'}
            variant="soft"
            color="red"
            title="Interrupt query"
            disabled={!props.query.loading}
            onClick={() => {
              service.QueryService.InterruptQuery(panel.id)
              queryPromise.current?.cancel()
            }}
          ><SquareIcon size={10} /></Button>
        </div>
        <div>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <button className="w-6 h-6 flex items-center justify-center cursor-pointer rounded-sm outline-0 text-gray-400 hover:text-gray-600 hover:bg-black/10"><EllipsisIcon size={15} /></button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content size={"1"}>
              <DropdownMenu.Item onSelect={openQueryMaxCount}>
                <Settings2Icon size={14} />
                Query limit
              </DropdownMenu.Item>
              <DropdownMenu.Item onSelect={() => setQueryLogsOpen(true)}>
                <HistoryIcon size={14} />
                Query logs
              </DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        </div>
      </div>
      <div className="flex-1 min-h-0"
        onKeyDown={e => {
          if (!panel.active) return
          // cmd+r / ctrl+r
          if((e.metaKey || e.ctrlKey) && e.key === 'r') {
            e.preventDefault()
            handleQuery()
          }
        }}
      >
        <MonacoEditor className="h-full"
          options={{
            model: null,
            theme: theme.theme === 'dark' ? 'vs-dark' : 'vs',
            language: 'sql',
            folding: true,
            minimap: {
              enabled: false
            },
            tabSize: 2,
            insertSpaces: true,
            automaticLayout: true,
            roundedSelection: false,
            scrollBeyondLastLine: true,
          }}
          onInited={(editor) => {
            setEditor(editor)
          }}
          onChange={onChange}
        />
      </div>
      <Dialog.Root open={queryMaxCountOpen} onOpenChange={setQueryMaxCountOpen}>
        <Dialog.Content maxWidth="400px">
          <Dialog.Title>Query row limit</Dialog.Title>
          <label className="text-sm">
            <span className="block mb-1">Maximum rows</span>
            <TextField.Root
              autoFocus
              type="number"
              min="1"
              step="1"
              value={queryMaxCount}
              onChange={event => setQueryMaxCount(event.target.value)}
              onKeyDown={event => {
                if (event.key === 'Enter') saveQueryMaxCount()
              }}
            />
          </label>
          <div className="flex gap-3 justify-end mt-4">
            <Button variant="soft" color="gray" onClick={() => setQueryMaxCountOpen(false)}>
              Cancel
            </Button>
            <Button onClick={saveQueryMaxCount}>Save</Button>
          </div>
        </Dialog.Content>
      </Dialog.Root>
      <QueryLogDialog open={queryLogsOpen} onOpenChange={setQueryLogsOpen} />
    </div>
  )
}
