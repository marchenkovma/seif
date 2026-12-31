// pattern — адрес сайта в виде, в котором Chrome выдаёт к нему доступ.
export function pattern(address) {
  if (!/^https?:/.test(address ?? '')) return null;
  const u = new URL(address);
  return `${u.protocol}//${u.hostname}:${u.port || (u.protocol === 'https:' ? 443 : 80)}/*`;
}

// matches — записи открытой базы, которые подходят к адресу.
export const matches = async (call, tabUrl) => ((await call({ op: 'list', tabUrl })).items ?? []).filter((it) => it.match);
