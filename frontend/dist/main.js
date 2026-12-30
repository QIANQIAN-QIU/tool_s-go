(() => {
  'use strict';

  const api = () => window.go.main.App;

  const ICONS = {
    android: 'M17.6 9.48l1.84-3.18c.16-.31.04-.69-.26-.85-.29-.15-.65-.06-.83.22l-1.88 3.24c-2.86-1.21-6.08-1.21-8.94 0L5.65 5.67c-.19-.29-.58-.38-.87-.2-.28.18-.37.54-.22.83L6.4 9.48C3.3 11.25 1.28 14.44 1 18h22c-.28-3.56-2.3-6.75-5.4-8.52zM7 15.25c-.69 0-1.25-.56-1.25-1.25s.56-1.25 1.25-1.25 1.25.56 1.25 1.25-.56 1.25-1.25 1.25zm10 0c-.69 0-1.25-.56-1.25-1.25s.56-1.25 1.25-1.25 1.25.56 1.25 1.25-.56 1.25-1.25 1.25z',
    desktop_windows: 'M21 2H3c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h7v2H8v2h8v-2h-2v-2h7c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zm0 14H3V4h18v12z',
    create_new_folder: 'M20 6h-8l-2-2H4c-1.11 0-1.99.89-1.99 2L2 18c0 1.11.89 2 2 2h16c1.11 0 2-.89 2-2V8c0-1.11-.89-2-2-2zm-1 8h-3v3h-2v-3h-3v-2h3V9h2v3h3v2z',
    phone_android: 'M16 1H8C6.34 1 5 2.34 5 4v16c0 1.66 1.34 3 3 3h8c1.66 0 3-1.34 3-3V4c0-1.66-1.34-3-3-3zm-2 20h-4v-1h4v1zm3-3H7V4h10v14z',
    play_circle: 'M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 14.5v-9l6 4.5-6 4.5z',
    add_circle_outline: 'M13 7h-2v4H7v2h4v4h2v-4h4v-2h-4V7zm-1-5C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8z',
    cleaning_services: 'M16 11h-1V3c0-1.1-.9-2-2-2h-2c-1.1 0-2 .9-2 2v8H8c-2.76 0-5 2.24-5 5v7h18v-7c0-2.76-2.24-5-5-5zm-5-8h2v8h-2V3z',
    upgrade: 'M16 18l2.29-2.29-4.88-4.88-4 4L2 7.41 3.41 6l6 6 4-4 6.3 6.29L22 12v6z',
    add: 'M19 13h-6v6h-2v-6H5v-2h6V5h2v6h6v2z',
    title: 'M5 4v3h5.5v12h3V7H19V4z',
    label: 'M17.63 5.84C17.27 5.33 16.67 5 16 5L5 5.01C3.9 5.01 3 5.9 3 7v10c0 1.1.9 1.99 2 1.99L16 19c.67 0 1.27-.33 1.63-.84L22 12l-4.37-6.16z',
    image: 'M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z',
    font_download: 'M9.93 13.5h4.14L12 7.98zM20 2H4c-1.1 0-2 .9-2 2v16c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zm-4.05 16.5l-1.14-3H9.17l-1.12 3H5.96l5.11-13h1.86l5.11 13h-2.09z',
    swap_horiz: 'M6.99 11L3 15l3.99 4v-3H14v-2H6.99v-3zM21 9l-3.99-4v3H10v2h7.01v3L21 9z',
    terminal: 'M20 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2zm0 14H4V8h16v10zm-2-1h-6v-2h6v2zM7.5 17l-1.41-1.41L8.67 13l-2.59-2.59L7.5 9l4 4-4 4z',
    power_off: 'M13 3h-2v10h2V3zm4.83 2.17l-1.42 1.42C17.99 7.86 19 9.81 19 12c0 3.87-3.13 7-7 7s-7-3.13-7-7c0-2.19 1.01-4.14 2.58-5.42L6.17 5.17C4.23 6.82 3 9.26 3 12c0 4.97 4.03 9 9 9s9-4.03 9-9c0-2.74-1.23-5.18-3.17-6.83z',
    copy: 'M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z',
    clear_all: 'M5 13h14v-2H5v2zm-2 4h14v-2H3v2zM7 7v2h14V7H7z',
    stop_circle: 'M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm4 14H8V8h8v8z',
    folder_open: 'M20 6h-8l-2-2H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2zm0 12H4V8h16v10z',
    refresh: 'M17.65 6.35C16.2 4.9 14.21 4 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08c-.82 2.33-3.04 4-5.65 4-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z',
    info_outline: 'M11 7h2v2h-2zm0 4h2v6h-2zm1-9C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8z'
  };

  function svg(name, size = 24) {
    return `<svg class="svg-icon" width="${size}" height="${size}" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="${ICONS[name] || ''}"></path></svg>`;
  }

  function escapeHtml(value) {
    return String(value == null ? '' : value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function basename(path) {
    if (!path) return '';
    const parts = String(path).split(/[\\/]/);
    return parts[parts.length - 1];
  }

  // ------------------------------------------------------------------ 状态与日志

  let state = {
    pubspec_path: '',
    working_directory: '',
    project_name: '',
    version: '',
    running: false,
    has_android: false,
    has_windows: false
  };
  let logs = [];
  let toastTimer = null;

  const $ = (id) => document.getElementById(id);

  const ACTION_ROWS = [
    [
      { id: 'buildApk', label: '构建 APK', icon: 'android', color: '#4CAF50', needProject: true },
      { id: 'buildWindows', label: '构建 Windows', icon: 'desktop_windows', color: '#03A9F4', needProject: true },
      { id: 'createProject', label: '创建项目', icon: 'create_new_folder', color: '#03A9F4', needProject: false },
      { id: 'runAndroid', label: '运行 Android', icon: 'phone_android', color: '#009688', needProject: true },
      { id: 'runWindows', label: '运行 Windows', icon: 'play_circle', color: '#2196F3', needProject: true },
      { id: 'createAndroid', label: '创建 Android', icon: 'add_circle_outline', color: '#FF9800', needProject: true },
      { id: 'createWindows', label: '创建 Windows', icon: 'add_circle_outline', color: '#3F51B5', needProject: true }
    ],
    [
      { id: 'clean', label: 'Clean', icon: 'cleaning_services', color: '#9C27B0', needProject: true },
      { id: 'upgrade', label: '升级包', icon: 'upgrade', color: '#00BCD4', needProject: true },
      { id: 'bumpBuild', label: '增加构建号', icon: 'add', color: '#795548', needProject: true },
      { id: 'windowTitle', label: '窗口标题', icon: 'title', color: '#E91E63', needProject: true },
      { id: 'apkLabel', label: 'APK名称', icon: 'label', color: '#4CAF50', needProject: true },
      { id: 'launcherIcon', label: '应用图标', icon: 'image', color: '#FFC107', needProject: true },
      { id: 'fontSetting', label: '字体设置', icon: 'font_download', color: '#FF5722', needProject: true }
    ],
    [
      { id: 'gradleSource', label: 'Gradle换源', icon: 'swap_horiz', color: '#009688', needProject: true },
      { id: 'consoleWriter', label: '控制台写入', icon: 'terminal', color: '#3F51B5', needProject: false },
      { id: 'killAdb', label: '终止 ADB', icon: 'power_off', color: '#F44336', needProject: false }
    ]
  ];

  function logColor(line) {
    if (line.includes('[错误]') || line.includes('[ERR]') || line.includes('[EXCEPTION]')) return '#FF5252';
    if (line.includes('[警告]')) return '#FFAB40';
    if (line.startsWith('==========')) return '#18FFFF';
    if (line.startsWith('> ')) return '#B9F6CA';
    if (line.includes('成功') || line.includes('✅')) return '#69F0AE';
    return 'rgba(255,255,255,0.7)';
  }

  function updateConsoleControls() {
    const copyBtn = $('copyBtn');
    const clearBtn = $('clearBtn');
    const spinner = $('consoleSpinner');
    if (!copyBtn) return;
    copyBtn.disabled = logs.length === 0;
    clearBtn.disabled = false;
    spinner.hidden = !state.running;
  }

  function addLog(line) {
    logs.push(line);
    const container = $('consoleLines');
    if (container) {
      const div = document.createElement('div');
      div.className = 'log-line';
      div.style.color = logColor(line);
      div.textContent = line;
      container.appendChild(div);
      const body = $('consoleBody');
      if (body) {
        requestAnimationFrame(() => {
          body.scrollTop = body.scrollHeight;
        });
      }
    }
    updateConsoleControls();
  }

  function clearConsole() {
    logs = [];
    const container = $('consoleLines');
    if (container) container.innerHTML = '';
    updateConsoleControls();
  }

  function showSnack(message) {
    const toast = $('toast');
    if (!toast) return;
    toast.textContent = message;
    toast.classList.add('show');
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toast.classList.remove('show');
    }, 1000);
  }

  async function copyAll() {
    if (logs.length === 0) return;
    const text = logs.join('\n');
    let ok = false;
    try {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(text);
        ok = true;
      }
    } catch (_) {
      ok = false;
    }
    if (!ok) {
      try {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        ok = document.execCommand('copy');
        document.body.removeChild(ta);
      } catch (_) {
        ok = false;
      }
    }
    if (ok) showSnack('已复制全部内容到剪贴板');
  }

  // ------------------------------------------------------------------ 界面渲染

  function renderSkeleton() {
    const app = $('app');
    app.innerHTML = `
      <div class="app-shell">
        <header class="appbar">
          <div class="appbar-title">Flutter 工具箱</div>
          <button class="icon-btn stop-btn" id="stopBtn" title="终止当前进程" hidden>${svg('stop_circle', 24)}</button>
        </header>
        <section class="project-panel" id="projectPanel">
          <div class="project-row">
            <button class="filled-btn pick-btn" id="pickPubspecBtn">
              <span class="btn-icon">${svg('folder_open', 18)}</span>
              <span>选择 pubspec.yaml</span>
            </button>
            <div class="project-info" id="projectInfo" hidden>
              <div class="project-name" id="projectName"></div>
              <div class="project-path" id="projectPath"></div>
              <div class="project-version" id="projectVersion"></div>
            </div>
            <div class="project-empty" id="projectEmpty">请选择一个 Flutter 项目的 pubspec.yaml 文件</div>
          </div>
        </section>
        <div class="divider"></div>
        <section class="actions-panel">
          <div class="action-row" id="row1"></div>
          <div class="action-row" id="row2"></div>
          <div class="action-row" id="row3"></div>
        </section>
        <div class="divider"></div>
        <section class="console-panel">
          <div class="console-head">
            <span class="console-ico">${svg('terminal', 16)}</span>
            <span class="console-title">控制台</span>
            <span class="spacer"></span>
            <span class="spinner" id="consoleSpinner" hidden></span>
            <button class="console-btn" id="copyBtn" title="复制全部">${svg('copy', 16)}</button>
            <button class="console-btn" id="clearBtn" title="清空控制台">${svg('clear_all', 16)}</button>
          </div>
          <div class="console-body" id="consoleBody">
            <div id="consoleLines"></div>
          </div>
        </section>
        <div id="toast" class="snackbar"></div>
        <div id="modalRoot"></div>
      </div>
    `;
    updateConsoleControls();
  }

  function actionEnabled(action) {
    if (state.running) return false;
    if (action.needProject && !state.working_directory) return false;
    return true;
  }

  function renderActions() {
    ACTION_ROWS.forEach((row, idx) => {
      const container = $('row' + (idx + 1));
      if (!container) return;
      container.innerHTML = row.map((action) => {
        const enabled = actionEnabled(action);
        return `
          <button class="chip" data-action="${action.id}" style="--c:${action.color}" ${enabled ? '' : 'disabled'}>
            <span class="chip-icon">${svg(action.icon, 16)}</span>
            <span class="chip-label">${escapeHtml(action.label)}</span>
          </button>
        `;
      }).join('');
    });
  }

  function renderState() {
    const stopBtn = $('stopBtn');
    if (stopBtn) stopBtn.hidden = !state.running;

    const info = $('projectInfo');
    const empty = $('projectEmpty');
    if (state.working_directory) {
      info.hidden = false;
      empty.hidden = true;
      $('projectName').textContent = '项目: ' + state.project_name;
      $('projectPath').textContent = state.working_directory;
      $('projectVersion').textContent = '版本: ' + (state.version || '未知');
    } else {
      info.hidden = true;
      empty.hidden = false;
    }

    renderActions();
    updateConsoleControls();
  }

  // ------------------------------------------------------------------ 调用封装

  async function call(fn) {
    try {
      return await fn();
    } catch (err) {
      addLog('[EXCEPTION] ' + (err && err.message ? err.message : String(err)));
      return undefined;
    }
  }

  // ------------------------------------------------------------------ 通用弹窗

  function showModal(builder, cardClass = '') {
    return new Promise((resolve) => {
      const root = $('modalRoot');
      root.innerHTML = `<div class="modal-backdrop"><div class="modal-card ${cardClass}" role="dialog" aria-modal="true"></div></div>`;
      const backdrop = root.querySelector('.modal-backdrop');
      const card = root.querySelector('.modal-card');
      let closed = false;
      const onKey = (e) => {
        if (e.key === 'Escape') close(null);
      };
      const close = (value) => {
        if (closed) return;
        closed = true;
        document.removeEventListener('keydown', onKey);
        root.innerHTML = '';
        resolve(value);
      };
      document.addEventListener('keydown', onKey);
      backdrop.addEventListener('mousedown', (e) => {
        if (e.target === backdrop) close(null);
      });
      builder(card, close);
    });
  }

  function showConfirm(title, content, confirmLabel = '继续', cancelLabel = '取消') {
    return showModal((card, close) => {
      card.innerHTML = `
        <h2 class="modal-title">${escapeHtml(title)}</h2>
        <div class="modal-content"><p class="confirm-text">${escapeHtml(content)}</p></div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">${escapeHtml(cancelLabel)}</button>
          <button class="filled-btn" data-role="confirm">${escapeHtml(confirmLabel)}</button>
        </div>
      `;
      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(false));
      card.querySelector('[data-role="confirm"]').addEventListener('click', () => close(true));
    }).then((v) => v === true);
  }

  function showDevicePicker(devices) {
    return showModal((card, close) => {
      card.innerHTML = `
        <h2 class="modal-title">选择安卓设备</h2>
        <div class="modal-content">
          <div class="device-list">
            ${devices.map((d, i) => `
              <button class="device-item" data-index="${i}">
                <span class="device-icon">${svg('phone_android', 24)}</span>
                <span class="device-text">
                  <span class="device-name">${escapeHtml(d.name)}</span>
                  <span class="device-sub">${escapeHtml(d.id)} · ${escapeHtml(d.target_platform)}</span>
                </span>
              </button>
            `).join('')}
          </div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">取消</button>
        </div>
      `;
      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(null));
      card.querySelectorAll('.device-item').forEach((btn) => {
        btn.addEventListener('click', () => {
          const idx = Number(btn.dataset.index);
          close(devices[idx].id);
        });
      });
    });
  }

  function showTextDialog({ title, currentLabel, fieldLabel, value, confirmEnabled }) {
    return showModal((card, close) => {
      let latest = value || '';
      card.innerHTML = `
        <h2 class="modal-title">${escapeHtml(title)}</h2>
        <div class="modal-content">
          <div class="dialog-current">${escapeHtml(currentLabel)}</div>
          <div class="outline-field">
            <label class="outline-label">${escapeHtml(fieldLabel)}</label>
            <input class="outline-input" id="textDialogInput" type="text" autocomplete="off" />
          </div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">取消</button>
          <button class="filled-btn" data-role="confirm">确定</button>
        </div>
      `;
      const input = card.querySelector('#textDialogInput');
      const confirmBtn = card.querySelector('[data-role="confirm"]');
      input.value = latest;
      const update = () => {
        latest = input.value;
        confirmBtn.disabled = confirmEnabled ? !confirmEnabled(latest) : false;
      };
      input.addEventListener('input', update);
      update();
      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(null));
      confirmBtn.addEventListener('click', () => {
        if (!confirmBtn.disabled) close(latest);
      });
      setTimeout(() => {
        input.focus();
        input.select();
      }, 0);
    });
  }

  function showCreateProjectDialog() {
    return showModal((card, close) => {
      let directory = null;
      let projectName = '';
      const selectedPlatforms = new Set();
      const allPlatforms = ['android', 'windows', 'ios', 'macos', 'linux', 'web'];

      card.innerHTML = `
        <h2 class="modal-title">创建 Flutter 项目</h2>
        <div class="modal-content">
          <div class="field-label">项目目录</div>
          <div class="pick-row">
            <div class="pick-value" id="cpDir">未选择</div>
            <button class="outlined-btn small" id="cpPickDir">${svg('folder_open', 16)}<span>选择</span></button>
          </div>
          <div class="field-label spaced">项目名称 (仅英文小写)</div>
          <input class="outlined-input plain" id="cpName" type="text" placeholder="如: my_app" autocomplete="off" />
          <div class="field-error" id="cpNameError" hidden>必须以小写字母开头，仅含小写字母、数字和下划线</div>
          <div class="field-label spaced">平台 (不选择则创建全部平台)</div>
          <div class="chip-wrap" id="cpPlatforms">
            ${allPlatforms.map((p) => `<button class="filter-chip" data-platform="${p}">${p}</button>`).join('')}
          </div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">取消</button>
          <button class="filled-btn" data-role="confirm" disabled>创建</button>
        </div>
      `;

      const dirEl = card.querySelector('#cpDir');
      const nameInput = card.querySelector('#cpName');
      const nameError = card.querySelector('#cpNameError');
      const confirmBtn = card.querySelector('[data-role="confirm"]');

      const nameValid = () => /^[a-z][a-z0-9_]*$/.test(projectName);
      const update = () => {
        const invalid = projectName.length > 0 && !nameValid();
        nameError.hidden = !invalid;
        dirEl.textContent = directory || '未选择';
        dirEl.classList.toggle('muted', !directory);
        confirmBtn.disabled = !(directory && projectName.length > 0 && nameValid());
      };

      nameInput.addEventListener('input', () => {
        const filtered = nameInput.value.replace(/[^a-z0-9_]/g, '');
        if (filtered !== nameInput.value) nameInput.value = filtered;
        projectName = filtered;
        update();
      });

      card.querySelector('#cpPickDir').addEventListener('click', async () => {
        const path = await call(() => api().PickProjectDirectory());
        if (path) {
          directory = path;
          update();
        }
      });

      card.querySelectorAll('.filter-chip').forEach((chip) => {
        chip.addEventListener('click', () => {
          const p = chip.dataset.platform;
          if (selectedPlatforms.has(p)) {
            selectedPlatforms.delete(p);
            chip.classList.remove('selected');
          } else {
            selectedPlatforms.add(p);
            chip.classList.add('selected');
          }
        });
      });

      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(null));
      confirmBtn.addEventListener('click', () => {
        if (confirmBtn.disabled) return;
        close({
          directory,
          projectName,
          platforms: Array.from(selectedPlatforms)
        });
      });

      update();
      setTimeout(() => nameInput.focus(), 0);
    });
  }

  function showFontDialog(existing) {
    const scopeLabels = { android: '仅安卓', windows: '仅Windows', all: '全设置' };
    return showModal((card, close) => {
      let fontPath = null;
      let familyName = existing && existing.has_existing ? existing.font_family_name : '';
      let scope = existing && existing.has_existing ? existing.scope : 'all';
      const hasExisting = !!(existing && existing.has_existing);

      card.innerHTML = `
        <h2 class="modal-title">字体设置</h2>
        <div class="modal-content">
          ${hasExisting ? `
            <div class="info-box">
              <span class="info-icon">${svg('info_outline', 18)}</span>
              <span>已配置字体: ${escapeHtml(existing.font_family_name)}（${escapeHtml(scopeLabels[existing.scope] || '全设置')}）</span>
            </div>
          ` : ''}
          <div class="field-label">字体文件</div>
          <div class="pick-row">
            <div class="pick-value ${fontPath || hasExisting ? '' : 'muted'}" id="fontFileText">${fontPath ? escapeHtml(basename(fontPath)) : (hasExisting ? '使用已有字体' : '未选择')}</div>
            <button class="outlined-btn small" id="fontPickBtn">${svg('folder_open', 16)}<span>${hasExisting ? '更换' : '选择'}</span></button>
          </div>
          <div class="field-label spaced">字体名称 (family)</div>
          <input class="outlined-input plain" id="fontFamilyInput" type="text" placeholder="如: FangSong" autocomplete="off" />
          <div class="field-label spaced">应用范围</div>
          <div class="segmented" id="fontScopeSeg">
            <button data-scope="android">仅安卓</button>
            <button data-scope="windows">仅Windows</button>
            <button data-scope="all">全设置</button>
          </div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">取消</button>
          <button class="filled-btn" data-role="confirm">确定</button>
        </div>
      `;

      const fileText = card.querySelector('#fontFileText');
      const familyInput = card.querySelector('#fontFamilyInput');
      const confirmBtn = card.querySelector('[data-role="confirm"]');
      const segButtons = Array.from(card.querySelectorAll('#fontScopeSeg button'));

      const update = () => {
        fileText.textContent = fontPath ? basename(fontPath) : (hasExisting ? '使用已有字体' : '未选择');
        fileText.classList.toggle('muted', !(fontPath || hasExisting));
        segButtons.forEach((b) => b.classList.toggle('selected', b.dataset.scope === scope));
        const canConfirm = hasExisting ? familyName.length > 0 : (!!fontPath && familyName.length > 0);
        confirmBtn.disabled = !canConfirm;
      };

      familyInput.value = familyName;
      familyInput.addEventListener('input', () => {
        familyName = familyInput.value;
        update();
      });

      segButtons.forEach((b) => {
        b.addEventListener('click', () => {
          scope = b.dataset.scope;
          update();
        });
      });

      card.querySelector('#fontPickBtn').addEventListener('click', async () => {
        const path = await call(() => api().PickFontFile());
        if (!path) return;
        fontPath = path;
        if (familyName.length === 0) {
          const name = basename(path);
          const dot = name.lastIndexOf('.');
          const stem = dot >= 0 ? name.slice(0, dot) : name;
          familyName = stem;
          familyInput.value = stem;
        }
        update();
      });

      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(null));
      confirmBtn.addEventListener('click', () => {
        if (confirmBtn.disabled) return;
        close({
          fontPath: fontPath || '',
          fontFamilyName: familyName,
          scope
        });
      });

      update();
    });
  }

  function showIconDialog(existing) {
    const hasExisting = !!(existing && existing.has_existing);
    return showModal((card, close) => {
      let iconPath = null;
      let hasAndroid = !!state.has_android;
      let hasWindows = !!state.has_windows;
      const platformAndroid = !!state.has_android;
      const platformWindows = !!state.has_windows;

      card.innerHTML = `
        <h2 class="modal-title">图标设置</h2>
        <div class="modal-content">
          ${hasExisting ? `
            <div class="info-box">
              <span class="info-icon">${svg('info_outline', 18)}</span>
              <span>已配置图标: ${escapeHtml(existing.image_path || 'assets/icon.png')}（${existing.has_android ? 'Android ' : ''}${existing.has_windows ? 'Windows' : ''}）</span>
            </div>
          ` : ''}
          <div class="field-label">图标文件</div>
          <div class="pick-row">
            <div class="pick-value ${iconPath || hasExisting ? '' : 'muted'}" id="iconFileText">${iconPath ? escapeHtml(basename(iconPath)) : (hasExisting ? '使用已有图标' : '未选择')}</div>
            <button class="outlined-btn small" id="iconPickBtn">${svg('folder_open', 16)}<span>${hasExisting ? '更换' : '选择'}</span></button>
          </div>
          <div class="field-label spaced">目标平台</div>
          <div class="chip-wrap">
            ${platformAndroid ? `<button class="filter-chip" id="iconAndroidChip">Android</button>` : ''}
            ${platformWindows ? `<button class="filter-chip" id="iconWindowsChip">Windows</button>` : ''}
          </div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="cancel">取消</button>
          <button class="filled-btn" data-role="confirm">确定</button>
        </div>
      `;

      const fileText = card.querySelector('#iconFileText');
      const confirmBtn = card.querySelector('[data-role="confirm"]');
      const androidChip = card.querySelector('#iconAndroidChip');
      const windowsChip = card.querySelector('#iconWindowsChip');

      const update = () => {
        fileText.textContent = iconPath ? basename(iconPath) : (hasExisting ? '使用已有图标' : '未选择');
        fileText.classList.toggle('muted', !(iconPath || hasExisting));
        if (androidChip) androidChip.classList.toggle('selected', hasAndroid);
        if (windowsChip) windowsChip.classList.toggle('selected', hasWindows);
        let canConfirm;
        if (hasExisting && !iconPath) {
          canConfirm = hasAndroid || hasWindows;
        } else {
          canConfirm = !!iconPath && (hasAndroid || hasWindows);
        }
        confirmBtn.disabled = !canConfirm;
      };

      if (androidChip) {
        androidChip.addEventListener('click', () => {
          hasAndroid = !hasAndroid;
          update();
        });
      }
      if (windowsChip) {
        windowsChip.addEventListener('click', () => {
          hasWindows = !hasWindows;
          update();
        });
      }

      card.querySelector('#iconPickBtn').addEventListener('click', async () => {
        const path = await call(() => api().PickIconFile());
        if (!path) return;
        iconPath = path;
        update();
      });

      card.querySelector('[data-role="cancel"]').addEventListener('click', () => close(null));
      confirmBtn.addEventListener('click', () => {
        if (confirmBtn.disabled) return;
        close({
          iconPath: iconPath || '',
          hasAndroid,
          hasWindows
        });
      });

      update();
    });
  }

  function openConsoleWriter() {
    showModal((card, close) => {
      let processes = [];
      let selected = null;
      let loading = false;
      let isInputMode = true;
      let addEnter = true;
      let status = '';
      let closed = false;
      let sending = false;

      card.classList.add('console-writer-card');
      card.innerHTML = `
        <h2 class="modal-title">控制台写入</h2>
        <div class="modal-content cw-content">
          <div class="cw-targets">
            <div class="cw-targets-head">
              <span class="field-label">目标进程</span>
              <button class="text-btn small" id="cwRefresh">${svg('refresh', 16)}<span>刷新</span></button>
            </div>
            <div class="cw-list" id="cwList"></div>
          </div>
          <div class="divider"></div>
          <div class="cw-options">
            <span class="cw-mode-label">模式：</span>
            <div class="segmented" id="cwModeSeg">
              <button data-mode="input">输入模式</button>
              <button data-mode="display">显示模式</button>
            </div>
            <label class="checkbox-row">
              <input type="checkbox" id="cwAddEnter" checked />
              <span>自动加回车</span>
            </label>
          </div>
          <textarea class="outlined-input cw-textarea" id="cwText" rows="3" placeholder="输入要发送的文本..."></textarea>
          <div class="cw-status" id="cwStatus"></div>
        </div>
        <div class="modal-actions">
          <button class="text-btn" data-role="close">关闭</button>
          <button class="filled-btn" data-role="send">发送</button>
        </div>
      `;

      const listEl = card.querySelector('#cwList');
      const refreshBtn = card.querySelector('#cwRefresh');
      const modeButtons = Array.from(card.querySelectorAll('#cwModeSeg button'));
      const addEnterInput = card.querySelector('#cwAddEnter');
      const textInput = card.querySelector('#cwText');
      const statusEl = card.querySelector('#cwStatus');

      const renderStatus = () => {
        statusEl.textContent = status;
        statusEl.classList.toggle('success', status.includes('成功'));
        statusEl.classList.toggle('error', status.includes('失败'));
      };

      const renderList = () => {
        refreshBtn.disabled = loading;
        if (loading) {
          listEl.innerHTML = `<div class="cw-loading"><span class="spinner dark"></span></div>`;
          return;
        }
        if (processes.length === 0) {
          listEl.innerHTML = `<div class="cw-empty">没有找到进程</div>`;
          return;
        }
        listEl.innerHTML = processes.map((p, i) => `
          <button class="cw-process ${selected && selected.pid === p.pid ? 'selected' : ''}" data-index="${i}">
            <span class="cw-pid">${p.pid}</span>
            <span class="cw-name">${escapeHtml(p.name)}</span>
            <span class="cw-mem">${escapeHtml(p.mem)}</span>
          </button>
        `).join('');
        listEl.querySelectorAll('.cw-process').forEach((row) => {
          row.addEventListener('click', () => {
            const idx = Number(row.dataset.index);
            selected = processes[idx];
            renderList();
          });
        });
      };

      const refresh = async () => {
        loading = true;
        status = '扫描中...';
        renderList();
        renderStatus();
        const result = await call(() => api().FindProcesses());
        if (closed) return;
        loading = false;
        if (Array.isArray(result)) {
          processes = result;
          selected = null;
          status = `找到 ${processes.length} 个进程`;
        } else {
          processes = [];
          selected = null;
          status = '找到 0 个进程';
        }
        renderList();
        renderStatus();
      };

      const send = async () => {
        if (!selected) {
          status = '请先选择目标进程';
          renderStatus();
          return;
        }
        const text = textInput.value;
        if (!text) {
          status = '请输入要发送的文本';
          renderStatus();
          return;
        }
        if (sending) return;
        sending = true;
        status = `正在发送到 PID=${selected.pid}...`;
        renderStatus();
        const result = await call(() => api().SendToConsole(selected.pid, isInputMode ? 'input' : 'display', addEnter, text));
        if (closed) return;
        sending = false;
        if (result && result.ok) {
          status = `发送成功！PID=${selected.pid}`;
        } else {
          const errCode = result ? result.err : -1;
          let msg = `发送失败，错误码=${errCode}`;
          if (errCode === 5) msg += '（需要管理员权限）';
          if (errCode === 65) msg += '（请尝试输入模式）';
          status = msg;
        }
        renderStatus();
      };

      refreshBtn.addEventListener('click', () => {
        if (!loading) refresh();
      });
      modeButtons.forEach((btn) => {
        btn.addEventListener('click', () => {
          isInputMode = btn.dataset.mode === 'input';
          modeButtons.forEach((b) => b.classList.toggle('selected', b === btn));
        });
      });
      addEnterInput.addEventListener('change', () => {
        addEnter = addEnterInput.checked;
      });
      card.querySelector('[data-role="close"]').addEventListener('click', () => {
        closed = true;
        close(null);
      });
      card.querySelector('[data-role="send"]').addEventListener('click', send);

      modeButtons.forEach((b) => b.classList.toggle('selected', b.dataset.mode === 'input'));
      renderStatus();
      refresh();
    }, '');
  }

  // ------------------------------------------------------------------ 业务动作

  async function handleBuildAndroid() {
    await call(() => api().BuildAndroid());
  }

  async function handleBuildWindows() {
    await call(() => api().BuildWindows());
  }

  async function handleCreateProject() {
    if (state.running) {
      addLog('[警告] 有任务正在执行中，请等待完成');
      return;
    }
    const config = await showCreateProjectDialog();
    if (!config) {
      addLog('已取消创建项目');
      return;
    }
    await call(() => api().CreateProject(config.directory, config.projectName, config.platforms));
  }

  async function handleRunAndroid() {
    const result = await call(() => api().RunAndroid(''));
    if (!result) return;
    if (result.need_select && Array.isArray(result.devices) && result.devices.length > 0) {
      const deviceId = await showDevicePicker(result.devices);
      if (deviceId) {
        await call(() => api().RunAndroidDevice(deviceId));
      } else {
        await call(() => api().CancelRunAndroid());
      }
    }
  }

  async function handleRunWindows() {
    await call(() => api().RunWindows());
  }

  async function handleCreatePlatform(platform) {
    if (state.running) {
      addLog('[警告] 有任务正在执行中，请等待完成');
      return;
    }
    const exists = platform === 'android' ? state.has_android : state.has_windows;
    const platformLabel = platform === 'android' ? 'Android' : 'Windows';
    if (exists) {
      const confirmed = await showConfirm(
        '平台已存在',
        `检测到项目已包含 ${platformLabel} 平台文件。\n\n继续执行可能会覆盖现有配置，是否继续？`,
        '继续',
        '取消'
      );
      await call(() => api().CreatePlatform(platform, confirmed));
    } else {
      await call(() => api().CreatePlatform(platform, false));
    }
  }

  async function handleClean() {
    await call(() => api().FlutterClean());
  }

  async function handleUpgrade() {
    await call(() => api().FlutterPubUpgrade());
  }

  async function handleBumpBuild() {
    await call(() => api().BumpBuildNumber());
  }

  async function handleWindowTitle() {
    const current = await call(() => api().GetWindowTitle());
    if (!current) return;
    if (!current.ok) {
      addLog('[错误] 未找到 windows/runner/main.cpp 或无法解析当前标题');
      return;
    }
    const newTitle = await showTextDialog({
      title: '修改 Windows 窗口标题',
      currentLabel: '当前标题: ' + current.value,
      fieldLabel: '新标题',
      value: current.value
    });
    if (newTitle === null || newTitle === '') {
      addLog('已取消修改窗口标题');
      return;
    }
    await call(() => api().ApplyWindowTitle(newTitle));
  }

  async function handleApkLabel() {
    const current = await call(() => api().GetApkLabel());
    if (!current) return;
    if (!current.ok) {
      addLog('[错误] 无法读取 AndroidManifest.xml 中的 android:label');
      return;
    }
    const newLabel = await showTextDialog({
      title: '修改 APK 名称',
      currentLabel: '当前名称: ' + current.value,
      fieldLabel: '新名称',
      value: current.value,
      confirmEnabled: (v) => v.length > 0
    });
    if (newLabel === null || newLabel === '') {
      addLog('已取消修改 APK 名称');
      return;
    }
    await call(() => api().ApplyApkLabel(newLabel));
  }

  async function handleLauncherIcon() {
    if (!state.has_android && !state.has_windows) {
      addLog('[错误] 项目没有 Android 或 Windows 平台');
      return;
    }
    const existing = await call(() => api().GetIconConfig());
    if (!existing) return;
    const config = await showIconDialog(existing);
    if (!config) {
      addLog('已取消图标设置');
      return;
    }
    await call(() => api().ApplyIconConfig(config.iconPath, config.hasAndroid, config.hasWindows));
  }

  async function handleFontSetting() {
    const existing = await call(() => api().GetFontConfig());
    if (!existing) return;
    const config = await showFontDialog(existing);
    if (!config) {
      addLog('已取消字体设置');
      return;
    }
    await call(() => api().ApplyFontConfig(config.fontPath, config.fontFamilyName, config.scope));
  }

  async function handleGradleSource() {
    const current = await call(() => api().GetGradleUrl());
    if (!current) return;
    if (!current.ok) {
      addLog('[错误] 无法读取 gradle-wrapper.properties');
      return;
    }
    const newUrl = await showTextDialog({
      title: '修改 Gradle 源',
      currentLabel: '当前源: ' + current.value,
      fieldLabel: '新源链接',
      value: current.value,
      confirmEnabled: (v) => v.length > 0
    });
    if (newUrl === null || newUrl === '') {
      addLog('已取消换源');
      return;
    }
    await call(() => api().ApplyGradleUrl(newUrl));
  }

  async function handleKillAdb() {
    await call(() => api().KillAdb());
  }

  function dispatchAction(actionId) {
    switch (actionId) {
      case 'buildApk': return handleBuildAndroid();
      case 'buildWindows': return handleBuildWindows();
      case 'createProject': return handleCreateProject();
      case 'runAndroid': return handleRunAndroid();
      case 'runWindows': return handleRunWindows();
      case 'createAndroid': return handleCreatePlatform('android');
      case 'createWindows': return handleCreatePlatform('windows');
      case 'clean': return handleClean();
      case 'upgrade': return handleUpgrade();
      case 'bumpBuild': return handleBumpBuild();
      case 'windowTitle': return handleWindowTitle();
      case 'apkLabel': return handleApkLabel();
      case 'launcherIcon': return handleLauncherIcon();
      case 'fontSetting': return handleFontSetting();
      case 'gradleSource': return handleGradleSource();
      case 'consoleWriter': {
        if (state.running) {
          addLog('[警告] 有任务正在执行中，请等待完成');
          return;
        }
        openConsoleWriter();
        return;
      }
      case 'killAdb': return handleKillAdb();
      default: return undefined;
    }
  }

  // ------------------------------------------------------------------ 事件绑定与初始化

  function bindEvents() {
    $('pickPubspecBtn').addEventListener('click', async () => {
      const next = await call(() => api().PickPubspec());
      if (next) {
        state = next;
        renderState();
      }
    });

    $('stopBtn').addEventListener('click', async () => {
      await call(() => api().KillCurrentProcess());
    });

    $('copyBtn').addEventListener('click', copyAll);
    $('clearBtn').addEventListener('click', clearConsole);

    document.querySelector('.actions-panel').addEventListener('click', (e) => {
      const btn = e.target.closest('button.chip');
      if (!btn || btn.disabled) return;
      dispatchAction(btn.dataset.action);
    });
  }

  async function init() {
    renderSkeleton();
    bindEvents();

    if (window.runtime && window.runtime.EventsOn) {
      window.runtime.EventsOn('log:line', (line) => addLog(String(line)));
      window.runtime.EventsOn('console:clear', () => clearConsole());
      window.runtime.EventsOn('state:update', (next) => {
        if (next && typeof next === 'object') {
          state = next;
          renderState();
        }
      });
    }

    try {
      const initial = await api().GetState();
      if (initial) {
        state = initial;
        renderState();
      }
    } catch (err) {
      addLog('[EXCEPTION] ' + (err && err.message ? err.message : String(err)));
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
