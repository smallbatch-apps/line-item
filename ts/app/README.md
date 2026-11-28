# line-item web app

Next.js product UI. It holds no data and does no auth itself: every page calls the Go server (`go/`) with the signed-in user's session cookie, and `/api/*` is proxied to it.

```sh
npm install
API_URL=http://localhost:8080 npm run dev   # with `make serve` running the Go server
```

`API_URL` is the Go server's address. On Railway it is the server's private address.
