import { createContext, useContext, useEffect, useState } from 'react'

const ThemeKey = 'theme'

const getSystemTheme = () => (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches)
  ? 'dark'
  : 'light'

const getStoreTheme = () => {
  const local = localStorage.getItem(ThemeKey)
  if (local && ['light', 'dark', 'system'].includes(local)) {
    return {
      theme: local === 'system'
        ? getSystemTheme()
        : local,
      value: local,
    } as Theme
  }

  const value = getSystemTheme()
  return {
    theme: value,
    value: value,
  } as Theme
}

export interface Theme {
  theme: 'light' | 'dark'
  value: 'light' | 'dark' | 'system'
}

const ThemeContext = createContext<[Theme, setTheme: (v: Theme["value"]) => void]>([getStoreTheme(), () => {}])

// eslint-disable-next-line react-refresh/only-export-components
export const useTheme = () => {
  return useContext(ThemeContext)
}

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState<Theme>(() => getStoreTheme())

  const handleSetTheme = (v: Theme["value"]) => {
    const value = v === 'system'
      ? getSystemTheme()
      : v
    setTheme({ theme: value, value: v })
    localStorage.setItem(ThemeKey, v)
  }

  useEffect(() => {
    const handleSystemChange = (_: MediaQueryListEvent) => {
      const value = getSystemTheme()
      setTheme({
        theme: value,
        value: theme.value === 'system' ? theme.value : value,
      })

      if (theme.value !== 'system') {
        localStorage.setItem(ThemeKey, value)
      }
    }

    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', handleSystemChange, false)
    return () => {
      window.matchMedia('(prefers-color-scheme: dark)').removeEventListener('change', handleSystemChange, false)
    }
  }, [theme.value])

  useEffect(() => {
    // document.documentElement.setAttribute('data-theme', theme.theme)
    document.documentElement.classList.remove('system', 'light', 'dark')
    document.documentElement.classList.add(theme.theme)
  }, [theme.theme])

  return (
    <ThemeContext.Provider value={[theme, handleSetTheme]}>
      {children}
    </ThemeContext.Provider>
  )
}
