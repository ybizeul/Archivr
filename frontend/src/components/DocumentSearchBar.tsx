import { useEffect, useMemo, useRef, useState } from 'react'
import { Combobox, Group, Input, Pill, PillsInput, Text, useCombobox } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { IconSearch } from '@tabler/icons-react'
import { useCorrespondents, useTags, useTypes } from '../api/queries'
import { fold } from '../lib/fold'

export type SearchProperty = 'title' | 'type' | 'correspondent' | 'date' | 'ocr' | 'tag'
export type SearchOperator = 'AND' | 'OR' | 'NOT'

export type SearchToken =
  | { kind: 'criterion'; prop: SearchProperty; value: string }
  | { kind: 'op'; value: SearchOperator }
  | { kind: 'paren'; value: '(' | ')' }
  | { kind: 'text'; value: string }

export interface DocumentSearchCriteria {
  q: string
  type?: number
  correspondent: string
  from: string
  to: string
  ocr: string
  tag: string
}

export type DocumentSearchChanges = Partial<
  Record<'q' | 'type' | 'correspondent' | 'from' | 'to' | 'ocr' | 'tag', string | undefined>
>

interface DocumentSearchBarProps {
  value: DocumentSearchCriteria
  onChange?: (changes: DocumentSearchChanges) => void
  /**
   * Called at once with the query as it stands, for a form that saves it. `problem` says why it is
   * not complete yet: a criterion without a chosen value, or unbalanced parentheses.
   */
  onDraft?: (query: string, problem: string | null) => void
  label?: string
  error?: string | null
  /** Render the suggestions in a portal, so a dialog does not clip them. */
  withinPortal?: boolean
}

const PROPERTIES: { key: SearchProperty; hint: string }[] = [
  { key: 'title', hint: 'Document title' },
  { key: 'type', hint: 'Document type' },
  { key: 'correspondent', hint: 'Sender or recipient' },
  { key: 'date', hint: 'Year, month, day, or range' },
  { key: 'ocr', hint: 'OCR status' },
  { key: 'tag', hint: 'Document tag' },
]

const OPERATORS: { key: SearchOperator | '(' | ')'; kind: 'op' | 'paren'; hint: string }[] = [
  { key: 'AND', kind: 'op', hint: 'Match both' },
  { key: 'OR', kind: 'op', hint: 'Match either' },
  { key: 'NOT', kind: 'op', hint: 'Exclude next' },
  { key: '(', kind: 'paren', hint: 'Start group' },
  { key: ')', kind: 'paren', hint: 'End group' },
]

const PROP_SET = new Set<string>(PROPERTIES.map((p) => p.key))

const OCR_VALUES = [
  { value: 'done', label: 'Text found' },
  { value: 'pending', label: 'OCR pending' },
  { value: 'failed', label: 'OCR failed' },
  { value: 'skipped', label: 'OCR off' },
]

const ACTIVE_PROP_RE = /(?:^|\s)(title|type|correspondent|date|ocr|tag):(.*)$/i

function lastDayOfMonth(year: number, month: number): number {
  return new Date(Date.UTC(year, month, 0)).getUTCDate()
}

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

function parseDateBound(raw: string, edge: 'start' | 'end'): string | null {
  const s = raw.trim()
  const y = /^(\d{4})$/.exec(s)
  if (y) {
    const year = Number(y[1])
    if (year < 1000 || year > 9999) return null
    return edge === 'start' ? `${y[1]}-01-01` : `${y[1]}-12-31`
  }
  const ym = /^(\d{4})-(\d{2})$/.exec(s)
  if (ym) {
    const year = Number(ym[1])
    const month = Number(ym[2])
    if (month < 1 || month > 12) return null
    return edge === 'start' ? `${ym[1]}-${ym[2]}-01` : `${ym[1]}-${ym[2]}-${pad2(lastDayOfMonth(year, month))}`
  }
  const ymd = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s)
  if (ymd) {
    const year = Number(ymd[1])
    const month = Number(ymd[2])
    const day = Number(ymd[3])
    if (month < 1 || month > 12 || day < 1 || day > lastDayOfMonth(year, month)) return null
    return s
  }
  return null
}

function parseDateCriterion(raw: string): { from?: string; to?: string; label: string } | null {
  const s = raw.trim()
  if (!s) return null

  if (s.startsWith('>=')) {
    const from = parseDateBound(s.slice(2), 'start')
    return from ? { from, label: `>=${s.slice(2).trim()}` } : null
  }
  if (s.startsWith('<=')) {
    const to = parseDateBound(s.slice(2), 'end')
    return to ? { to, label: `<=${s.slice(2).trim()}` } : null
  }
  if (s.includes('..')) {
    const parts = s.split('..')
    if (parts.length !== 2) return null
    const [a, b] = parts.map((p) => p.trim())
    const from = a ? (parseDateBound(a, 'start') ?? undefined) : undefined
    const to = b ? (parseDateBound(b, 'end') ?? undefined) : undefined
    if (a && !from) return null
    if (b && !to) return null
    if (!from && !to) return null
    if (from && to && from > to) return null
    return { from, to, label: formatDateCriterion(from ?? '', to ?? '') }
  }

  const from = parseDateBound(s, 'start')
  const to = parseDateBound(s, 'end')
  if (!from || !to) return null
  return { from, to, label: s }
}

function formatDateCriterion(from: string, to: string): string {
  if (!from && !to) return ''
  if (from && to) {
    if (from === to) return from
    if (from.endsWith('-01-01') && to.endsWith('-12-31') && from.slice(0, 4) === to.slice(0, 4)) {
      return from.slice(0, 4)
    }
    if (from.endsWith('-01') && from.slice(0, 7) === to.slice(0, 7)) {
      const year = Number(from.slice(0, 4))
      const month = Number(from.slice(5, 7))
      if (to === `${from.slice(0, 7)}-${pad2(lastDayOfMonth(year, month))}`) {
        return from.slice(0, 7)
      }
    }
    return `${from}..${to}`
  }
  if (from) return `>=${from}`
  return `<=${to}`
}

function quoteIfNeeded(s: string): string {
  if (/[\s()"]/.test(s)) {
    return `"${s.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`
  }
  return s
}

function serializeWithCursor(tokens: SearchToken[], cursorIndex: number, freeText: string): string {
  const parts: string[] = []
  const pushTok = (tok: SearchToken) => {
    if (tok.kind === 'criterion') {
      parts.push(`${tok.prop}:${quoteIfNeeded(tok.value)}`)
    } else if (tok.kind === 'op' || tok.kind === 'paren') {
      parts.push(tok.value)
    } else if (tok.value.trim()) {
      parts.push(tok.value.trim())
    }
  }
  for (let i = 0; i < tokens.length; i++) {
    if (i === cursorIndex && freeText.trim()) {
      parts.push(freeText.trim())
    }
    pushTok(tokens[i])
  }
  if (cursorIndex >= tokens.length && freeText.trim()) {
    parts.push(freeText.trim())
  }
  return parts.join(' ')
}

function readQuoted(s: string, start: number): { val: string; next: number } {
  let i = start + 1
  let out = ''
  while (i < s.length) {
    if (s[i] === '\\' && i + 1 < s.length && (s[i + 1] === '"' || s[i + 1] === '\\')) {
      out += s[i + 1]
      i += 2
      continue
    }
    if (s[i] === '"') {
      return { val: out, next: i + 1 }
    }
    out += s[i]
    i++
  }
  return { val: out, next: i }
}

function parseQueryString(q: string): { tokens: SearchToken[]; trailingText: string } {
  const rawTokens: SearchToken[] = []
  let i = 0
  while (i < q.length) {
    if (/\s/.test(q[i])) {
      i++
      continue
    }
    if (q[i] === '(' || q[i] === ')') {
      rawTokens.push({ kind: 'paren', value: q[i] as '(' | ')' })
      i++
      continue
    }
    if (q[i] === '"') {
      const { val, next } = readQuoted(q, i)
      i = next
      if (val) rawTokens.push({ kind: 'text', value: `"${val}"` })
      continue
    }
    const start = i
    while (i < q.length && !/[\s()"]/.test(q[i])) i++
    const word = q.slice(start, i)
    const colon = word.indexOf(':')
    if (colon > 0) {
      const prop = word.slice(0, colon).toLowerCase()
      if (PROP_SET.has(prop)) {
        let val = word.slice(colon + 1)
        if (!val && i < q.length && q[i] === '"') {
          const res = readQuoted(q, i)
          val = res.val
          i = res.next
        }
        if (val) {
          rawTokens.push({ kind: 'criterion', prop: prop as SearchProperty, value: val })
          continue
        }
      }
    }
    const upper = word.toUpperCase()
    if (upper === 'AND' || upper === 'OR' || upper === 'NOT') {
      rawTokens.push({ kind: 'op', value: upper })
    } else {
      rawTokens.push({ kind: 'text', value: word })
    }
  }

  const merged: SearchToken[] = []
  for (const tok of rawTokens) {
    const prev = merged[merged.length - 1]
    if (tok.kind === 'text' && prev && prev.kind === 'text') {
      prev.value = `${prev.value} ${tok.value}`
    } else {
      merged.push(tok)
    }
  }
  let trailingText = ''
  if (merged.length > 0 && merged[merged.length - 1].kind === 'text') {
    const last = merged.pop()!
    trailingText = last.value
  }
  return { tokens: merged, trailingText }
}

function checkParenBalance(tokens: SearchToken[]): string | null {
  let depth = 0
  for (const tok of tokens) {
    if (tok.kind === 'paren') {
      if (tok.value === '(') depth++
      else depth--
      if (depth < 0) return 'Unexpected closing parenthesis'
    }
  }
  if (depth > 0) return 'Unclosed parenthesis'
  return null
}

interface DropdownOption {
  id: string
  kind: 'property' | 'op' | 'paren' | 'value'
  property?: SearchProperty
  label: string
  hint?: string
  color?: string
  commitValue?: string
}

/**
 * Unified document search input with `property: value` criteria pills,
 * formatted AND / OR / NOT / ( ) grammar, cursor positioning between pills,
 * and plain free-text search.
 */
export function DocumentSearchBar({ value, onChange, onDraft, label, error, withinPortal = false }: DocumentSearchBarProps) {
  const types = useTypes()
  const correspondents = useCorrespondents()
  const tags = useTags()

  const inputRef = useRef<HTMLInputElement>(null)
  const combobox = useCombobox({
    onDropdownClose: () => combobox.resetSelectedOption(),
    onDropdownOpen: () => combobox.updateSelectedOptionIndex('active'),
  })

  const externalSignature = `${value.q}|${value.type ?? ''}|${value.correspondent}|${value.from}|${value.to}|${value.ocr}|${value.tag}`
  const buildFromValue = () => {
    const legacy: SearchToken[] = []
    if (value.type) {
      const t = types.data?.find((item) => item.id === value.type)
      legacy.push({ kind: 'criterion', prop: 'type', value: t ? t.name : String(value.type) })
    }
    if (value.correspondent) legacy.push({ kind: 'criterion', prop: 'correspondent', value: value.correspondent })
    const dateLabel = formatDateCriterion(value.from, value.to)
    if (dateLabel) legacy.push({ kind: 'criterion', prop: 'date', value: dateLabel })
    if (value.ocr) legacy.push({ kind: 'criterion', prop: 'ocr', value: value.ocr })
    if (value.tag) legacy.push({ kind: 'criterion', prop: 'tag', value: value.tag })
    const parsed = parseQueryString(value.q)
    return { tokens: [...legacy, ...parsed.tokens], text: parsed.trailingText }
  }

  const [tokens, setTokens] = useState<SearchToken[]>(() => buildFromValue().tokens)
  const [text, setText] = useState<string>(() => buildFromValue().text)
  const [cursorIndex, setCursorIndex] = useState<number>(() => buildFromValue().tokens.length)
  const [seenSig, setSeenSig] = useState(externalSignature)

  // Clamp cursorIndex to valid range [0, tokens.length].
  const clampedCursor = Math.max(0, Math.min(cursorIndex, tokens.length))

  const activeMatch = useMemo(() => {
    const m = ACTIVE_PROP_RE.exec(text)
    if (!m) return null
    const prop = m[1].toLowerCase() as SearchProperty
    const valQuery = m[2].trimStart()
    const prefix = text.slice(0, m.index).trim()
    return { prop, valQuery, prefix }
  }, [text])

  const freeText = activeMatch ? activeMatch.prefix : text
  const serialized = useMemo(
    () => serializeWithCursor(tokens, clampedCursor, freeText),
    [tokens, clampedCursor, freeText],
  )
  const syntaxHint = useMemo(() => checkParenBalance(tokens), [tokens])

  if (externalSignature !== seenSig) {
    setSeenSig(externalSignature)
    const expectedSig = `${serialized}||||||`
    if (externalSignature !== expectedSig) {
      const next = buildFromValue()
      setTokens(next.tokens)
      setText(next.text)
      setCursorIndex(next.tokens.length)
    }
  }

  const [debouncedSerialized] = useDebouncedValue(serialized, 250)
  const onChangeRef = useRef(onChange)
  useEffect(() => {
    onChangeRef.current = onChange
  }, [onChange])

  useEffect(() => {
    if (syntaxHint || debouncedSerialized !== serialized) return
    const hasLegacy = Boolean(value.type || value.correspondent || value.from || value.to || value.ocr || value.tag)
    if (debouncedSerialized !== value.q || hasLegacy) {
      onChangeRef.current?.({
        q: debouncedSerialized || undefined,
        type: undefined,
        correspondent: undefined,
        from: undefined,
        to: undefined,
        ocr: undefined,
        tag: undefined,
      })
    }
  }, [debouncedSerialized, serialized, syntaxHint, value.q, value.type, value.correspondent, value.from, value.to, value.ocr, value.tag])

  const problem = activeMatch ? `Choose a value for ${activeMatch.prop}:` : syntaxHint
  const onDraftRef = useRef(onDraft)
  useEffect(() => {
    onDraftRef.current = onDraft
  }, [onDraft])
  useEffect(() => {
    onDraftRef.current?.(serialized, problem)
  }, [serialized, problem])

  const focusInput = (caretPos?: number) => {
    requestAnimationFrame(() => {
      const el = inputRef.current
      if (!el) return
      el.focus()
      if (caretPos !== undefined) {
        el.setSelectionRange(caretPos, caretPos)
      }
    })
  }

  // Move the input cursor to a specific slot between tokens, committing any current text first.
  const moveCursorTo = (targetIndex: number) => {
    const trimmed = text.trim()
    if (trimmed) {
      const next = [...tokens]
      next.splice(clampedCursor, 0, { kind: 'text', value: trimmed })
      const adjusted = targetIndex > clampedCursor ? targetIndex + 1 : targetIndex
      setTokens(next)
      setText('')
      setCursorIndex(Math.max(0, Math.min(adjusted, next.length)))
    } else {
      setCursorIndex(Math.max(0, Math.min(targetIndex, tokens.length)))
    }
    combobox.openDropdown()
    focusInput()
  }

  const removeTokenAt = (index: number) => {
    setTokens((prev) => prev.filter((_, i) => i !== index))
    setCursorIndex((prev) => (index < prev ? prev - 1 : Math.min(prev, tokens.length - 1)))
    focusInput()
  }

  const clearAll = () => {
    setTokens([])
    setText('')
    setCursorIndex(0)
    onChange?.({
      q: undefined,
      type: undefined,
      correspondent: undefined,
      from: undefined,
      to: undefined,
      ocr: undefined,
      tag: undefined,
    })
    focusInput()
  }

  // Insert one or more tokens at the current cursorIndex.
  const insertAtCursor = (toInsert: SearchToken[], precedingText = '', followingText = '') => {
    const batch: SearchToken[] = []
    if (precedingText.trim()) {
      batch.push({ kind: 'text', value: precedingText.trim() })
    }
    batch.push(...toInsert)
    setTokens((prev) => {
      const next = [...prev]
      next.splice(clampedCursor, 0, ...batch)
      return next
    })
    setCursorIndex(clampedCursor + batch.length)
    setText(followingText)
    combobox.resetSelectedOption()
    focusInput(0)
  }

  // Build dropdown options for either property/operator selection (Step 1) or value selection (Step 2).
  const options = useMemo<DropdownOption[]>(() => {
    if (!activeMatch) {
      const endsWithSpace = /\s$/.test(text)
      const trimmed = text.trimStart()
      const lastSpace = trimmed.lastIndexOf(' ')
      const token = endsWithSpace ? '' : (lastSpace === -1 ? trimmed : trimmed.slice(lastSpace + 1))
      const tokenLower = token.toLowerCase()
      const tokenUpper = token.toUpperCase()

      const propOpts: DropdownOption[] = PROPERTIES.filter(
        (p) => !tokenLower || p.key.startsWith(tokenLower),
      ).map((p) => ({
        id: `prop:${p.key}`,
        kind: 'property',
        property: p.key,
        label: `${p.key}:`,
        hint: p.hint,
      }))

      const opOpts: DropdownOption[] = OPERATORS.filter(
        (o) => !tokenUpper || o.key.startsWith(tokenUpper),
      ).map((o) => ({
        id: `op:${o.key}`,
        kind: o.kind,
        label: o.key,
        hint: o.hint,
        commitValue: o.key,
      }))

      return [...propOpts, ...opOpts]
    }

    const { prop, valQuery } = activeMatch
    const needle = fold(valQuery)

    if (prop === 'title') {
      let trimmed = valQuery.trim()
      if (trimmed.startsWith('"') && trimmed.endsWith('"') && trimmed.length >= 2) {
        trimmed = trimmed.slice(1, -1).trim()
      }
      if (!trimmed) return []
      return [
        {
          id: `val:title:${trimmed}`,
          kind: 'value' as const,
          property: 'title' as const,
          label: trimmed,
          hint: 'Match title',
          commitValue: trimmed,
        },
      ]
    }

    if (prop === 'type') {
      return (types.data ?? [])
        .filter((t) => !needle || fold(t.name).includes(needle))
        .map((t) => ({
          id: `val:type:${t.id}`,
          kind: 'value' as const,
          property: 'type' as const,
          label: t.name,
          color: t.color,
          commitValue: t.name,
        }))
    }

    if (prop === 'correspondent') {
      return (correspondents.data ?? [])
        .filter((c) => !needle || fold(c.name).includes(needle))
        .slice(0, 30)
        .map((c) => ({
          id: `val:correspondent:${c.id}`,
          kind: 'value' as const,
          property: 'correspondent' as const,
          label: c.name,
          hint: c.document_count > 0 ? String(c.document_count) : undefined,
          commitValue: c.name,
        }))
    }

    if (prop === 'ocr') {
      return OCR_VALUES.filter(
        (o) => !needle || fold(o.value).includes(needle) || fold(o.label).includes(needle),
      ).map((o) => ({
        id: `val:ocr:${o.value}`,
        kind: 'value' as const,
        property: 'ocr' as const,
        label: o.value,
        hint: o.label,
        commitValue: o.value,
      }))
    }

    if (prop === 'tag') {
      return (tags.data ?? [])
        .filter((t) => !needle || fold(t.name).includes(needle))
        .slice(0, 30)
        .map((t) => ({
          id: `val:tag:${t.id}`,
          kind: 'value' as const,
          property: 'tag' as const,
          label: t.name,
          hint: t.document_count > 0 ? String(t.document_count) : undefined,
          commitValue: t.name,
        }))
    }

    // prop === 'date'
    const now = new Date()
    const thisYear = String(now.getFullYear())
    const lastYear = String(now.getFullYear() - 1)
    const thisMonth = `${thisYear}-${pad2(now.getMonth() + 1)}`
    const presets = [
      { value: thisYear, hint: 'This year' },
      { value: lastYear, hint: 'Last year' },
      { value: thisMonth, hint: 'This month' },
      { value: `>=${thisYear}-01-01`, hint: `Since ${thisYear}` },
    ]

    const list: DropdownOption[] = []
    const parsed = parseDateCriterion(valQuery)
    if (parsed && !presets.some((p) => p.value === valQuery.trim())) {
      list.push({
        id: `val:date:${valQuery.trim()}`,
        kind: 'value',
        property: 'date',
        label: parsed.label,
        hint: 'Custom date',
        commitValue: parsed.label,
      })
    }
    for (const p of presets) {
      if (!needle || p.value.includes(needle) || fold(p.hint).includes(needle)) {
        list.push({
          id: `val:date:${p.value}`,
          kind: 'value',
          property: 'date',
          label: p.value,
          hint: p.hint,
          commitValue: p.value,
        })
      }
    }
    return list
  }, [activeMatch, text, types.data, correspondents.data, tags.data])

  const applyOption = (opt: DropdownOption) => {
    if (opt.kind === 'property' && opt.property) {
      if (/\s$/.test(text) || text === '') {
        setText(`${text}${opt.property}:`)
      } else {
        const lastSpace = text.lastIndexOf(' ')
        const lastWord = (lastSpace === -1 ? text : text.slice(lastSpace + 1)).toLowerCase()
        if (opt.property.startsWith(lastWord)) {
          const before = lastSpace === -1 ? '' : `${text.slice(0, lastSpace)} `
          setText(`${before}${opt.property}:`)
        } else {
          setText(`${text} ${opt.property}:`)
        }
      }
      combobox.openDropdown()
      combobox.resetSelectedOption()
      focusInput()
      return
    }

    if (opt.kind === 'op' || opt.kind === 'paren') {
      const endsWithSpace = /\s$/.test(text)
      let before = text.trim()
      if (!endsWithSpace && text) {
        const lastSpace = text.lastIndexOf(' ')
        const lastWord = (lastSpace === -1 ? text : text.slice(lastSpace + 1)).toUpperCase()
        if ((opt.commitValue ?? '').startsWith(lastWord)) {
          before = lastSpace === -1 ? '' : text.slice(0, lastSpace).trim()
        }
      }
      if (opt.kind === 'op') {
        insertAtCursor([{ kind: 'op', value: opt.commitValue as SearchOperator }], before)
      } else {
        insertAtCursor([{ kind: 'paren', value: opt.commitValue as '(' | ')' }], before)
      }
      return
    }

    if (opt.kind === 'value' && opt.property && opt.commitValue) {
      insertAtCursor([{ kind: 'criterion', prop: opt.property, value: opt.commitValue }], activeMatch?.prefix ?? '')
    }
  }

  const handleOptionSubmit = (id: string) => {
    const opt = options.find((o) => o.id === id)
    if (opt) applyOption(opt)
  }

  const handleTextChange = (nextVal: string) => {
    // Format typed grammar tokens ('(', ')', and 'AND ' / 'OR ' / 'NOT ') immediately when not inside a criterion value.
    if (!ACTIVE_PROP_RE.test(nextVal)) {
      const parenIdx = nextVal.search(/[()]/)
      if (parenIdx !== -1) {
        const paren = nextVal[parenIdx] as '(' | ')'
        const before = nextVal.slice(0, parenIdx).trim()
        const after = nextVal.slice(parenIdx + 1)
        insertAtCursor([{ kind: 'paren', value: paren }], before, after)
        combobox.openDropdown()
        return
      }
      const opMatch = /^(.*?)(?:^|\s)(AND|OR|NOT)\s(.*)$/i.exec(nextVal)
      if (opMatch) {
        insertAtCursor(
          [{ kind: 'op', value: opMatch[2].toUpperCase() as SearchOperator }],
          opMatch[1].trim(),
          opMatch[3],
        )
        combobox.openDropdown()
        return
      }
    }
    setText(nextVal)
    combobox.openDropdown()
    combobox.resetSelectedOption()
  }

  const hasContent = tokens.length > 0 || text.length > 0
  const typeColorMap = useMemo(() => {
    const map = new Map<string, string>()
    for (const t of types.data ?? []) {
      map.set(t.name.toLowerCase(), t.color)
    }
    return map
  }, [types.data])

  const isInlineCursor = clampedCursor < tokens.length

  const renderToken = (tok: SearchToken, idx: number) => {
    const handleTokenClick = (e: React.MouseEvent<HTMLElement>) => {
      e.stopPropagation()
      if (tok.kind === 'text') {
        // Edit this text token directly in the input field at its position.
        const next = tokens.filter((_, i) => i !== idx)
        const trimmed = text.trim()
        if (trimmed) {
          const insertPos = clampedCursor > idx ? clampedCursor - 1 : clampedCursor
          next.splice(insertPos, 0, { kind: 'text', value: trimmed })
        }
        setTokens(next)
        setText(tok.value)
        setCursorIndex(idx)
        focusInput(tok.value.length)
        return
      }
      const rect = e.currentTarget.getBoundingClientRect()
      const clickAfter = e.clientX > rect.left + rect.width / 2
      moveCursorTo(clickAfter ? idx + 1 : idx)
    }

    if (tok.kind === 'text') {
      return (
        <span key={`t-${idx}`} className="ax-search-text-token" onClick={handleTokenClick}>
          {tok.value}
        </span>
      )
    }
    if (tok.kind === 'op' || tok.kind === 'paren') {
      return (
        <span
          key={`o-${idx}`}
          className={tok.kind === 'op' ? 'ax-search-op' : 'ax-search-paren'}
          onClick={handleTokenClick}
        >
          {tok.value.toUpperCase()}
        </span>
      )
    }
    const color = tok.prop === 'type' ? typeColorMap.get(tok.value.toLowerCase()) : undefined
    return (
      <Pill
        key={`c-${idx}`}
        size="sm"
        withRemoveButton
        onRemove={() => removeTokenAt(idx)}
        className="ax-search-pill"
        onClick={handleTokenClick}
      >
        <span className="ax-search-pill-inner">
          {color && <span className="ax-type-dot" style={{ background: color }} aria-hidden="true" />}
          <span className="ax-search-pill-key">{tok.prop}:</span> {tok.value}
        </span>
      </Pill>
    )
  }

  const fieldElement = (
    <Combobox.EventsTarget key="search-field">
      <PillsInput.Field
        ref={inputRef}
        value={text}
        style={
          isInlineCursor
            ? { flex: '0 0 auto', width: `${Math.max(1, text.length + 1)}ch`, minWidth: 8 }
            : undefined
        }
        placeholder={
          tokens.length === 0
            ? 'Search text or criteria (title:, type:, correspondent:, date:, ocr:, tag:) with AND, OR, NOT, ( )'
            : isInlineCursor
              ? ''
              : 'Add text, criterion, or operator…'
        }
        aria-label="Search documents"
        onFocus={() => combobox.openDropdown()}
        onBlur={() => combobox.closeDropdown()}
        onClick={(e) => e.stopPropagation()}
        onChange={(e) => handleTextChange(e.currentTarget.value)}
        onKeyDown={(e) => {
          const el = e.currentTarget
          const atStart = el.selectionStart === 0 && el.selectionEnd === 0
          const atEnd = el.selectionStart === text.length && el.selectionEnd === text.length

          if (e.key === 'ArrowLeft' && atStart && clampedCursor > 0) {
            e.preventDefault()
            const prevTok = tokens[clampedCursor - 1]
            const next = [...tokens]
            if (text.trim()) {
              next.splice(clampedCursor, 0, { kind: 'text', value: text.trim() })
            }
            if (prevTok.kind === 'text') {
              next.splice(clampedCursor - 1, 1)
              setTokens(next)
              setText(prevTok.value)
              setCursorIndex(clampedCursor - 1)
              focusInput(prevTok.value.length)
            } else {
              setTokens(next)
              setText('')
              setCursorIndex(clampedCursor - 1)
              focusInput(0)
            }
            return
          }

          if (e.key === 'ArrowRight' && atEnd && clampedCursor < tokens.length) {
            e.preventDefault()
            const nextTok = tokens[clampedCursor]
            const next = [...tokens]
            let newCursor = clampedCursor + 1
            if (text.trim()) {
              next.splice(clampedCursor, 0, { kind: 'text', value: text.trim() })
              newCursor++
            }
            if (nextTok.kind === 'text') {
              const removeIdx = text.trim() ? clampedCursor + 1 : clampedCursor
              next.splice(removeIdx, 1)
              setTokens(next)
              setText(nextTok.value)
              setCursorIndex(removeIdx)
              focusInput(0)
            } else {
              setTokens(next)
              setText('')
              setCursorIndex(newCursor)
              focusInput(0)
            }
            return
          }

          if (e.key === 'Backspace' && atStart && clampedCursor > 0) {
            e.preventDefault()
            const prevTok = tokens[clampedCursor - 1]
            setTokens((prev) => prev.filter((_, i) => i !== clampedCursor - 1))
            setCursorIndex(clampedCursor - 1)
            if (prevTok.kind === 'text') {
              const combined = text ? `${prevTok.value} ${text}` : prevTok.value
              setText(combined)
              focusInput(prevTok.value.length)
            }
            return
          }

          if (e.key === 'Delete' && atEnd && clampedCursor < tokens.length) {
            e.preventDefault()
            setTokens((prev) => prev.filter((_, i) => i !== clampedCursor))
            return
          }

          if (e.key === 'Escape') {
            combobox.closeDropdown()
            return
          }

          if (e.key === 'Enter' && activeMatch) {
            if (combobox.selectedOptionIndex >= 0 && options[combobox.selectedOptionIndex]) {
              e.preventDefault()
              applyOption(options[combobox.selectedOptionIndex])
            } else if (options.length === 1) {
              e.preventDefault()
              applyOption(options[0])
            }
          }
        }}
      />
    </Combobox.EventsTarget>
  )

  return (
    <Combobox store={combobox} onOptionSubmit={handleOptionSubmit} withinPortal={withinPortal}>
      <Combobox.DropdownTarget>
        <PillsInput
          className="ax-search-bar"
          size="sm"
          label={label}
          error={syntaxHint ?? error ?? undefined}
          leftSection={<IconSearch size={16} stroke={1.6} />}
          rightSection={
            hasContent ? (
              <Input.ClearButton
                aria-label="Clear search and filters"
                onMouseDown={(e) => e.preventDefault()}
                onClick={(e) => {
                  e.stopPropagation()
                  clearAll()
                }}
              />
            ) : null
          }
          onClick={() => moveCursorTo(tokens.length)}
        >
          <Pill.Group gap={6}>
            {tokens.slice(0, clampedCursor).map((tok, idx) => renderToken(tok, idx))}
            {fieldElement}
            {tokens.slice(clampedCursor).map((tok, idx) => renderToken(tok, clampedCursor + idx))}
          </Pill.Group>
        </PillsInput>
      </Combobox.DropdownTarget>

      {options.length > 0 && (
        <Combobox.Dropdown className="ax-search-dropdown">
          <Combobox.Options mah={260} style={{ overflowY: 'auto' }}>
            {options.map((opt) => (
              <Combobox.Option value={opt.id} key={opt.id}>
                <Group justify="space-between" gap="sm" wrap="nowrap">
                  <Group gap={6} wrap="nowrap" style={{ minWidth: 0 }}>
                    {opt.color && <span className="ax-type-dot" style={{ background: opt.color }} aria-hidden="true" />}
                    <Text size="sm" className={opt.kind !== 'value' ? 'ax-mono' : undefined} truncate>
                      {opt.label}
                    </Text>
                  </Group>
                  {opt.hint && (
                    <Text size="xs" c="dimmed" style={{ flexShrink: 0 }}>
                      {opt.hint}
                    </Text>
                  )}
                </Group>
              </Combobox.Option>
            ))}
          </Combobox.Options>
        </Combobox.Dropdown>
      )}
    </Combobox>
  )
}
