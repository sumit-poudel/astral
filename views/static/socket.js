let conn;

const EvtSendMessage = 'send_message';

const messages = () => document.getElementById('messages');

function appendMessage(message, mine) {
  const list = messages();
  if (!list) return;

  const row = document.createElement('div');
  row.className = mine ? 'flex justify-end' : 'flex';

  const bubble = document.createElement('div');
  bubble.className = [
    'max-w-md rounded-2xl px-4 py-2 text-sm wrap-break-word',
    mine
      ? 'bg-primary text-primary-foreground'
      : 'bg-surface-muted border border-border',
  ].join(' ');
  bubble.textContent = message;

  row.append(bubble);
  list.append(row);
  list.scrollTop = list.scrollHeight;
}

const receiveMessage = event => {
  if (event?.type !== EvtSendMessage) return;

  appendMessage(event.payload.message, false);
};

function connect() {
  const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
  conn = new WebSocket(`${protocol}//${location.host}/ws`);

  conn.onopen = () => {
    console.log('connected');
  };

  conn.onmessage = event => {
    let evt;
    try {
      evt = JSON.parse(event.data);
    } catch {
      console.error('bad message:', event.data);
      return;
    }
    receiveMessage(evt);
  };

  conn.onerror = error => {
    console.error('socket error:', error);
  };

  conn.onclose = () => {
    console.log('disconnected, reconnecting...');
    setTimeout(connect, 1000);
  };
}

function sendMessage() {
  const input = document.getElementById('message');
  if (!input || !conn || conn.readyState !== WebSocket.OPEN) return;

  const message = input.value.trim();
  if (message === '') return;

  conn.send(
    JSON.stringify({
      type: EvtSendMessage,
      payload: { to: Number(input.dataset.to ?? 20), message },
    }),
  );

  appendMessage(message, true);
  input.value = '';
}

window.onload = () => {
  connect();
  document
    .getElementById('send-message')
    ?.addEventListener('click', sendMessage);
  document.getElementById('message')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') {
      e.preventDefault();
      sendMessage();
    }
  });
};
