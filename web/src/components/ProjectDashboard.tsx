import { createSignal, For, Show } from 'solid-js'
import { tv } from 'tailwind-variants'
import { selectFolder, openFolder, setLastProject } from '~/lib/tauri'
import { api } from '~/lib/api'
import { Button } from '~/ui/button'
import { Card } from '~/ui/card'

interface ProjectEntry {
    name: string
    path: string
    folder?: string
}

interface FolderNode {
    name: string
    children: FolderNode[]
    projects: ProjectEntry[]
}

const PROJECTS_KEY = 'cv-projects'

function loadProjects(): ProjectEntry[] {
    try {
        return JSON.parse(localStorage.getItem(PROJECTS_KEY) || '[]')
    } catch {
        return []
    }
}

function saveProjects(projects: ProjectEntry[]) {
    localStorage.setItem(PROJECTS_KEY, JSON.stringify(projects))
}

function buildTree(projects: ProjectEntry[]): FolderNode[] {
    const root: FolderNode = { name: 'Projects', children: [], projects: [] }

    for (const project of projects) {
        const parts = (project.folder || '').split('/').filter(Boolean)
        let current = root
        for (const part of parts) {
            let next = current.children.find((c) => c.name === part)
            if (!next) {
                next = { name: part, children: [], projects: [] }
                current.children.push(next)
            }
            current = next
        }
        current.projects.push(project)
    }

    return [root]
}

const folderHeader = tv({
    base: 'mt-4 mb-2 flex items-center gap-2 text-sm font-bold uppercase tracking-wider text-fg-muted',
})

const projectRow = tv({
    base: 'flex items-center justify-between rounded bg-bg-soft px-4 py-2 hover:bg-bg-muted',
})

export function ProjectDashboard() {
    const [projects, setProjects] = createSignal<ProjectEntry[]>(loadProjects())
    const [folderInput, setFolderInput] = createSignal('')

    const addProject = async () => {
        const path = await selectFolder()
        if (!path) return
        const name = path.split('/').pop() || path
        const updated = [...projects(), { name, path, folder: folderInput() || undefined }]
        setProjects(updated)
        saveProjects(updated)
    }

    const removeProject = (path: string) => {
        const updated = projects().filter((p) => p.path !== path)
        setProjects(updated)
        saveProjects(updated)
    }

    const openProject = async (path: string) => {
        await setLastProject(path)
        await api.watchFolder(path)
        window.location.href = '/?tab=explorer'
    }

    // The export target folder is chosen via dialog; the project path is not needed
    const exportProject = async () => {
        const outDir = await selectFolder()
        if (!outDir) return
        try {
            const result = await api.generate(outDir)
            console.log('[export] generated at', result.outDir)
            await openFolder(result.outDir)
        } catch (e) {
            console.error('[export] failed', e)
        }
    }

    return (
        <div class="h-full overflow-auto bg-bg p-6">
            <div class="mb-6 flex items-center justify-between">
                <h2 class="text-2xl font-bold text-yellow">Projects</h2>
                <div class="flex items-center gap-2">
                    <input
                        type="text"
                        placeholder="Folder (optional)"
                        value={folderInput()}
                        onInput={(e) => setFolderInput(e.currentTarget.value)}
                        class="rounded border border-border bg-bg-soft px-3 py-1 text-sm text-fg outline-none focus:border-blue"
                    />
                    <Button variant="success" size="lg" onClick={addProject}>
                        + Add Project
                    </Button>
                </div>
            </div>

            <For each={buildTree(projects())}>
                {(node) => (
                    <FolderNodeView node={node} onOpen={openProject} onRemove={removeProject} onExport={exportProject} level={0} />
                )}
            </For>

            <Show when={projects().length === 0}>
                <Card variant="dashed" class="p-12 text-center text-fg-muted">
                    No projects yet. Click "Add Project" to open a folder.
                </Card>
            </Show>
        </div>
    )
}

function FolderNodeView(props: {
    node: FolderNode
    onOpen: (path: string) => void
    onRemove: (path: string) => void
    onExport: (path: string) => void
    level: number
}) {
    const padding = `${props.level * 1.5}rem`

    return (
        <div>
            <Show when={props.level > 0}>
                <div class={folderHeader()} style={{ 'padding-left': padding }}>
                    📁 {props.node.name}
                </div>
            </Show>

            <div class="space-y-1">
                <For each={props.node.projects}>
                    {(project) => (
                        <div class={projectRow()} style={{ 'margin-left': padding }}>
                            <button onClick={() => props.onOpen(project.path)} class="text-left text-fg hover:text-yellow">
                                <span class="font-bold">{project.name}</span>
                                <span class="ml-2 text-xs text-fg-muted">{project.path}</span>
                            </button>
                            <div class="flex items-center gap-2">
                                <Button variant="primary" size="sm" onClick={() => props.onExport(project.path)}>
                                    Export
                                </Button>
                                <Button variant="danger" size="sm" onClick={() => props.onRemove(project.path)}>
                                    ×
                                </Button>
                            </div>
                        </div>
                    )}
                </For>
            </div>

            <For each={props.node.children}>
                {(child) => (
                    <FolderNodeView
                        node={child}
                        onOpen={props.onOpen}
                        onRemove={props.onRemove}
                        onExport={props.onExport}
                        level={props.level + 1}
                    />
                )}
            </For>
        </div>
    )
}
