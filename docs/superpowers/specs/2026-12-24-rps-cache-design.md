# Cache work for higher RPS

**Why:** prod averages ~1 request/s and peaks at 68/s, so the goal is surviving
bursts: a live contest, and crawlers. Not a goal: caching every endpoint.

**Approaches considered:** (1) a Redis cache in front of every endpoint - rejected,
per-user data makes it risky; (2) an in-process copy - measured about as fast
as Redis, but lost on deploy and not shared by replicas; (3) **chosen:** Redis for the few
slow bodies that are the same for everyone, nginx for guest reads.

## Results

Local stack, made-up data, prod's table structure; API pinned to 4 cores, DB 3, web 4,
nginx and Redis share 1. Compare before with after; these are not prod limits.

| Step | Test | Before | After |
|---|---|---|---|
| 1. Redis copy | scoreboard, logged in | 306 rps | 1,374 rps |
| | name styles, logged in | 698 rps | 9,336 rps |
| | user ranking, logged in | 277 rps | 8,987 rps |
| 1. | 300 viewers, 2 grades/s | 325 rps (saturated), p95 1,183 ms | 580 rps (all served), p95 215 ms |
| 2. Spread refetches | 300 viewers, 2 grades/s | 581 rps, p95 185 ms | 78 rps needed, p95 7 ms |
| | 1,000 viewers, 2 grades/s | p95 1,240 ms | 253 rps needed, p95 38 ms |
| 3. Guest API in nginx | `/api/problems` | 751 rps | 5,017 rps |
| | `/api/user/<name>` | 1,063 rps | 5,099 rps |
| 4. Idle DB connections | contest detail, logged in | 883 / 499 rps, 150-509 new connections | 952 / 966 rps, 1 new connection |
| 5. Junk URLs | `/login?next=<new each time>` | 98 rps | 1,850 rps |
| | `/tickets/new?issue_url=…` | 1,792 rps | 9,269 rps |

## In-memory state checked for a move to Redis

| State | Decision |
|---|---|
| sessions, one-time tokens, lockouts, rate limits, permissions, audit log | already in Redis; the memory versions are for tests or a missing Redis |
| `auth.lastAccessSeen` (write throttle) | stays: Redis would add a call to every signed-in request to save one DB write per user per 5 min per replica |
| `events.Hub.clients` | stays: live socket connections of this process; events already fan out through Redis |
| `achievement.rarityTotal`, `scoring.varCache` | stay: one number, and a table of constants |
| `polygonPlaces` | stays: limits this process's own concurrent imports |

## Staleness accepted

Scoreboard 2 s (viewers refetch 2-5 s after a grade), user ranking 10 s, name styles 30 s
except admin edits (at once), guest API reads 10 s. A contest or problem that is
hidden stays readable by guests for up to 10 s.
