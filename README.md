# consentd

consentd is a small Go service that decides whether a company is allowed to use someone's data for a certain purpose.

I made it to learn how consent and data-use rules work in privacy software. It's a simplified model, not a real compliance tool.

## What it does

You send a request with four things: a user, a region, a kind of data, and a purpose. Say, user `u1`, the EU, email, advertising. consentd answers allowed or denied, with a reason.

Here's how it decides:

1. It finds every rule that matches the request. A rule can use `*` to match anything.
2. If more than one rule matches, the highest priority wins. If priorities tie, deny wins.
3. The winning rule does one of three things:
   - `allow`: the answer is yes.
   - `deny`: the answer is no.
   - `require_consent`: the answer is yes only if that user has already said yes to that purpose.
4. If no rule matches, the answer is no.

Every answer comes with a trace that lists which rules applied, so you can see why a request was allowed or denied. With the Postgres store, each decision and its trace are also saved so you can look them up later.

For example, with the sample rules, using email for advertising in the EU is denied until the user consents. Using location data for advertising is denied even if the user consents, because `no-location-ads` has a higher priority than the EU consent rule.

## Running it

You need Go 1.22 or newer and Docker. The commands here are for Windows PowerShell, since that's what I used.

Start Postgres. I use port 5433 because something on my machine was already using 5432:

```
docker run --name consentd-db -e POSTGRES_PASSWORD=devpass -e POSTGRES_DB=consentd -p 5433:5432 -d postgres:16
```

Give it a few seconds, then create the tables and load the sample rules:

```
Get-Content db\schema.sql | docker exec -i consentd-db psql -U postgres -d consentd
Get-Content db\seed.sql | docker exec -i consentd-db psql -U postgres -d consentd
```

Start the server:

```
$env:DATABASE_URL="postgres://postgres:devpass@localhost:5433/consentd?sslmode=disable"
go run ./cmd/server
```

If you don't set `DATABASE_URL`, the server uses an in-memory store instead. That works, but everything is gone when you stop it.

In a second terminal, try a request:

```
Invoke-RestMethod -Method Post -Uri http://localhost:8080/v1/decide -ContentType "application/json" -Body '{"user_id":"u1","region":"EU","data_category":"email","purpose":"advertising"}'
```

That should be denied, because u1 hasn't given consent. Record consent and ask again:

```
Invoke-RestMethod -Method Put -Uri http://localhost:8080/v1/consent -ContentType "application/json" -Body '{"user_id":"u1","purpose":"advertising","granted":true}'
```

Now the same decide request should come back allowed. Add `| ConvertTo-Json -Depth 5` to the end of it to see the full trace.


## Web UI

A small React + TypeScript frontend (Vite) is in `web/`. It allows you to submit a decision request and see the decision with its full rule trace. You can also grant or revoke consent, and browse a user's decision history.

With the server running (use Postgres, since the history log needs it):

```powershell
cd web
npm install
npm run dev
```

Then open http://localhost:5173. The server allows that origin through CORS by default and set `CORS_ORIGIN` to change it.


## Rate Limiting

It's off by default. if you want to turn it on you should set how many requests the client can make per minute before you start the server 

$env:RATE_LIMIT_PER_MINUTE="60"

We tell clients apart by their IP address. If a client goes over the limit, they will revieve an error. '/healthz' is never limited. Don't turn it on when you load test, or most requests will be rejected. 

we use a siliding window counter 





## Tests

```
go test ./...
```

The tests for the Postgres store need a real database, so they're skipped unless you set `TEST_DATABASE_URL` to one that already has the schema and sample rules loaded.

## API

| Endpoint | What it does |
|---|---|
| `POST /v1/decide` | Takes `user_id`, `region`, `data_category`, and `purpose`. Returns `allowed`, `reason`, and `trace`. |
| `PUT /v1/consent` | Takes `user_id`, `purpose`, and `granted`. Saves or updates that user's consent. |
| `GET /v1/decisions?user_id=u1&limit=20` | Returns that user's most recent decisions with their traces, newest first. `limit` can be 1 to 100. Only works with the Postgres store. |
| `GET /healthz` | Returns `ok`. |

## Performance

I load tested `/v1/decide` with [hey](https://github.com/rakyll/hey): 5,000 requests, 20 at a time. The server, hey, and Postgres (in Docker) were all running on my laptop, so take the numbers as rough.

| Store | Requests/sec | p95 latency |
|---|---|---|
| Postgres (3 runs) | 1,674 to 1,775 | 24 to 25 ms |
| In-memory | about 39,000 | about 1.2 ms |

Every decision makes two database calls, one to look up consent and one to write the decision log. Almost all of the time goes there. I haven't measured which of the two costs more. Writing the log in the background is the first thing I'd try.

To run it yourself, start the server and run:

```
hey -n 5000 -c 20 -m POST -H "Content-Type: application/json" -D body.json http://localhost:8080/v1/decide
```

`body.json` is in the repo.

## How the code is organized

- `internal/engine` is the decision logic. It doesn't know anything about HTTP or databases.
- `internal/store` is where rules, consent, and decisions are kept. There's an in-memory version and a Postgres version. Both fit the same `Store` interface.
- `internal/api` has the HTTP handlers.
- `db` has the Postgres schema and the sample rules.

- The rate limiter keeps its count in memory so it only works with a single server 
- clients can be told apart by their IP address, so users behind same proxy share a limit 

## What I learned

- Keeping the engine separate from storage meant I could add Postgres without touching any of the decision code.
- At first, consent only lived in memory, so it vanished every time I restarted the server. Seeing that happen is what made the database make sense to me.
- If the database can't be reached when the service checks consent, it treats that as "no consent" and denies the request. I'd rather it fail closed than let something through by accident.

## What's missing in it 

- Rules are loaded when the server starts, so changing a rule means restarting it.
- There's no authentication. Anyone who can reach the API can change consent.
- Consent is simplified. There's no expiry, no policy versions, and no legal bases.
- Each decision waits for its log entry to be written before the response goes out, which slows it down.