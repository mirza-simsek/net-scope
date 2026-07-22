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
Backend:  http://localhost:8081
```

## Packet Builder

Lets you craft a TCP or UDP packet from a form (destination IP/port, payload,
TCP flags) and send it out over a real network interface via `gopacket`/`pcap`.
Source IP/MAC always come from the selected interface and cannot be
overridden by the client — only destination fields are user-controlled.

Sending raw packets requires elevated privileges:

```bash
# development: run the backend with sudo
sudo go run ./api/cmd

# or grant the compiled binary raw-socket capability once (Linux)
sudo setcap cap_net_raw+eip ./netscope-backend
```

Without this, `/api/packet-builder/build` and `/api/packet-builder/resolve-mac`
will fail to open the network interface.
