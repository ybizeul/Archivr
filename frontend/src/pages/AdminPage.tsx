import { Navigate, useSearchParams } from 'react-router-dom'
import { Group, Select, Stack, Tabs, Title, Text } from '@mantine/core'
import { useAdminInfo } from '../api/queries'
import { useAuth } from '../auth/context'
import { AutoFilingSettingsPanel } from './admin/AutoFiling'
import { CatalogSettings } from './admin/Catalog'
import { MailSettings } from './admin/Mail'
import { OCRSettingsPanel } from './admin/OCR'
import { PaperlessPanel } from './admin/Paperless'
import { SignInSettings } from './admin/SignIn'
import { UsersSettings } from './admin/Users'
import { WatchFoldersSettings } from './admin/WatchFolders'

const TABS = ['signin', 'mail', 'folders', 'ocr', 'autofiling', 'catalog', 'paperless', 'users'] as const
type TabKey = (typeof TABS)[number]

const TAB_LABELS: { value: TabKey; label: string }[] = [
  { value: 'signin', label: 'Sign-in' },
  { value: 'mail', label: 'Mail' },
  { value: 'folders', label: 'Watch folders' },
  { value: 'ocr', label: 'Text recognition' },
  { value: 'autofiling', label: 'Auto-filing' },
  { value: 'catalog', label: 'Types and tags' },
  { value: 'paperless', label: 'Paperless' },
  { value: 'users', label: 'Users' },
]

export function AdminPage() {
  const { user } = useAuth()
  const [params, setParams] = useSearchParams()
  const info = useAdminInfo()

  if (user?.role !== 'admin') {
    return <Navigate to="/library" replace />
  }

  const requested = params.get('tab') as TabKey | null
  const tab: TabKey = requested && (TABS as readonly string[]).includes(requested) ? requested : 'signin'

  return (
    <Stack gap="lg" p={{ base: 'sm', sm: 'xl' }} className="ax-admin">
      <div>
        <Group gap="sm" align="baseline">
          <Title order={2}>Admin</Title>
          {info.data?.version ? (
            <Text c="dimmed" size="xs" className="ax-mono">
              {info.data.version}
            </Text>
          ) : null}
        </Group>
        <Text c="dimmed" size="sm">
          Sign-in, mail and folder intake, text recognition, document types, Paperless import and accounts.
        </Text>
      </div>
      <Select
        hiddenFrom="sm"
        aria-label="Admin section"
        data={TAB_LABELS}
        value={tab}
        onChange={(v) => setParams({ tab: v ?? 'signin' }, { replace: true })}
        allowDeselect={false}
      />
      <Tabs value={tab} onChange={(v) => setParams({ tab: v ?? 'signin' }, { replace: true })} keepMounted={false}>
        <Tabs.List mb="lg" visibleFrom="sm">
          <Tabs.Tab value="signin">Sign-in</Tabs.Tab>
          <Tabs.Tab value="mail">Mail</Tabs.Tab>
          <Tabs.Tab value="folders">Watch folders</Tabs.Tab>
          <Tabs.Tab value="ocr">Text recognition</Tabs.Tab>
          <Tabs.Tab value="autofiling">Auto-filing</Tabs.Tab>
          <Tabs.Tab value="catalog">Types and tags</Tabs.Tab>
          <Tabs.Tab value="paperless">Paperless</Tabs.Tab>
          <Tabs.Tab value="users">Users</Tabs.Tab>
        </Tabs.List>

        <Tabs.Panel value="signin">
          <SignInSettings />
        </Tabs.Panel>
        <Tabs.Panel value="mail">
          <MailSettings />
        </Tabs.Panel>
        <Tabs.Panel value="folders">
          <WatchFoldersSettings />
        </Tabs.Panel>
        <Tabs.Panel value="ocr">
          <OCRSettingsPanel />
        </Tabs.Panel>
        <Tabs.Panel value="autofiling">
          <AutoFilingSettingsPanel />
        </Tabs.Panel>
        <Tabs.Panel value="catalog">
          <CatalogSettings />
        </Tabs.Panel>
        <Tabs.Panel value="paperless">
          <PaperlessPanel />
        </Tabs.Panel>
        <Tabs.Panel value="users">
          <UsersSettings />
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
