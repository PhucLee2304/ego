# AI Tutor chat history

The AI service stores conversations in its own PostgreSQL database. Set `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` when running it directly. Docker Compose maps `AI_DB_USER`, `AI_DB_PASSWORD`, `AI_DB_NAME`, and `AI_DB_PORT` from the root `.env`; `AI_DB_PASSWORD` is required. Add it to the root `.env` before using either the regular or development Compose file. The database schema is created by GORM on service startup.

The AI Swagger document is available at `/ai/docs/index.html` and through the central Swagger UI. Regenerate its checked-in files with `make swag` after changing AI endpoints.

All endpoints require the existing Bearer token and use the authenticated user ID.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/v1/chat` | Send a message. Omit `conversationId` to start a conversation; include it to continue one. |
| GET | `/api/v1/chat/conversations?page=1&pageSize=10` | List the user's conversations, latest activity first. |
| GET | `/api/v1/chat/conversations/{id}?page=1&pageSize=10` | Read conversation details and a page of messages. Page 1 contains the newest messages, ordered oldest to newest within that page. |
| DELETE | `/api/v1/chat/conversations/{id}` | Delete a conversation and its messages. |

`POST /chat` still accepts the original `{"message":"..."}` body and returns `answer`. It now also returns `conversationId`; pass that ID in the next request to keep the context. A new request without an ID starts a new conversation. The model receives up to the last 20 saved messages, capped to about 12,000 characters. The full history remains available through the read endpoint.
