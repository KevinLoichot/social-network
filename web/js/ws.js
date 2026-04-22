let socket = null;
let listeners = [];
let currentUserId = null;

export function setCurrentUserId(id) {
  currentUserId = id;
}

// In-memory list of currently connected users.
let onlineUsers = [];

// Tracks the last message time per user (userId -> Date).
let lastMessageTime = {};

// Tracks unread message counts per user (userId -> count).
let notifications = {};

// connectWS opens a WebSocket connection to the server.
export function connectWS() {
  socket = new WebSocket(`ws://${window.location.host}/ws`);

  // Fired when the connection is successfully established.
  socket.onopen = () => {
    console.log("connected to websocket");
  };

  // Fired when a message is received from the server.
  socket.onmessage = (event) => {
    const data = JSON.parse(event.data);

    if (data.type === 'user_list') {
      // Initial list of all online users sent on connect.
      onlineUsers = data.users;
      window.dispatchEvent(new CustomEvent('presence'));
    } else if (data.type === 'user_online') {
      // A new user connected — add if not already present.
      if (!onlineUsers.find(u => u.userId === data.user.userId)) {
        onlineUsers.push(data.user);
      }
      window.dispatchEvent(new CustomEvent('presence'));
    } else if (data.type === 'user_offline') {
      // A user disconnected — remove from the list.
      onlineUsers = onlineUsers.filter(u => u.userId !== data.user.userId);
      window.dispatchEvent(new CustomEvent('presence'));
    } else {
      if (data.senderId && data.senderId !== currentUserId) {
        lastMessageTime[data.senderId] = new Date(data.createdAt);
        notifications[data.senderId] = (notifications[data.senderId] || 0) + 1;
        window.dispatchEvent(new CustomEvent('presence'));
      }
      listeners.forEach(cb => cb(data));
    }
  };

  // Fired when the connection is closed.
  socket.onclose = () => {
    console.log("disconnected from WebSocket");
  };
}

export function sendMessage(receiverId, content) {
  socket.send(JSON.stringify({
    type: "message",
    receiverId,
    content
  }));
  lastMessageTime[receiverId] = new Date();
  window.dispatchEvent(new CustomEvent('presence'));
}

export function onMessage(callback) {
  listeners.push(callback);
}

export function clearNotification(userId) {
  delete notifications[userId];
  window.dispatchEvent(new CustomEvent('presence'));
}

// disconnectWS closes the WebSocket and resets all presence state.
export function disconnectWS() {
  if (socket) {
    socket.close();
    socket = null;
  }
  onlineUsers = [];
  lastMessageTime = {};
  notifications = {};
  currentUserId = null;
}

export { onlineUsers, lastMessageTime, notifications };
