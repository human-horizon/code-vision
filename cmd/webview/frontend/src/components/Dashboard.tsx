import { createEffect, createResource, onCleanup, onMount } from 'solid-js';
import { Chart, registerables } from 'chart.js';
import { api } from '~/lib/api';
import { tv } from 'tailwind-variants';

Chart.register(...registerables);

const card = tv({
  base: 'rounded-lg border border-gruvbox-bg2 bg-gruvbox-bg0_s p-4',
});

const metric = tv({
  base: 'text-3xl font-bold text-gruvbox-green',
});

export function Dashboard() {
  const [data] = createResource(() => api.metrics());
  const [project] = createResource(() => api.project());

  let langCanvas: HTMLCanvasElement | undefined;
  let hotspotCanvas: HTMLCanvasElement | undefined;
  let langChart: Chart | undefined;
  let hotspotChart: Chart | undefined;

  createEffect(() => {
    const p = project();
    if (!p || !langCanvas) return;

    const labels = Object.keys(p.languages);
    const values = Object.values(p.languages);
    const colors = ['#98971a', '#d79921', '#458588', '#b16286', '#689d6a', '#d65d0e', '#cc241d'];

    langChart?.destroy();
    langChart = new Chart(langCanvas, {
      type: 'doughnut',
      data: {
        labels,
        datasets: [
          {
            data: values,
            backgroundColor: colors,
            borderColor: '#282828',
            borderWidth: 2,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { position: 'right', labels: { color: '#ebdbb2' } },
          title: { display: true, text: 'Languages', color: '#ebdbb2' },
        },
      },
    });
  });

  createEffect(() => {
    const m = data();
    if (!m || !hotspotCanvas || m.hotspots.length === 0) return;

    const sorted = [...m.hotspots].sort((a, b) => b.score - a.score).slice(0, 10);

    hotspotChart?.destroy();
    hotspotChart = new Chart(hotspotCanvas, {
      type: 'bar',
      data: {
        labels: sorted.map((h) => h.path.split('/').pop() || h.path),
        datasets: [
          {
            label: 'Hotspot score',
            data: sorted.map((h) => h.score),
            backgroundColor: '#d65d0e',
            borderColor: '#282828',
            borderWidth: 1,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        indexAxis: 'y',
        plugins: {
          legend: { display: false },
          title: { display: true, text: 'Top Hotspots', color: '#ebdbb2' },
        },
        scales: {
          x: { ticks: { color: '#928374' }, grid: { color: '#504945' } },
          y: { ticks: { color: '#ebdbb2' }, grid: { color: '#504945' } },
        },
      },
    });
  });

  onCleanup(() => {
    langChart?.destroy();
    hotspotChart?.destroy();
  });

  return (
    <div class="h-full overflow-auto bg-gruvbox-bg p-6">
      <h2 class="mb-6 text-2xl font-bold text-gruvbox-yellow">Dashboard</h2>

      <div class="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
        <div class={card()}>
          <div class="text-sm text-gruvbox-gray">Files</div>
          <div class={metric()}>{data()?.totalFiles ?? '-'}</div>
        </div>
        <div class={card()}>
          <div class="text-sm text-gruvbox-gray">LOC</div>
          <div class={metric()}>{data()?.totalLOC ?? '-'}</div>
        </div>
        <div class={card()}>
          <div class="text-sm text-gruvbox-gray">Imports</div>
          <div class={metric()}>{data()?.totalImports ?? '-'}</div>
        </div>
        <div class={card()}>
          <div class="text-sm text-gruvbox-gray">Max Depth</div>
          <div class={metric()}>{data()?.maxDepth ?? '-'}</div>
        </div>
      </div>

      <div class="grid h-80 grid-cols-1 gap-4 md:grid-cols-2">
        <div class={card()}>
          <canvas ref={langCanvas} />
        </div>
        <div class={card()}>
          <canvas ref={hotspotCanvas} />
        </div>
      </div>
    </div>
  );
}
