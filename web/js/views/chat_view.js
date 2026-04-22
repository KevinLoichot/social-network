import { getMessages, markConversationAsRead } from "../api.js";
import { onMessage, sendMessage, clearNotification } from "../ws.js";

const openPanels = new Map();
let wsReady = false;

/*MARK: openChat
	opens a floating chat panel for the given user,
	or brings it to front if already open*/
export function openChat(userId, username) {
    clearNotification(userId);
    markConversationAsRead(userId);

    if (openPanels.has(userId)) {
        openPanels.get(userId).element.style.zIndex = 300;
        return;
    }

    const state = { offset: 0, loading: false, lastCall: 0 };

    const panel = document.createElement('div');
    panel.className = 'chat-panel';
    panel.dataset.userId = userId;
    document.body.appendChild(panel);

    state.element = panel;
    openPanels.set(userId, state);

    panel.innerHTML = `
        <div class="chat-header">
            <span>${username}</span>
            <button class="chat-close">×</button>
        </div>
        <div class="chat-messages"></div>
        <div class="chat-input-area">
            <input class="chat-input" placeholder="Type a message..." />
            <button class="chat-send">Send</button>
        </div>
    `;

    positionPanels();

    panel.querySelector('.chat-close').addEventListener('click', () => {
        panel.remove();
        openPanels.delete(userId);
        positionPanels();
    });

    panel.querySelector('.chat-messages').addEventListener('scroll', (e) => {
        handleScroll(e, userId, state);
    });

    setupInput(panel, userId);

    if (!wsReady) {
        setupWS();
        wsReady = true;
    }

    loadMessages(userId, state);
}

/*MARK: closeAllPanels
	removes all open chat panels — called on logout*/
export function closeAllPanels() {
    openPanels.forEach((state) => state.element.remove());
    openPanels.clear();
}

function positionPanels() {
    let i = 0;
    openPanels.forEach((state) => {
        state.element.style.right = `${210 + i * 340}px`;
        i++;
    });
}

/*MARK: loadMessages
	fetches the initial 10 messages and renders them*/
async function loadMessages(userId, state) {
    const messages = await getMessages(userId, 0);
    if (!messages) return;

    const container = state.element.querySelector('.chat-messages');
    if (!container) return;

    container.innerHTML = "";
    messages.reverse().forEach(msg => appendMessage(msg, container));
    container.scrollTop = container.scrollHeight;
}

function setupInput(panel, userId) {
    const input = panel.querySelector(".chat-input");
    const button = panel.querySelector(".chat-send");

    input.addEventListener("keypress", (e) => {
        if (e.key === "Enter") sendCurrentMessage(panel, userId);
    });

    if (button) {
        button.onclick = () => sendCurrentMessage(panel, userId);
    }
}

function sendCurrentMessage(panel, userId) {
    const input = panel.querySelector(".chat-input");
    if (!userId || !input.value.trim()) return;
    sendMessage(userId, input.value.trim());
    input.value = "";
}

/*MARK: setupWS
	registers the global WS listener once — routes each message to the right panel*/
function setupWS() {
    onMessage((msg) => {
        const state = openPanels.get(msg.senderId) || openPanels.get(msg.receiverId);
        if (!state) return;

        const container = state.element.querySelector('.chat-messages');
        if (!container) return;

        appendMessage(msg, container);
        clearNotification(msg.senderId);
        container.scrollTop = container.scrollHeight;
    });
}

function appendMessage(msg, container) {
    const div = document.createElement("div");
    div.className = "chat-message";
    div.innerHTML = `
        <b>${msg.senderUsername}</b>
        ${msg.content}
        <small>${new Date(msg.createdAt).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })}</small>
    `;
    container.appendChild(div);
}

/*MARK: handleScroll
	loads 10 older messages when scrolled to top (throttled 500ms)*/
async function handleScroll(e, userId, state) {
    const container = e.target;
    if (container.scrollTop > 1 || state.loading) return;

    const now = Date.now();
    if (now - state.lastCall < 500) return;
    state.lastCall = now;

    state.loading = true;
    state.offset += 10;

    const messages = await getMessages(userId, state.offset);

    if (!messages || messages.length === 0) {
        state.loading = false;
        return;
    }

    const oldHeight = container.scrollHeight;

    messages.forEach(msg => {
        const div = document.createElement("div");
        div.className = "chat-message";
        div.innerHTML = `
            <b>${msg.senderUsername}</b>
            ${msg.content}
            <small>${new Date(msg.createdAt).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })}</small>
        `;
        container.prepend(div);
    });

    container.scrollTop = container.scrollHeight - oldHeight;
    state.loading = false;
}
