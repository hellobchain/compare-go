/** 上传页：选择/拖拽文件 → 创建任务 → 跳转结果页；样例一键创建（§8.2）。 */
(function () {
  const slot1 = document.getElementById('slot1');
  const slot2 = document.getElementById('slot2');
  const file1 = document.getElementById('file1');
  const file2 = document.getElementById('file2');
  const btnStart = document.getElementById('btnStart');
  const btnSample = document.getElementById('btnSample');
  const sampleSelect = document.getElementById('sampleSelect');
  const errTip = document.getElementById('errTip');
  const mask = document.getElementById('loadingMask');

  function showError(msg) {
    errTip.textContent = msg;
    errTip.classList.add('show');
  }
  function hideError() { errTip.classList.remove('show'); }
  function showLoading(show) { mask.style.display = show ? 'flex' : 'none'; }

  function bindSlot(slot, input) {
    slot.addEventListener('click', () => input.click());
    input.addEventListener('change', () => {
      const f = input.files[0];
      slot.classList.toggle('has-file', !!f);
      slot.querySelector('.file-name').textContent = f ? f.name : '';
      hideError();
      refreshStart();
    });
    ['dragover', 'dragleave', 'drop'].forEach(ev =>
      slot.addEventListener(ev, e => {
        e.preventDefault();
        if (ev === 'dragover') slot.classList.add('dragover');
        else slot.classList.remove('dragover');
        if (ev === 'drop') {
          if (e.dataTransfer.files.length) {
            input.files = e.dataTransfer.files;
            input.dispatchEvent(new Event('change'));
          }
        }
      }));
  }
  bindSlot(slot1, file1);
  bindSlot(slot2, file2);

  function refreshStart() {
    btnStart.disabled = !(file1.files[0] && file2.files[0]);
  }

  btnStart.addEventListener('click', async () => {
    hideError();
    showLoading(true);
    try {
      const fd = new FormData();
      fd.append('standard_file', file1.files[0]);
      fd.append('compare_file', file2.files[0]);
      const res = await apiFetch('/compare/tasks', { method: 'POST', body: fd });
      sessionStorage.setItem('task_created', JSON.stringify(res));
      location.href = '/robot/contract?task_id=' + res.task_id;
    } catch (e) {
      showLoading(false);
      showError(e.message);
    }
  });

  // 样例下拉
  apiFetch('/samples').then(list => {
    list.forEach(s => {
      const opt = document.createElement('option');
      opt.value = s.kind;
      opt.textContent = s.label;
      sampleSelect.appendChild(opt);
    });
    sampleSelect.addEventListener('change', () => {
      btnSample.disabled = !sampleSelect.value;
    });
  }).catch(e => showError(e.message));

  btnSample.addEventListener('click', async () => {
    if (!sampleSelect.value) return;
    hideError();
    showLoading(true);
    try {
      const res = await apiFetch('/samples/create?kind=' + sampleSelect.value, { method: 'POST' });
      sessionStorage.setItem('task_created', JSON.stringify(res));
      location.href = '/robot/contract?task_id=' + res.task_id;
    } catch (e) {
      showLoading(false);
      showError(e.message);
    }
  });
})();
