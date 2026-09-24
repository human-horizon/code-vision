// Prevents additional console window on Windows in release, DO NOT REMOVE!!
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::net::TcpListener;
use std::sync::{Arc, Mutex};
use tauri::Emitter;
use tauri::Manager;
use tauri_plugin_shell::process::CommandEvent;
use tauri_plugin_shell::ShellExt;

struct SidecarState {
    url: Arc<Mutex<Option<String>>>,
}

fn main() {
    env_logger::init();

    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_dialog::init())
        .manage(SidecarState {
            url: Arc::new(Mutex::new(None)),
        })
        .invoke_handler(tauri::generate_handler![
            greet,
            get_sidecar_url,
            select_folder,
            set_last_project,
            open_folder,
            log_error
        ])
        .setup(|app| {
            let handle = app.handle().clone();
            let state = handle.state::<SidecarState>();
            let url_lock = state.url.clone();

            tauri::async_runtime::spawn(async move {
                start_sidecar(handle, url_lock).await;
            });

            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}

#[tauri::command]
fn greet(name: &str) -> String {
    format!("Hello, {}! Welcome to Vision!", name)
}

#[tauri::command]
fn get_sidecar_url(state: tauri::State<SidecarState>) -> Option<String> {
    state.url.lock().unwrap().clone()
}

#[tauri::command]
async fn select_folder(app: tauri::AppHandle) -> Result<Option<String>, String> {
    use tauri_plugin_dialog::DialogExt;

    app.dialog()
        .file()
        .set_directory("/")
        .blocking_pick_folder()
        .map(|p| Some(p.to_string()))
        .ok_or_else(|| "No folder selected".to_string())
}

#[tauri::command]
fn open_folder(path: String) -> Result<(), String> {
    opener::open(&path).map_err(|e| format!("Failed to open folder: {}", e))
}

#[tauri::command]
fn set_last_project(app: tauri::AppHandle, path: String) -> Result<(), String> {
    save_last_project(&app, &path);
    Ok(())
}

fn last_project_file(app: &tauri::AppHandle) -> Option<std::path::PathBuf> {
    app.path()
        .app_config_dir()
        .ok()
        .map(|d| d.join("last-project"))
}

fn read_last_project(app: &tauri::AppHandle) -> Option<std::path::PathBuf> {
    let file = last_project_file(app)?;
    let dir = std::path::PathBuf::from(std::fs::read_to_string(file).ok()?.trim());
    if dir.is_dir() {
        Some(dir)
    } else {
        None
    }
}

fn save_last_project(app: &tauri::AppHandle, path: &str) {
    if let Some(file) = last_project_file(app) {
        if let Some(parent) = file.parent() {
            let _ = std::fs::create_dir_all(parent);
        }
        let _ = std::fs::write(file, path);
    }
}

#[tauri::command]
fn log_error(msg: String, stack: String) {
    log::error!("[frontend error] {} / {}", msg, stack);
}

async fn start_sidecar(app: tauri::AppHandle, url_lock: Arc<Mutex<Option<String>>>) {
    let port = find_free_port(18765);
    let port_str = port.to_string();

    let sidecar_command = app.shell().sidecar("code-vision-sidecar").unwrap();

    let cwd = initial_work_dir(&app);
    let _ = std::fs::create_dir_all(&cwd);

    let (mut rx, child) = sidecar_command
        .args(["watch", ".", "--port", &port_str, "--api-only"])
        .current_dir(cwd)
        .spawn()
        .expect("Failed to spawn sidecar");
    let child = Arc::new(Mutex::new(Some(child)));

    while let Some(event) = rx.recv().await {
        match event {
            CommandEvent::Stdout(line) => {
                let line = String::from_utf8_lossy(&line);
                log::info!("[sidecar] {}", line);
                if line.contains("Serving at") {
                    let url = line
                        .split("Serving at")
                        .nth(1)
                        .unwrap_or("")
                        .trim()
                        .to_string();
                    *url_lock.lock().unwrap() = Some(url.clone());
                    let _ = app.emit("sidecar-ready", url);
                }
                if line.contains("address already in use") {
                    log::error!("[sidecar] port {} already in use, terminating", port);
                    if let Some(c) = child.lock().unwrap().take() {
                        let _ = c.kill();
                    }
                }
            }
            CommandEvent::Stderr(line) => {
                log::error!("[sidecar] {}", String::from_utf8_lossy(&line));
            }
            CommandEvent::Error(err) => {
                log::error!("[sidecar error] {}", err);
            }
            CommandEvent::Terminated(payload) => {
                log::info!("[sidecar] terminated: {:?}", payload);
                break;
            }
            _ => {}
        }
    }
}

fn find_free_port(start: u16) -> u16 {
    for port in start..start + 100 {
        if let Ok(listener) = TcpListener::bind(("127.0.0.1", port)) {
            let local = listener.local_addr().unwrap();
            return local.port();
        }
    }
    start
}

// Startup directory priority: the project the user opened last time, then
// the process cwd (CLI/dev runs), then — for bundled .app launches whose cwd
// is the filesystem root — an empty app config dir so the sidecar serves
// instantly and the UI is ready for "Open Folder".
fn initial_work_dir(app: &tauri::AppHandle) -> std::path::PathBuf {
    if let Some(dir) = read_last_project(app) {
        return dir;
    }
    let cwd = std::env::current_dir().unwrap_or_default();
    if cwd.parent().is_some() {
        return cwd;
    }
    app.path().app_config_dir().unwrap_or(cwd)
}
