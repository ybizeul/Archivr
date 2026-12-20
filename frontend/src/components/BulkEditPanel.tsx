import { useState } from 'react'
import { Autocomplete, Button, Group, Input, Modal, Select, Stack, Text } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import {
  useCorrespondents,
  useDeleteDocument,
  useFolders,
  usePatchDocument,
  useTags,
  useTypes,
} from '../api/queries'
import type { Document, DocumentPatch } from '../api/types'
import { folderLabel, folderTitle, formatDate, isTrash, todayISO } from '../lib/format'
import { DateField } from './DateField'
import { NewFolder } from './NewFolder'
import { TagsField } from './TagsField'

/** What Update all applies to every selected document. Undefined means the panel left that field alone. */
interface BulkChanges {
  folderId?: number
  /** undefined leaves each document's date alone; an empty string clears it. */
  documentDate?: string
  /** undefined leaves each document's valid-until date alone; an empty string clears it. */
  validUntil?: string
  type?: string
  correspondent?: string
  addTags: string[]
  /** The tags field was emptied on the panel, so every selected document loses all of its tags. */
  clearTags: boolean
}

function commonValue(values: string[]): string {
  if (values.length === 0) return ''
  const first = values[0]
  return values.every((v) => v === first) ? first : ''
}

function computeBaseline(items: Document[]) {
  const first = items[0]
  const commonTags = first ? first.tags.filter((t) => items.every((d) => d.tags.includes(t))) : []
  const commonFolder = first && items.every((d) => d.folder_id === first.folder_id) ? String(first.folder_id) : null
  return {
    date: commonValue(items.map((d) => d.document_date ?? '')),
    validUntil: commonValue(items.map((d) => d.valid_until ?? '')),
    type: commonValue(items.map((d) => d.type?.name ?? '')),
    correspondent: commonValue(items.map((d) => d.correspondent)),
    tags: commonTags,
    folderId: commonFolder,
  }
}

export function BulkEditPanel({
  items,
  onClearSelection,
}: {
  items: Document[]
  onClearSelection: () => void
}) {
  const folders = useFolders()
  const types = useTypes()
  const correspondents = useCorrespondents()
  const allTags = useTags()
  const patch = usePatchDocument()
  const remove = useDeleteDocument()

  const baseline = computeBaseline(items)

  // Only fields the user explicitly edits are recorded as drafts, so checking additional documents
  // keeps untouched fields in sync with the selection while preserving edits already typed here.
  const [draftDate, setDraftDate] = useState<string | undefined>(undefined)
  const [draftValidUntil, setDraftValidUntil] = useState<string | undefined>(undefined)
  const [draftType, setDraftType] = useState<string | undefined>(undefined)
  const [draftCorrespondent, setDraftCorrespondent] = useState<string | undefined>(undefined)
  const [draftTags, setDraftTags] = useState<{ base: string[]; value: string[] } | undefined>(undefined)
  const [draftFolderId, setDraftFolderId] = useState<string | null | undefined>(undefined)

  const [confirmUpdate, setConfirmUpdate] = useState<BulkChanges | null>(null)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [running, setRunning] = useState(false)

  const date = draftDate ?? baseline.date
  const validUntil = draftValidUntil ?? baseline.validUntil
  const typeName = draftType ?? baseline.type
  const correspondent = draftCorrespondent ?? baseline.correspondent
  const tags = draftTags ? draftTags.value : baseline.tags
  const folderId = draftFolderId !== undefined ? draftFolderId : baseline.folderId

  const changes: BulkChanges = {
    folderId: draftFolderId !== undefined && draftFolderId !== null && draftFolderId !== baseline.folderId
      ? Number(draftFolderId)
      : undefined,
    documentDate: draftDate !== undefined && draftDate !== baseline.date ? draftDate : undefined,
    validUntil: draftValidUntil !== undefined && draftValidUntil !== baseline.validUntil ? draftValidUntil : undefined,
    type: draftType !== undefined && draftType.trim() !== baseline.type ? draftType.trim() : undefined,
    correspondent: draftCorrespondent !== undefined && draftCorrespondent.trim() !== baseline.correspondent
      ? draftCorrespondent.trim()
      : undefined,
    addTags: draftTags ? draftTags.value.filter((t) => !draftTags.base.includes(t)) : [],
    clearTags: draftTags ? draftTags.base.length > 0 && draftTags.value.length === 0 : false,
  }

  const hasChanges =
    changes.folderId !== undefined ||
    changes.documentDate !== undefined ||
    changes.validUntil !== undefined ||
    changes.type !== undefined ||
    changes.correspondent !== undefined ||
    changes.clearTags ||
    changes.addTags.length > 0

  const folderData = (folders.data ?? []).map((f) => ({
    value: String(f.id),
    label: folderTitle(f),
  }))
  const typeData = (types.data ?? []).map((t) => t.name)
  const correspondentData = (correspondents.data ?? []).map((c) => c.name)
  const tagData = (allTags.data ?? []).map((t) => t.name)

  const trashId = folders.data?.find(isTrash)?.id
  const allInTrash = trashId !== undefined && items.every((d) => d.folder_id === trashId)

  const updateAll = async (c: BulkChanges) => {
    let done = 0
    let failed = 0
    setRunning(true)
    for (const d of items) {
      const body: DocumentPatch = {}
      if (c.folderId !== undefined) body.folder_id = c.folderId
      if (c.documentDate !== undefined) body.document_date = c.documentDate
      if (c.validUntil !== undefined) body.valid_until = c.validUntil
      if (c.type !== undefined) body.type = c.type
      if (c.correspondent !== undefined) body.correspondent = c.correspondent
      if (c.clearTags) body.tags = []
      else if (c.addTags.length > 0) body.tags = [...new Set([...d.tags, ...c.addTags])]
      try {
        await patch.mutateAsync({ id: d.id, patch: body })
        done++
      } catch {
        failed++
      }
    }
    setRunning(false)
    setConfirmUpdate(null)
    onClearSelection()
    notifications.show({
      color: failed ? 'red' : 'prussian',
      title: failed ? `${failed} could not be updated` : undefined,
      message: `Updated ${done} document${done === 1 ? '' : 's'}`,
    })
  }

  const deleteAll = async () => {
    if (!allInTrash && trashId === undefined) {
      notifications.show({ color: 'red', title: "Couldn't move to Trash", message: 'Trash is not available yet.' })
      return
    }
    let done = 0
    let failed = 0
    setRunning(true)
    for (const d of items) {
      const inTrash = trashId !== undefined && d.folder_id === trashId
      try {
        if (inTrash) {
          await remove.mutateAsync(d.id)
        } else {
          await patch.mutateAsync({ id: d.id, patch: { folder_id: trashId } })
        }
        done++
      } catch {
        failed++
      }
    }
    setRunning(false)
    setConfirmDelete(false)
    onClearSelection()
    notifications.show({
      color: failed ? 'red' : 'prussian',
      title: failed ? `${failed} could not be deleted` : undefined,
      message: allInTrash
        ? `Deleted ${done} document${done === 1 ? '' : 's'}`
        : `Moved ${done} document${done === 1 ? '' : 's'} to Trash`,
    })
  }

  const count = items.length
  const plural = count === 1 ? '' : 's'

  return (
    <>
      <Stack className="ax-card" gap={10}>
        <Group justify="space-between" align="center" wrap="nowrap">
          <Text className="ax-mono ax-accent" size="xs">
            {count} selected
          </Text>
          <Button variant="subtle" color="gray" size="compact-xs" onClick={onClearSelection} disabled={running}>
            Clear
          </Button>
        </Group>

        <DateField label="Date" value={date} onValueChange={setDraftDate} disabled={running} size="sm" />

        <DateField
          label="Valid until"
          description={
            validUntil && validUntil < todayISO() ? 'This date has passed.' : 'Optional. Moves to Trash the day after.'
          }
          value={validUntil}
          onValueChange={setDraftValidUntil}
          disabled={running}
          size="sm"
        />

        <Autocomplete
          label="Type"
          data={typeData}
          value={typeName}
          onChange={setDraftType}
          disabled={running}
          size="sm"
          maxLength={80}
          placeholder="Pick one, or type a new type"
          rightSection={
            typeName && !running ? (
              <Input.ClearButton
                tabIndex={-1}
                aria-label="Clear type"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => setDraftType('')}
              />
            ) : null
          }
        />

        <Autocomplete
          label="Correspondent"
          data={correspondentData}
          value={correspondent}
          onChange={setDraftCorrespondent}
          disabled={running}
          size="sm"
          maxLength={200}
          placeholder="Pick one, or type a new name"
          rightSection={
            correspondent && !running ? (
              <Input.ClearButton
                tabIndex={-1}
                aria-label="Clear correspondent"
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => setDraftCorrespondent('')}
              />
            ) : null
          }
        />

        <TagsField
          label="Tags"
          data={tagData}
          value={tags}
          onChange={(next) => setDraftTags((prev) => ({ base: prev?.base ?? baseline.tags, value: next }))}
          disabled={running}
          size="sm"
          placeholder="Add a tag"
          clearable
        />

        <Group align="flex-end" gap="xs" wrap="nowrap">
          <Select
            label="Folder"
            data={folderData}
            value={folderId}
            onChange={setDraftFolderId}
            disabled={running}
            searchable
            clearable
            size="sm"
            placeholder="Keep current folder"
            nothingFoundMessage="No folder yet. Use the New folder button."
            style={{ flex: 1 }}
          />
          <NewFolder
            compact
            disabled={running}
            selectedFolder={folderId}
            onCreated={(f) => setDraftFolderId(String(f.id))}
          />
        </Group>

        <Stack gap={6} mt="auto" className="ax-card-actions">
          <Button
            fullWidth
            onClick={() => setConfirmUpdate(changes)}
            disabled={running || !hasChanges}
            title="Apply the fields you changed to every selected document. Each keeps its own title."
          >
            Update all
          </Button>
          <Button
            fullWidth
            variant="subtle"
            color="oxide"
            onClick={() => setConfirmDelete(true)}
            disabled={running}
            size="xs"
          >
            Delete all
          </Button>
        </Stack>
      </Stack>

      <Modal
        opened={confirmUpdate !== null}
        onClose={() => !running && setConfirmUpdate(null)}
        title={`Update ${count} document${plural}?`}
        centered
      >
        <Stack>
          <Text size="sm">
            The {count} document{plural} you ticked will be updated with the fields you changed below. Each keeps its own
            title, and added tags are merged with its existing ones unless the tags were cleared.
          </Text>
          {confirmUpdate && (
            <Stack gap={2}>
              {confirmUpdate.folderId !== undefined && (
                <Text size="sm">
                  <b>Folder:</b>{' '}
                  {(() => {
                    const f = folders.data?.find((x) => x.id === confirmUpdate.folderId)
                    return f ? folderTitle(f) : folderLabel('')
                  })()}
                </Text>
              )}
              {confirmUpdate.documentDate !== undefined && (
                <Text size="sm">
                  <b>Date:</b> {confirmUpdate.documentDate ? formatDate(confirmUpdate.documentDate) : 'cleared'}
                </Text>
              )}
              {confirmUpdate.validUntil !== undefined && (
                <Text size="sm">
                  <b>Valid until:</b> {confirmUpdate.validUntil ? formatDate(confirmUpdate.validUntil) : 'cleared'}
                </Text>
              )}
              {confirmUpdate.type !== undefined && (
                <Text size="sm">
                  <b>Type:</b> {confirmUpdate.type || 'cleared'}
                </Text>
              )}
              {confirmUpdate.correspondent !== undefined && (
                <Text size="sm">
                  <b>Correspondent:</b> {confirmUpdate.correspondent || 'cleared'}
                </Text>
              )}
              {confirmUpdate.clearTags && (
                <Text size="sm">
                  <b>Tags:</b> cleared (all tags are removed)
                </Text>
              )}
              {confirmUpdate.addTags.length > 0 && (
                <Text size="sm">
                  <b>Add tags:</b> {confirmUpdate.addTags.join(', ')}
                </Text>
              )}
            </Stack>
          )}
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setConfirmUpdate(null)} disabled={running}>
              Cancel
            </Button>
            <Button loading={running} onClick={() => confirmUpdate && void updateAll(confirmUpdate)}>
              Update all
            </Button>
          </Group>
        </Stack>
      </Modal>

      <Modal
        opened={confirmDelete}
        onClose={() => !running && setConfirmDelete(false)}
        title={
          allInTrash
            ? `Delete ${count} document${plural} permanently?`
            : `Move ${count} document${plural} to Trash?`
        }
        centered
      >
        <Stack>
          <Text size="sm">
            {allInTrash
              ? 'This removes the selected files and their search entries. Their numbers are not reused. This cannot be undone.'
              : 'The selected documents leave their folders and wait in Trash. Open Trash to file them somewhere else, or delete them there for good.'}
          </Text>
          <Group justify="flex-end">
            <Button variant="default" onClick={() => setConfirmDelete(false)} disabled={running}>
              Keep {count === 1 ? 'it' : 'them'}
            </Button>
            <Button color="oxide" loading={running} onClick={() => void deleteAll()}>
              {allInTrash ? 'Delete permanently' : 'Move to Trash'}
            </Button>
          </Group>
        </Stack>
      </Modal>
    </>
  )
}
