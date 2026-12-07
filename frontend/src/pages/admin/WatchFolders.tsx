import { useState } from 'react'
import { ActionIcon, Button, Code, Group, Loader, Paper, Select, Stack, Text, TextInput, Title, Tooltip } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconPlus, IconTrash } from '@tabler/icons-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { keys, useFolders, useWatchFolders } from '../../api/queries'
import type { Folder, WatchFolders } from '../../api/types'
import { NewFolder } from '../../components/NewFolder'
import { errorMessage, folderTitle, isTrash } from '../../lib/format'

const INBOX = '1'

/** A row being edited. The folder is a string because the picker holds strings. */
interface Draft {
  path: string
  folder: string | null
}

export function WatchFoldersSettings() {
  const saved = useWatchFolders()
  const folders = useFolders()
  if (saved.isPending || folders.isPending) return <Loader size="sm" />
  if (!saved.data || !folders.data) return <Text c="dimmed">The watch folder settings could not be loaded.</Text>
  return <WatchFoldersForm key={JSON.stringify(saved.data)} saved={saved.data} folders={folders.data} />
}

function WatchFoldersForm({ saved, folders }: { saved: WatchFolders; folders: Folder[] }) {
  const qc = useQueryClient()
  const [rows, setRows] = useState<Draft[]>(() =>
    saved.folders.map((f) => ({ path: f.path, folder: String(f.folder_id) })),
  )

  // Private folders belong to one person, and Trash is where documents go to be deleted.
  const usable = folders.filter((f) => !isTrash(f) && !f.private && !f.private_inherited)
  const data = usable.map((f) => ({ value: String(f.id), label: f.is_system ? 'Inbox (sort them with triage)' : folderTitle(f) }))
  const known = new Set(data.map((d) => d.value))

  const patch = (i: number, change: Partial<Draft>) => setRows(rows.map((r, j) => (j === i ? { ...r, ...change } : r)))
  const seen = new Set<string>()
  const duplicate = rows.map((r) => {
    const key = r.path.trim().replace(/\/+$/, '')
    if (!key) return false
    const dup = seen.has(key) || key === saved.main_path.replace(/\/+$/, '')
    seen.add(key)
    return dup
  })
  const complete = (r: Draft, i: number) =>
    r.path.trim().startsWith('/') && r.folder !== null && known.has(r.folder) && !duplicate[i]
  const allComplete = rows.every(complete)

  const body = () => ({
    folders: rows.map((r) => ({ path: r.path.trim(), folder_id: Number(r.folder) || Number(INBOX) })),
  })
  const savedRows = JSON.stringify(saved.folders.map((f) => ({ path: f.path, folder_id: f.folder_id })))
  const dirty = JSON.stringify(body().folders) !== savedRows

  const save = useMutation({
    mutationFn: () => api.put<WatchFolders>('/admin/settings/watch-folders', body()),
    onSuccess: (res) => {
      notifications.show({ color: 'prussian', message: 'Watch folders saved' })
      qc.setQueryData(keys.adminWatchFolders, res)
    },
    onError: (err) => notifications.show({ color: 'red', title: "Couldn't save", message: errorMessage(err) }),
  })

  const problems = new Map(saved.folders.map((f) => [f.path, f.problem]))

  return (
    <Stack maw={720} gap="md">
      <div>
        <Title order={4}>Watch folders</Title>
        <Text size="sm" c="dimmed">
          Files dropped into a watch folder are imported like a scan. The main folder always files into the Inbox. Add
          more folders on the server, such as one for each scanner or sync tool, and choose the Archivr folder each one
          files into, so those documents skip the Inbox.
        </Text>
      </div>

      <Paper withBorder p="sm">
        <Group justify="space-between" wrap="nowrap" align="flex-start">
          <div style={{ minWidth: 0 }}>
            <Text size="sm" fw={500}>
              Main watch folder
            </Text>
            <Code style={{ wordBreak: 'break-all' }}>{saved.main_path}</Code>
          </div>
          <Text size="sm" c="dimmed" style={{ whiteSpace: 'nowrap' }}>
            Files into Inbox
          </Text>
        </Group>
        <Text size="xs" c="dimmed" mt={4}>
          Set when the server starts (<Code>WATCH_DIR</Code>). It cannot be removed.
        </Text>
      </Paper>

      <Stack gap="xs">
        <Group justify="space-between">
          <Text fw={500} size="sm">
            Extra watch folders
          </Text>
          <NewFolder onCreated={() => {}} />
        </Group>
        {rows.length === 0 && (
          <Text size="sm" c="dimmed">
            None yet. Add one to file a scanner's output straight into a folder.
          </Text>
        )}
        {rows.map((r, i) => {
          const problem = problems.get(r.path.trim())
          return (
            <Group key={i} gap="xs" align="flex-start" wrap="nowrap" className="ax-rule-row">
              <TextInput
                aria-label={`Path of watch folder ${i + 1}`}
                placeholder="/srv/scans/receipts"
                value={r.path}
                onChange={(e) => patch(i, { path: e.currentTarget.value })}
                error={
                  duplicate[i]
                    ? 'Already watched'
                    : r.path.trim() !== '' && !r.path.trim().startsWith('/')
                      ? 'Use an absolute path, starting with /'
                      : problem || undefined
                }
                autoComplete="off"
                style={{ flex: 1 }}
              />
              <Select
                aria-label={`Destination of watch folder ${i + 1}`}
                placeholder="Destination"
                data={data}
                value={r.folder}
                onChange={(v) => patch(i, { folder: v })}
                searchable
                allowDeselect={false}
                error={r.folder !== null && !known.has(r.folder) ? 'This folder is gone or cannot be used' : undefined}
                style={{ flex: 1 }}
              />
              <Group mt={4} gap={2} wrap="nowrap">
                <NewFolder compact onCreated={(f) => patch(i, { folder: String(f.id) })} />
                <Tooltip label="Stop watching this folder">
                  <ActionIcon
                    variant="subtle"
                    color="red"
                    aria-label="Remove watch folder"
                    onClick={() => setRows(rows.filter((_, j) => j !== i))}
                  >
                    <IconTrash size={16} />
                  </ActionIcon>
                </Tooltip>
              </Group>
            </Group>
          )
        })}
        <Group>
          <Button
            variant="default"
            size="xs"
            leftSection={<IconPlus size={14} />}
            onClick={() => setRows([...rows, { path: '', folder: INBOX }])}
          >
            Add watch folder
          </Button>
        </Group>
      </Stack>

      <Text size="xs" c="dimmed">
        The folder must already exist on the server and be writable: imported files move into a <Code>.imported</Code>{' '}
        folder inside it, and rejected ones into <Code>.rejected</Code>. If a destination folder is deleted later, files
        go to the Inbox. Changes apply within a few seconds.
      </Text>

      <Group justify="flex-end">
        <Button onClick={() => save.mutate()} loading={save.isPending} disabled={!dirty || !allComplete}>
          Save watch folders
        </Button>
      </Group>
    </Stack>
  )
}
