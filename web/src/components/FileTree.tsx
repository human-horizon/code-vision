import { createResource, For, Show, createSignal } from 'solid-js'
import { tv } from 'tailwind-variants'
import { api } from '~/lib/api'
import { PanelTitle } from '~/ui/panel'
import type { TreeNode } from '~/types'

interface FileTreeProps {
    onSelect: (path: string) => void
    selected: string
}

const treeStyles = tv({
    slots: {
        root: 'h-full overflow-auto p-2',
        folder: 'w-full rounded px-2 py-1 text-left text-sm transition-colors hover:bg-bg-muted',
        file: 'w-full rounded px-2 py-1 text-left text-sm transition-colors',
        nested: 'ml-4 border-l border-border pl-1',
    },
    variants: {
        selected: {
            true: { file: 'bg-green text-bg' },
            false: { file: 'text-fg hover:bg-bg-muted' },
        },
    },
})

export function FileTree(props: FileTreeProps) {
    const [data] = createResource(() => api.tree())
    const styles = treeStyles()

    return (
        <div class={styles.root()}>
            <PanelTitle>Explorer</PanelTitle>
            <Show when={data()}>
                {(tree) => (
                    <TreeNodeView node={tree()} level={0} onSelect={props.onSelect} selected={props.selected} styles={styles} />
                )}
            </Show>
        </div>
    )
}

function TreeNodeView(props: {
    node: TreeNode
    level: number
    onSelect: (path: string) => void
    selected: string
    styles: ReturnType<typeof treeStyles>
}) {
    const [expanded, setExpanded] = createSignal(true)

    if (!props.node.isDir) {
        const isSelected = () => props.selected === props.node.path
        return (
            <button
                onClick={() => props.onSelect(props.node.path)}
                class={props.styles.file({ selected: isSelected() })}
                style={{ 'padding-left': `${0.5 + props.level * 0.75}rem` }}
            >
                <span class="mr-1">{iconForLang(props.node.name)}</span>
                {props.node.name}
            </button>
        )
    }

    return (
        <div>
            <button
                onClick={() => setExpanded((v) => !v)}
                class={props.styles.folder()}
                style={{ 'padding-left': `${0.5 + props.level * 0.75}rem` }}
            >
                <span class="mr-1">{expanded() ? '📂' : '📁'}</span>
                {props.node.name}
            </button>
            <Show when={expanded()}>
                <div class={props.styles.nested()}>
                    <For each={props.node.children}>
                        {(child) => (
                            <TreeNodeView
                                node={child}
                                level={props.level + 1}
                                onSelect={props.onSelect}
                                selected={props.selected}
                                styles={props.styles}
                            />
                        )}
                    </For>
                </div>
            </Show>
        </div>
    )
}

export function iconForLang(name: string): string {
    if (name.endsWith('.go')) return '🐹'
    if (name.endsWith('.js') || name.endsWith('.mjs')) return '📜'
    if (name.endsWith('.ts') || name.endsWith('.tsx')) return '📘'
    if (name.endsWith('.py')) return '🐍'
    if (name.endsWith('.rs')) return '🦀'
    return '📄'
}
