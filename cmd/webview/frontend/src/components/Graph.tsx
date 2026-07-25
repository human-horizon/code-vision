import { createEffect, createResource, onCleanup } from 'solid-js';
import * as d3 from 'd3';
import { api } from '~/lib/api';
import type { GraphNode, GraphEdge } from '~/types';

export function Graph() {
  const [data] = createResource(() => api.graph());

  let container: HTMLDivElement | undefined;
  let svg: d3.Selection<SVGSVGElement, unknown, null, undefined> | undefined;

  const width = 800;
  const height = 600;

  createEffect(() => {
    const graph = data();
    if (!graph || !container) return;

    container.innerHTML = '';

    svg = d3
      .select(container)
      .append('svg')
      .attr('viewBox', `0 0 ${width} ${height}`)
      .attr('width', '100%')
      .attr('height', '100%')
      .attr('style', 'background: #282828;');

    const nodes: (GraphNode & { x?: number; y?: number })[] = graph.nodes.map((n) => ({ ...n }));
    const links: { source: string; target: string; kind: string; label: string }[] = graph.edges.map((e) => ({
      source: e.from,
      target: e.to,
      kind: e.kind,
      label: e.label,
    }));

    const simulation = d3
      .forceSimulation(nodes as d3.SimulationNodeDatum[])
      .force(
        'link',
        d3
          .forceLink(links)
          .id((d: any) => d.id)
          .distance(80)
      )
      .force('charge', d3.forceManyBody().strength(-300))
      .force('center', d3.forceCenter(width / 2, height / 2));

    const link = svg
      .append('g')
      .attr('stroke', '#928374')
      .attr('stroke-opacity', 0.6)
      .selectAll('line')
      .data(links)
      .join('line')
      .attr('stroke-width', 1.5);

    const node = svg
      .append('g')
      .selectAll('g')
      .data(nodes)
      .join('g')
      .attr('cursor', 'pointer')
      .call(d3.drag<any, any>().on('start', dragstarted).on('drag', dragged).on('end', dragended));

    node
      .append('circle')
      .attr('r', (d) => (d.type === 'file' ? 8 : 5))
      .attr('fill', (d) => colorForType(d.type));

    node
      .append('text')
      .text((d) => d.label)
      .attr('x', 10)
      .attr('y', 4)
      .attr('fill', '#ebdbb2')
      .attr('font-size', '11px')
      .attr('font-family', 'monospace');

    simulation.on('tick', () => {
      link
        .attr('x1', (d: any) => d.source.x)
        .attr('y1', (d: any) => d.source.y)
        .attr('x2', (d: any) => d.target.x)
        .attr('y2', (d: any) => d.target.y);

      node.attr('transform', (d: any) => `translate(${d.x},${d.y})`);
    });

    function dragstarted(event: any) {
      if (!event.active) simulation.alphaTarget(0.3).restart();
      event.subject.fx = event.subject.x;
      event.subject.fy = event.subject.y;
    }

    function dragged(event: any) {
      event.subject.fx = event.x;
      event.subject.fy = event.y;
    }

    function dragended(event: any) {
      if (!event.active) simulation.alphaTarget(0);
      event.subject.fx = null;
      event.subject.fy = null;
    }
  });

  onCleanup(() => {
    container && (container.innerHTML = '');
  });

  return (
    <div class="h-full overflow-hidden bg-gruvbox-bg p-4">
      <h2 class="mb-4 text-2xl font-bold text-gruvbox-yellow">Dependency Graph</h2>
      <div ref={container} class="h-[calc(100%-3rem)] w-full rounded-lg border border-gruvbox-bg2" />
    </div>
  );
}

function colorForType(type: string): string {
  switch (type) {
    case 'file':
      return '#458588';
    case 'module':
      return '#98971a';
    case 'function':
      return '#d79921';
    default:
      return '#b16286';
  }
}
