# Rules for AI agents working in this repo

## Git

- **Never commit or push without an explicit instruction from the user in the current request.** Make the changes, build, test, then stop and report. Wait for "commit" / "push" before running `git commit` or `git push`.
- Never amend, rebase, reset or force-push without being asked.

## Design decisions

- **Routing uses consistent hashing (a hash ring with virtual nodes), not fixed buckets.** Do not add `hash % N`, bucket counts, or a bucket → shard table.
