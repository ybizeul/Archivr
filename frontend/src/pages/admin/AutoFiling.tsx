import { useState } from 'react'
import { ActionIcon, Button, Code, Group, Loader, Select, Stack, Text, TextInput, Title, Tooltip } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconArrowDown, IconArrowUp, IconPlus, IconTrash } from '@tabler/icons-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { keys, useAutoFiling, useFolders } from '../../api/queries'
import type { AutoFilingSettings, Folder } from '../../api/types'
import { NewFolder } from '../../components/NewFolder'
import { errorMessage, folderTitle, isTrash } from '../../lib/format'

interface Draft {
  query: string
  folder: string | null
  problem?: string
}

export function AutoFilingSettingsPanel() {
  const saved = useAutoFiling()
  const folders = useFolders()
  if (saved.isPending || folders.isPending) return <Loader size="sm" />
  if (!saved.data || !folders.data) return <Text c="dimmed">The auto-filing settings could not be loaded.</Text>
  return <AutoFilingForm key={JSON.stringify(saved.data)} saved={saved.data} folders={folders.data} />
}

function AutoFilingForm({ saved, folders }: { saved: AutoFilingSettings; folders: Folder[] }) {
  const qc = useQueryClient()
  const [rows, setRows] = useState<Draft[]>(() =>
    saved.rules.map((r) => ({ query: r.query, folder: String(r.folder_id), problem: r.problem })),
  )

  // Exclude Inbox (documents start there), Trash, and private folders.
  const usable = folders.filter((f) => !f.is_system && !isTrash(f) && !f.private && !f.private_inherited)
  const data = usable.map((f) => ({ value: String(f.id), label: folderTitle(f) }))
  const known = new Set(data.map((d) => d.value))

  const patch = (i: number, change: Partial<Draft>) =>
    setRows(rows.map((r, j) => (j === i ? { ...r, ...change, problem: undefined } : r)))

  const move = (i: number, delta: number) => {
    const target = i + delta
    if (target < 0 || target >= rows.length) return
    const next = [...rows]
    const [item] = next.splice(i, 1)
    next.splice(target, 0, item)
    setRows(next)
  }

  const remove = (i: number) => setRows(rows.filter((_, j) => j !== i))

  const add = () => setRows([...rows, { query: '', folder: data[0]?.value ?? null }])

  const complete = (r: Draft) => r.query.trim() !== '' && r.folder !== null && known.has(r.folder)
  const allComplete = rows.every(complete)

  const body = () => ({
    rules: rows.map((r) => ({ query: r.query.trim(), folder_id: Number(r.folder) || 0 })),
  })
  const savedRows = JSON.stringify(saved.rules.map((r) => ({ query: r.query, folder_id: r.folder_id })))
  const dirty = JSON.stringify(body().rules) !== savedRows

  const save = useMutation({
    mutationFn: () => api.put<AutoFilingSettings>('/admin/settings/auto-filing', body()),
    onSuccess: (res) => {
      notifications.show({ color: 'prussian', message: 'Auto-filing rules saved' })
      qc.setQueryData(keys.adminAutoFiling, res)
    },
    onError: (err) => notifications.show({ color: 'red', title: "Couldn't save", message: errorMessage(err) }),
  })

  return (
    <Stack maw={780} gap="md">
      <div>
        <Title order={4}>Auto-filing</Title>
        <Text size="sm" c="dimmed">
          Automatically file Inbox documents into a folder after OCR completes. Rules are checked in order and stop at
          the first match. Combine keywords with <Code>and</Code>, <Code>or</Code>, and parentheses, and wrap phrases
          with spaces in double quotes — for example:{' '}
          <Code>(invoice and &quot;electric company&quot;) or electricity</Code>.
        </Text>
      </div>

      <Stack gap="xs">
        <Group justify="space-between">
          <Text fw={500} size="sm">
            Filing rules
          </Text>
          <NewFolder onCreated={() => {}} />
        </Group>

        {rows.length === 0 && (
          <Text size="sm" c="dimmed">
            No rules yet. Add a rule to automatically file documents based on OCR text.
          </Text>
        )}

        {rows.map((r, i) => (
          <Group key={i} gap="xs" align="flex-start" wrap="nowrap" className="ax-rule-row">
            <TextInput
              aria-label={`Keyword expression for rule ${i + 1}`}
              placeholder='(keyword1 and "keyword 2") or keyword3'
              value={r.query}
              onChange={(e) => patch(i, { query: e.currentTarget.value })}
              error={r.problem}
              style={{ flex: 2 }}
            />
            <Select
              aria-label={`Destination folder for rule ${i + 1}`}
              placeholder="Choose folder"
              data={data}
              value={r.folder && known.has(r.folder) ? r.folder : null}
              onChange={(v) => patch(i, { folder: v })}
              searchable
              style={{ flex: 1, minWidth: 180 }}
            />
            <Group gap={4} wrap="nowrap" mt={2}>
              <Tooltip label="Move up">
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  aria-label={`Move rule ${i + 1} up`}
                  disabled={i === 0}
                  onClick={() => move(i, -1)}
                >
                  <IconArrowUp size={16} />
                </ActionIcon>
              </Tooltip>
              <Tooltip label="Move down">
                <ActionIcon
                  variant="subtle"
                  color="gray"
                  aria-label={`Move rule ${i + 1} down`}
                  disabled={i === rows.length - 1}
                  onClick={() => move(i, 1)}
                >
                  <IconArrowDown size={16} />
                </ActionIcon>
              </Tooltip>
              <Tooltip label="Remove rule">
                <ActionIcon
                  variant="subtle"
                  color="red"
                  aria-label={`Remove rule ${i + 1}`}
                  onClick={() => remove(i)}
                >
                  <IconTrash size={16} />
                </ActionIcon>
              </Tooltip>
            </Group>
          </Group>
        ))}

        <Group justify="space-between" mt="xs">
          <Button variant="default" size="xs" leftSection={<IconPlus size={14} />} onClick={add}>
            Add rule
          </Button>
          <Button
            size="sm"
            loading={save.isPending}
            disabled={!dirty || !allComplete}
            onClick={() => save.mutate()}
          >
            Save
          </Button>
        </Group>
      </Stack>
    </Stack>
  )
}
