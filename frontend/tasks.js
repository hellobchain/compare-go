/** 任务列表：拉取 /api/contracts/v1/tasks 并渲染为法务文档风卡片。 */
(function () {
  const listEl = document.getElementById('taskList');
  const emptyEl = document.getElementById('emptyTip');
  const countEl = document.getElementById('taskCount');

  // 差异计数徽章文案：修改 / 删除 / 增加
  const statusText = { change: '修改', delete: '删除', insert: '增加' };
  // 渲染引擎徽章
  const engineText = {
    pypdfium2: 'PyPDFium', word: 'Word', libreoffice: 'LibreOffice', easy: '简易',
    pdf_native: 'PDF原生'
  };

  function fmtTime(ms) {
    if (!ms) return '--';
    const d = new Date(ms);
    const pad = n => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
  }

  function percent(v) {
    if (typeof v !== 'number' || !isFinite(v)) return '--';
    return (v * 100).toFixed(1) + '%';
  }

  function engineOf(renderedBy) {
    if (!renderedBy || typeof renderedBy !== 'object') return '';
    const vals = Object.values(renderedBy);
    if (!vals.length) return '';
    return engineText[vals[0]] || String(vals[0]);
  }

  function card(task) {
    const counts = task.counts || {};
    const badges = ['change', 'delete', 'insert']
      .filter(k => counts[k] > 0)
      .map(k => `<span class="diff-badge diff-${k}">${statusText[k]} ${counts[k]}</span>`)
      .join('');
    const engine = engineOf(task.rendered_by);

    return `<article class="task-card" data-id="${task.task_id}">
      <div class="tc-main">
        <div class="tc-files">
          <div class="tc-file">
            <span class="tc-tag tc-tag-standard">标准</span>
            <span class="tc-name">${task.standard_name || '—'}</span>
          </div>
          <div class="tc-vs">↔</div>
          <div class="tc-file">
            <span class="tc-tag tc-tag-compare">比对</span>
            <span class="tc-name">${task.compare_name || '—'}</span>
          </div>
        </div>
        <div class="tc-meta">
          <span class="tc-time">${fmtTime(task.created_at)}</span>
          ${engine ? `<span class="tc-engine">${engine}</span>` : ''}
        </div>
      </div>
      <div class="tc-aside">
        <div class="tc-badges">${badges}</div>
        <div class="tc-sim">
          <span class="tc-sim-num">${percent(task.similarity)}</span>
          <span class="tc-sim-label">相似度</span>
        </div>
        <a class="btn-primary tc-open" href="/robot/contract?task_id=${task.task_id}">查看</a>
      </div>
    </article>`;
  }

  async function load() {
    try {
      const list = await apiFetch('/tasks');
      if (!list || !list.length) {
        listEl.style.display = 'none';
        emptyEl.style.display = '';
        countEl.textContent = '共 0 个任务';
        return;
      }
      emptyEl.style.display = 'none';
      listEl.style.display = '';
      listEl.innerHTML = list.map(card).join('');
      countEl.textContent = '共 ' + list.length + ' 个任务';
    } catch (e) {
      emptyEl.style.display = '';
      listEl.style.display = 'none';
      countEl.textContent = '加载失败';
      emptyEl.querySelector('.empty-title').textContent = '任务加载失败';
      emptyEl.querySelector('.empty-sub').textContent = e.message || '请稍后重试';
    }
  }

  load();
})();