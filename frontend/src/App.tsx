import Layout from './Layout'
import { Theme } from '@radix-ui/themes'
import { ThemeProvider } from './ThemeProvider'
import { ConfirmProvider } from './ConfirmProvider'
import { Toaster } from 'sonner'

function App() {
  return (
    <>
      <Theme hasBackground={false}>
        <ThemeProvider>
          <ConfirmProvider>
            <Layout />
          </ConfirmProvider>
        </ThemeProvider>
      </Theme>
      <Toaster richColors />
    </>
  )
}

export default App
