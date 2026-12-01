/** 比对结果页：三栏联动 + 差异高亮 + 同步缩放滚动 + 忽略/筛选/导出（上游 §5 交互表）。
 *  前端不感知源格式：只消费页面图 + 文本 + 坐标 + 差异数据。 */
(function () {
  const $ = id => document.getElementById(id);
  const SCALE_MIN = 0.4, SCALE_MAX = 3;

  const state = {
    task: null, taskId: '', sync: true,
    curPage: { 1: 1, 2: 1 },
    scale: { 1: 1, 2: 1 },
    textMode: { 1: false, 2: false },
    activeDiff: null,
    topFilter: 'total', typeFilter: 'all',
  };

  const pageMain = { 1: $('pageMain1'), 2: $('pageMain2') };
  const pageList = { 1: $('pageList1'), 2: $('pageList2') };
  const STATUS_COLOR = { change: '#FFBD1A', delete: '#EF6463', insert: '#1BCDCA' };

  // ---------- 数据 ----------
  const taskId = new URLSearchParams(location.search).get('task_id');
  if (!taskId) { location.href = '/'; return; }
  state.taskId = taskId;

  function pages(side) { return side === 1 ? state.task.page_list1 : state.task.page_list2; }
  function pageCount(side) { return pages(side).length; }
  function findDiff(i) { return state.task.diff_list.find(d => d.index === i); }

  load();

  async function load() {
    try {
      state.task = await apiFetch('/compare/tasks/' + taskId);
      const rb = state.task.rendered_by || {};
      if (Object.values(rb).some(v => v === 'simple_layout')) {
        const bar = $('noticeBar');
        bar.textContent = 'Word 文档使用简易渲染，如需真实版式请安装 Microsoft Word 或 LibreOffice';
        bar.classList.add('show');
      }
      $('simBadge').textContent = '比对相似度： ' + (state.task.similarity * 100).toFixed(2) + '%';
      $('name1').textContent = state.task.standard_name;
      $('name2').textContent = state.task.compare_name;
      $('name1').title = state.task.standard_name;
      $('name2').title = state.task.compare_name;
      if (!state.task.apply_stamp) $('tabStamp').style.display = 'none';
      renderDoc(1); renderDoc(2);
      renderThumbs();
      updateCounts(); renderDiffList();
      bindEvents();
      hideLoading();
    } catch (e) {
      $('loadingMask').style.display = 'none';
      document.body.innerHTML =
        '<div style="padding:60px;text-align:center;color:#3A415C;font-size:14px">' +
        (e.message || '加载失败') + '</div>';
    }
  }

  function hideLoading() {
    const imgs = [...document.querySelectorAll('.page-list img')].slice(0, 2);
    Promise.all(imgs.map(img => img.complete ? Promise.resolve()
      : new Promise(r => { img.onload = img.onerror = r; })))
      .then(() => { $('loadingMask').style.display = 'none'; });
    setTimeout(() => { $('loadingMask').style.display = 'none'; }, 6000);
  }

  // ---------- 渲染：文档区 ----------
  function renderDoc(side) {
    const list = pageList[side];
    list.innerHTML = '';
    pages(side).forEach(p => {
      const item = document.createElement('div');
      item.className = 'page-item';
      item.dataset.page = p.index;
      const inner = document.createElement('div');
      inner.className = 'page-inner';
      const img = document.createElement('img');
      img.src = p.url; img.draggable = false; img.alt = '';
      inner.appendChild(img);
      (p.diff_list || []).forEach(mk => (mk.pos || []).forEach(box => {
        const [x0, y0, x1, y1] = box;
        const el = document.createElement('div');
        el.className = 'mark-item';
        el.dataset.status = mk.status;
        el.dataset.diffIndex = mk.pi;
        el.style.left = (x0 / p.page_width * 100) + '%';
        el.style.top = (y0 / p.page_height * 100) + '%';
        el.style.width = ((x1 - x0) / p.page_width * 100) + '%';
        el.style.height = ((y1 - y0) / p.page_height * 100) + '%';
        el.title = '#' + mk.pi + ' : ' + (mk.text || '').slice(0, 60);
        el.addEventListener('click', e => { e.stopPropagation(); activateDiff(mk.pi); });
        inner.appendChild(el);
      }));
      item.appendChild(inner);
      const tv = document.createElement('div');
      tv.className = 'text-view';
      tv.textContent = p.text || '';
      item.appendChild(tv);
      list.appendChild(item);
    });
    applyScale(side, false);
    updateIndicator(side);
  }

  // ---------- 渲染：缩略图 ----------
  function renderThumbs() {
    const wrap = $('thumbList');
    wrap.innerHTML = '';
    const n = Math.max(pageCount(1), pageCount(2));
    for (let i = 1; i <= n; i++) {
      const p = pages(1)[i - 1] || pages(2)[i - 1];
      const cnt = state.task.diff_list
        .filter(d => !d.ignored && (d.page1 === i || d.page2 === i)).length;
      const item = document.createElement('div');
      item.className = 'thumb-item' + (cnt ? ' has-diff' : '');
      item.dataset.page = i;
      item.innerHTML = '<div class="thumb-box"><img src="' + p.url + '" draggable="false"></div>' +
        '<div class="page-badge">' + i + '</div>' +
        '<div class="diff-dot" title="本页共' + cnt + '处差异"></div>';
      item.addEventListener('click', () => { gotoPage(1, i); gotoPage(2, i); });
      wrap.appendChild(item);
    }
    highlightThumb();
  }

  function highlightThumb() {
    document.querySelectorAll('.thumb-item').forEach(el =>
      el.classList.toggle('active', +el.dataset.page === state.curPage[1]));
  }

  // ---------- 翻页 ----------
  function gotoPage(side, n, follow = true) {
    const count = pageCount(side);
    if (n < 1 || n > count) {
      toast((side === 1 ? '标准文档' : '比对文档') + '最大页码为' + count);
      $('pageInput' + side).value = state.curPage[side];
      return;
    }
    state.curPage[side] = n;
    const item = pageList[side].querySelector('.page-item[data-page="' + n + '"]');
    if (item) pageMain[side].scrollTop = item.offsetTop;
    updateIndicator(side);
    highlightThumb();
    if (follow && state.sync) {
      const other = side === 1 ? 2 : 1;
      gotoPage(other, Math.min(n, pageCount(other)), false);
    }
  }

  function updateIndicator(side) {
    $('pageInput' + side).value = state.curPage[side];
    $('total' + side).textContent = '/ ' + pageCount(side);
    $('prev' + side).disabled = state.curPage[side] <= 1;
    $('next' + side).disabled = state.curPage[side] >= pageCount(side);
  }

  // ---------- 缩放 ----------
  function applyScale(side, syncOther = true) {
    pageList[side].style.maxWidth = 'none';
    pageList[side].style.width = Math.round(352 * state.scale[side]) + 'px';
    $('zoomOut' + side).disabled = state.scale[side] <= SCALE_MIN;
    $('zoomIn' + side).disabled = state.scale[side] >= SCALE_MAX;
    if (syncOther && state.sync) {
      const other = side === 1 ? 2 : 1;
      state.scale[other] = state.scale[side];
      applyScale(other, false);
    }
    clearLink();
  }

  function setScale(side, s) {
    state.scale[side] = Math.min(SCALE_MAX, Math.max(SCALE_MIN, Math.round(s * 10) / 10));
    applyScale(side);
  }

  // ---------- 差异列表 ----------
  function visibleDiffs() {
    const ds = state.task.diff_list;
    if (state.topFilter === 'ignored') return ds.filter(d => d.ignored);
    let out = ds.filter(d => !d.ignored);
    if (state.typeFilter !== 'all') out = out.filter(d => d.status === state.typeFilter);
    return out;
  }

  function renderDiffList() {
    const list = $('diffList');
    list.innerHTML = '';
    const ds = visibleDiffs();
    if (!ds.length) { list.innerHTML = '<div class="diff-empty">暂无差异</div>'; return; }
    ds.forEach(d => {
      const item = document.createElement('div');
      item.className = 'diff-item' + (d.ignored ? ' ignored' : '') +
        (state.activeDiff === d.index ? ' active' : '');
      item.dataset.index = d.index;
      item.dataset.status = d.status;
      const opLabel = d.ignored ? '取消忽略' : '忽略';
      item.innerHTML =
        '<div class="diff-nth"><span class="dot"></span>' +
        '<span class="status-text">' + d.status_text + '</span>' +
        '<a class="op-link">' + opLabel + '</a></div>' +
        '<div class="std-text"><span class="name">标准：</span>' +
        '<span class="txt" data-full="' + escAttr(d.text1) + '">' + escHtml(d.text1) + '</span></div>' +
        '<div class="com-text"><span class="name">比对：</span>' +
        '<span class="txt" data-full="' + escAttr(d.text2) + '">' + escHtml(d.text2) + '</span></div>';
      item.querySelector('.op-link').addEventListener('click', e => {
        e.stopPropagation(); toggleIgnore(d);
      });
      item.querySelectorAll('.txt').forEach(txt => {
        if ((txt.dataset.full || '').length > 90) bindTip(txt);
      });
      item.addEventListener('click', () => activateDiff(d.index));
      list.appendChild(item);
    });
    const card = list.querySelector('[data-index="' + state.activeDiff + '"]');
    if (card) card.scrollIntoView({ block: 'nearest' });
  }

  function escHtml(s) {
    return String(s == null ? '' : s).replace(/[&<>"]/g,
      c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  }
  function escAttr(s) { return escHtml(s); }

  // ---------- 差异激活联动 ----------
  function activateDiff(index) {
    state.activeDiff = index;
    const d = findDiff(index);
    document.querySelectorAll('.mark-item').forEach(el => {
      el.classList.toggle('active', +el.dataset.diffIndex === index);
    });
    renderDiffList();
    [1, 2].forEach(side => scrollToDiff(side, d));
    drawLink(d);
  }

  function scrollToDiff(side, d) {
    const pageNo = side === 1 ? d.page1 : d.page2;
    if (!pageNo) return;
    state.curPage[side] = Math.min(pageNo, pageCount(side));
    const item = pageList[side].querySelector('.page-item[data-page="' + pageNo + '"]');
    if (!item) { updateIndicator(side); return; }
    const inner = item.querySelector('.page-inner');
    const mark = item.querySelector('.mark-item[data-diff-index="' + d.index + '"]');
    const y = mark ? inner.offsetTop + mark.offsetTop : item.offsetTop;
    pageMain[side].scrollTop = y - pageMain[side].clientHeight / 2 + (mark ? mark.offsetHeight / 2 : 0);
    updateIndicator(side);
  }

  function getMarkRect(side, d) {
    const pageNo = side === 1 ? d.page1 : d.page2;
    const item = pageList[side].querySelector('.page-item[data-page="' + pageNo + '"]');
    const mark = item && item.querySelector('.mark-item[data-diff-index="' + d.index + '"]');
    return mark ? mark.getBoundingClientRect() : null;
  }

  function drawLink(d) {
    const svg = $('link-svg');
    svg.innerHTML = '';
    const r1 = getMarkRect(1, d), r2 = getMarkRect(2, d);
    if (!r1 || !r2) return;
    const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
    line.setAttribute('x1', r1.right); line.setAttribute('y1', r1.top + r1.height / 2);
    line.setAttribute('x2', r2.left); line.setAttribute('y2', r2.top + r2.height / 2);
    line.setAttribute('stroke', STATUS_COLOR[d.status]);
    line.setAttribute('stroke-dasharray', '4 3');
    svg.appendChild(line);
  }

  function clearLink() { $('link-svg').innerHTML = ''; }

  // ---------- 忽略 ----------
  async function toggleIgnore(d) {
    try {
      const res = await apiFetch(
        '/compare/tasks/' + state.taskId + '/diffs/' + d.index + '/ignore',
        { method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ ignored: d.ignored ? 0 : 1 }) });
      d.ignored = res.diff.ignored;
      state.task.counts = res.counts;
      updateCounts(); renderThumbs(); renderDiffList(); refreshMarksVisibility();
    } catch (e) { toast(e.message); }
  }

  function refreshMarksVisibility() {
    document.querySelectorAll('.mark-item').forEach(el => {
      const d = findDiff(+el.dataset.diffIndex);
      el.classList.toggle('hidden', !!(d && d.ignored));
    });
  }

  // ---------- 计数 ----------
  function updateCounts() {
    const c = state.task.counts;
    $('cTotal').textContent = c.total;
    $('cStamp').textContent = c.stamp;
    $('cIgnored').textContent = c.ignored;
    const tt = { all: c.total, change: c.change, delete: c.delete, insert: c.insert };
    document.querySelectorAll('#typeTabs .tt').forEach(el => {
      el.textContent = { all: '全部', change: '修改', delete: '删除', insert: '增加' }[el.dataset.t] +
        '(' + tt[el.dataset.t] + ')';
    });
  }

  // ---------- 事件绑定 ----------
  function bindEvents() {
    $('syncCheck').addEventListener('change', e => {
      state.sync = e.target.checked;
      if (state.sync) { setScale(1, state.scale[1]); gotoPage(2, state.curPage[1]); }
    });

    [1, 2].forEach(side => {
      $('prev' + side).addEventListener('click', () => gotoPage(side, state.curPage[side] - 1));
      $('next' + side).addEventListener('click', () => gotoPage(side, state.curPage[side] + 1));
      const input = $('pageInput' + side);
      input.addEventListener('keydown', e => { if (e.key === 'Enter') input.blur(); });
      input.addEventListener('change', () => {
        const n = parseInt(input.value, 10);
        if (isNaN(n)) { input.value = state.curPage[side]; return; }
        gotoPage(side, n);
      });
      $('zoomOut' + side).addEventListener('click', () => setScale(side, state.scale[side] - 0.1));
      $('zoomIn' + side).addEventListener('click', () => setScale(side, state.scale[side] + 0.1));
      $('zoomReset' + side).addEventListener('click', () => setScale(side, 1));

      pageMain[side].addEventListener('wheel', e => {
        if (!e.altKey) return;
        e.preventDefault();
        setScale(side, state.scale[side] + (e.deltaY < 0 ? 0.1 : -0.1));
      }, { passive: false });

      pageMain[side].addEventListener('scroll', () => { clearLink(); updateCurFromScroll(side); });
    });

    // 滚动同步
    let syncing = false;
    [1, 2].forEach(side => pageMain[side].addEventListener('scroll', () => {
      if (!state.sync || syncing) return;
      syncing = true;
      const other = side === 1 ? 2 : 1;
      pageMain[other].scrollTop = pageMain[side].scrollTop;
      pageMain[other].scrollLeft = pageMain[side].scrollLeft;
      syncing = false;
    }));

    // 纯文本切换
    document.querySelectorAll('.plain-link').forEach(btn =>
      btn.addEventListener('click', () => {
        const side = +btn.dataset.side;
        state.textMode[side] = !state.textMode[side];
        pageMain[side].classList.toggle('text-mode', state.textMode[side]);
        if (state.sync) {
          const other = side === 1 ? 2 : 1;
          state.textMode[other] = state.textMode[side];
          pageMain[other].classList.toggle('text-mode', state.textMode[side]);
        }
      }));

    // 顶部三类 + 四类筛选
    $('topTabs').addEventListener('click', e => {
      const tab = e.target.closest('.tab');
      if (!tab || tab.id === 'tabStamp') return;
      document.querySelectorAll('#topTabs .tab').forEach(t => t.classList.remove('active'));
      tab.classList.add('active');
      state.topFilter = tab.dataset.f;
      renderDiffList();
    });
    $('typeTabs').addEventListener('click', e => {
      const tab = e.target.closest('.tt');
      if (!tab) return;
      document.querySelectorAll('#typeTabs .tt').forEach(t => t.classList.remove('active'));
      tab.classList.add('active');
      state.typeFilter = tab.dataset.t;
      renderDiffList();
    });

    // 导出
    $('btnExport').addEventListener('click', () => $('exportModal').classList.add('show'));
    $('btnExportCancel').addEventListener('click', () => $('exportModal').classList.remove('show'));
    $('btnExportOk').addEventListener('click', () => {
      const fmt = document.querySelector('input[name=fmt]:checked').value;
      $('exportModal').classList.remove('show');
      window.location.href = API_BASE + '/compare/tasks/' + state.taskId + '/export?format=' + fmt;
    });

    // 键盘 ↑/↓ 切换可见差异
    document.addEventListener('keydown', e => {
      const tag = (document.activeElement || {}).tagName;
      if (['INPUT', 'TEXTAREA', 'SELECT'].includes(tag)) return;
      if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
      e.preventDefault();
      const ds = visibleDiffs();
      if (!ds.length) return;
      let i = ds.findIndex(d => d.index === state.activeDiff);
      i = e.key === 'ArrowDown' ? Math.min(ds.length - 1, i + 1) : (i <= 0 ? 0 : i - 1);
      activateDiff(ds[i].index);
    });

    window.addEventListener('resize', clearLink);
  }

  function updateCurFromScroll(side) {
    const items = pageList[side].querySelectorAll('.page-item');
    let cur = 1;
    items.forEach(item => { if (item.offsetTop <= pageMain[side].scrollTop + 40) cur = +item.dataset.page; });
    state.curPage[side] = cur;
    updateIndicator(side);
    if (side === 1) highlightThumb();
  }

  // ---------- 轻提示 / 深色 tooltip ----------
  function toast(msg) {
    const t = $('darkTip');
    t.textContent = msg; t.style.display = 'block';
    clearTimeout(t._h); t._h = setTimeout(() => { t.style.display = 'none'; }, 1800);
    const r = document.activeElement ? document.activeElement.getBoundingClientRect() : null;
    t.style.left = r ? Math.max(10, r.left) + 'px' : '40%';
    t.style.top = r ? (r.bottom + 6) + 'px' : '40%';
  }

  function bindTip(el) {
    el.addEventListener('mouseenter', () => {
      const t = $('darkTip');
      t.textContent = el.dataset.full;
      t.style.display = 'block';
      const r = el.getBoundingClientRect();
      t.style.left = Math.min(window.innerWidth - 380, r.left) + 'px';
      t.style.top = Math.min(window.innerHeight - 120, r.bottom + 6) + 'px';
    });
    el.addEventListener('mouseleave', () => { $('darkTip').style.display = 'none'; });
  }
})();
