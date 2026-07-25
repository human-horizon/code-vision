/* @refresh reload */
import { render } from 'solid-js/web';
import App from './App';
import './index.css';

// Global error handler for Tauri debugging
window.onerror = (msg, url, line, col, err) => {
  console.error('[global]', msg, url, line, col, err);
  // Try to send to Tauri Rust side
  try {
    const { invoke } = window.__TAURI_INTERNALS__ || {};
    if (invoke) {
      invoke('log_error', { msg: String(msg), stack: err?.stack || '' });
    }
  } catch {}
};
window.addEventListener('unhandledrejection', (e) => {
  console.error('[unhandled]', e.reason);
  try {
    const { invoke } = window.__TAURI_INTERNALS__ || {};
    if (invoke) {
      invoke('log_error', { msg: String(e.reason), stack: e.reason?.stack || '' });
    }
  } catch {}
});

const root = document.getElementById('root');

if (root) {
  render(() => <App />, root);
} else {
  document.body.innerHTML = '<div style="color:red;padding:2rem;">Error: #root not found</div>';
}
