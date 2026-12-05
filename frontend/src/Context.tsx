import { createContext, useCallback, useContext, useEffect, type ReactNode } from 'react'
import { useImmer, type Updater } from 'use-immer'
import * as service from '../bindings/changeme/service'

const ACTIVE_PANELS_KEY = 'editor.activePanels'

export interface ActivePanel {
  id: string
  title: string
  active?: boolean
  isTemp?: boolean
  detail?: service.Panel
  old?: {
    content?: string
    dbname?: string
    schema?: string
  }
  schemas?: service.Schema[]
}

export interface QueryState {
  loading?: boolean
  errmsg?: string
  result?: service.QueryResult
}

export interface ViewState {
  panels?: service.Panel[]
  attachs?: service.Attach[]
  databases?: service.Database[]
  activePanels?: ActivePanel[]
}

const Context = createContext<[ViewState, Updater<ViewState>]>([
  {},
  () => {}
])

function loadActivePanels(): ActivePanel[] {
  try {
    return JSON.parse(localStorage.getItem(ACTIVE_PANELS_KEY) || '[]')
  } catch {
    return []
  }
}

export function ContextProvider(props: {children: ReactNode}) {
  const [state, setState] = useImmer<ViewState>(() => ({
    activePanels: loadActivePanels(),
  }))

  useEffect(() => {
    const text = JSON.stringify(state.activePanels?.map(panel => ({
      id: panel.id,
      title: panel.title,
      active: panel.active === true,
      ...(panel.isTemp ? { isTemp: true } : {}),
      ...(panel.detail ? { detail: panel.detail } : {}),
      ...(panel.old ? { old: panel.old } : {}),
    })) || [])
    localStorage.setItem(ACTIVE_PANELS_KEY, text)
  }, [state.activePanels])

  return (
    <Context.Provider value={[state, setState]}>
      {props.children}
    </Context.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export function useViewState() {
  return useContext(Context)
}

// eslint-disable-next-line react-refresh/only-export-components
export function useLoadDatabase() {
  const [_, setState] = useViewState()
  return useCallback(() => {
    service.QueryService.GetDatabases().then(arr => {
      setState(prev => {
        prev.databases = arr || []
        return prev
      })
    })
  }, [])
}
