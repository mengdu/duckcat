import { DesktopIcon, MoonIcon, SunIcon } from '@radix-ui/react-icons'
import { DropdownMenu } from '@radix-ui/themes'
import { System } from '@wailsio/runtime'
import { PanelLeftClose, PanelRightClose } from 'lucide-react'
import { useTheme, type Theme } from './ThemeProvider'

export function AppHeader(props: {
  toggleSidebar: () => void
  collapsed: boolean
}) {
  const [theme, setTheme] = useTheme()
  const TriggerIcon =
    theme.value === 'dark'
      ? MoonIcon
      : theme.value === 'light'
        ? SunIcon
        : DesktopIcon

  function changeTheme(value: string) {
    setTheme(value as Theme['value'])
  }

  return (
    <div className="h-9 px-2 flex items-center bg-(--app-header-bg) border-b-(length:--border-width) border-(--border-color) [--wails-draggable:drag]"
      style={{paddingLeft: System.IsMac() ? '70px' : ''}}
    >
      <button
        type="button"
        className="w-6 h-6 flex items-center justify-center cursor-pointer rounded-sm text-gray-400 hover:text-gray-600 hover:bg-black/10 [--wails-draggable:no-drag]"
        onClick={props.toggleSidebar}
      >
        {props.collapsed ? <PanelRightClose className="w-4 h-4" /> : <PanelLeftClose className="w-4 h-4" />}
      </button>
      <div className="flex-1 flex items-center justify-center font-medium select-none">Duckcat</div>
      <div className="text-sm [--wails-draggable:no-drag]">
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <button className="w-6 h-6 flex items-center justify-center cursor-pointer rounded-sm text-gray-400 hover:text-gray-600 hover:bg-black/10 [--wails-draggable:no-drag]">
              <TriggerIcon className="w-4 h-4"/>
            </button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content onChange={e => console.log(e)}>
            <DropdownMenu.RadioGroup
              value={theme.value}
              onValueChange={changeTheme}
            >
              <DropdownMenu.RadioItem value="system"><DesktopIcon />&nbsp;System</DropdownMenu.RadioItem>
              <DropdownMenu.RadioItem value="light"><SunIcon />&nbsp;Light</DropdownMenu.RadioItem>
              <DropdownMenu.RadioItem value="dark"><MoonIcon />&nbsp;Dark</DropdownMenu.RadioItem>
            </DropdownMenu.RadioGroup>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </div>
    </div>
  )
}
