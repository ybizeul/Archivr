import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react'
import { Badge, Box, Button, Checkbox, Collapse, Group, Input, Pagination, Paper, SegmentedControl, Select, Stack, Table, Text, TextInput, Title, UnstyledButton, Switch, Loader } from '@mantine/core'
import { useDebouncedValue, useLocalStorage, useMediaQuery } from '@mantine/hooks'
import { IconAdjustmentsHorizontal, IconChevronDown, IconChevronUp, IconCornerLeftUp, IconFolder, IconLayoutGrid, IconList, IconSearch } from '@tabler/icons-react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useDocuments, useFolders, useTypes } from '../api/queries'
import type { Document, Folder } from '../api/types'
import { useAuth } from '../auth/context'
import { BulkEditPanel } from '../components/BulkEditPanel'
import { DateField } from '../components/DateField'
import { EmptyTrashDialog } from '../components/EmptyTrashDialog'
import { LibraryBrowser } from '../components/LibraryBrowser'
import { PullToRefresh } from '../components/PullToRefresh'
import { Snippet } from '../components/Snippet'
import { DocumentStamp } from '../components/Stamp'
import { accession, formatDate, folderLabel, folderName, folderTitle, isTrash, OCR_LABEL } from '../lib/format'
import { setFolderSubtree, useFolderSubtree } from '../lib/folderSubtree'
import { rememberLibraryLocation } from '../lib/libraryLocation'

const PAGE_SIZE = 50

type LibraryView = 'list' | 'grid'

function ViewLabel({ icon, text }: { icon: ReactNode; text: string }) {
  return (
    <Group gap={6} wrap="nowrap" justify="center">
      {icon}
      <span className="ax-view-label">{text}</span>
    </Group>
  )
}

const SORTS = [
  { value: '', label: 'Newest first' },
  { value: 'oldest', label: 'Oldest first' },
  { value: 'date', label: 'Document date' },
  { value: 'title', label: 'Title' },
]

const OCR_FILTERS = [
  { value: '', label: 'Any OCR state' },
  { value: 'done', label: 'Text found' },
  { value: 'pending', label: 'OCR pending' },
  { value: 'failed', label: 'OCR failed' },
  { value: 'skipped', label: 'OCR off' },
]

export function LibraryPage() {
  const [params, setParams] = useSearchParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const isMobile = useMediaQuery('(max-width: 767px)', undefined, { getInitialValueInEffect: false }) ?? false
  const [browseOpen, setBrowseOpen] = useState(false)
  const [filtersOpen, setFiltersOpen] = useState(false)
  const [emptyTrashOpen, setEmptyTrashOpen] = useState(false)
  // The chosen layout is a personal preference, so it is remembered in this browser rather than the URL.
  const [view, setView] = useLocalStorage<LibraryView>({ key: 'archivr-library-view', defaultValue: 'grid' })

  const favorites = params.get('favorites') === '1'
  const folder = Number(params.get('folder')) || undefined
  const q = params.get('q') ?? ''
  const type = Number(params.get('type')) || undefined
  const tag = params.get('tag') ?? ''
  const from = params.get('from') ?? ''
  const to = params.get('to') ?? ''
  const ocr = params.get('ocr') ?? ''
  const sort = params.get('sort') ?? ''
  const savedSubtree = useFolderSubtree(folder)
  const subtreeParam = params.get('subtree')
  const subtree = subtreeParam === null ? savedSubtree : subtreeParam !== '0'
  const page = Math.max(1, Number(params.get('page')) || 1)

  // Each control writes its value to the URL, so a filtered view can be bookmarked and shared.
  const update = (changes: Record<string, string | undefined>) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(changes)) {
      if (v === undefined || v === '') next.delete(k)
      else next.set(k, v)
    }
    if (!('page' in changes)) next.delete('page')
    setParams(next, { replace: true })
  }

  // The search box is debounced, so typing does not send a request per key.
  const [qText, setQText] = useState(q)
  const [seenQ, setSeenQ] = useState(q)
  // When the URL changes from outside (a bookmark, or the Spotlight search), follow it.
  if (q !== seenQ) {
    setSeenQ(q)
    setQText(q)
  }
  const [qDebounced] = useDebouncedValue(qText, 250)
  useEffect(() => {
    if (qDebounced !== q) update({ q: qDebounced })
    // update is rebuilt on each render; only the debounced text should trigger this.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [qDebounced])

  const docs = useDocuments({
    q: q || undefined,
    favorite: favorites || undefined,
    folder,
    subtree: folder !== undefined && subtree,
    type,
    tag: tag || undefined,
    from: from || undefined,
    to: to || undefined,
    ocr: ocr || undefined,
    sort: sort || (q ? 'relevance' : undefined),
    limit: PAGE_SIZE,
    offset: (page - 1) * PAGE_SIZE,
  })
  const folders = useFolders()
  const types = useTypes()

  // Documents ticked in the current list/grid view.
  const [checkedIds, setCheckedIds] = useState<Set<number>>(() => new Set())
  // The last document whose box was clicked: the other end of a shift-click range.
  const lastCheckedId = useRef(0)

  // Remember where the user is, so coming back from a document (or another section) lands here again.
  const search = params.toString()
  const [seenSearch, setSeenSearch] = useState(search)
  if (search !== seenSearch) {
    setSeenSearch(search)
    if (checkedIds.size > 0) setCheckedIds(new Set())
  }
  useEffect(() => {
    rememberLibraryLocation(search ? `?${search}` : '')
  }, [search])

  const items = docs.data?.items ?? []
  const checkedItems = items.filter((d) => checkedIds.has(d.id))
  // Shift-click ticks (or unticks) every document between the last one clicked and this one.
  const setChecked = (id: number, on: boolean, range = false) => {
    const from = items.findIndex((d) => d.id === lastCheckedId.current)
    const to = items.findIndex((d) => d.id === id)
    const ids =
      range && from !== -1 && to !== -1
        ? items.slice(Math.min(from, to), Math.max(from, to) + 1).map((d) => d.id)
        : [id]
    lastCheckedId.current = id
    setCheckedIds((prev) => {
      const next = new Set(prev)
      for (const i of ids) {
        if (on) next.add(i)
        else next.delete(i)
      }
      return next
    })
  }
  const setAllChecked = (on: boolean) => {
    setCheckedIds(on ? new Set(items.map((d) => d.id)) : new Set())
  }

  const currentFolder = folders.data?.find((f) => f.id === folder)
  // Emptying Trash is permanent, so only admins are offered it.
  const canEmptyTrash = user?.role === 'admin' && currentFolder !== undefined && isTrash(currentFolder)
  const trashCount = canEmptyTrash ? currentFolder.document_count : 0
  // With "Include subfolders" off, only this folder's own documents are listed, so its direct subfolders appear as cards to browse deeper.
  const showSubfolders = folder !== undefined && !subtree && !q && page === 1 && !(currentFolder && isTrash(currentFolder))
  const subfolders = showSubfolders
    ? (folders.data ?? []).filter((f) => f.parent_id === folder).sort((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true, sensitivity: 'base' }))
    : []
  // The "up" card is always offered inside a folder; a top-level folder goes up to all documents.
  const parentFolder = currentFolder?.parent_id != null ? folders.data?.find((f) => f.id === currentFolder.parent_id) : undefined
  const parentCard: ParentCard | undefined =
    folder !== undefined && currentFolder
      ? { id: parentFolder?.id, label: parentFolder ? folderTitle(parentFolder) : 'All documents' }
      : undefined
  const title = q ? `Results for “${q}”` : favorites ? 'Favorites' : currentFolder ? (folderTitle(currentFolder)) : 'All documents'
  const activeFilters = [type, from, to, ocr, sort].filter(Boolean).length
  const pages = Math.max(1, Math.ceil((docs.data?.total ?? 0) / PAGE_SIZE))
  const refetchDocs = docs.refetch
  const refetchFolders = folders.refetch
  const handleRefresh = useCallback(async () => {
    await Promise.all([refetchDocs(), refetchFolders()])
  }, [refetchDocs, refetchFolders])

  return (
    <PullToRefresh enabled={isMobile} onRefresh={handleRefresh}>
      <Box className="ax-library">
      <Box className="ax-library-side">
        {isMobile && (
          <Button
            variant="default"
            fullWidth
            justify="space-between"
            leftSection={<IconFolder size={16} stroke={1.6} />}
            rightSection={browseOpen ? <IconChevronUp size={16} stroke={1.6} /> : <IconChevronDown size={16} stroke={1.6} />}
            onClick={() => setBrowseOpen((o) => !o)}
            aria-expanded={browseOpen}
            className="ax-collapse-toggle"
          >
            Folders: {favorites ? 'Favorites' : currentFolder ? (folderTitle(currentFolder)) : 'all'}
            {tag ? ` · #${tag}` : ''}
          </Button>
        )}
        <Collapse expanded={!isMobile || browseOpen}>
          <Box className="ax-library-side-body">
            <LibraryBrowser
              folder={folder}
              tag={tag}
              favorites={favorites}
              onFavorites={() => {
                update({ favorites: '1', folder: undefined, subtree: undefined, page: undefined })
                setBrowseOpen(false)
              }}
              onFolder={(id) => {
                update({ folder: id ? String(id) : undefined, favorites: undefined, subtree: undefined, page: undefined })
                setBrowseOpen(false)
              }}
              onTag={(t) => update({ tag: t })}
            />
          </Box>
        </Collapse>
      </Box>

      <Box className="ax-library-main">
        <Group justify="space-between" align="flex-end" wrap="nowrap" mb="md" gap="sm">
          <Title order={2} className="ax-library-title">
            {title}
          </Title>
          <Group gap="sm" wrap="nowrap" style={{ flexShrink: 0 }}>
            {trashCount > 0 && (
              <Button variant="subtle" color="oxide" size="xs" onClick={() => setEmptyTrashOpen(true)}>
                Empty Trash
              </Button>
            )}
            <SegmentedControl
              size="xs"
              value={view}
              onChange={(v) => setView(v as LibraryView)}
              aria-label="Library view"
              data={[
                { value: 'grid', label: <ViewLabel icon={<IconLayoutGrid size={16} stroke={1.6} />} text="Cards" /> },
                { value: 'list', label: <ViewLabel icon={<IconList size={16} stroke={1.6} />} text="List" /> },
              ]}
            />
          </Group>
        </Group>

        <Box className="ax-filters">
          <TextInput
            className="ax-filter-search"
            placeholder="Search text, titles, tags, or a number"
            leftSection={<IconSearch size={16} stroke={1.6} />}
            rightSection={
              qText ? (
                <Input.ClearButton
                  aria-label="Clear search"
                  // Keep focus in the field, so clearing leaves the user ready to type a new search.
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => setQText('')}
                />
              ) : null
            }
            value={qText}
            onChange={(e) => setQText(e.currentTarget.value)}
            aria-label="Search documents"
            w={{ base: '100%', sm: 300 }}
            size="sm"
          />
          {isMobile && (
            <Button
              variant="default"
              size="sm"
              className="ax-filter-toggle"
              leftSection={<IconAdjustmentsHorizontal size={16} stroke={1.6} />}
              rightSection={filtersOpen ? <IconChevronUp size={16} stroke={1.6} /> : <IconChevronDown size={16} stroke={1.6} />}
              onClick={() => setFiltersOpen((o) => !o)}
              aria-expanded={filtersOpen}
            >
              Filters{activeFilters > 0 ? ` (${activeFilters})` : ''}
            </Button>
          )}
          <Collapse expanded={!isMobile || filtersOpen} className="ax-filter-collapse">
            <Box className="ax-filter-grid">
              <Select
                aria-label="Type"
                placeholder="All types"
                data={(types.data ?? []).map((t) => ({ value: String(t.id), label: t.name }))}
                value={type ? String(type) : null}
                onChange={(v) => update({ type: v ?? undefined })}
                clearable
                w={{ base: '100%', sm: 170 }}
                size="sm"
              />
              <DateField
                aria-label="Documents from"
                value={from}
                onValueChange={(v) => update({ from: v })}
                w={{ base: '100%', sm: 170 }}
                size="sm"
              />
              <DateField
                aria-label="Documents to"
                value={to}
                onValueChange={(v) => update({ to: v })}
                w={{ base: '100%', sm: 170 }}
                size="sm"
              />
              <Select
                aria-label="OCR state"
                data={OCR_FILTERS}
                value={ocr}
                onChange={(v) => update({ ocr: v ?? undefined })}
                allowDeselect={false}
                w={{ base: '100%', sm: 170 }}
                size="sm"
              />
              <Select
                aria-label="Sort"
                data={q ? [{ value: 'relevance', label: 'Best match' }, ...SORTS] : SORTS}
                value={sort || (q ? 'relevance' : '')}
                onChange={(v) => update({ sort: v ?? undefined })}
                allowDeselect={false}
                w={{ base: '100%', sm: 170 }}
                size="sm"
              />
              {folder !== undefined && !(currentFolder && isTrash(currentFolder)) && (
                <Switch
                  className="ax-filter-wide"
                  label="Include subfolders"
                  checked={subtree}
                  onChange={(e) => {
                    setFolderSubtree(folder, e.currentTarget.checked)
                    update({ subtree: undefined })
                  }}
                  size="sm"
                />
              )}
            </Box>
          </Collapse>
        </Box>

        {(parentCard || subfolders.length > 0) && (
          <FolderGrid
            folders={subfolders}
            parent={parentCard}
            onOpen={(id) => update({ folder: id === undefined ? undefined : String(id), favorites: undefined, subtree: undefined })}
          />
        )}

        {!docs.isPending && items.length > 0 && view === 'grid' ? (
          <DocumentGrid
            items={items}
            checkedIds={checkedIds}
            onOpen={(id) => navigate(`/documents/${id}`)}
            onCheck={setChecked}
          />
        ) : (
          <Paper className="ax-table-sheet" p={0} withBorder>
            {docs.isPending ? (
              <Box p="lg">
                <Loader size="sm" />
              </Box>
            ) : items.length === 0 ? (
              <Box p="xl">
                {favorites && !q && !type && !tag && !from && !to && !ocr ? (
                  <>
                    <Text fw={600}>No favorites yet.</Text>
                    <Text c="dimmed" size="sm">
                      Open a document and press the bookmark to keep it here.
                    </Text>
                  </>
                ) : currentFolder && isTrash(currentFolder) && !q && !type && !tag && !from && !to && !ocr ? (
                  <>
                    <Text fw={600}>Trash is empty.</Text>
                    <Text c="dimmed" size="sm">
                      Documents you delete wait here. File one into another folder to restore it.
                    </Text>
                  </>
                ) : (
                  <>
                    <Text fw={600}>Nothing matches.</Text>
                    <Text c="dimmed" size="sm">
                      Try fewer filters, or search for a shorter word.
                    </Text>
                  </>
                )}
              </Box>
            ) : isMobile ? (
              <DocumentCards
                items={items}
                showSnippet={q !== ''}
                checkedIds={checkedIds}
                onOpen={(id) => navigate(`/documents/${id}`)}
                onCheck={setChecked}
              />
            ) : (
              <DocumentTable
                items={items}
                showSnippet={q !== ''}
                checkedIds={checkedIds}
                onOpen={(id) => navigate(`/documents/${id}`)}
                onCheck={setChecked}
                onCheckAll={setAllChecked}
              />
            )}
          </Paper>
        )}

        <EmptyTrashDialog opened={emptyTrashOpen && canEmptyTrash} count={trashCount} onClose={() => setEmptyTrashOpen(false)} />

        <Group justify="space-between" mt="md" gap="xs">
          <Text size="sm" c="dimmed" className="ax-mono">
            {docs.data ? `${docs.data.total} document${docs.data.total === 1 ? '' : 's'}` : ''}
          </Text>
          {pages > 1 && (
            <Pagination total={pages} value={page} onChange={(p) => update({ page: p > 1 ? String(p) : undefined })} size="sm" siblings={isMobile ? 0 : 1} />
          )}
        </Group>
      </Box>

      {checkedItems.length > 0 && (
        <Box className="ax-library-edit">
          <BulkEditPanel items={checkedItems} onClearSelection={() => setCheckedIds(new Set())} />
        </Box>
      )}
    </Box>
    </PullToRefresh>
  )
}

/** Where the "up" card leads: a folder id, or undefined for all documents. */
interface ParentCard {
  id: number | undefined
  label: string
}

/** One card per direct subfolder of the current folder; opening a card browses into it. */
function FolderGrid({
  folders,
  parent,
  onOpen,
}: {
  folders: Folder[]
  parent?: ParentCard
  onOpen: (id: number | undefined) => void
}) {
  return (
    <ul className="ax-folder-grid" aria-label="Folders">
      {parent && (
        <li>
          <UnstyledButton className="ax-folder-tile" onClick={() => onOpen(parent.id)} aria-label={`Up to ${parent.label}`}>
            <IconCornerLeftUp size={22} stroke={1.5} className="ax-accent" aria-hidden="true" />
            <div className="ax-folder-tile-text">
              <Text size="sm" fw={600} truncate>
                {parent.label}
              </Text>
            </div>
          </UnstyledButton>
        </li>
      )}
      {folders.map((f) => (
        <li key={f.id}>
          <UnstyledButton className="ax-folder-tile" onClick={() => onOpen(f.id)} aria-label={`Folder ${folderName(f)}`}>
            <IconFolder size={22} stroke={1.5} className="ax-accent" aria-hidden="true" />
            <div className="ax-folder-tile-text">
              <Text size="sm" fw={600} truncate>
                {folderName(f)} ({f.document_count})
              </Text>
            </div>
          </UnstyledButton>
        </li>
      ))}
    </ul>
  )
}

function DocumentTable({
  items,
  showSnippet,
  checkedIds,
  onOpen,
  onCheck,
  onCheckAll,
}: {
  items: Document[]
  showSnippet: boolean
  checkedIds: Set<number>
  onOpen: (id: number) => void
  onCheck: (id: number, checked: boolean, range?: boolean) => void
  onCheckAll: (checked: boolean) => void
}) {
  const checkedCount = items.filter((d) => checkedIds.has(d.id)).length
  const anyChecked = checkedCount > 0
  const allChecked = items.length > 0 && checkedCount === items.length

  return (
    <Table
      highlightOnHover
      verticalSpacing="sm"
      horizontalSpacing="md"
      className="ax-doc-table"
      data-any-checked={anyChecked || undefined}
      stickyHeader
    >
      <Table.Thead>
        <Table.Tr>
          <Table.Th w={36}>
            <Checkbox
              className="ax-table-check"
              size="xs"
              checked={allChecked}
              indeterminate={anyChecked && !allChecked}
              data-checked={anyChecked || undefined}
              onChange={(e) => onCheckAll(e.currentTarget.checked)}
              aria-label="Select all documents on this page"
            />
          </Table.Th>
          <Table.Th>No.</Table.Th>
          <Table.Th>Title</Table.Th>
          <Table.Th>Date</Table.Th>
          <Table.Th>Type</Table.Th>
          <Table.Th>Folder</Table.Th>
          <Table.Th>Tags</Table.Th>
          <Table.Th>OCR</Table.Th>
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {items.map((d) => {
          const checked = checkedIds.has(d.id)
          return (
            <Table.Tr
              key={d.id}
              data-checked={checked || undefined}
              onClick={() => onOpen(d.id)}
              style={{ cursor: 'pointer' }}
              tabIndex={0}
              onKeyDown={(e) => {
                if (e.key === 'Enter') onOpen(d.id)
              }}
            >
              <Table.Td onClick={(e) => e.stopPropagation()} w={36}>
                <Checkbox
                  className="ax-table-check"
                  size="xs"
                  checked={checked}
                  data-checked={checked || undefined}
                  onChange={(e) => onCheck(d.id, e.currentTarget.checked, (e.nativeEvent as MouseEvent).shiftKey === true)}
                  aria-label={`Select No. ${d.id}`}
                />
              </Table.Td>
              <Table.Td className="ax-mono">{accession(d.id)}</Table.Td>
              <Table.Td maw={380}>
                <Text size="sm" fw={600} truncate>
                  {d.title}
                </Text>
                {showSnippet && d.snippet && (
                  <Text size="xs" c="dimmed" lineClamp={2} className="ax-snippet">
                    <Snippet text={d.snippet} />
                  </Text>
                )}
              </Table.Td>
              <Table.Td className="ax-mono" style={{ whiteSpace: 'nowrap' }}>
                {formatDate(d.document_date)}
              </Table.Td>
              <Table.Td>
                {d.type ? (
                  <Group gap={6} wrap="nowrap">
                    <span className="ax-type-dot" style={{ background: d.type.color }} aria-hidden="true" />
                    <Text size="sm">{d.type.name}</Text>
                  </Group>
                ) : (
                  <Text size="sm" c="dimmed">
                    —
                  </Text>
                )}
              </Table.Td>
              <Table.Td>
                <Text size="sm" truncate maw={200}>
                  {folderLabel(d.folder.path)}
                </Text>
              </Table.Td>
              <Table.Td>
                <Group gap={4} wrap="nowrap">
                  {d.tags.slice(0, 3).map((t) => (
                    <Badge key={t} variant="light" color="gray" size="sm" radius="sm">
                      {t}
                    </Badge>
                  ))}
                </Group>
              </Table.Td>
              <Table.Td>
                <Badge variant="outline" color={d.ocr_status === 'failed' ? 'oxide' : 'gray'} size="sm" radius="sm">
                  {OCR_LABEL[d.ocr_status]}
                </Badge>
              </Table.Td>
            </Table.Tr>
          )
        })}
      </Table.Tbody>
    </Table>
  )
}

/** The phone layout of the document list: one card per document, so no column needs a sideways scroll. */
function DocumentCards({
  items,
  showSnippet,
  checkedIds,
  onOpen,
  onCheck,
}: {
  items: Document[]
  showSnippet: boolean
  checkedIds: Set<number>
  onOpen: (id: number) => void
  onCheck: (id: number, checked: boolean, range?: boolean) => void
}) {
  const anyChecked = items.some((d) => checkedIds.has(d.id))
  return (
    <Stack gap={0} className="ax-doc-cards" component="ul" data-any-checked={anyChecked || undefined}>
      {items.map((d) => {
        const checked = checkedIds.has(d.id)
        return (
          <li key={d.id} className="ax-doc-card-wrap" data-checked={checked || undefined}>
            <label className="ax-doc-card-check" data-checked={checked || undefined}>
              <Checkbox
                size="xs"
                checked={checked}
                onChange={(e) => onCheck(d.id, e.currentTarget.checked, (e.nativeEvent as MouseEvent).shiftKey === true)}
                aria-label={`Select No. ${d.id}`}
              />
            </label>
            <UnstyledButton className="ax-doc-card" onClick={() => onOpen(d.id)} aria-label={`No. ${d.id}, ${d.title}`}>
              <Group justify="space-between" gap="xs" wrap="nowrap">
                <Text size="xs" className="ax-mono ax-accent">
                  {accession(d.id)}
                </Text>
                <Text size="xs" c="dimmed" className="ax-mono">
                  {formatDate(d.document_date)}
                </Text>
              </Group>
              <Text size="sm" fw={600} lineClamp={2} className="ax-doc-card-title">
                {d.title}
              </Text>
              {showSnippet && d.snippet && (
                <Text size="xs" c="dimmed" lineClamp={2} className="ax-snippet">
                  <Snippet text={d.snippet} />
                </Text>
              )}
              <Group gap={6} mt={4}>
                {d.type && (
                  <Group gap={6} wrap="nowrap">
                    <span className="ax-type-dot" style={{ background: d.type.color }} aria-hidden="true" />
                    <Text size="xs">{d.type.name}</Text>
                  </Group>
                )}
                <Text size="xs" c="dimmed" className="ax-doc-card-folder">
                  {folderLabel(d.folder.path)}
                </Text>
              </Group>
              <Group gap={4} mt={4}>
                {d.tags.slice(0, 3).map((t) => (
                  <Badge key={t} variant="light" color="gray" size="sm" radius="sm">
                    {t}
                  </Badge>
                ))}
                {(d.ocr_status === 'failed' || d.ocr_status === 'pending') && (
                  <Badge variant="outline" color={d.ocr_status === 'failed' ? 'oxide' : 'gray'} size="sm" radius="sm">
                    {OCR_LABEL[d.ocr_status]}
                  </Badge>
                )}
              </Group>
            </UnstyledButton>
          </li>
        )
      })}
    </Stack>
  )
}

/** The card view: a thumbnail of the first page above the document's metadata. */
function DocumentGrid({
  items,
  checkedIds,
  onOpen,
  onCheck,
}: {
  items: Document[]
  checkedIds: Set<number>
  onOpen: (id: number) => void
  onCheck: (id: number, checked: boolean, range?: boolean) => void
}) {
  const anyChecked = items.some((d) => checkedIds.has(d.id))
  return (
    <ul className="ax-doc-grid" data-any-checked={anyChecked || undefined}>
      {items.map((d) => {
        const checked = checkedIds.has(d.id)
        return (
          <li key={d.id} className="ax-doc-tile-wrap" data-checked={checked || undefined}>
            <label className="ax-doc-tile-check" data-checked={checked || undefined}>
              <Checkbox
                size="xs"
                checked={checked}
                onChange={(e) => onCheck(d.id, e.currentTarget.checked, (e.nativeEvent as MouseEvent).shiftKey === true)}
                aria-label={`Select No. ${d.id}`}
              />
            </label>
            <UnstyledButton className="ax-doc-tile" onClick={() => onOpen(d.id)} aria-label={`No. ${d.id}, ${d.title}`}>
              <div className="ax-doc-tile-thumb">
                <img
                  // A new element for a new file: a failed load hides the old one for good.
                  key={d.sha256}
                  data-turn={d.rotation || undefined}
                  src={`/api/v1/documents/${d.id}/thumbnail?v=${d.sha256.slice(0, 12)}`}
                  alt=""
                  loading="lazy"
                  onError={(e) => {
                    e.currentTarget.style.visibility = 'hidden'
                  }}
                />
                <DocumentStamp label={d.stamp} size="thumb" />
              </div>
              <div className="ax-doc-tile-body">
                <Group justify="space-between" gap="xs" wrap="nowrap">
                  <Text size="xs" className="ax-mono ax-accent">
                    {accession(d.id)}
                  </Text>
                  <Text size="xs" c="dimmed" className="ax-mono">
                    {formatDate(d.document_date)}
                  </Text>
                </Group>
                <Text size="sm" fw={600} lineClamp={2} className="ax-doc-card-title">
                  {d.title}
                </Text>
                {d.type && (
                  <Group gap={6} wrap="nowrap">
                    <span className="ax-type-dot" style={{ background: d.type.color }} aria-hidden="true" />
                    <Text size="xs" truncate>
                      {d.type.name}
                    </Text>
                  </Group>
                )}
                <Text size="xs" c="dimmed" truncate>
                  {folderLabel(d.folder.path)}
                </Text>
                <Group gap={4}>
                  {d.tags.slice(0, 3).map((t) => (
                    <Badge key={t} variant="light" color="gray" size="sm" radius="sm">
                      {t}
                    </Badge>
                  ))}
                  {(d.ocr_status === 'failed' || d.ocr_status === 'pending') && (
                    <Badge variant="outline" color={d.ocr_status === 'failed' ? 'oxide' : 'gray'} size="sm" radius="sm">
                      {OCR_LABEL[d.ocr_status]}
                    </Badge>
                  )}
                </Group>
              </div>
            </UnstyledButton>
          </li>
        )
      })}
    </ul>
  )
}
