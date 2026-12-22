import { useState } from 'react'
import { ActionIcon, Box, Button, Group, Menu, Modal, Stack, Text, TextInput, UnstyledButton } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconDots, IconFolderSearch } from '@tabler/icons-react'
import { useSmartFolderMutations, useSmartFolders } from '../api/queries'
import type { SmartFolder } from '../api/types'
import { errorMessage } from '../lib/format'
import { DocumentSearchBar } from './DocumentSearchBar'

/** The user's smart folders in the folder list: saved searches that open like a folder. */
export function SmartFolderRows({
  selected,
  onSelect,
  onDeleted,
}: {
  selected?: number
  onSelect: (id: number) => void
  /** Called after the open smart folder was deleted. */
  onDeleted: () => void
}) {
  const smartFolders = useSmartFolders()
  const [editing, setEditing] = useState<SmartFolder | null>(null)
  const [deleting, setDeleting] = useState<SmartFolder | null>(null)

  return (
    <>
      {(smartFolders.data ?? []).map((f) => {
        const active = selected === f.id
        return (
          <Group key={f.id} gap={2} wrap="nowrap" className={`ax-tree-row${active ? ' active' : ''}`}>
            <UnstyledButton
              className="ax-tree-link"
              onClick={() => onSelect(f.id)}
              aria-current={active ? 'true' : undefined}
              title={f.query}
            >
              <IconFolderSearch size={16} stroke={1.6} aria-label="Smart folder" />
              <Text component="span" size="sm" truncate className="ax-tree-name">
                {f.name}
              </Text>
              <Text component="span" size="xs" c="dimmed" className="ax-mono">
                {f.document_count}
              </Text>
            </UnstyledButton>
            <Menu position="bottom-end" withinPortal>
              <Menu.Target>
                <ActionIcon variant="subtle" color="gray" size="sm" aria-label={`Actions for ${f.name}`}>
                  <IconDots size={14} stroke={1.6} />
                </ActionIcon>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Item onClick={() => setEditing(f)}>Edit</Menu.Item>
                <Menu.Divider />
                <Menu.Item color="red" onClick={() => setDeleting(f)}>
                  Delete
                </Menu.Item>
              </Menu.Dropdown>
            </Menu>
          </Group>
        )
      })}
      {editing && (
        <SmartFolderDialog folder={editing} onClose={() => setEditing(null)} onSaved={() => setEditing(null)} />
      )}
      {deleting && (
        <SmartFolderDelete
          folder={deleting}
          onClose={() => setDeleting(null)}
          onDeleted={() => {
            if (deleting.id === selected) onDeleted()
            setDeleting(null)
          }}
        />
      )}
    </>
  )
}

/** Creates a smart folder, or edits `folder`. The search is entered in the library's own search bar. */
export function SmartFolderDialog({
  folder,
  onClose,
  onSaved,
}: {
  folder?: SmartFolder
  onClose: () => void
  onSaved: (folder: SmartFolder) => void
}) {
  const { create, update } = useSmartFolderMutations()
  const [name, setName] = useState(folder?.name ?? '')
  const [draft, setDraft] = useState<{ query: string; problem: string | null }>({ query: folder?.query ?? '', problem: null })
  const [nameError, setNameError] = useState<string | null>(null)
  const [queryError, setQueryError] = useState<string | null>(null)
  const [saveError, setSaveError] = useState<string | null>(null)

  const save = () => {
    const trimmed = name.trim()
    const missingName = trimmed ? null : 'Enter a name'
    const badQuery = draft.problem ?? (draft.query ? null : 'Enter a search')
    setNameError(missingName)
    setQueryError(badQuery)
    setSaveError(null)
    if (missingName || badQuery) return
    const done = { onSuccess: onSaved, onError: (err: Error) => setSaveError(errorMessage(err)) }
    if (folder) update.mutate({ id: folder.id, name: trimmed, query: draft.query }, done)
    else create.mutate({ name: trimmed, query: draft.query }, done)
  }

  return (
    <Modal opened onClose={onClose} title={folder ? `Edit ${folder.name}` : 'New smart folder'} size="lg" centered>
      <Stack>
        <TextInput
          label="Name"
          withAsterisk
          autoFocus
          maxLength={100}
          value={name}
          onChange={(e) => {
            setName(e.currentTarget.value)
            setNameError(null)
          }}
          error={nameError}
          onKeyDown={(e) => e.key === 'Enter' && save()}
        />
        <Box>
          <DocumentSearchBar
            label="Search"
            value={{ q: folder?.query ?? '', correspondent: '', from: '', to: '', ocr: '', tag: '' }}
            onDraft={(query, problem) => {
              setDraft({ query, problem })
              setQueryError(null)
            }}
            error={queryError}
            withinPortal
          />
        </Box>
        <Text size="xs" c="dimmed">
          Lists every document that matches, wherever it is filed. Only you see this smart folder.
        </Text>
        {saveError && (
          <Text size="sm" c="red" role="alert">
            {saveError}
          </Text>
        )}
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            Cancel
          </Button>
          <Button onClick={save} loading={create.isPending || update.isPending}>
            {folder ? 'Save' : 'Create smart folder'}
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}

function SmartFolderDelete({
  folder,
  onClose,
  onDeleted,
}: {
  folder: SmartFolder
  onClose: () => void
  onDeleted: () => void
}) {
  const { remove } = useSmartFolderMutations()
  const confirm = () => {
    remove.mutate(folder.id, {
      onSuccess: () => {
        notifications.show({ color: 'prussian', message: `Deleted ${folder.name}` })
        onDeleted()
      },
      onError: (err) => {
        notifications.show({ color: 'red', title: "Couldn't delete the smart folder", message: errorMessage(err) })
        onClose()
      },
    })
  }
  return (
    <Modal opened onClose={onClose} title={`Delete ${folder.name}?`} centered>
      <Stack>
        <Text size="sm">Only the saved search is deleted. The documents it lists stay where they are.</Text>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            Cancel
          </Button>
          <Button color="red" onClick={confirm} loading={remove.isPending}>
            Delete smart folder
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
