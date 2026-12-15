import { useMemo, useRef, useState, type CSSProperties } from 'react'
import {
  ActionIcon,
  Autocomplete,
  Button,
  Code,
  Group,
  Input,
  Loader,
  Select,
  Stack,
  Text,
  Title,
  Tooltip,
} from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { IconArrowDown, IconArrowUp, IconPlus, IconTrash } from '@tabler/icons-react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { keys, useAutoFiling, useCorrespondents, useFolders, useTypes } from '../../api/queries'
import type { AutoFilingRule, AutoFilingRuleKind, AutoFilingSettings, Correspondent, DocType, Folder } from '../../api/types'
import { NewFolder } from '../../components/NewFolder'
import { errorMessage, folderTitle, isTrash } from '../../lib/format'

interface Draft {
  kind: AutoFilingRuleKind
  query: string
  folder: string | null
  correspondent: string
  type: string | null
  problem?: string
}

const KIND_OPTIONS: { value: AutoFilingRuleKind; label: string }[] = [
  { value: 'folder', label: 'Filing (Folder)' },
  { value: 'correspondent', label: 'Correspondent' },
  { value: 'type', label: 'Document type' },
]

export function AutoFilingSettingsPanel() {
  const saved = useAutoFiling()
  const folders = useFolders()
  const types = useTypes()
  const correspondents = useCorrespondents()

  if (saved.isPending || folders.isPending || types.isPending || correspondents.isPending) {
    return <Loader size="sm" />
  }
  if (!saved.data || !folders.data || !types.data || !correspondents.data) {
    return <Text c="dimmed">The auto-filing settings could not be loaded.</Text>
  }
  return (
    <AutoFilingForm
      key={JSON.stringify(saved.data)}
      saved={saved.data}
      folders={folders.data}
      types={types.data}
      correspondents={correspondents.data}
    />
  )
}

function AutoFilingForm({
  saved,
  folders,
  types,
  correspondents,
}: {
  saved: AutoFilingSettings
  folders: Folder[]
  types: DocType[]
  correspondents: Correspondent[]
}) {
  const qc = useQueryClient()
  const [rows, setRows] = useState<Draft[]>(() =>
    saved.rules.map((r) => ({
      kind: r.kind || 'folder',
      query: r.query,
      folder: r.folder_id ? String(r.folder_id) : null,
      correspondent: r.correspondent ?? '',
      type: r.type_id ? String(r.type_id) : null,
      problem: r.problem,
    })),
  )

  // Exclude Inbox (documents start there), Trash, and private folders.
  const usableFolders = folders.filter((f) => !f.is_system && !isTrash(f) && !f.private && !f.private_inherited)
  const folderOptions = usableFolders.map((f) => ({ value: String(f.id), label: folderTitle(f) }))
  const knownFolders = new Set(folderOptions.map((d) => d.value))

  const typeOptions = types.map((t) => ({ value: String(t.id), label: t.name }))
  const knownTypes = new Set(typeOptions.map((d) => d.value))

  const correspondentNames = correspondents.map((c) => c.name)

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

  const add = () =>
    setRows([
      ...rows,
      {
        kind: 'folder',
        query: '',
        folder: folderOptions[0]?.value ?? null,
        correspondent: '',
        type: typeOptions[0]?.value ?? null,
      },
    ])

  const complete = (r: Draft) => {
    if (r.query.trim() === '') return false
    switch (r.kind) {
      case 'folder':
        return r.folder !== null && knownFolders.has(r.folder)
      case 'correspondent':
        return r.correspondent.trim() !== ''
      case 'type':
        return r.type !== null && knownTypes.has(r.type)
    }
  }
  const allComplete = rows.every(complete)

  const serialize = (list: Draft[]): AutoFilingRule[] =>
    list.map((r) => {
      const base: AutoFilingRule = { kind: r.kind, query: r.query.trim() }
      if (r.kind === 'folder') base.folder_id = Number(r.folder) || 0
      if (r.kind === 'correspondent') base.correspondent = r.correspondent.trim()
      if (r.kind === 'type') base.type_id = Number(r.type) || 0
      return base
    })

  const body = () => ({ rules: serialize(rows) })
  const savedSerialized = JSON.stringify(
    saved.rules.map((r) => {
      const base: AutoFilingRule = { kind: r.kind || 'folder', query: r.query }
      if (base.kind === 'folder') base.folder_id = r.folder_id
      if (base.kind === 'correspondent') base.correspondent = r.correspondent
      if (base.kind === 'type') base.type_id = r.type_id
      return base
    }),
  )
  const dirty = JSON.stringify(body().rules) !== savedSerialized

  const save = useMutation({
    mutationFn: () => api.put<AutoFilingSettings>('/admin/settings/auto-filing', body()),
    onSuccess: (res) => {
      notifications.show({ color: 'prussian', message: 'Auto-filing rules saved' })
      qc.setQueryData(keys.adminAutoFiling, res)
    },
    onError: (err) => notifications.show({ color: 'red', title: "Couldn't save", message: errorMessage(err) }),
  })

  return (
    <Stack maw={920} gap="md">
      <div>
        <Title order={4}>Auto-filing</Title>
        <Text size="sm" c="dimmed">
          Automatically set a document&apos;s folder, correspondent, or type after OCR completes. Rules are checked in
          order and stop at the first match for each rule kind. Combine keywords with <Code>and</Code>, <Code>or</Code>,{' '}
          <Code>not</Code>, and parentheses, and wrap phrases with spaces in double quotes — for example:{' '}
          <Code>(invoice and &quot;electric company&quot;) and not draft</Code>.
        </Text>
      </div>

      <Stack gap="xs">
        <Group justify="space-between">
          <Text fw={500} size="sm">
            Rules
          </Text>
          <NewFolder onCreated={() => {}} />
        </Group>

        {rows.length === 0 && (
          <Text size="sm" c="dimmed">
            No rules yet. Add a rule to automatically file documents or fill in their correspondent and type from OCR
            text.
          </Text>
        )}

        {rows.map((r, i) => (
          <Group key={i} gap="xs" align="flex-start" wrap="nowrap" className="ax-rule-row">
            <Select
              aria-label={`Rule ${i + 1} kind`}
              data={KIND_OPTIONS}
              value={r.kind}
              onChange={(v) => {
                if (!v) return
                const kind = v as AutoFilingRuleKind
                patch(i, {
                  kind,
                  folder: r.folder ?? folderOptions[0]?.value ?? null,
                  type: r.type ?? typeOptions[0]?.value ?? null,
                })
              }}
              allowDeselect={false}
              style={{ width: 165, flexShrink: 0 }}
            />
            <RuleExpressionInput
              aria-label={`Keyword expression for rule ${i + 1}`}
              placeholder='(keyword1 AND "keyword 2") OR keyword3'
              value={r.query}
              onChange={(v) => patch(i, { query: v })}
              error={r.problem}
              style={{ flex: 2 }}
            />
            {r.kind === 'folder' && (
              <Select
                aria-label={`Destination folder for rule ${i + 1}`}
                placeholder="Choose folder"
                data={folderOptions}
                value={r.folder && knownFolders.has(r.folder) ? r.folder : null}
                onChange={(v) => patch(i, { folder: v })}
                searchable
                style={{ flex: 1, minWidth: 180 }}
              />
            )}
            {r.kind === 'correspondent' && (
              <Autocomplete
                aria-label={`Correspondent for rule ${i + 1}`}
                placeholder="Correspondent name"
                data={correspondentNames}
                value={r.correspondent}
                onChange={(v) => patch(i, { correspondent: v })}
                style={{ flex: 1, minWidth: 180 }}
              />
            )}
            {r.kind === 'type' && (
              <Select
                aria-label={`Document type for rule ${i + 1}`}
                placeholder="Choose type"
                data={typeOptions}
                value={r.type && knownTypes.has(r.type) ? r.type : null}
                onChange={(v) => patch(i, { type: v })}
                searchable
                style={{ flex: 1, minWidth: 180 }}
              />
            )}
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

type RuleTokenKind = 'operator' | 'string' | 'paren' | 'whitespace'

interface RuleToken {
  kind: RuleTokenKind
  text: string
}

function tokenizeRuleExpression(input: string): RuleToken[] {
  const tokens: RuleToken[] = []
  let i = 0
  while (i < input.length) {
    const ch = input[i]
    if (/\s/.test(ch)) {
      const start = i
      while (i < input.length && /\s/.test(input[i])) i++
      tokens.push({ kind: 'whitespace', text: input.slice(start, i) })
      continue
    }
    if (ch === '(' || ch === ')') {
      tokens.push({ kind: 'paren', text: ch })
      i++
      continue
    }
    if (ch === '"') {
      const start = i
      i++
      while (i < input.length) {
        if (input[i] === '\\' && i + 1 < input.length && (input[i + 1] === '"' || input[i + 1] === '\\')) {
          i += 2
          continue
        }
        if (input[i] === '"') {
          i++
          break
        }
        i++
      }
      tokens.push({ kind: 'string', text: input.slice(start, i) })
      continue
    }
    const start = i
    while (i < input.length && input[i] !== '(' && input[i] !== ')' && input[i] !== '"' && !/\s/.test(input[i])) {
      i++
    }
    const text = input.slice(start, i)
    const lower = text.toLowerCase()
    if (lower === 'and' || lower === 'or' || lower === 'not') {
      tokens.push({ kind: 'operator', text })
    } else {
      tokens.push({ kind: 'string', text })
    }
  }
  return tokens
}

function RuleExpressionInput({
  value,
  onChange,
  error,
  placeholder,
  'aria-label': ariaLabel,
  style,
}: {
  value: string
  onChange: (value: string) => void
  error?: string
  placeholder?: string
  'aria-label': string
  style?: CSSProperties
}) {
  const inputRef = useRef<HTMLInputElement>(null)
  const backdropRef = useRef<HTMLDivElement>(null)

  const syncScroll = () => {
    if (inputRef.current && backdropRef.current) {
      backdropRef.current.scrollLeft = inputRef.current.scrollLeft
    }
  }

  const tokens = useMemo(() => tokenizeRuleExpression(value), [value])

  return (
    <Input.Wrapper error={error} style={style}>
      <div className="ax-rule-expr">
        <div ref={backdropRef} className="ax-rule-expr-backdrop" aria-hidden="true">
          <span className="ax-rule-expr-content">
            {tokens.map((tok, idx) => {
              if (tok.kind === 'operator') {
                return (
                  <span key={idx} className="ax-rule-tok-op">
                    {tok.text}
                  </span>
                )
              }
              if (tok.kind === 'string') {
                return (
                  <span key={idx} className="ax-rule-tok-str">
                    {tok.text}
                  </span>
                )
              }
              return <span key={idx}>{tok.text}</span>
            })}
          </span>
        </div>
        <Input
          ref={inputRef}
          aria-label={ariaLabel}
          placeholder={placeholder}
          value={value}
          error={Boolean(error)}
          onChange={(e) => {
            onChange(e.currentTarget.value)
            requestAnimationFrame(syncScroll)
          }}
          onScroll={syncScroll}
          onKeyUp={syncScroll}
          onClick={syncScroll}
          classNames={{ input: 'ax-rule-expr-input' }}
        />
      </div>
    </Input.Wrapper>
  )
}
