# Typing in Progress Engine

## Objectives

You must follow the same principles as the first subject.

For this project, you must create a **Typing in Progress Engine**.

---

## Description

A **Typing in Progress Engine** allows users to see, in real time, when another user is typing a message.  
This improves communication clarity and user experience by showing that a reply is actively being written.

The engine **must work in real time**, meaning that when a user starts typing, the other user should immediately see a typing indicator.

---

## Requirements

The typing in progress engine **must include**:

- A **WebSocket** connection to establish real-time communication between users
- A **smooth typing animation**
  - No interruptions or jank
  - Subtle and user-friendly
  - Clear enough to draw attention
- Display of the **name of the user** who is typing
- Automatic removal of the typing indicator when:
  - The user stops typing
  - The message is sent
  - The conversation ends
- A short delay before hiding the typing indicator may optionally be added for better UX

---

## Technical Guidelines

To detect typing activity, you may use JavaScript events such as:

- **Keyboard Events**
  - `keydown`
  - `keyup`
- **Focus Events**
  - `focus`
  - `blur`

---

## Allowed Packages

### Go Standard Library

- All standard Go packages are allowed

### Third-Party Libraries

- `github.com/gorilla/websocket`
- `github.com/mattn/go-sqlite3`
- `golang.org/x/crypto/bcrypt`
- `github.com/gofrs/uuid` or `github.com/google/uuid`

---

## Learning Outcomes

This project will help you learn and practice:

- Go routines
- Go channels
- WebSockets in Go
- WebSockets in JavaScript
- JavaScript event handling
- Real-time UI updates
