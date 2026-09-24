import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, setSidecarBase, resetSidecarBase } from '~/lib/api'

function mockFetchOnce(body: unknown, ok = true) {
    return vi.fn().mockResolvedValue({
        ok,
        status: ok ? 200 : 500,
        json: () => Promise.resolve(body),
        text: () => Promise.resolve(typeof body === 'string' ? body : JSON.stringify(body)),
    })
}

describe('api client', () => {
    beforeEach(() => {
        resetSidecarBase()
    })

    afterEach(() => {
        vi.unstubAllGlobals()
    })

    it('uses /api base outside Tauri', async () => {
        const fetchMock = mockFetchOnce({ name: 'demo' })
        vi.stubGlobal('fetch', fetchMock)

        const project = await api.project()

        expect(fetchMock).toHaveBeenCalledWith('/api/project')
        expect(project).toEqual({ name: 'demo' })
    })

    it('uses sidecar base when set', async () => {
        setSidecarBase('http://127.0.0.1:18765/api')
        const fetchMock = mockFetchOnce({ name: 'tree' })
        vi.stubGlobal('fetch', fetchMock)

        await api.tree()

        expect(fetchMock).toHaveBeenCalledWith('http://127.0.0.1:18765/api/tree')
    })

    it('throws on non-ok response', async () => {
        const fetchMock = mockFetchOnce({}, false)
        vi.stubGlobal('fetch', fetchMock)

        await expect(api.metrics()).rejects.toThrow('HTTP 500')
    })

    it('encodes symbol name in URL', async () => {
        const fetchMock = mockFetchOnce({ Name: 'foo' })
        vi.stubGlobal('fetch', fetchMock)

        await api.symbol('pkg/file.go', 'foo/bar')

        expect(fetchMock).toHaveBeenCalledWith('/api/symbol/pkg/file.go/foo%2Fbar')
    })

    it('posts path for watchFolder', async () => {
        const fetchMock = mockFetchOnce({ watching: true })
        vi.stubGlobal('fetch', fetchMock)

        await api.watchFolder('/tmp/demo')

        expect(fetchMock).toHaveBeenCalledWith('/api/watch', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ path: '/tmp/demo' }),
        })
    })
})
