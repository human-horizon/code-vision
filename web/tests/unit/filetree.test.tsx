import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, fireEvent, render, screen } from '@solidjs/testing-library'
import { FileTree, iconForLang } from '~/components/FileTree'
import type { TreeNode } from '~/types'

afterEach(cleanup)

vi.mock('~/lib/api', () => ({
    api: {
        tree: vi.fn().mockResolvedValue({
            name: 'root',
            path: '',
            isDir: true,
            children: [
                {
                    name: 'cmd',
                    path: 'cmd',
                    isDir: true,
                    children: [{ name: 'main.go', path: 'cmd/main.go', isDir: false }],
                },
                { name: 'README.md', path: 'README.md', isDir: false },
            ],
        }),
    },
}))

const treeFixture: TreeNode = {
    name: 'root',
    path: '',
    isDir: true,
    children: [
        {
            name: 'cmd',
            path: 'cmd',
            isDir: true,
            children: [{ name: 'main.go', path: 'cmd/main.go', isDir: false }],
        },
        { name: 'README.md', path: 'README.md', isDir: false },
    ],
}

describe('FileTree', () => {
    it('renders tree from api', async () => {
        render(() => <FileTree onSelect={() => {}} selected="" />)

        expect(await screen.findByText('cmd')).toBeTruthy()
        expect(await screen.findByText('main.go')).toBeTruthy()
        expect(await screen.findByText('README.md')).toBeTruthy()
    })

    it('calls onSelect with file path', async () => {
        const selected: string[] = []
        render(() => <FileTree onSelect={(p) => selected.push(p)} selected="" />)

        const file = await screen.findByText('main.go')
        fireEvent.click(file)

        expect(selected).toEqual(['cmd/main.go'])
    })

    it('collapses folder on click', async () => {
        render(() => <FileTree onSelect={() => {}} selected="" />)

        const folder = await screen.findByText('cmd')
        expect(screen.getByText('main.go')).toBeTruthy()

        fireEvent.click(folder)
        expect(screen.queryByText('main.go')).toBeNull()
    })

    it('highlights selected file', async () => {
        render(() => <FileTree onSelect={() => {}} selected="cmd/main.go" />)

        const file = await screen.findByText('main.go')
        expect(file.className).toContain('bg-green')
    })

    it('maps extensions to icons', () => {
        expect(iconForLang('main.go')).toBe('🐹')
        expect(iconForLang('app.ts')).toBe('📘')
        expect(iconForLang('lib.rs')).toBe('🦀')
        expect(iconForLang('unknown.xyz')).toBe('📄')
    })
})

describe('tree fixture sanity', () => {
    it('fixture matches mocked shape', () => {
        expect(treeFixture.children).toHaveLength(2)
    })
})
