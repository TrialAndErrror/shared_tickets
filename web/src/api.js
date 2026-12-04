// Who is acting, for the ticket history. Same localStorage key App.vue writes.
function who() {
  try { return localStorage.getItem('st.name') || '' } catch { return '' }
}

async function req(method, path, body) {
  const headers = { 'X-User': encodeURIComponent(who()) }
  if (body) headers['Content-Type'] = 'application/json'
  const res = await fetch('/api' + path, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || res.statusText)
  return res.status === 204 ? null : res.json()
}

export const api = {
  list: () => req('GET', '/tickets'),
  create: (t) => req('POST', '/tickets', t),
  update: (id, patch) => req('PUT', `/tickets/${id}`, patch),
  remove: (id) => req('DELETE', `/tickets/${id}`),
  addPart: (id, p) => req('POST', `/tickets/${id}/parts`, p),
  patchPart: (id, pid, patch) => req('PATCH', `/tickets/${id}/parts/${pid}`, patch),
  removePart: (id, pid) => req('DELETE', `/tickets/${id}/parts/${pid}`),
}
