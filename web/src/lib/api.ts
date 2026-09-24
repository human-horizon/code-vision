import { isTauri, getSidecarURL } from './tauri'
import type { Project, FileInfo, FileDetail, Export, TreeNode, GraphData, MetricsData } from '~/types'

let sidecarBase: string | null = null

export function setSidecarBase(base: string) {
    sidecarBase = base
}

export function resetSidecarBase() {
    sidecarBase = null
}

export async function waitForSidecarURL(timeoutMs = 10000): Promise<string | null> {
    if (!isTauri) return null
    const start = Date.now()
    while (Date.now() - start < timeoutMs) {
        const url = await getSidecarURL()
        if (url) return url
        await new Promise((r) => setTimeout(r, 200))
    }
    return null
}

async function resolveBase(): Promise<string> {
    if (sidecarBase) return sidecarBase
    if (isTauri) {
        const url = await waitForSidecarURL()
        if (url) {
            sidecarBase = `${url}/api`
            return sidecarBase
        }
    }
    return '/api'
}

async function fetchJSON<T>(path: string): Promise<T> {
    const base = await resolveBase()
    const res = await fetch(`${base}${path}`)
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    return res.json() as Promise<T>
}

export const api = {
    project: () => fetchJSON<Project>('/project'),
    files: (path = '') => fetchJSON<{ files: FileInfo[]; path: string }>(`/files/${path}`),
    tree: () => fetchJSON<TreeNode>('/tree'),
    file: (path: string) => fetchJSON<FileDetail>(`/file/${path}`),
    source: async (path: string) => {
        const base = await resolveBase()
        return fetch(`${base}/source/${path}`).then((r) => r.text())
    },
    watchFolder: async (path: string) => {
        const base = await resolveBase()
        const res = await fetch(`${base}/watch`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ path }),
        })
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return res.json()
    },
    generate: async (path: string) => {
        const base = await resolveBase()
        const res = await fetch(`${base}/generate`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ path }),
        })
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return res.json()
    },
    symbol: (path: string, name: string) =>
        fetchJSON<Export & { sourceHTML: string }>(`/symbol/${path}/${encodeURIComponent(name)}`),
    graph: () => fetchJSON<GraphData>('/graph'),
    metrics: () => fetchJSON<MetricsData>('/metrics'),
}
