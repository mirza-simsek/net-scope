# NetScope

NetScope is a small network operations toolkit with a Go backend and a Vue frontend.

## Structure

```text
backend/
  api/
    cmd/
    handlers/
    router/
    viewmodel/
  common/
    service/
  pkg/
    app/
    config/
frontend/
  src/
    assets/
    components/
    model/
    services/
    utils/
```

## Development

Backend:

```bash
cd backend
go run ./api/cmd
```

Frontend:

```bash
cd frontend
npm install
npm run dev
```

Default URLs:

```text
Frontend: http://localhost:5173
Backend:  http://localhost:8080
```
