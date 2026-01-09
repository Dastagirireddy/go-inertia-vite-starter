# go-inertia-vite-starter

A modern **Go + Gin + Inertia + Vite + React** starter kit with:

- ⚡ Vite HMR (frontend)
- 🔁 Air hot reload (backend)
- 🧠 Inertia.js (SPA without an API)
- 🎨 Tailwind + shadcn/ui
- 🏗 Production-ready asset handling via Vite manifest
- 🧩 Clean dev / prod separation

This repo is intended as a **real-world Go starter**, not a toy example.

---

## 🧱 Tech Stack

- **Backend**
  - Go
  - Gin
  - Inertia.js (`petaki/inertia-go`)
  - Air (dev reload)

- **Frontend**
  - Vite
  - React
  - Tailwind CSS
  - shadcn/ui
  - pnpm

---

## 📁 Project Structure

```

.
├── main.go               # Gin + Inertia server
├── app.gohtml            # Single HTML shell (Inertia mount)
├── .air.toml             # Air configuration
├── Makefile              # Dev / Prod commands
├── frontend/
│   ├── src/
│   │   ├── pages/        # Inertia pages (React)
│   │   ├── components/   # UI components
│   │   ├── app.css
│   │   └── main.jsx      # Vite entry
│   ├── index.html        # Used ONLY by Vite dev server
│   └── package.json

````

---

## 🚀 Getting Started

### 1️⃣ Prerequisites

- Go 1.21+
- Node.js 18+
- pnpm
- Make

---

### 2️⃣ Install dependencies

```bash
go mod tidy
cd frontend && pnpm install
````

---

### 3️⃣ Development mode (HMR + Air)

```bash
make dev
```

This starts:

* Gin server → `http://localhost:8080`
* Vite dev server → `http://localhost:5173`

#### What reloads when?

| Change           | Result               |
| ---------------- | -------------------- |
| `.go`, `.gohtml` | Air restarts backend |
| `.jsx`, `.css`   | Vite HMR (no reload) |

---

### 4️⃣ Production mode

```bash
make prod
```

This will:

1. Build frontend (`vite build`)
2. Read `manifest.json`
3. Serve hashed assets via Gin
4. Run Go server in prod mode

---

## 🔥 How HMR Works (Important)

In **dev mode**:

* HTML is served by **Gin**
* JS/CSS are served by **Vite**
* React Refresh preamble is **manually injected**
* Vite handles HMR, Gin handles routing

In **prod mode**:

* Vite builds hashed assets
* Gin reads `manifest.json`
* Assets are served from `/assets`

No hacks. No proxying. No rebuild loops.

---

## 🧠 Key Concepts

### Inertia Architecture

* One HTML shell (`app.gohtml`)
* Server controls routing
* Client renders pages
* No REST / GraphQL API needed

### Asset Handling

* **Dev** → Vite dev server
* **Prod** → Vite manifest + Gin static files

### Tooling

* Air is project-local (via `tools.go`)
* No global dependencies required

---

## 🧪 Testing Routes

Example:

```bash
curl -H "X-Inertia: true" http://localhost:8080/about
```

Returns JSON payload instead of HTML.

---

## ❗ Notes / Caveats

* Do **not** open `localhost:5173` for the app
* Always access the app via `localhost:8080`
* Vite’s `index.html` is **not used by Gin**
* This setup assumes frontend + backend are deployed together

---

## 📦 Makefile Commands

```bash
make dev           # Dev mode (Air + Vite HMR)
make build-frontend
make prod          # Production run
make clean
```

---

## 🛣 Roadmap (Optional)

* [ ] Auth + sessions
* [ ] Protected routes
* [ ] Error pages (404 / 500)
* [ ] Docker support
* [ ] CI pipeline

---

## 📜 License

MIT

---

## 🙌 Credits

Inspired by:

* Inertia.js
* Laravel + Vite architecture
* Real-world Go production setups

---

## ⭐ Final Note

This starter is designed to **scale**, not just demo.

If you’re building:

* Admin panels
* Internal tools
* SaaS dashboards
* Server-driven SPAs

This setup is a solid foundation.
