# consentd

consentd is a small Go service that answers this question: **can we use this person's data for this purpose?**

You send it a request with a user, a region, a type of data, and a purpose. It replies allowed or denied, and will tell you why that is. I built it to learn how consent and data-use rules work in privacy software.

## How a decision is made

1. Look through the rules and keep the ones that match the request. A rule can use `*` to match anything.
2. If more than one rule matches, the one with the highest priority wins. On a tie, deny wins.
3. The winning rule has an effect:
   - `allow`: the answer is yes.
   - `deny`: the answer is no.
   - `require_consent`: the answer is yes only if that user has said yes to that purpose.
4. If no rule matches, the answer is no.

Every response includes a trace listing which rules applied, so a decision can always be explained.

Example: with the sample rules, using email data for advertising in the EU is denied until the user consents. Using location data for advertising is denied even with consent, because the `no-location-ads` rule has a higher priority than the EU consent rule.

## Run it

Go and Docker needed. commands below are for Windows PowerShell.

Start Postgres (I use port 5433 because 5432 was already taken on my machine):

```
docker run --name consentd-db -e POSTGRES_PASSWORD=devpass -e POSTGRES_DB=consentd -p 5433:5432 -d postgres:16
```

Wait a few seconds and then create the tables and load the sample rules:

```
Get-Content db\schema.sql | docker exec -i consentd-db psql -U postgres -d consentd
Get-Content db\seed.sql | docker exec -i consentd-db psql -U postgres -d consentd
```

Start the server:

```
$env:DATABASE_URL="postgres://postgres:devpass@localhost:5433/consentd?sslmode=disable"
go run ./cmd/server
```

If `DATABASE_URL` isn't set the server uses an in-memory store instead and everything is lost when it stops.

in a second terminal do this: 

```
# ask: denied, because there's no consent on record
Invoke-RestMethod -Method Post -Uri http://localhost:8080/v1/decide -ContentType "application/json" -Body '{"user_id":"u1","region":"EU","data_category":"email","purpose":"advertising"}'

# record consent
Invoke-RestMethod -Method Put -Uri http://localhost:8080/v1/consent -ContentType "application/json" -Body '{"user_id":"u1","purpose":"advertising","granted":true}'

# ask again: allowed
```

Add `| ConvertTo-Json -Depth 5` to the decide request to see the full trace.

Run the tests:

```
go test ./...
```

The Postgres tests are skipped unless you set `TEST_DATABASE_URL` to a database that has the schema and sample rules loaded.

## API

| Endpoint | What it does |
|---|---|
| `POST /v1/decide` | Takes `user_id`, `region`, `data_category`, `purpose`. Returns `allowed`, `reason`, and `trace`. |
| `PUT /v1/consent` | Takes `user_id`, `purpose`, `granted`. Saves or updates that user's consent. |
| `GET /healthz` | Returns `ok`. |


## Performance

I load tested the decision endpoint with `hey` (5,000 requests, 20 concurrent clients). The server, `hey`, and Postgres (in Docker) all ran on the same laptop, so treat the numbers as rough.

| Store | Requests/sec | p95 latency |
|---|---|---|
| Postgres (3 runs) | 1,674 to 1,775 | 24 to 25 ms |
| In-memory | about 39,000 | about 1.2 ms |

Each decision does two database calls (a consent lookup and a write to the decision log), which is where nearly all the time goes. I haven't tested which of the two costs more. One thing I'd try next is writing the log in the background.

## Project layout

- `internal/engine`: the decision logic. It doesn't know about HTTP or databases.
- `internal/store`: where rules and consent are kept. There is an in-memory version and a Postgres version, both behind the same `Store` interface.
- `internal/api`: the HTTP handlers.
- `db`: the Postgres schema and sample rules.

## What I learned

- Keeping the engine separate from storage meant I could add Postgres without changing any decision code.
- My consent data disappeared whenever the server restarted, because it was only in memory. Seeing that happen is what made the database make sense.
- If the database can't be reached when checking consent, the service treats it as "no consent" and denies the request.

## Limitations

- Decisions aren't saved anywhere yet. There's a `decisions` table in the schema, but nothing writes to it.
- Rules are loaded when the server starts, so changing a rule means restarting.
- There's no authentication. Anyone who can reach the API can change consent.
- Consent is simplified. There is no expiry, no policy versions, and no legal bases.
- I haven't load tested it, so I have no performance numbers yet.