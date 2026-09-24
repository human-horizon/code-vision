import { invoke } from '@tauri-apps/api/core'

export function checkTauri(): boolean {
    if (typeof window === 'undefined') return false
    return '__TAURI_INTERNALS__' in window || '__TAURI__' in window
}

export const isTauri = checkTauri()

export async function selectFolder(): Promise<string | null> {
    if (!isTauri) return null
    try {
        const path = await invoke<string | null>('select_folder')
        console.log('[tauri] select_folder ->', path)
        return path
    } catch (e) {
        console.error('[tauri] select_folder failed', e)
        return null
    }
}

export async function getSidecarURL(): Promise<string | null> {
    if (!isTauri) return null
    try {
        const url = await invoke<string | null>('get_sidecar_url')
        console.log('[tauri] get_sidecar_url ->', url)
        return url
    } catch (e) {
        console.error('[tauri] get_sidecar_url failed', e)
        return null
    }
}

export async function openFolder(path: string): Promise<void> {
    if (!isTauri) return
    try {
        await invoke('open_folder', { path })
    } catch (e) {
        console.error('[tauri] open_folder failed', e)
    }
}

export async function setLastProject(path: string): Promise<void> {
    if (!isTauri) return
    try {
        await invoke('set_last_project', { path })
    } catch (e) {
        console.error('[tauri] set_last_project failed', e)
    }
}
