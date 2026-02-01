# Typing in Progress Engine

This document describes how the typing indicator works in the real-time chat.

## Overview
- Real-time typing signals are sent over WebSocket events (`typing` and `typing_stop`).
- The indicator shows the typing user's nickname and an animated dot sequence.
- The indicator clears when the sender stops typing, sends a message, or switches chats.

## Client Flow
1. When a user types in the chat input, the client sends `typing` (throttled).
2. If the user stops typing or blurs the input, the client sends `typing_stop`.
3. The receiving client displays the typing indicator with a short auto-hide delay.

## Server Flow
1. The WS server receives `typing` and `typing_stop` messages.
2. It validates both users are participants of the chat.
3. It forwards the event only to the other participant.

## Files
- Client logic: `web/src/js/chat/typing.js`
- WS message routing: `internal/ws/client_read.go`
- WS typing handler: `internal/ws/typing.go`
- WS payload struct additions: `internal/ws/types.go`
- UI markup: `web/index.html`
- UI styles: `web/src/css/chat/messages.css`

## Event Payloads
`typing` and `typing_stop` both send:
- `chat_id`: Active chat ID
- `to`: Recipient user ID

Inbound payload (to client):
- `chat_id`
- `from_id`
- `from_nickname`

## UX Notes
- Outbound events are throttled to avoid flooding.
- Inbound indicators auto-hide after a short delay for smoother UX.
