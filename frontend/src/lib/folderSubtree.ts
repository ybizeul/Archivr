import { useSyncExternalStore } from 'react'

// Per-folder "Include subfolders" preference, stored as a map of folder id -> false
// (true is the default, so only folders where it is turned off need an entry).
const KEY = 'archivr-folder-subtree'

const listeners = new Set<() => void>()

function readMap(): Record<string, boolean> {
  try {
    const raw = localStorage.getItem(KEY)
    if (!raw) return {}
    const parsed: unknown = JSON.parse(raw)
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return parsed as Record<string, boolean>
    }
  } catch {
    // Storage can be blocked or contain invalid JSON; fall back to defaults.
  }
  return {}
}

export function getFolderSubtree(folderId: number): boolean {
  return readMap()[String(folderId)] !== false
}

export function setFolderSubtree(folderId: number, include: boolean): void {
  const map = readMap()
  const key = String(folderId)
  if (include) {
    delete map[key]
  } else {
    map[key] = false
  }
  try {
    if (Object.keys(map).length === 0) localStorage.removeItem(KEY)
    else localStorage.setItem(KEY, JSON.stringify(map))
  } catch {
    // Storage can be blocked (private mode); the choice then lasts until reload.
  }
  listeners.forEach((l) => l())
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  window.addEventListener('storage', listener)
  return () => {
    listeners.delete(listener)
    window.removeEventListener('storage', listener)
  }
}

/** Whether "Include subfolders" is enabled for the given folder, defaulting to true. */
export function useFolderSubtree(folderId: number | undefined): boolean {
  return useSyncExternalStore(
    subscribe,
    () => (folderId === undefined ? true : getFolderSubtree(folderId)),
    () => true,
  )
}
