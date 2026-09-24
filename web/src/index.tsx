/* @refresh reload */
import { render } from 'solid-js/web'
import App from './App'
import './index.css'

declare global {
    interface Window {
        __TAURI_INTERNALS__?: {
            invoke?: (cmd: string, args?: Record<string, unknown>) => Promise<unknown>
        }
    }
}

// Forward global errors to the Rust log in Tauri for debugging
function reportError(msg: unknown, stack: string) {
    try {
        const invoke = window.__TAURI_INTERNALS__?.invoke
        if (invoke) {
            invoke('log_error', { msg: String(msg), stack })
        }
    } catch {
        // Not running inside Tauri — nothing to report to
    }
}

window.onerror = (msg, url, line, col, err) => {
    console.error('[global]', msg, url, line, col, err)
    reportError(msg, err?.stack || '')
}
window.addEventListener('unhandledrejection', (e) => {
    console.error('[unhandled]', e.reason)
    reportError(e.reason, e.reason?.stack || '')
})

const root = document.getElementById('root')

if (root) {
    render(() => <App />, root)
} else {
    document.body.innerHTML = '<div style="color:red;padding:2rem;">Error: #root not found</div>'
}
