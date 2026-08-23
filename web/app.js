let lastGrant = null;

async function j(url, opts) {
  const r = await fetch(url, opts);
  if (!r.ok) throw new Error(await r.text());
  return r.json();
}

async function refreshHealth() {
  const h = await j('/api/health');
  const s = await j('/api/stats');
  document.getElementById('health').textContent =
    `健康=${h.ok} 资源=${h.resources} 持有=${h.held} 全局序=${h.global_seq} 续期=${s.renewals}`;
}

async function refreshLocks() {
  const rows = await j('/api/locks');
  document.getElementById('locks').textContent = JSON.stringify(rows, null, 2);
}

document.getElementById('refresh').onclick = async () => {
  await refreshHealth();
  await refreshLocks();
};

document.getElementById('acquire').onclick = async () => {
  const resource = document.getElementById('resource').value;
  const holder = document.getElementById('holder').value;
  const out = await j('/api/acquire', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ resource, holder, ttl_sec: 60 })
  });
  lastGrant = out;
  document.getElementById('acquire-out').textContent = JSON.stringify(out, null, 2);
  await refreshHealth();
  await refreshLocks();
};

document.getElementById('renew').onclick = async () => {
  if (!lastGrant) { alert('请先加锁'); return; }
  const out = await j('/api/renew', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      resource: lastGrant.resource,
      holder: lastGrant.holder_id,
      token: lastGrant.token,
      ttl_sec: 60
    })
  });
  lastGrant = out;
  document.getElementById('renew-out').textContent = JSON.stringify(out, null, 2);
  await refreshHealth();
};

document.getElementById('release').onclick = async () => {
  if (!lastGrant) { alert('请先加锁'); return; }
  const out = await j('/api/release', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      resource: lastGrant.resource,
      holder: lastGrant.holder_id,
      token: lastGrant.token
    })
  });
  document.getElementById('release-out').textContent = JSON.stringify(out, null, 2);
  lastGrant = null;
  await refreshHealth();
  await refreshLocks();
};

refreshHealth();
refreshLocks();
