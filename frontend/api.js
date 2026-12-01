/** API 封装：baseURL /api/contracts/v1，token 头取自 localStorage.doc_compare_token（§5.1）。 */
const API_BASE = '/api/contracts/v1';

async function apiFetch(path, opts = {}) {
  const headers = Object.assign({}, opts.headers || {});
  const token = localStorage.getItem('doc_compare_token');
  if (token) headers['token'] = token;
  const res = await fetch(API_BASE + path, Object.assign({}, opts, { headers: headers }));
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.message || ('请求失败（' + res.status + '）'));
    err.code = data.code || 'UNKNOWN';
    throw err;
  }
  return data;
}
