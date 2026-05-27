import { onlineUsers, lastMessageTime, notifications } from './ws.js';
import { openChat } from './views/chat_view.js';
import { getUsers, getConversationSummaries } from './api.js';

let allUsers = [];

export async function initSidebar() {
  allUsers = await getUsers();

  const summaries = await getConversationSummaries();
  if (summaries) {
    summaries.forEach(s => {
      lastMessageTime[s.otherUserId] = new Date(s.lastMessageAt);
      if (s.unreadCount > 0) {
        notifications[s.otherUserId] = s.unreadCount;
      }
    });
  }

  renderSidebar();
}

// clearSidebar resets the users list and empties the sidebar HTML.
export function clearSidebar() {
  allUsers = [];
  const sidebar = document.getElementById('sidebar');
  if (sidebar) sidebar.innerHTML = '';
}

// renderSidebar updates the sidebar with all users and their online/offline status, sorted by last message then alphabetically.
export function renderSidebar() {
  const sidebar = document.getElementById('sidebar');

  const onlineIds = new Set(onlineUsers.map(u => u.userId));

  const sorted = [...allUsers].sort((a, b) => {
    const tA = lastMessageTime[a.id] || 0;
    const tB = lastMessageTime[b.id] || 0;
    if (tB !== tA) return tB - tA;
    return a.userName.localeCompare(b.userName);
  });

  const onlineCount = sorted.filter(u => onlineIds.has(u.id)).length;

  sidebar.innerHTML = `
    <div class="sidebar-title">Online (${onlineCount})</div>
    <ul class="sidebar-users">
      ${sorted.map(u => {
        const isOnline = onlineIds.has(u.id);
        const count = notifications[u.id];
        return `
          <li class="sidebar-user ${isOnline ? '' : 'offline'}" data-id="${u.id}" data-username="${u.userName}">
            <span class="${isOnline ? 'online-dot' : 'offline-dot'}"></span>
            ${u.userName}
            ${count ? `<span class="notif-badge">${count}</span>` : ''}
          </li>
        `;
      }).join('')}
    </ul>
  `;

  sidebar.querySelectorAll('.sidebar-user').forEach(li => {
    li.addEventListener('click', () => {
      openChat(parseInt(li.dataset.id), li.dataset.username);
    });
  });
}
