import { createEffect, createResource, onCleanup } from 'solid-js'
import * as d3 from 'd3'
import { api } from '~/lib/api'
import type { GraphNode } from '~/types'

interface SimNode extends GraphNode, d3.SimulationNodeDatum {}

interface SimLink extends d3.SimulationLinkDatum<SimNode> {
    kind: string
    label: string
}

export function Graph() {
    const [data] = createResource(() => api.graph())

    let container: HTMLDivElement | undefined

    const width = 800
    const height = 600

    createEffect(() => {
        const graph = data()
        if (!graph || !container) return

        container.innerHTML = ''

        const svg = d3
            .select(container)
            .append('svg')
            .attr('viewBox', `0 0 ${width} ${height}`)
            .attr('width', '100%')
            .attr('height', '100%')
            .attr('style', 'background: #282828;')

        const nodes: SimNode[] = graph.nodes.map((n) => ({ ...n }))
        const links: SimLink[] = graph.edges.map((e) => ({
            source: e.from,
            target: e.to,
            kind: e.kind,
            label: e.label,
        }))

        const simulation = d3
            .forceSimulation(nodes)
            .force(
                'link',
                d3.forceLink<SimNode, SimLink>(links).id((d) => d.id).distance(80),
            )
            .force('charge', d3.forceManyBody().strength(-300))
            .force('center', d3.forceCenter(width / 2, height / 2))

        const link = svg
            .append('g')
            .attr('stroke', '#928374')
            .attr('stroke-opacity', 0.6)
            .selectAll('line')
            .data(links)
            .join('line')
            .attr('stroke-width', 1.5)

        const node = svg
            .append('g')
            .selectAll<SVGGElement, SimNode>('g')
            .data(nodes)
            .join('g')
            .attr('cursor', 'pointer')
            .call(
                d3
                    .drag<SVGGElement, SimNode>()
                    .on('start', (event) => {
                        if (!event.active) simulation.alphaTarget(0.3).restart()
                        event.subject.fx = event.subject.x
                        event.subject.fy = event.subject.y
                    })
                    .on('drag', (event) => {
                        event.subject.fx = event.x
                        event.subject.fy = event.y
                    })
                    .on('end', (event) => {
                        if (!event.active) simulation.alphaTarget(0)
                        event.subject.fx = null
                        event.subject.fy = null
                    }),
            )

        node.append('circle')
            .attr('r', (d) => (d.type === 'file' ? 8 : 5))
            .attr('fill', (d) => colorForType(d.type))

        node.append('text')
            .text((d) => d.label)
            .attr('x', 10)
            .attr('y', 4)
            .attr('fill', '#ebdbb2')
            .attr('font-size', '11px')
            .attr('font-family', 'monospace')

        simulation.on('tick', () => {
            link.attr('x1', (d) => (d.source as SimNode).x ?? 0)
                .attr('y1', (d) => (d.source as SimNode).y ?? 0)
                .attr('x2', (d) => (d.target as SimNode).x ?? 0)
                .attr('y2', (d) => (d.target as SimNode).y ?? 0)

            node.attr('transform', (d) => `translate(${d.x ?? 0},${d.y ?? 0})`)
        })
    })

    onCleanup(() => {
        if (container) container.innerHTML = ''
    })

    return (
        <div class="h-full overflow-hidden bg-bg p-4">
            <h2 class="mb-4 text-2xl font-bold text-yellow">Dependency Graph</h2>
            <div ref={container} class="h-[calc(100%-3rem)] w-full rounded-lg border border-border" />
        </div>
    )
}

function colorForType(type: string): string {
    switch (type) {
        case 'file':
            return '#458588'
        case 'module':
            return '#98971a'
        case 'function':
            return '#d79921'
        default:
            return '#b16286'
    }
}
