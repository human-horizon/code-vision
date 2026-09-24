import { createSignal, onMount, Show } from 'solid-js'
import { listen } from '@tauri-apps/api/event'
import { Explorer } from '~/components/Explorer'
import { Dashboard } from '~/components/Dashboard'
import { Graph } from '~/components/Graph'
import { ProjectDashboard } from '~/components/ProjectDashboard'
import { selectFolder, setLastProject, isTauri } from '~/lib/tauri'
import { api, waitForSidecarURL, setSidecarBase } from '~/lib/api'
import { Tab } from '~/ui/tabs'
import { Button } from '~/ui/button'
import { Spinner } from '~/ui/spinner'

type TabId = 'explorer' | 'dashboard' | 'graph' | 'projects'

const TAB_IDS: TabId[] = ['explorer', 'dashboard', 'graph', 'projects']

export default function App() {
    const [active, setActive] = createSignal<TabId>('explorer')
    const [sidecarReady, setSidecarReady] = createSignal(!isTauri)
    const [sidecarError, setSidecarError] = createSignal('')

    onMount(async () => {
        console.log('[app] mounted, isTauri=', isTauri)
        if (isTauri) {
            const unlisten = await listen<string>('sidecar-ready', (event) => {
                console.log('[app] sidecar-ready event', event.payload)
                setSidecarBase(`${event.payload}/api`)
                setSidecarReady(true)
                unlisten()
            })
            const url = await waitForSidecarURL(15000)
            console.log('[app] sidecar url from poll', url)
            if (url) {
                setSidecarBase(`${url}/api`)
                setSidecarReady(true)
            } else {
                setSidecarError('Could not connect to sidecar. Please restart the app.')
            }
        }
        const params = new URLSearchParams(window.location.search)
        const t = params.get('tab') as TabId | null
        if (t && TAB_IDS.includes(t)) {
            setActive(t)
        }
    })

    const selectTab = (t: TabId) => {
        setActive(t)
        const params = new URLSearchParams(window.location.search)
        params.set('tab', t)
        window.history.replaceState(null, '', `?${params.toString()}`)
    }

    const openFolderDialog = async () => {
        const path = await selectFolder()
        if (path) {
            await setLastProject(path)
            await api.watchFolder(path)
            window.location.reload()
        }
    }

    return (
        <div class="flex h-screen flex-col bg-bg text-fg">
            <header class="border-b border-border-strong bg-bg-hard px-4 pt-3">
                <div class="flex items-center justify-between">
                    <div class="flex items-center gap-3">
                        <h1 class="text-lg font-bold text-yellow">Code Vision</h1>
                        <Show when={isTauri}>
                            <Button variant="primary" size="md" onClick={openFolderDialog}>
                                Open Folder
                            </Button>
                        </Show>
                    </div>
                    <nav class="flex gap-1">
                        <Tab active={active() === 'explorer'} onClick={() => selectTab('explorer')}>
                            Explorer
                        </Tab>
                        <Tab active={active() === 'dashboard'} onClick={() => selectTab('dashboard')}>
                            Dashboard
                        </Tab>
                        <Tab active={active() === 'graph'} onClick={() => selectTab('graph')}>
                            Graph
                        </Tab>
                        <Tab active={active() === 'projects'} onClick={() => selectTab('projects')}>
                            Projects
                        </Tab>
                    </nav>
                </div>
            </header>

            <Show
                when={sidecarReady()}
                fallback={
                    <div class="flex flex-1 items-center justify-center bg-bg">
                        <Show
                            when={!sidecarError()}
                            fallback={
                                <div class="text-center">
                                    <div class="mb-2 text-2xl text-red">⚠️</div>
                                    <div class="text-red">{sidecarError()}</div>
                                </div>
                            }
                        >
                            <Spinner label="Connecting to sidecar..." />
                        </Show>
                    </div>
                }
            >
                <main class="flex-1 overflow-hidden">
                    {active() === 'explorer' && <Explorer />}
                    {active() === 'dashboard' && <Dashboard />}
                    {active() === 'graph' && <Graph />}
                    {active() === 'projects' && <ProjectDashboard />}
                </main>
            </Show>
        </div>
    )
}
