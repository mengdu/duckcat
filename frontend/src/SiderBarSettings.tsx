import { useState } from 'react'
import { DropdownMenu } from '@radix-ui/themes'
import {
  CubeIcon,
  DesktopIcon,
  GearIcon,
  MoonIcon,
  SunIcon,
} from '@radix-ui/react-icons'
import { useTheme, type Theme } from './ThemeProvider'
import { ExtensionsManager } from './ExtensionsManager'

export function SiderBarSettings() {
  const [theme, setTheme] = useTheme()
  const [extensionsOpen, setExtensionsOpen] = useState(false)
  const TriggerIcon =
    theme.value === 'dark'
      ? MoonIcon
      : theme.value === 'light'
        ? SunIcon
        : DesktopIcon
  const themeLabel =
    theme.value === 'dark'
      ? 'Dark'
      : theme.value === 'light'
        ? 'Light'
        : 'System'

  function changeTheme(value: string) {
    setTheme(value as Theme['value'])
  }

  return (
    <>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          <button className="w-full h-full text-sm outline-none flex items-center cursor-pointer hover:bg-(--sider-bar-hover-bg)">
            <GearIcon className="w-4 h-4 ml-3 text-(--sider-bar-icon-color)"/><span className="ml-1.5">Settings</span>
          </button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Content size={"1"}>
          <DropdownMenu.Item onSelect={() => setExtensionsOpen(true)}>
            <CubeIcon /> Extensions
          </DropdownMenu.Item>
          <DropdownMenu.Sub>
            <DropdownMenu.SubTrigger>
              <TriggerIcon />
              <span className="flex-1">Theme</span>
              <span className="text-xs text-gray-400">{themeLabel}</span>
            </DropdownMenu.SubTrigger>
            <DropdownMenu.SubContent>
              <DropdownMenu.RadioGroup
                value={theme.value}
                onValueChange={changeTheme}
              >
                <DropdownMenu.RadioItem value="system"><DesktopIcon />&nbsp;System</DropdownMenu.RadioItem>
                <DropdownMenu.RadioItem value="light"><SunIcon />&nbsp;Light</DropdownMenu.RadioItem>
                <DropdownMenu.RadioItem value="dark"><MoonIcon />&nbsp;Dark</DropdownMenu.RadioItem>
              </DropdownMenu.RadioGroup>
            </DropdownMenu.SubContent>
          </DropdownMenu.Sub>
        </DropdownMenu.Content>
      </DropdownMenu.Root>

      <ExtensionsManager open={extensionsOpen} onOpenChange={setExtensionsOpen} />
    </>
  )
}
