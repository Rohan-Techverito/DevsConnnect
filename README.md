<h1 align="center" id="title">DevsConnect</h1>

<p id="description">A platform to share projects request others to contribute in their projects dicuss like and collaborate.</p>

<h2>🚀 Demo</h2>

[https://drive.google.com/file/d/1c1lLqgAG2XDWS93jIc19eur1rcHLltzB/view](https://drive.google.com/file/d/1c1lLqgAG2XDWS93jIc19eur1rcHLltzB/view)

<h2>🕸️ Live </h2>

https://production-devsconnnect.onrender.com/


<h2> 🖼️ Screenshots </h2>

![Screenshot 2024-06-04 135003](https://github.com/RohanM-12/DevsConnnect/assets/98544765/4ed8a9c1-8046-4ffc-bd6f-037f1cb616e0)

![Screenshot 2024-06-17 120834](https://github.com/RohanM-12/DevsConnnect/assets/98544765/02d1ba9c-de93-4dc6-b305-18a8b0b7c08b)

![Screenshot 2024-06-17 120941](https://github.com/RohanM-12/DevsConnnect/assets/98544765/f8f58b3a-ba2f-4785-b4fd-3e4257925088)

![Screenshot 2024-06-17 121300](https://github.com/RohanM-12/DevsConnnect/assets/98544765/ac40bc7f-beff-4c02-9284-6df5e6a1402d)

![Screenshot 2024-06-17 123618](https://github.com/RohanM-12/DevsConnnect/assets/98544765/00cfc769-95d5-49a2-a034-eaa592895033)

![Screenshot 2024-06-17 123644](https://github.com/RohanM-12/DevsConnnect/assets/98544765/c79ef260-16e0-4afd-95ec-d70a5fbf3e08)

![Screenshot 2024-06-17 123702](https://github.com/RohanM-12/DevsConnnect/assets/98544765/38d2bc8c-7ddc-42b7-9d3a-6cf06ca8be0e)

## 🛠️ Tech Stack

**Backend**

- Node.js with Express 4 (ESM modules)
- Prisma ORM 5 with a PostgreSQL datasource defined in `prisma/schema.prisma`
- PostgreSQL database

**Auth and security**

- `jsonwebtoken` for JWT signing and verification, using the `SECRET` environment variable (see `src/middlewares/authMiddleware.js`)
- `bcrypt` for password hashing

**Supporting libraries**

- `multer` for thumbnail image uploads
- `cors`
- `dotenv`
- `concurrently`

**Frontend**

- React 18
- Vite 5
- Tailwind CSS 3
- Ant Design 5
- `react-router-dom`
- `axios`
- `react-hot-toast`

## ✨ Features

All API routes are grouped under `/api/v1` as defined in `src/routes/index.js`.

- **User accounts and auth**: registration with bcrypt-hashed passwords, login returning a JWT, protected route checks via `requireSignIn`, and college name lookup (`src/controllers/userController.js`).
- **Project posts**: create, read, update and delete project posts, thumbnail uploads via multer, likes, and technology tags stored as a string array (`src/controllers/postController.js`).
- **Contribution requests**: request to contribute to a post with a status, interest description, wishes to work on and a rating, limited to one request per requester per post, with status updates that add the requester to the post chat room when accepted (`src/controllers/contriReqController.js`).
- **Connections**: follow and unfollow other users to build a connections/followers network (`src/controllers/connectionController.js`).
- **Discuss / chat**: per-post chat rooms that are auto-created with each post, listing the chat rooms a user belongs to, reading message history and sending messages (`src/controllers/discussController.js`).

## 🚀 Getting Started

### Prerequisites

- Node.js 18 or newer and npm
- A running PostgreSQL instance

### Environment variables

Create a `.env` file at the repository root with:

```bash
DATABASE_URL="postgresql://<user>:<password>@localhost:5432/<database>?schema=public"
SECRET="your_jwt_secret"
PORT=5000
```

- `DATABASE_URL` is the PostgreSQL connection string used by the Prisma datasource in `prisma/schema.prisma`.
- `SECRET` is used to sign and verify JWTs (`src/controllers/userController.js`, `src/middlewares/authMiddleware.js`).
- `PORT` is optional and defaults to `5000`.

Create a `.env` file in `frontend/` with:

```bash
VITE_REACT_APP_API="http://localhost:5000"
```

`VITE_REACT_APP_API` is used as the axios `baseURL` in `frontend/src/main.jsx`.

### Installation

```bash
npm install
npm install --prefix ./frontend
```

### Prisma setup

```bash
npx prisma generate
npx prisma migrate dev
```

Use `npx prisma db push` instead of `migrate dev` if you only want to sync the schema without creating a migration.

### Running in development

```bash
npm run dev
```

This uses `concurrently` to start the Express server (`npm run server`, nodemon on `server.js`) and the Vite dev client (`npm run client`) together.

To run the server alone:

```bash
npm run start
```

### Building for production

```bash
npm run build
```

This installs the frontend dependencies and builds the frontend for production; `server.js` serves the built client from `frontend/dist`.

## 📁 Project Structure

```text
.
├── server.js              # Express entry point, serves the API and frontend build
├── prisma/
│   ├── schema.prisma      # Prisma schema (PostgreSQL datasource and models)
│   └── migrations/        # Database migrations
├── src/
│   ├── controllers/       # Request handlers for users, posts, contribution requests, connections and chat
│   ├── db/
│   │   └── db.config.js   # Shared PrismaClient instance
│   ├── middlewares/
│   │   ├── authMiddleware.js     # JWT verification with the SECRET env var
│   │   └── multerMIddleware.js   # Multer import
│   └── routes/
│       ├── index.js       # Mounts all routes under /api/v1
│       ├── user.routes.js
│       ├── posts.routes.js
│       ├── contriReq.routes.js
│       ├── connection.routes.js
│       ├── discuss.routes.js
│       ├── extras.routes.js
│       └── uploads/       # Uploaded post thumbnails
└── frontend/
    ├── index.html
    ├── vite.config.js     # Vite + React config (dev server on port 3000)
    ├── tailwind.config.js
    └── src/
        ├── main.jsx       # React entry point, axios baseURL from VITE_REACT_APP_API
        ├── Pages/         # Page components (home, explore, upload, discuss, profile, ...)
        ├── Components/    # Reusable UI components (navbar, PostCard, modals, ...)
        └── contexts/      # Auth context
```

