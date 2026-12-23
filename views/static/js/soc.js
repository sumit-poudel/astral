// message types
const TYPE_MESSAGE = 'send_message';

// constants
const Event = (type, payload) => {
  return {
    type: type,
    payload: payload,
  };
};

const messagePayload = (handle, message) => {
  return {
    handle: handle,
    message: message,
  };
};

const OutboundMessage = (handle, message) => {
  return Event(TYPE_MESSAGE, messagePayload(handle, message));
};

// escape text to prevent XSS
const escapeHtml = (text) => {
  const div = document.createElement('div');
  div.textContent = text;
  return div.innerHTML;
};

// chat bubble: fromMe true = right side (sent), false = left side (received)
const chatBubble = ({ handle, message, fromMe = false }) => {
  const div = document.createElement('div');
  div.className = fromMe ? 'send-container' : 'receive-container';
  div.innerHTML = `
    <div class="max-w-md rounded-2xl px-4 py-2 text-sm wrap-break-word ${fromMe ? 'bg-primary text-primary-foreground' : 'border border-border bg-surface-muted'}">
      ${escapeHtml(message)}
    </div>
  `;
  return div;
};

// connection stuff
let wsConn = null;

const scroller = document.getElementById('scroller');
const messageArea = document.getElementById('messages');
const currentUserHandle = scroller?.getAttribute('data-user-handle') || '';

const receiveMessage = event => {
  try {
    const data = JSON.parse(event.data);
    if (data.type !== TYPE_MESSAGE) return;

    const { to, from, message, roomid, time } = data.payload;
    const fromMe = from === currentUserHandle;

    // update sidebar last message / time for this room
    const sidebarItem = document.querySelector(`[data-sidebar-room-id="${roomid}"]`);
    if (sidebarItem) {
      const lastMsgEl = sidebarItem.querySelector('[data-last-message]');
      const lastTimeEl = sidebarItem.querySelector('[data-last-time]');
      if (lastMsgEl) lastMsgEl.textContent = message;
      if (lastTimeEl) lastTimeEl.textContent = new Date(time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    }

    // ignore messages that belong to a different chat
    const input = document.getElementById('message');
    const openChat = input?.getAttribute('receiver-handle');
    if ((fromMe ? to : from) !== openChat) return;

    const nearBottom = Math.abs(scroller.scrollTop) < 100;
    messageArea.prepend(chatBubble({ handle: from, message, fromMe }));

    // don't yank someone who is reading older messages
    if (fromMe || nearBottom) scroller.scrollTop = 0;
  } catch (e) {
    console.error('Failed to handle WebSocket message', e);
  }
};

const connection = () => {
  const protocol = location.protocol === 'https:' ? 'wss' : 'ws';
  const conn = new ReconnectingWebSocket(`${protocol}://${location.host}/ws`, [], {
    reconnectInterval: 1000,
    maxReconnectInterval: 30000,
    reconnectDecay: 1.5,
    timeoutInterval: 2000,
  });

  conn.onopen = () => console.log('WebSocket connected');
  conn.onclose = () => console.log('WebSocket disconnected');
  conn.onerror = error => console.error('WebSocket error:', error);
  conn.onmessage = receiveMessage;

  return conn;
};

const sendMessage = () => {
  const input = document.getElementById('message');
  const receiver = input?.getAttribute('receiver-handle') || '';
  const text = input?.value?.trim();
  if (!text) return;

  if (wsConn?.readyState === WebSocket.OPEN) {
    wsConn.send(JSON.stringify(OutboundMessage(receiver, text)));
    input.value = '';
  } else {
    console.error('WebSocket not open');
  }
};

// expose to global scope so Datastar data-on:click can find it
window.sendMessage = sendMessage;

wsConn = connection();
