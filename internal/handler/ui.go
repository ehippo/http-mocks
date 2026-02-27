package handler

import (
	"net/http"
)

// UIHandler serves the embedded single-page management UI.
func UIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uiHTML))
}

const uiHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>httpmock — control plane</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@300;400;500;700&family=Syne:wght@400;600;800&display=swap" rel="stylesheet">
<style>
  :root {
    --bg:        #0a0c10;
    --bg2:       #0f1218;
    --bg3:       #151a22;
    --border:    #1e2530;
    --border2:   #2a3340;
    --text:      #c8d8e8;
    --text2:     #7a90a8;
    --text3:     #3a4858;
    --accent:    #00d4ff;
    --accent2:   #0099bb;
    --green:     #00e676;
    --yellow:    #ffd740;
    --red:       #ff5252;
    --orange:    #ff9100;
    --purple:    #b388ff;
    --font-mono: 'JetBrains Mono', monospace;
    --font-ui:   'Syne', sans-serif;
  }

  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

  body {
    background: var(--bg);
    color: var(--text);
    font-family: var(--font-mono);
    font-size: 13px;
    line-height: 1.6;
    min-height: 100vh;
    overflow-x: hidden;
  }

  /* Scanline overlay */
  body::before {
    content: '';
    position: fixed; inset: 0;
    background: repeating-linear-gradient(
      0deg,
      transparent,
      transparent 2px,
      rgba(0,0,0,0.06) 2px,
      rgba(0,0,0,0.06) 4px
    );
    pointer-events: none;
    z-index: 9999;
  }

  /* ---- Layout ---- */
  .shell {
    display: grid;
    grid-template-rows: 48px 1fr;
    grid-template-columns: 260px 1fr;
    height: 100vh;
  }

  /* ---- Header ---- */
  header {
    grid-column: 1 / -1;
    background: var(--bg2);
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    padding: 0 20px;
    gap: 16px;
    position: relative;
  }
  .logo {
    font-family: var(--font-ui);
    font-size: 17px;
    font-weight: 800;
    color: var(--accent);
    letter-spacing: -0.5px;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .logo-dot { width: 8px; height: 8px; background: var(--green); border-radius: 50%;
    box-shadow: 0 0 8px var(--green); animation: pulse 2s infinite; }
  @keyframes pulse { 0%,100% { opacity:1 } 50% { opacity:.4 } }
  .header-path {
    font-size: 11px;
    color: var(--text3);
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .header-path span { color: var(--text2); }
  .conn-badge {
    font-size: 10px;
    padding: 2px 8px;
    border-radius: 2px;
    background: rgba(0,230,118,0.1);
    color: var(--green);
    border: 1px solid rgba(0,230,118,0.2);
    margin-left: 12px;
  }

  /* ---- Sidebar ---- */
  aside {
    background: var(--bg2);
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .sidebar-section {
    padding: 16px 16px 8px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 2px;
    color: var(--text3);
    text-transform: uppercase;
    font-family: var(--font-ui);
  }
  .nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 16px;
    cursor: pointer;
    border-left: 2px solid transparent;
    transition: all 0.15s;
    color: var(--text2);
    font-size: 12px;
  }
  .nav-item:hover { background: var(--bg3); color: var(--text); border-left-color: var(--border2); }
  .nav-item.active { background: rgba(0,212,255,0.06); color: var(--accent); border-left-color: var(--accent); }
  .nav-icon { width: 16px; text-align: center; opacity: 0.7; }
  .nav-count {
    margin-left: auto;
    font-size: 10px;
    background: var(--bg3);
    border: 1px solid var(--border2);
    padding: 1px 6px;
    border-radius: 10px;
    color: var(--text2);
  }
  .nav-count.live { background: rgba(0,230,118,0.1); border-color: rgba(0,230,118,0.3); color: var(--green); }

  .sidebar-stats {
    margin-top: auto;
    border-top: 1px solid var(--border);
    padding: 14px 16px;
  }
  .stat-row { display: flex; justify-content: space-between; padding: 3px 0; font-size: 11px; }
  .stat-label { color: var(--text3); }
  .stat-val { color: var(--text2); font-weight: 500; }
  .stat-val.green { color: var(--green); }

  /* ---- Main content ---- */
  main {
    overflow: auto;
    background: var(--bg);
    padding: 24px;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  /* ---- Panel ---- */
  .panel {
    background: var(--bg2);
    border: 1px solid var(--border);
    border-radius: 4px;
  }
  .panel-header {
    padding: 12px 16px;
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .panel-title {
    font-family: var(--font-ui);
    font-size: 13px;
    font-weight: 600;
    color: var(--text);
    letter-spacing: 0.3px;
  }
  .panel-actions { margin-left: auto; display: flex; gap: 8px; align-items: center; }

  /* ---- Buttons ---- */
  .btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 14px;
    border-radius: 3px;
    border: 1px solid;
    font-family: var(--font-mono);
    font-size: 11px;
    cursor: pointer;
    transition: all 0.15s;
    white-space: nowrap;
    font-weight: 500;
  }
  .btn-primary {
    background: rgba(0,212,255,0.1);
    border-color: rgba(0,212,255,0.4);
    color: var(--accent);
  }
  .btn-primary:hover { background: rgba(0,212,255,0.18); border-color: var(--accent); box-shadow: 0 0 12px rgba(0,212,255,0.15); }
  .btn-danger {
    background: rgba(255,82,82,0.08);
    border-color: rgba(255,82,82,0.3);
    color: var(--red);
  }
  .btn-danger:hover { background: rgba(255,82,82,0.15); border-color: var(--red); }
  .btn-ghost {
    background: transparent;
    border-color: var(--border2);
    color: var(--text2);
  }
  .btn-ghost:hover { background: var(--bg3); color: var(--text); }
  .btn-sm { padding: 4px 10px; font-size: 10px; }
  .btn-icon { padding: 5px 8px; }
  .btn:disabled { opacity: 0.4; cursor: not-allowed; }

  /* ---- Table ---- */
  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; }
  th {
    text-align: left;
    padding: 9px 16px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 1.5px;
    text-transform: uppercase;
    color: var(--text3);
    border-bottom: 1px solid var(--border);
    background: var(--bg2);
    font-family: var(--font-ui);
  }
  td {
    padding: 10px 16px;
    border-bottom: 1px solid rgba(30,37,48,0.6);
    vertical-align: middle;
    color: var(--text2);
    font-size: 12px;
  }
  tr:last-child td { border-bottom: none; }
  tr:hover td { background: rgba(255,255,255,0.015); }
  .td-name { color: var(--text); font-weight: 500; }
  .td-path { color: var(--accent); font-size: 11px; }
  .td-actions { display: flex; gap: 6px; justify-content: flex-end; }

  /* ---- Method badges ---- */
  .method {
    display: inline-block;
    padding: 2px 7px;
    border-radius: 2px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.5px;
    font-family: var(--font-ui);
    min-width: 46px;
    text-align: center;
  }
  .method-GET    { background: rgba(0,230,118,0.12); color: var(--green); border: 1px solid rgba(0,230,118,0.25); }
  .method-POST   { background: rgba(0,212,255,0.12); color: var(--accent); border: 1px solid rgba(0,212,255,0.25); }
  .method-PUT    { background: rgba(255,215,64,0.12); color: var(--yellow); border: 1px solid rgba(255,215,64,0.25); }
  .method-DELETE { background: rgba(255,82,82,0.12); color: var(--red); border: 1px solid rgba(255,82,82,0.25); }
  .method-PATCH  { background: rgba(255,145,0,0.12); color: var(--orange); border: 1px solid rgba(255,145,0,0.25); }
  .method-ANY    { background: rgba(179,136,255,0.12); color: var(--purple); border: 1px solid rgba(179,136,255,0.25); }

  /* ---- Status codes ---- */
  .status {
    font-weight: 700;
    font-size: 11px;
    padding: 2px 6px;
    border-radius: 2px;
  }
  .s2xx { color: var(--green); background: rgba(0,230,118,0.1); }
  .s3xx { color: var(--accent); background: rgba(0,212,255,0.1); }
  .s4xx { color: var(--yellow); background: rgba(255,215,64,0.1); }
  .s5xx { color: var(--red); background: rgba(255,82,82,0.1); }

  /* ---- Toggle ---- */
  .toggle {
    position: relative;
    display: inline-block;
    width: 32px;
    height: 18px;
    cursor: pointer;
  }
  .toggle input { opacity: 0; width: 0; height: 0; }
  .toggle-slider {
    position: absolute; inset: 0;
    background: var(--bg3);
    border: 1px solid var(--border2);
    border-radius: 18px;
    transition: 0.2s;
  }
  .toggle-slider::before {
    content: '';
    position: absolute;
    width: 12px; height: 12px;
    left: 2px; bottom: 2px;
    background: var(--text3);
    border-radius: 50%;
    transition: 0.2s;
  }
  .toggle input:checked + .toggle-slider { background: rgba(0,230,118,0.15); border-color: rgba(0,230,118,0.4); }
  .toggle input:checked + .toggle-slider::before { transform: translateX(14px); background: var(--green); box-shadow: 0 0 6px rgba(0,230,118,0.5); }

  /* ---- Empty state ---- */
  .empty {
    padding: 48px;
    text-align: center;
    color: var(--text3);
  }
  .empty-icon { font-size: 32px; margin-bottom: 12px; opacity: 0.3; }
  .empty-msg { font-family: var(--font-ui); font-size: 14px; margin-bottom: 6px; color: var(--text2); }
  .empty-sub { font-size: 11px; }

  /* ---- Modal ---- */
  .modal-overlay {
    position: fixed; inset: 0;
    background: rgba(0,0,0,0.7);
    backdrop-filter: blur(4px);
    z-index: 100;
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.2s;
  }
  .modal-overlay.open { opacity: 1; pointer-events: all; }
  .modal {
    background: var(--bg2);
    border: 1px solid var(--border2);
    border-radius: 6px;
    width: 680px;
    max-width: 96vw;
    max-height: 92vh;
    display: flex;
    flex-direction: column;
    transform: translateY(12px);
    transition: transform 0.2s;
    box-shadow: 0 24px 80px rgba(0,0,0,0.6), 0 0 0 1px rgba(0,212,255,0.05);
  }
  .modal-overlay.open .modal { transform: translateY(0); }
  .modal-header {
    padding: 16px 20px;
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .modal-title { font-family: var(--font-ui); font-size: 15px; font-weight: 600; color: var(--text); }
  .modal-close {
    margin-left: auto;
    background: none;
    border: none;
    color: var(--text3);
    font-size: 18px;
    cursor: pointer;
    padding: 2px 6px;
    border-radius: 3px;
    transition: all 0.15s;
    font-family: var(--font-mono);
  }
  .modal-close:hover { background: var(--bg3); color: var(--text); }
  .modal-body { padding: 20px; overflow-y: auto; flex: 1; }
  .modal-footer {
    padding: 14px 20px;
    border-top: 1px solid var(--border);
    display: flex;
    gap: 8px;
    justify-content: flex-end;
  }

  /* ---- Form ---- */
  .form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .form-full { grid-column: 1 / -1; }
  .form-group { display: flex; flex-direction: column; gap: 5px; }
  .form-label {
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 1px;
    text-transform: uppercase;
    color: var(--text3);
    font-family: var(--font-ui);
  }
  .form-label .req { color: var(--red); margin-left: 2px; }
  input, select, textarea {
    background: var(--bg3);
    border: 1px solid var(--border2);
    border-radius: 3px;
    color: var(--text);
    font-family: var(--font-mono);
    font-size: 12px;
    padding: 8px 10px;
    transition: border-color 0.15s;
    outline: none;
    width: 100%;
  }
  input:focus, select:focus, textarea:focus {
    border-color: rgba(0,212,255,0.5);
    box-shadow: 0 0 0 2px rgba(0,212,255,0.06);
  }
  textarea { resize: vertical; min-height: 80px; }
  select option { background: var(--bg3); }
  .form-hint { font-size: 10px; color: var(--text3); margin-top: 2px; }

  .section-divider {
    grid-column: 1/-1;
    border: none;
    border-top: 1px solid var(--border);
    margin: 4px 0;
    position: relative;
  }
  .section-divider::after {
    content: attr(data-label);
    position: absolute;
    top: -8px;
    left: 0;
    background: var(--bg2);
    padding-right: 10px;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 1.5px;
    text-transform: uppercase;
    color: var(--text3);
    font-family: var(--font-ui);
  }

  /* ---- Hits panel ---- */
  .hit-row { display: grid; grid-template-columns: 90px 52px 1fr 60px 80px; gap: 12px; align-items: center; }
  .hit-time { color: var(--text3); font-size: 10px; }
  .hit-path { font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hit-matched { text-align: center; }
  .matched-yes { color: var(--green); }
  .matched-no  { color: var(--red); }

  /* ---- Toast ---- */
  .toasts {
    position: fixed;
    bottom: 20px;
    right: 20px;
    z-index: 9000;
    display: flex;
    flex-direction: column;
    gap: 8px;
    pointer-events: none;
  }
  .toast {
    padding: 10px 16px;
    border-radius: 4px;
    font-size: 12px;
    border-left: 3px solid;
    background: var(--bg2);
    animation: slideIn 0.2s ease, fadeOut 0.3s ease 2.7s forwards;
    pointer-events: all;
    max-width: 320px;
    border-right: 1px solid var(--border2);
    border-top: 1px solid var(--border2);
    border-bottom: 1px solid var(--border2);
  }
  .toast-ok    { border-left-color: var(--green);  color: var(--green); }
  .toast-err   { border-left-color: var(--red);    color: var(--red); }
  .toast-info  { border-left-color: var(--accent); color: var(--accent); }
  @keyframes slideIn { from { transform: translateX(20px); opacity: 0; } to { transform: translateX(0); opacity: 1; } }
  @keyframes fadeOut { from { opacity: 1; } to { opacity: 0; transform: translateX(8px); } }

  /* ---- Loading ---- */
  .spinner {
    width: 14px; height: 14px;
    border: 2px solid var(--border2);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
    display: inline-block;
  }
  @keyframes spin { to { transform: rotate(360deg); } }

  /* ---- Misc ---- */
  .chip {
    display: inline-block;
    font-size: 10px;
    padding: 1px 6px;
    border-radius: 10px;
    font-family: var(--font-ui);
    font-weight: 600;
  }
  .chip-ok  { background: rgba(0,230,118,0.1); color: var(--green); border: 1px solid rgba(0,230,118,0.2); }
  .chip-off { background: rgba(122,144,168,0.08); color: var(--text3); border: 1px solid var(--border); }
  .hit-count { font-size: 11px; color: var(--text3); }
  .hit-count span { color: var(--purple); }
  code {
    font-family: var(--font-mono);
    font-size: 11px;
    background: var(--bg3);
    border: 1px solid var(--border);
    padding: 1px 5px;
    border-radius: 2px;
    color: var(--accent);
  }

  .prio-badge {
    font-size: 10px;
    padding: 1px 6px;
    background: rgba(255,215,64,0.08);
    border: 1px solid rgba(255,215,64,0.2);
    border-radius: 2px;
    color: var(--yellow);
    font-weight: 600;
  }

  .tab-bar {
    display: flex;
    border-bottom: 1px solid var(--border);
    padding: 0 16px;
    gap: 0;
  }
  .tab {
    padding: 10px 16px;
    font-size: 12px;
    cursor: pointer;
    color: var(--text2);
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
    transition: all 0.15s;
  }
  .tab:hover { color: var(--text); }
  .tab.active { color: var(--accent); border-bottom-color: var(--accent); }

  .view { display: none; }
  .view.active { display: block; }

  .refresh-btn { cursor: pointer; }
  .auto-refresh { display: flex; align-items: center; gap: 6px; font-size: 11px; color: var(--text3); }
</style>
</head>
<body>
<div class="shell">

  <!-- Header -->
  <header>
    <div class="logo">
      <div class="logo-dot" id="connDot"></div>
      httpmock
    </div>
    <span style="color:var(--text3);font-size:12px;">control plane</span>
    <div class="header-path">
      <span>base url:</span> <code id="baseUrl">http://localhost:8080</code>
    </div>
    <div class="conn-badge" id="connBadge">● connected</div>
  </header>

  <!-- Sidebar -->
  <aside>
    <div class="sidebar-section">Views</div>
    <div class="nav-item active" onclick="switchView('mocks', this)">
      <span class="nav-icon">⬡</span> Mocks
      <span class="nav-count live" id="mockCount">0</span>
    </div>
    <div class="nav-item" onclick="switchView('hits', this)">
      <span class="nav-icon" style="top:1px;position:relative">◈</span> Request Hits
      <span class="nav-count" id="hitCount">0</span>
    </div>

    <div class="sidebar-section" style="margin-top:16px;">Quick create</div>
    <div class="nav-item" onclick="openModal(null, 'GET')">
      <span class="nav-icon" style="color:var(--green)">+</span> GET mock
    </div>
    <div class="nav-item" onclick="openModal(null, 'POST')">
      <span class="nav-icon" style="color:var(--accent)">+</span> POST mock
    </div>
    <div class="nav-item" onclick="openModal(null, 'PUT')">
      <span class="nav-icon" style="color:var(--yellow)">+</span> PUT mock
    </div>
    <div class="nav-item" onclick="openModal(null, 'DELETE')">
      <span class="nav-icon" style="color:var(--red)">+</span> DELETE mock
    </div>

    <div class="sidebar-stats">
      <div class="stat-row"><span class="stat-label">enabled</span><span class="stat-val green" id="statEnabled">0</span></div>
      <div class="stat-row"><span class="stat-label">disabled</span><span class="stat-val" id="statDisabled">0</span></div>
      <div class="stat-row"><span class="stat-label">total hits</span><span class="stat-val" id="statHits">0</span></div>
      <div class="stat-row"><span class="stat-label">unmatched</span><span class="stat-val" id="statUnmatched">0</span></div>
    </div>
  </aside>

  <!-- Main -->
  <main>

    <!-- Mocks view -->
    <div id="view-mocks" class="view active">
      <div class="panel">
        <div class="panel-header">
          <div class="panel-title">Configured Mocks</div>
          <div class="panel-actions">
            <button class="btn btn-ghost btn-sm refresh-btn" onclick="loadMocks()">↻ refresh</button>
            <button class="btn btn-primary btn-sm" onclick="openModal()">+ new mock</button>
          </div>
        </div>
        <div class="table-wrap" id="mocksTable">
          <div class="empty"><div class="spinner"></div></div>
        </div>
      </div>
    </div>

    <!-- Hits view -->
    <div id="view-hits" class="view">
      <div class="panel">
        <div class="panel-header">
          <div class="panel-title">Request Hits</div>
          <div class="panel-actions">
            <label class="auto-refresh">
              <input type="checkbox" id="autoRefresh" onchange="toggleAutoRefresh()"> auto-refresh
            </label>
            <button class="btn btn-ghost btn-sm" onclick="loadHits()">↻ refresh</button>
            <button class="btn btn-danger btn-sm" onclick="clearHits()">✕ clear</button>
          </div>
        </div>
        <div id="hitsTable">
          <div class="empty"><div class="spinner"></div></div>
        </div>
      </div>
    </div>

  </main>
</div>

<!-- Modal -->
<div class="modal-overlay" id="modalOverlay" onclick="closeModalOnOverlay(event)">
  <div class="modal">
    <div class="modal-header">
      <div class="modal-title" id="modalTitle">New Mock</div>
      <button class="modal-close" onclick="closeModal()">✕</button>
    </div>
    <div class="modal-body">
      <div class="form-grid">
        <div class="form-group form-full">
          <label class="form-label">Name <span class="req">*</span></label>
          <input type="text" id="fName" placeholder="e.g. Get user by ID">
        </div>
        <div class="form-group form-full">
          <label class="form-label">Description</label>
          <input type="text" id="fDesc" placeholder="optional note">
        </div>

        <hr class="section-divider" data-label="Request matching">

        <div class="form-group">
          <label class="form-label">Method <span class="req">*</span></label>
          <select id="fMethod">
            <option>GET</option><option>POST</option><option>PUT</option>
            <option>PATCH</option><option>DELETE</option><option>HEAD</option><option>OPTIONS</option><option>*</option>
          </select>
        </div>
        <div class="form-group">
          <label class="form-label">Path <span class="req">*</span></label>
          <input type="text" id="fPath" placeholder="/api/users/{id}">
          <div class="form-hint">supports {param} and ** wildcards</div>
        </div>
        <div class="form-group form-full">
          <label class="form-label">Request body match</label>
          <div style="display:flex;gap:8px">
            <input type="text" id="fReqBody" placeholder='e.g. "action":"pay"' style="flex:1">
            <select id="fBodyMatch" style="width:110px">
              <option value="contains">contains</option>
              <option value="exact">exact</option>
              <option value="regex">regex</option>
            </select>
          </div>
        </div>
        <div class="form-group form-full">
          <label class="form-label">Required request headers <span class="form-hint" style="display:inline;text-transform:none;letter-spacing:0">(JSON object)</span></label>
          <input type="text" id="fReqHeaders" placeholder='{"Authorization": "Bearer test-token"}'>
        </div>
        <div class="form-group form-full">
          <label class="form-label">Query params <span class="form-hint" style="display:inline;text-transform:none;letter-spacing:0">(JSON object)</span></label>
          <input type="text" id="fQueryParams" placeholder='{"env": "staging", "version": "2"}'>
        </div>

        <hr class="section-divider" data-label="Response">

        <div class="form-group">
          <label class="form-label">Status code <span class="req">*</span></label>
          <input type="number" id="fStatusCode" value="200" min="100" max="599">
        </div>
        <div class="form-group">
          <label class="form-label">Delay (ms)</label>
          <input type="number" id="fDelayMs" value="0" min="0" placeholder="0">
        </div>
        <div class="form-group form-full">
          <label class="form-label">Response headers <span class="form-hint" style="display:inline;text-transform:none;letter-spacing:0">(JSON object)</span></label>
          <input type="text" id="fRespHeaders" placeholder='{"Content-Type": "application/json"}'>
        </div>
        <div class="form-group form-full">
          <label class="form-label">Response body</label>
          <textarea id="fRespBody" placeholder='{"id": 1, "name": "Alice"}'></textarea>
        </div>

        <hr class="section-divider" data-label="Options">

        <div class="form-group">
          <label class="form-label">Priority</label>
          <input type="number" id="fPriority" value="0">
          <div class="form-hint">higher = evaluated first</div>
        </div>
        <div class="form-group" style="justify-content:flex-end;align-items:flex-end">
          <label class="form-label">Enabled</label>
          <label class="toggle" style="margin-bottom:6px">
            <input type="checkbox" id="fEnabled" checked>
            <span class="toggle-slider"></span>
          </label>
        </div>
      </div>
    </div>
    <div class="modal-footer">
      <div id="formError" style="color:var(--red);font-size:11px;margin-right:auto;align-self:center"></div>
      <button class="btn btn-ghost" onclick="closeModal()">cancel</button>
      <button class="btn btn-primary" onclick="saveMock()" id="saveBtn">save mock</button>
    </div>
  </div>
</div>

<!-- Toasts -->
<div class="toasts" id="toasts"></div>

<script>
const API = '/api';
let editingId = null;
let autoRefreshTimer = null;
let allMocks = [];
let allHits = [];

// ---- API ---------------------------------------------------------------

async function apiFetch(path, opts={}) {
  const res = await fetch(API + path, {
    headers: { 'Content-Type': 'application/json', ...opts.headers },
    ...opts
  });
  const text = await res.text();
  let data;
  try { data = JSON.parse(text); } catch { data = text; }
  if (!res.ok) throw new Error(data?.error || 'HTTP ' + res.status);
  return data;
}

// ---- Mocks view -------------------------------------------------------

async function loadMocks() {
  try {
    allMocks = (await apiFetch('/mocks')) || [];
    renderMocks(allMocks);
    updateStats();
    document.getElementById('mockCount').textContent = allMocks.length;
    updateConnected(true);
  } catch(e) {
    updateConnected(false);
    toast('failed to load mocks: ' + e.message, 'err');
  }
}

function renderMocks(mocks) {
  const el = document.getElementById('mocksTable');
  if (!mocks || mocks.length === 0) {
    el.innerHTML = '<div class="empty"><div class="empty-icon">⬡</div><div class="empty-msg">No mocks configured</div><div class="empty-sub">Click "+ new mock" to create your first one</div></div>';
    return;
  }
  el.innerHTML = '<table><thead><tr>' +
    '<th>Method</th><th>Path</th><th>Name</th><th style="text-align:center">Status</th>' +
    '<th style="text-align:center">Hits</th><th style="text-align:center">Priority</th>' +
    '<th style="text-align:center">Enabled</th><th style="text-align:right">Actions</th>' +
    '</tr></thead><tbody>' +
    mocks.map(m => {
      const sc = m.status_code;
      const scClass = sc>=500?"s5xx":sc>=400?"s4xx":sc>=300?"s3xx":"s2xx";
      const method = (m.method||'GET').toUpperCase();
      const mClass = method==='*'?'method-ANY':'method-'+method;
      return '<tr>' +
        '<td><span class="method '+mClass+'">'+(method==='*'?'ANY':method)+'</span></td>' +
        '<td class="td-path"><code style="background:none;border:none;padding:0;color:var(--accent)">'+esc(m.path)+'</code></td>' +
        '<td class="td-name">'+esc(m.name)+'<br><span style="color:var(--text3);font-size:10px">'+esc(m.description||'')+'</span></td>' +
        '<td style="text-align:center"><span class="status '+scClass+'">'+sc+'</span></td>' +
        '<td style="text-align:center"><span class="hit-count"><span>'+m.hit_count+'</span></span></td>' +
        '<td style="text-align:center">'+(m.priority>0?'<span class="prio-badge">'+m.priority+'</span>':'<span style="color:var(--text3)">0</span>')+'</td>' +
        '<td style="text-align:center"><label class="toggle"><input type="checkbox" '+(m.enabled?'checked':'')+' onchange="toggleMock(\''+m.id+'\',this)"><span class="toggle-slider"></span></label></td>' +
        '<td><div class="td-actions">' +
          '<button class="btn btn-ghost btn-sm btn-icon" onclick="openModal(\''+m.id+'\')">✎</button>' +
          '<button class="btn btn-danger btn-sm btn-icon" onclick="deleteMock(\''+m.id+'\',\''+esc(m.name)+'\')">✕</button>' +
        '</div></td>' +
        '</tr>';
    }).join('') +
    '</tbody></table>';
}

async function toggleMock(id, cb) {
  const mock = allMocks.find(m => m.id === id);
  if (!mock) return;
  try {
    const upd = { ...mock, enabled: cb.checked };
    await apiFetch('/mocks/' + id, { method: 'PUT', body: JSON.stringify(upd) });
    mock.enabled = cb.checked;
    updateStats();
    toast(mock.name + (cb.checked ? ' enabled' : ' disabled'), 'info');
  } catch(e) {
    cb.checked = !cb.checked;
    toast('toggle failed: ' + e.message, 'err');
  }
}

async function deleteMock(id, name) {
  if (!confirm('Delete mock "' + name + '"?')) return;
  try {
    await apiFetch('/mocks/' + id, { method: 'DELETE' });
    toast('"' + name + '" deleted', 'ok');
    loadMocks();
  } catch(e) {
    toast('delete failed: ' + e.message, 'err');
  }
}

// ---- Hits view --------------------------------------------------------

async function loadHits() {
  try {
    allHits = (await apiFetch('/hits?limit=200')) || [];
    renderHits(allHits);
    document.getElementById('hitCount').textContent = allHits.length;
    updateStats();
  } catch(e) {
    toast('failed to load hits: ' + e.message, 'err');
  }
}

function renderHits(hits) {
  const el = document.getElementById('hitsTable');
  if (!hits || hits.length === 0) {
    el.innerHTML = '<div class="empty"><div class="empty-icon">◈</div><div class="empty-msg">No requests yet</div><div class="empty-sub">Hit your mock endpoints and they will appear here</div></div>';
    return;
  }
  el.innerHTML = '<table><thead><tr>' +
    '<th>Time</th><th>Method</th><th>Path</th><th style="text-align:center">Status</th><th style="text-align:center">Matched</th>' +
    '</tr></thead><tbody>' +
    hits.map(h => {
      const method = (h.method||'GET').toUpperCase();
      const mClass = method==='*'?'method-ANY':'method-'+method;
      const sc = h.status_code;
      const scClass = sc>=500?'s5xx':sc>=400?'s4xx':sc>=300?'s3xx':'s2xx';
      const t = new Date(h.timestamp);
      const timeStr = t.toTimeString().slice(0,8);
      return '<tr>' +
        '<td class="hit-time">'+timeStr+'</td>' +
        '<td><span class="method '+mClass+'" style="font-size:9px">'+method+'</span></td>' +
        '<td class="hit-path"><code style="background:none;border:none;padding:0;color:var(--text2)">'+esc(h.path)+'</code></td>' +
        '<td style="text-align:center"><span class="status '+scClass+'">'+sc+'</span></td>' +
        '<td class="hit-matched" style="text-align:center">'+(h.matched
          ? '<span class="matched-yes">✓</span>'
          : '<span class="matched-no">✗</span>')+
        '</td>' +
        '</tr>';
    }).join('') +
    '</tbody></table>';
}

async function clearHits() {
  if (!confirm('Clear all hit history?')) return;
  try {
    await apiFetch('/hits', { method: 'DELETE' });
    allHits = [];
    renderHits([]);
    document.getElementById('hitCount').textContent = '0';
    updateStats();
    toast('hit history cleared', 'ok');
  } catch(e) {
    toast('clear failed: ' + e.message, 'err');
  }
}

function toggleAutoRefresh() {
  const on = document.getElementById('autoRefresh').checked;
  if (autoRefreshTimer) { clearInterval(autoRefreshTimer); autoRefreshTimer = null; }
  if (on) autoRefreshTimer = setInterval(loadHits, 3000);
}

// ---- Modal ------------------------------------------------------------

function openModal(id, defaultMethod) {
  editingId = id || null;
  clearForm();
  if (defaultMethod) document.getElementById('fMethod').value = defaultMethod;

  if (id) {
    const m = allMocks.find(x => x.id === id);
    if (!m) return;
    document.getElementById('modalTitle').textContent = 'Edit Mock';
    document.getElementById('fName').value = m.name || '';
    document.getElementById('fDesc').value = m.description || '';
    document.getElementById('fMethod').value = m.method || 'GET';
    document.getElementById('fPath').value = m.path || '';
    document.getElementById('fReqBody').value = m.req_body || '';
    document.getElementById('fBodyMatch').value = m.body_match || 'contains';
    document.getElementById('fReqHeaders').value = m.req_headers && Object.keys(m.req_headers).length ? JSON.stringify(m.req_headers) : '';
    document.getElementById('fQueryParams').value = m.query_params && Object.keys(m.query_params).length ? JSON.stringify(m.query_params) : '';
    document.getElementById('fStatusCode').value = m.status_code || 200;
    document.getElementById('fDelayMs').value = m.delay_ms || 0;
    document.getElementById('fRespHeaders').value = m.resp_headers && Object.keys(m.resp_headers).length ? JSON.stringify(m.resp_headers) : '';
    document.getElementById('fRespBody').value = m.resp_body || '';
    document.getElementById('fPriority').value = m.priority || 0;
    document.getElementById('fEnabled').checked = m.enabled !== false;
  } else {
    document.getElementById('modalTitle').textContent = 'New Mock';
  }
  document.getElementById('modalOverlay').classList.add('open');
  setTimeout(() => document.getElementById('fName').focus(), 100);
}

function closeModal() {
  document.getElementById('modalOverlay').classList.remove('open');
  editingId = null;
}

function closeModalOnOverlay(e) {
  if (e.target === document.getElementById('modalOverlay')) closeModal();
}

function clearForm() {
  ['fName','fDesc','fPath','fReqBody','fReqHeaders','fQueryParams','fRespBody','fRespHeaders'].forEach(id => document.getElementById(id).value = '');
  document.getElementById('fMethod').value = 'GET';
  document.getElementById('fBodyMatch').value = 'contains';
  document.getElementById('fStatusCode').value = '200';
  document.getElementById('fDelayMs').value = '0';
  document.getElementById('fPriority').value = '0';
  document.getElementById('fEnabled').checked = true;
  document.getElementById('formError').textContent = '';
}

function parseJSONField(id) {
  const val = document.getElementById(id).value.trim();
  if (!val) return {};
  try { return JSON.parse(val); }
  catch { throw new Error(id.replace('f','') + ' is not valid JSON'); }
}

async function saveMock() {
  document.getElementById('formError').textContent = '';
  const btn = document.getElementById('saveBtn');

  let payload;
  try {
    payload = {
      name: document.getElementById('fName').value.trim(),
      description: document.getElementById('fDesc').value.trim(),
      method: document.getElementById('fMethod').value,
      path: document.getElementById('fPath').value.trim(),
      req_body: document.getElementById('fReqBody').value.trim(),
      body_match: document.getElementById('fBodyMatch').value,
      req_headers: parseJSONField('fReqHeaders'),
      query_params: parseJSONField('fQueryParams'),
      status_code: parseInt(document.getElementById('fStatusCode').value),
      delay_ms: parseInt(document.getElementById('fDelayMs').value) || 0,
      resp_headers: parseJSONField('fRespHeaders'),
      resp_body: document.getElementById('fRespBody').value,
      priority: parseInt(document.getElementById('fPriority').value) || 0,
      enabled: document.getElementById('fEnabled').checked,
    };
  } catch(e) {
    document.getElementById('formError').textContent = e.message;
    return;
  }

  btn.disabled = true;
  btn.innerHTML = '<span class="spinner"></span> saving…';

  try {
    if (editingId) {
      await apiFetch('/mocks/' + editingId, { method: 'PUT', body: JSON.stringify(payload) });
      toast('mock updated', 'ok');
    } else {
      await apiFetch('/mocks', { method: 'POST', body: JSON.stringify(payload) });
      toast('mock created', 'ok');
    }
    closeModal();
    loadMocks();
  } catch(e) {
    document.getElementById('formError').textContent = e.message;
  } finally {
    btn.disabled = false;
    btn.innerHTML = 'save mock';
  }
}

// ---- Navigation -------------------------------------------------------

function switchView(name, el) {
  document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
  document.getElementById('view-' + name).classList.add('active');
  document.querySelectorAll('.nav-item').forEach(n => n.classList.remove('active'));
  el.classList.add('active');
  if (name === 'hits') loadHits();
}

// ---- Stats & status ---------------------------------------------------

function updateStats() {
  const enabled  = allMocks.filter(m => m.enabled).length;
  const disabled = allMocks.length - enabled;
  const totalHits = allMocks.reduce((s,m) => s + (m.hit_count||0), 0);
  const unmatched = allHits.filter(h => !h.matched).length;
  document.getElementById('statEnabled').textContent = enabled;
  document.getElementById('statDisabled').textContent = disabled;
  document.getElementById('statHits').textContent = totalHits;
  document.getElementById('statUnmatched').textContent = unmatched;
}

function updateConnected(ok) {
  const dot = document.getElementById('connDot');
  const badge = document.getElementById('connBadge');
  dot.style.background = ok ? 'var(--green)' : 'var(--red)';
  dot.style.boxShadow  = ok ? '0 0 8px var(--green)' : '0 0 8px var(--red)';
  badge.textContent = ok ? '● connected' : '● offline';
  badge.style.color = ok ? 'var(--green)' : 'var(--red)';
  badge.style.borderColor = ok ? 'rgba(0,230,118,0.2)' : 'rgba(255,82,82,0.2)';
  badge.style.background  = ok ? 'rgba(0,230,118,0.1)' : 'rgba(255,82,82,0.1)';
}

// ---- Toasts -----------------------------------------------------------

function toast(msg, type='info') {
  const el = document.createElement('div');
  el.className = 'toast toast-' + type;
  el.textContent = msg;
  document.getElementById('toasts').appendChild(el);
  setTimeout(() => el.remove(), 3200);
}

// ---- Utils ------------------------------------------------------------

function esc(s) {
  return String(s||'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

// ---- Keyboard shortcuts -----------------------------------------------

document.addEventListener('keydown', e => {
  if (e.key === 'Escape') closeModal();
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    if (document.getElementById('modalOverlay').classList.contains('open')) saveMock();
  }
});

// ---- Init -------------------------------------------------------------

document.getElementById('baseUrl').textContent = window.location.origin;
loadMocks();
</script>
</body>
</html>`
