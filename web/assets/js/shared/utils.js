/* shared/utils.js - Shared utilities (FSD: shared layer) */
var SIDEBAR_COLLAPSED_KEY = 'isSidebarCollapsed';

function formatTimestamp(ts) {
  if (!ts || ts === '0') return '—';
  var d = new Date(parseInt(ts));
  return d.toLocaleString('ru-RU');
}

function formatRelativeTime(ts) {
  if (!ts || ts === '0') return 'никогда';
  var now = Date.now();
  var diff = now - parseInt(ts);
  var minutes = Math.floor(diff / 60000);
  var hours = Math.floor(diff / 3600000);
  var days = Math.floor(diff / 86400000);
  if (minutes < 1) return 'только что';
  if (minutes < 60) return minutes + ' мин. назад';
  if (hours < 24) return hours + ' ч. назад';
  return days + ' дн. назад';
}

function formatInterval(minutes) {
  if (!minutes) return '—';
  var m = parseInt(minutes);
  if (m < 60) return m + ' мин.';
  if (m < 1440) return Math.floor(m / 60) + ' ч.';
  return Math.floor(m / 1440) + ' дн.';
}
