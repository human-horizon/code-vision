import { createResource, createSignal, Show } from 'solid-js'
import { FileTree } from '~/components/FileTree'
import { Outline } from '~/components/Outline'
import { SourceViewer } from '~/components/SourceViewer'
import { Panel } from '~/ui/panel'
import { api } from '~/lib/api'

export function Explorer() {
    const [selectedPath, setSelectedPath] = createSignal('')
    const [selectedSymbol, setSelectedSymbol] = createSignal('')

    const [file] = createResource(selectedPath, (path) => (path ? api.file(path) : null))

    const handleSelectFile = (path: string) => {
        setSelectedPath(path)
        setSelectedSymbol('')
        updateURL(path, '')
    }

    const handleSelectSymbol = (name: string) => {
        setSelectedSymbol(name)
        updateURL(selectedPath(), name)
    }

    return (
        <div class="flex h-full overflow-hidden">
            <Panel class="w-64 shrink-0 p-0">
                <FileTree onSelect={handleSelectFile} selected={selectedPath()} />
            </Panel>

            <Panel class="w-80 shrink-0 p-0">
                <Show when={file()}>{(f) => <Outline exports={f().exports} onSelect={handleSelectSymbol} />}</Show>
            </Panel>

            <section class="flex-1 overflow-hidden bg-bg">
                <Show
                    when={selectedPath()}
                    fallback={
                        <div class="flex h-full items-center justify-center text-fg-muted">
                            Select a file to explore
                        </div>
                    }
                >
                    <SourceViewer path={selectedPath()} symbolName={selectedSymbol()} />
                </Show>
            </section>
        </div>
    )
}

function updateURL(path: string, symbol: string) {
    const params = new URLSearchParams()
    if (path) params.set('file', path)
    if (symbol) params.set('symbol', symbol)
    const qs = params.toString()
    const url = qs ? `?${qs}` : window.location.pathname
    window.history.replaceState(null, '', url)
}
