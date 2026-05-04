# SentinelForge Dashboard

React + Tailwind operator dashboard for SentinelForge EDR.

## Local Run

```bash
cd dashboard
npm install
npm run dev
```

The dashboard expects the backend at `http://localhost:8443` by default. Override it with:

```bash
VITE_API_URL=http://localhost:8443 npm run dev
```

Default development login values are controlled by the backend `.env` file.
