import { createSignal, For, Show } from 'solid-js';
import { selectFolder, openFolder } from '~/lib/tauri';
import { api } from '~/lib/api';

interface Project {
  name: string;
  path: string;
  folder?: string;
}

interface FolderNode {
  name: string;
  children: FolderNode[];
  projects: Project[];
}

function loadProjects(): Project[] {
  try {
    return JSON.parse(localStorage.getItem('cv-projects') || '[]');
  } catch {
    return [];
  }
}

function saveProjects(projects: Project[]) {
  localStorage.setItem('cv-projects', JSON.stringify(projects));
}

function buildTree(projects: Project[]): FolderNode[] {
  const root: FolderNode = { name: 'Projects', children: [], projects: [] };

  for (const project of projects) {
    const parts = (project.folder || '').split('/').filter(Boolean);
    let current = root;
    for (const part of parts) {
      let next = current.children.find((c) => c.name === part);
      if (!next) {
        next = { name: part, children: [], projects: [] };
        current.children.push(next);
      }
      current = next;
    }
    current.projects.push(project);
  }

  return [root];
}

export function ProjectDashboard() {
  const [projects, setProjects] = createSignal<Project[]>(loadProjects());
  const [folderInput, setFolderInput] = createSignal('');

  const addProject = async () => {
    const path = await selectFolder();
    if (!path) return;
    const name = path.split('/').pop() || path;
    const updated = [...projects(), { name, path, folder: folderInput() || undefined }];
    setProjects(updated);
    saveProjects(updated);
  };

  const removeProject = (path: string) => {
    const updated = projects().filter((p) => p.path !== path);
    setProjects(updated);
    saveProjects(updated);
  };

  const openProject = async (path: string) => {
    await api.watchFolder(path);
    window.location.href = '/?tab=explorer';
  };

  const exportProject = async (path: string) => {
    const outDir = await selectFolder();
    if (!outDir) return;
    try {
      const result = await api.generate(outDir);
      console.log('[export] generated at', result.outDir);
      await openFolder(result.outDir);
    } catch (e) {
      console.error('[export] failed', e);
    }
  };

  return (
    <div class="h-full overflow-auto bg-gruvbox-bg p-6">
      <div class="mb-6 flex items-center justify-between">
        <h2 class="text-2xl font-bold text-gruvbox-yellow">Projects</h2>
        <div class="flex items-center gap-2">
          <input
            type="text"
            placeholder="Folder (optional)"
            value={folderInput()}
            onInput={(e) => setFolderInput(e.currentTarget.value)}
            class="rounded border border-gruvbox-bg2 bg-gruvbox-bg0_s px-3 py-1 text-sm text-gruvbox-fg outline-none focus:border-gruvbox-blue"
          />
          <button
            onClick={addProject}
            class="rounded bg-gruvbox-green px-4 py-1 text-sm font-medium text-gruvbox-bg hover:bg-gruvbox-aqua"
          >
            + Add Project
          </button>
        </div>
      </div>

      <For each={buildTree(projects())}>
        {(node) => <FolderNode node={node} onOpen={openProject} onRemove={removeProject} onExport={exportProject} level={0} />}
      </For>

      <Show when={projects().length === 0}>
        <div class="rounded-lg border border-dashed border-gruvbox-bg2 p-12 text-center text-gruvbox-gray">
          No projects yet. Click "Add Project" to open a folder.
        </div>
      </Show>
    </div>
  );
}

function FolderNode(props: {
  node: FolderNode;
  onOpen: (path: string) => void;
  onRemove: (path: string) => void;
  onExport: (path: string) => void;
  level: number;
}) {
  const padding = `${props.level * 1.5}rem`;

  return (
    <div>
      <Show when={props.level > 0}>
        <div
          class="mb-2 mt-4 flex items-center gap-2 text-sm font-bold uppercase tracking-wider text-gruvbox-gray"
          style={{ 'padding-left': padding }}
        >
          📁 {props.node.name}
        </div>
      </Show>

      <div class="space-y-1">
        <For each={props.node.projects}>
          {(project) => (
            <div
              class="flex items-center justify-between rounded bg-gruvbox-bg0_s px-4 py-2 hover:bg-gruvbox-bg1"
              style={{ 'margin-left': padding }}
            >
              <button
                onClick={() => props.onOpen(project.path)}
                class="text-left text-gruvbox-fg hover:text-gruvbox-yellow"
              >
                <span class="font-bold">{project.name}</span>
                <span class="ml-2 text-xs text-gruvbox-gray">{project.path}</span>
              </button>
              <div class="flex items-center gap-2">
                <button
                  onClick={() => props.onExport(project.path)}
                  class="rounded bg-gruvbox-blue px-2 py-0.5 text-xs text-gruvbox-bg hover:bg-gruvbox-aqua"
                >
                  Export
                </button>
                <button
                  onClick={() => props.onRemove(project.path)}
                  class="text-gruvbox-red hover:text-gruvbox-orange"
                >
                  ×
                </button>
              </div>
            </div>
          )}
        </For>
      </div>

      <For each={props.node.children}>
        {(child) => (
          <FolderNode node={child} onOpen={props.onOpen} onRemove={props.onRemove} onExport={props.onExport} level={props.level + 1} />
        )}
      </For>
    </div>
  );
}
