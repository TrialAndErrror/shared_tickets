# Shared Tickets

Vue 3 (Vite) + Go API + MongoDB. A ticket has several **parts**, each owned by a person with their own start/due dates. A ticket is complete only when every part is marked done.

```
docker compose up -d        # MongoDB on :27017
cd api && go run .          # API on :8080  (MONGO_URI, MONGO_DB, ADDR, CORS_ORIGIN)
cd web && npm i && npm run dev   # UI on :5173, proxies /api
```

## License
Public domain, under [The Unlicense](LICENSE).

## API
- `GET/POST /api/tickets`, `GET/PUT/DELETE /api/tickets/{id}`
- `POST /api/tickets/{id}/parts`, `PATCH/DELETE /api/tickets/{id}/parts/{pid}` (`done`, `owner`, `title`, `dueDate`)
- `PUT` also takes `status`: `Not Started` | `In Progress` | `In Review` | `Done`. Setting `Done` marks every part done; finishing the last part sets `Done`; reopening a part moves a `Done` ticket back to `In Progress`.
- Send `X-User: <url-encoded name>` to attribute changes. Each ticket keeps `createdBy`, `completedAt` (actual) and a `history` log (status changes, parts added/removed/done, due-date changes). Projected = latest part `dueDate`.

## Views
Tickets are normalized into abstract events (`web/src/events.js`). Cards (by category) and Timeline both render events, and "Together" / "Split by person" toggles whether a ticket is one split-color event or one event per person.
