# DevOps Flashcards

Review with [[DevOps/AI Prompt - DevOps Flashcard Review|the flashcard review prompt]]. Results live in [[DevOps/DevOps Weak Points|DevOps Weak Points]].

## Review queue

| Card | Box | Due |
|---|---|---|
| Inspect owner, group and mode | 2 | 2027-01-01 |
| Set exact permissions symbolically | 1 | 2026-12-30 |
| Change owner and group | 1 | 2026-12-08 |
| Traverse parent directories | 1 | 2026-12-08 |
| kubectl client | 2 | 2027-01-01 |
| Pod startup | 1 | 2026-12-30 |
| PostgreSQL storage | 1 | 2026-12-30 |
| DaemonSet placement | 1 | 2026-12-25 |

## Cards

**Which client sends terminal requests to the Kubernetes API server?**

> [!answer]- Show answer
> kubectl

**After scheduling, who ensures containers run and who starts them?**

> [!answer]- Show answer
> The kubelet asks the container runtime to start them and monitors their state.

**What preserves PostgreSQL files when its Pod is replaced?**

> [!answer]- Show answer
> Persistent storage mounted at the data directory via a PVC bound to a PV.

**A fourth eligible node joins. What happens with a DaemonSet versus a three-replica Deployment?**

> [!answer]- Show answer
> The DaemonSet adds a Pod there. The Deployment still targets three replicas overall.

🤖 Starter cards for Linux ownership and permissions. Try each prompt before opening the answer.

**A service cannot read its config. How do you inspect the file’s owner, group and mode?**

> [!answer]- Show answer
> Run `ls -l app.conf`. Read the owner and group columns and the three permission triplets. Use `id <service-user>` to check the account’s groups.

**A config already belongs to the right owner and group. How do you use symbolic `chmod` to give the owner read/write access, the group read access, and everyone else no access?**

> [!answer]- Show answer
> Run `chmod u=rw,g=r,o= app.conf`. Verify that `ls -l app.conf` shows `-rw-r-----` for a regular file.

**The mode is correct, but the file belongs to the wrong service account. Which command changes its owner and group?**

> [!answer]- Show answer
> With appropriate privileges, use `chown app:ops app.conf` if the intended owner is `app` and the group is `ops`. Verify both columns with `ls -l app.conf`.

**A service can read a config file’s mode bits but still gets “permission denied” opening its known path. Which permission should you check on every parent directory?**

> [!answer]- Show answer
> The service account needs search (execute, `x`) permission on each parent directory to traverse the path. On Linux, `namei -l /path/to/app.conf` shows the components for inspection.
