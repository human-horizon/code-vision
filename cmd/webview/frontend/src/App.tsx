import { createResource, createSignal, onMount, Show } from 'solid-js';
import { listen } from '@tauri-apps/api/event';
import { Explorer } from '~/components/Explorer';
import { Dashboard } from '~/components/Dashboard';
import { Graph } from '~/components/Graph';
import { ProjectDashboard } from '~/components/ProjectDashboard';
import { selectFolder, isTauri } from '~/lib/tauri';
import { api, waitForSidecarURL, setSidecarBase } from '~/lib/api';
import { tv } from 'tailwind-variants';

type Tab = 'explorer' | 'dashboard' | 'graph' | 'projects';

const tab = tv({
  base: 'rounded-t-lg px-4 py-2 text-sm font-medium transition-colors',
  variants: {
    active: {
      true: 'bg-gruvbox-bg0_s text-gruvbox-yellow',
      false: 'text-gruvbox-gray hover:bg-gruvbox-bg1 hover:text-gruvbox-fg',
    },
  },
});

export default function App() {
  const [active, setActive] = createSignal<Tab>('explorer');
  const [sidecarReady, setSidecarReady] = createSignal(!isTauri);
  const [sidecarError, setSidecarError] = createSignal('');

  onMount(async () => {
    console.log('[app] mounted, isTauri=', isTauri);
    if (isTauri) {
      const unlisten = await listen<string>('sidecar-ready', (event) => {
        console.log('[app] sidecar-ready event', event.payload);
        setSidecarBase(`${event.payload}/api`);
        setSidecarReady(true);
        unlisten();
      });
      const url = await waitForSidecarURL(15000);
      console.log('[app] sidecar url from poll', url);
      if (url) {
        setSidecarBase(`${url}/api`);
        setSidecarReady(true);
      } else {
        setSidecarError('Could not connect to sidecar. Please restart the app.');
      }
    }
    const params = new URLSearchParams(window.location.search);
    const t = params.get('tab') as Tab | null;
    if (t && ['explorer', 'dashboard', 'graph', 'projects'].includes(t)) {
      setActive(t);
    }
  });

  const selectTab = (t: Tab) => {
    setActive(t);
    const params = new URLSearchParams(window.location.search);
    params.set('tab', t);
    window.history.replaceState(null, '', `?${params.toString()}`);
  };

  return (
    <div class="flex h-screen flex-col bg-gruvbox-bg text-gruvbox-fg">
      <header class="border-b border-gruvbox-bg3 bg-gruvbox-bg0_h px-4 pt-3">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-3">
            <h1 class="text-lg font-bold text-gruvbox-yellow">Code Vision</h1>
            <Show when={isTauri}>
              <button
                onClick={async () => {
                  const path = await selectFolder();
                  if (path) {
                    await api.watchFolder(path);
                    window.location.reload();
                  }
                }}
                class="rounded bg-gruvbox-blue px-3 py-1 text-xs font-medium text-gruvbox-bg hover:bg-gruvbox-aqua"
              >
                Open Folder
              </button>
            </Show>
          </div>
          <nav class="flex gap-1">
            <button class={tab({ active: active() === 'explorer' })} onClick={() => selectTab('explorer')}>
              Explorer
            </button>
            <button class={tab({ active: active() === 'dashboard' })} onClick={() => selectTab('dashboard')}>
              Dashboard
            </button>
            <button class={tab({ active: active() === 'graph' })} onClick={() => selectTab('graph')}>
              Graph
            </button>
            <button class={tab({ active: active() === 'projects' })} onClick={() => selectTab('projects')}>
              Projects
            </button>
          </nav>
        </div>
      </header>

      <Show
        when={sidecarReady()}
        fallback={
          <div class="flex flex-1 items-center justify-center bg-gruvbox-bg">
            <Show
              when={!sidecarError()}
              fallback={
                <div class="text-center">
                  <div class="mb-2 text-2xl text-gruvbox-red">⚠️</div>
                  <div class="text-gruvbox-red">{sidecarError()}</div>
                </div>
              }
            >
              <div class="text-center">
                <div class="mb-2 animate-pulse text-2xl text-gruvbox-yellow">⏳</div>
                <div class="text-gruvbox-gray">Connecting to sidecar...</div>
              </div>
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
  );
}
