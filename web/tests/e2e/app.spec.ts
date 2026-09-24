import { test, expect } from '@playwright/test'

const treeFixture = {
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
    ],
}

const fileFixture = {
    path: 'cmd/main.go',
    name: 'main.go',
    lang: 'go',
    size: 100,
    loc: 10,
    metrics: { LOC: 10, Complexity: 1, ImportCount: 0, ExportCount: 1, CommentLOC: 0 },
    exports: [
        {
            Name: 'main',
            Kind: 'function',
            Line: 1,
            StartLine: 1,
            EndLine: 5,
            Signature: 'func main()',
            Doc: '',
            Source: '',
        },
    ],
    imports: [],
}

const metricsFixture = {
    totalFiles: 5,
    totalLOC: 500,
    totalImports: 12,
    maxDepth: 3,
    cyclomaticAvg: 2.1,
    hotspots: [{ path: 'cmd/main.go', score: 9.5 }],
}

const projectFixture = {
    name: 'demo',
    root: '/tmp/demo',
    languages: { go: 5 },
    metrics: { totalFiles: 5, totalLOC: 500, totalModules: 1, mainLanguage: 'go' },
}

const graphFixture = {
    nodes: [{ id: 'a', label: 'main.go', type: 'file' }],
    edges: [],
}

async function mockApi(page: import('@playwright/test').Page) {
    await page.route('**/api/tree', (route) => route.fulfill({ json: treeFixture }))
    await page.route('**/api/file/**', (route) => route.fulfill({ json: fileFixture }))
    await page.route('**/api/source/**', (route) => route.fulfill({ body: 'package main' }))
    await page.route('**/api/metrics', (route) => route.fulfill({ json: metricsFixture }))
    await page.route('**/api/project', (route) => route.fulfill({ json: projectFixture }))
    await page.route('**/api/graph', (route) => route.fulfill({ json: graphFixture }))
}

test.describe('tabs', () => {
    test('switches tabs and syncs URL', async ({ page }) => {
        await mockApi(page)
        await page.goto('/')

        await expect(page.getByRole('button', { name: 'Explorer' })).toBeVisible()

        await page.getByRole('button', { name: 'Dashboard' }).click()
        await expect(page).toHaveURL(/tab=dashboard/)
        await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()

        await page.getByRole('button', { name: 'Graph' }).click()
        await expect(page).toHaveURL(/tab=graph/)
        await expect(page.getByRole('heading', { name: 'Dependency Graph' })).toBeVisible()

        await page.getByRole('button', { name: 'Projects' }).click()
        await expect(page).toHaveURL(/tab=projects/)
        await expect(page.getByRole('heading', { name: 'Projects' })).toBeVisible()
    })

    test('opens tab from URL parameter', async ({ page }) => {
        await mockApi(page)
        await page.goto('/?tab=dashboard')

        await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible()
    })
})

test.describe('explorer', () => {
    test('selects file and shows source', async ({ page }) => {
        await mockApi(page)
        await page.goto('/')

        await page.getByText('main.go').click()

        await expect(page.getByText('package main')).toBeVisible()
        await expect(page).toHaveURL(/file=cmd/)
    })
})
