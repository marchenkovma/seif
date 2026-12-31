// Часть страницы настройки, своя у варианта с seif.exe: база в файле
// рядом с программой, создать новую можно, только если файла ещё нет.
import { t } from './i18n.js';
import { call } from './backend.js';

const $ = (id) => document.getElementById(id);

export function init() {}
export async function beforeCreate() {}

export async function refresh() {
  const r = await call({ op: 'status' });
  $('current').textContent = r.noVault
    ? t('Базы ещё нет. Она появится здесь: {0}', r.path)
    : t('База: {0}. Предыдущая версия лежит рядом, в файле с окончанием .bak.', r.path);
  $('create-section').hidden = !r.noVault && !$('create-status').textContent;
}
