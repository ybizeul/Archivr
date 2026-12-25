import type { Document } from '../api/types'

/**
 * The address of a document's thumbnail. The hash gives a replaced file a new address.
 * The "r2-" prefix skips copies that browsers stored when the server still sent thumbnails as
 * immutable. The server now has browsers revalidate, so it needs no bump for later rendering changes.
 */
export function thumbnailUrl(doc: Pick<Document, 'id' | 'sha256'>): string {
  return `/api/v1/documents/${doc.id}/thumbnail?v=r2-${doc.sha256.slice(0, 12)}`
}
