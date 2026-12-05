import { useState } from 'react'
import { Alert, Badge, Button, Checkbox, Group, Loader, NumberInput, SimpleGrid, Stack, Switch, Text } from '@mantine/core'
import { notifications } from '@mantine/notifications'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { keys, useOCRSettings } from '../../api/queries'
import type { OCRSettings } from '../../api/types'
import { errorMessage } from '../../lib/format'
import { ocrLanguageChoices, ocrLanguageName, splitLanguages } from '../../lib/ocrLanguages'

export function OCRSettingsPanel() {
  const settings = useOCRSettings()
  if (settings.isPending) return <Loader size="sm" />
  if (!settings.data) return <Text c="dimmed">The OCR settings could not be loaded.</Text>
  return <OCRForm key={JSON.stringify(settings.data)} initial={settings.data} />
}

function OCRForm({ initial }: { initial: OCRSettings }) {
  const qc = useQueryClient()
  const [enabled, setEnabled] = useState(initial.enabled)
  const [languages, setLanguages] = useState<string[]>(() => splitLanguages(initial.languages))
  const [timeout, setTimeoutSeconds] = useState<number | string>(initial.timeout_seconds)
  const choices = ocrLanguageChoices(initial.installed_languages, splitLanguages(initial.languages))
  const installedCount = initial.installed_languages.filter((c) => c !== 'osd').length

  const save = useMutation({
    mutationFn: () =>
      api.put<OCRSettings>('/admin/settings/ocr', {
        enabled,
        languages: languages.join('+'),
        timeout_seconds: Number(timeout) || 300,
      }),
    onSuccess: () => {
      notifications.show({ color: 'prussian', message: 'OCR settings saved' })
      void qc.invalidateQueries({ queryKey: keys.adminOCR })
    },
    onError: (err) => notifications.show({ color: 'red', title: "Couldn't save", message: errorMessage(err) }),
  })

  const runMissing = useMutation({
    mutationFn: () => api.post<{ queued: number }>('/admin/ocr/run-missing'),
    onSuccess: ({ queued }) => {
      notifications.show({
        color: 'prussian',
        message: queued === 0 ? 'No documents are missing OCR' : `OCR queued for ${queued} document${queued === 1 ? '' : 's'}`,
      })
      void qc.invalidateQueries({ queryKey: keys.adminOCR })
    },
    onError: (err) => notifications.show({ color: 'red', title: "Couldn't start OCR", message: errorMessage(err) }),
  })

  return (
    <Stack maw={620} gap="md">
      <Stack gap={6}>
        <Text fw={600}>This machine</Text>
        <Group gap="xs">
          <Badge variant="outline" color={initial.tesseract ? 'prussian' : 'oxide'} radius="sm">
            {initial.tesseract ? `Tesseract ${initial.tesseract_version}` : 'Tesseract not found'}
          </Badge>
          <Badge variant="outline" color={initial.poppler ? 'prussian' : 'gray'} radius="sm">
            {initial.poppler ? 'Poppler found' : 'Poppler not found'}
          </Badge>
        </Group>
        <Text size="sm" c="dimmed">
          {installedCount} language{installedCount === 1 ? '' : 's'} installed. Tick the ones your documents are
          written in below.
        </Text>
        {!initial.tesseract && (
          <Alert color="oxide" variant="light" title="OCR is off">
            Install Tesseract to read text from scans. Archivr keeps the files either way.
          </Alert>
        )}
        {initial.missing_languages.length > 0 && (
          <Alert color="oxide" variant="light" title="Missing language data">
            Install the Tesseract data for {initial.missing_languages.join(', ')}, or untick it below.
          </Alert>
        )}
        {!initial.poppler && (
          <Text size="xs" c="dimmed">
            Without poppler-utils, scanned PDFs get no text and no preview.
          </Text>
        )}
      </Stack>

      <Switch label="Read text from new documents" checked={enabled} onChange={(e) => setEnabled(e.currentTarget.checked)} />
      <Checkbox.Group
        label="Languages"
        description="Every ticked language is tried on each page, so reading takes longer the more you tick. Tick only what you need."
        value={languages}
        onChange={setLanguages}
        error={languages.length === 0 ? 'Tick at least one language' : undefined}
      >
        <SimpleGrid cols={{ base: 2, xs: 3 }} spacing="xs" mt="xs">
          {choices.map((code) => {
            const installed = initial.installed_languages.includes(code)
            return (
              <Checkbox
                key={code}
                value={code}
                label={
                  <>
                    {ocrLanguageName(code)}
                    {!installed && initial.tesseract && (
                      <Text span size="xs" c="oxide" ml={6}>
                        not installed
                      </Text>
                    )}
                  </>
                }
                description={ocrLanguageName(code) === code ? undefined : code}
                styles={{ description: { fontFamily: 'var(--mantine-font-family-monospace)' } }}
              />
            )
          })}
        </SimpleGrid>
      </Checkbox.Group>
      <NumberInput
        label="Time limit per page (seconds)"
        description="Between 30 and 1800 seconds. Each page of a scan has this long to be rendered and read."
        value={timeout}
        onChange={setTimeoutSeconds}
        min={30}
        max={1800}
        w={260}
      />
      <Group justify="flex-end">
        <Button onClick={() => save.mutate()} loading={save.isPending} disabled={languages.length === 0}>
          Save OCR settings
        </Button>
      </Group>

      <Stack gap={6}>
        <Text fw={600}>Documents without text</Text>
        <Text size="sm" c="dimmed">
          {initial.documents_missing_ocr === 0
            ? 'Every document has OCR text.'
            : `${initial.documents_missing_ocr} document${initial.documents_missing_ocr === 1 ? ' has' : 's have'} no OCR text: OCR failed, was skipped, or found nothing.`}{' '}
          Save your settings first, then run OCR on them.
        </Text>
        <Group>
          <Button
            variant="default"
            onClick={() => runMissing.mutate()}
            loading={runMissing.isPending}
            disabled={initial.documents_missing_ocr === 0 || !initial.tesseract}
          >
            Run OCR on documents without text
          </Button>
        </Group>
      </Stack>
    </Stack>
  )
}
