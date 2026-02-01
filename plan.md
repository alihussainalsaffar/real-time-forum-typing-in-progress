# Real-Time Forum  
Project Description, Plans, and Constraints

---

## 1. Project Description, Requirements, and Features

### Project Name
**Real-Time Forum**

### Description
This project is a real-time forum web application built using **Go**, **SQLite**, **WebSockets**, and **Vanilla JavaScript**.  
The application allows users to register, log in, create forum posts, comment on posts, and communicate with other users through private real-time messages.

The application follows a **Single Page Application (SPA)** architecture, meaning only one HTML file is used and all navigation and view changes are handled using JavaScript.

---

### Main Requirements and Features

#### Authentication
- User registration with the following fields:
  - Nickname
  - Age
  - Gender
  - First Name
  - Last Name
  - Email
  - Password
- Secure password hashing using **bcrypt**
- Login using **nickname or email + password**
- Session-based authentication using cookies
- Logout functionality available from any page

#### Forum System
- Users can create posts
- Posts can be assigned one or more categories
- Users can view posts in a feed layout
- Users can click a post to view its details and comments
- Users can add comments to posts
- Data persistence using SQLite
- Pagination for posts and comments

#### Private Messaging System
- User-to-user private messaging
- Messages delivered in real time using **WebSockets**
- Online and offline user presence
- Chat sidebar always visible
- User list sorted by:
  1. Last message sent
  2. Alphabetical order for users without messages
- Message history:
  - Load last 10 messages
  - Load additional messages on scroll
  - Scroll events must be throttled or debounced

#### Technologies
- **Backend:** Go, Gorilla WebSocket, SQLite
- **Frontend:** HTML, CSS, Vanilla JavaScript
- ❌ No frontend frameworks allowed (React, Vue, Angular, etc.)

---

## 2. Ali Plan (My Plan)

### Responsibilities
- Authentication system (backend and frontend)
- Forum system (posts, categories, comments)
- SPA routing and application shell
- Base layout and global UI structure

### Backend Tasks
- Design and implement SQLite schema for:
  - Users
  - Sessions
  - Posts
  - Categories
  - Comments
- Implement registration, login, and logout endpoints
- Implement session management and authentication middleware
- Implement REST APIs for:
  - Creating posts
  - Fetching post feed
  - Fetching single post details
  - Creating and fetching comments
- Input validation and proper error handling

### Frontend Tasks
- Implement Login and Register views
- Handle form validation and API communication
- Implement SPA routing logic
- Implement post feed UI
- Implement post creation UI
- Implement post detail and comments UI
- Ensure logout functionality works from any page
- Handle loading and error states

### Goal
Deliver a fully functional authentication system and forum system that integrates smoothly with the real-time messaging system.

---

## 3. Teammate Plan (Ahmed Plan)

### Responsibilities
- Real-time private messaging system
- WebSocket backend and frontend
- Online/offline presence tracking
- Chat user interface

### Backend Tasks
- Implement WebSocket server using Gorilla WebSocket
- Authenticate WebSocket connections using session cookies
- Manage active user connections
- Implement real-time message delivery
- Store private messages in SQLite
- Implement APIs for:
  - Fetching chat user list
  - Fetching message history with pagination
- Track and update user online/offline status

### Frontend Tasks
- Implement WebSocket client logic in JavaScript
- Implement chat sidebar UI (always visible)
- Implement chat conversation UI
- Handle incoming real-time messages
- Load chat history (10 messages at a time)
- Implement scroll-based pagination using throttle/debounce
- Update user presence indicators in real time

### Goal
Deliver a stable and responsive real-time private messaging system that integrates seamlessly with the forum and authentication components.

---

## 4. Project Constraints

- Only **one HTML file** is allowed
- All navigation must be handled using JavaScript (SPA)
- No frontend libraries or frameworks are allowed
- Only standard Go packages are allowed, plus:
  - Gorilla WebSocket
  - sqlite3
  - bcrypt
  - gofrs/uuid or google/uuid
- SQLite must be used as the database
- Passwords must never be stored in plain text
- WebSockets must be used for real-time features
- Scroll events must be throttled or debounced to avoid performance issues
- Code must be modular and merge-friendly for team collaboration

---
