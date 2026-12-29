# 📘 Designing Data-Intensive Applications (2nd Ed.)

> Martin Kleppmann & Chris Riccomini · O'Reilly · 14 chapters
>
> Studied with Claude, one session a week. Rules: [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA|AI Prompt - DDIA]]

---

## 📊 Progress

**Overall:** <progress value="41" max="517"></progress> `41 / 517 pages · 8%`

**📍 Chapter 1 reading checkpoint:** "From data warehouse to data lake" (p. 9)

**📍 Current reading:** Ch.3, Data Models and Query Languages, through paragraph 2 of printed p. 74 (PDF p. 98). Resume at paragraph 3 on OLTP and analytical workloads. Chapter 2 reference is available; recall answers are pending and deferred. Chapter 1’s remaining reading and recall are deferred.

**🎤 Presenting:** Ch.1 (tentative)

---

## 📖 Current Chapter: Ch.3 Data Models and Query Languages

<progress value="9" max="44"></progress> `9 / 44 pages · 20%`

- [x] Chapter opening (pp. 65–66)
- [ ] Relational Versus Document Models (pp. 67–84)
    - [x] Section opening (p. 67)
    - [x] The Object-Relational Mismatch and ORM discussion through p. 68
    - [x] Finished The Object-Relational Mismatch (pp. 69–71)
    - [x] Normalization, Denormalization, and Joins through paragraph 2 of p. 74 (pp. 72–73 complete)
    - [ ] Finish Normalization, Denormalization, and Joins from paragraph 3 of p. 74 through the timeline case study on p. 75
    - [ ] Many-to-One and Many-to-Many Relationships through When to Use Which Model (pp. 75–84)
- [ ] Graph-Like Data Models (pp. 84–101)
- [ ] Event Sourcing and CQRS (pp. 101–105)
- [ ] DataFrames, Matrices, and Arrays (pp. 105–107)
- [ ] Summary (pp. 107–108)

## 📖 Ch.2 Defining Nonfunctional Requirements

<progress value="24" max="24"></progress> `24 / 24 pages · 100%` confirmed for personal reading. The chapter starts on printed p. 33 (PDF p. 57).

- [x] Chapter opening and Case Study · Social Network Home Timelines (pp. 33–36)
    - [x] Representing Users, Posts, and Follows (p. 34)
    - [x] Materializing and Updating Timelines (pp. 35–36)
- [x] Describing Performance (pp. 37–43)
    - [x] Read from the section opening through The User Impact of Response Times (pp. 37–42)
    - [x] Computing Percentiles (pp. 42–43)
- [x] Reliability and Fault Tolerance (pp. 43–49)
- [x] Scalability (pp. 49–52)
- [x] Maintainability (pp. 52–56)
- [x] Summary (p. 56)

## 📖 Chapter 1 checklist: Trade-Offs in Data Systems Architecture

<progress value="8" max="26"></progress> `8 / 26 pages · 31%`

- [ ] Operational Versus Analytical Systems: p. 3
    - [x] Characterizing Transaction Processing and Analytics: p. 5
    - [ ] Data Warehousing: p. 7
        - [x] Why a separate warehouse · ETL/ELT · SaaS connectors · HTAP · specialization: pp. 7–9
        - [ ] From data warehouse to data lake: p. 9
        - [ ] Beyond the data lake: p. 10
    - [ ] Systems of Record and Derived Data: p. 10
- [ ] Cloud Versus Self-Hosting: p. 12
    - [ ] Pros and Cons of Cloud Services: p. 13
    - [ ] Cloud Native System Architecture: p. 14
    - [ ] Operations in the Cloud Era: p. 17
- [ ] Distributed Versus Single-Node Systems: p. 19
    - [ ] Problems with Distributed Systems: p. 20
    - [ ] Microservices and Serverless: p. 21
    - [ ] Cloud Computing Versus Supercomputing: p. 23
- [ ] Data Systems, Law, and Society: p. 24
- [ ] Summary: p. 25

---

## 🗂️ Chapters

Page numbers are the book's **printed** pages; add 24 for the PDF page. Counts exclude each chapter's reference list.

| # | Chapter | Pages | Progress | Note | 🎤 |
|---|---|---|---|---|---|
| 1 | Trade-Offs in Data Systems Architecture | 1–26 | <progress value="8" max="26"></progress> 8/26 | [[01 - Trade-Offs in Data Systems Architecture\|📝]] | 🎤 |
| 2 | Defining Nonfunctional Requirements | 33–56 | <progress value="24" max="24"></progress> 24/24 | [[02 - Defining Nonfunctional Requirements\|📝]] | |
| 3 | Data Models and Query Languages | 65–108 | <progress value="9" max="44"></progress> 9/44 | | |
| 4 | Storage and Retrieval | 115–151 | <progress value="0" max="37"></progress> 0/37 | | |
| 5 | Encoding and Evolution | 161–193 | <progress value="0" max="33"></progress> 0/33 | | |
| 6 | Replication | 197–244 | <progress value="0" max="48"></progress> 0/48 | | |
| 7 | Sharding | 251–273 | <progress value="0" max="23"></progress> 0/23 | | |
| 8 | Transactions | 277–337 | <progress value="0" max="61"></progress> 0/61 | | |
| 9 | The Trouble with Distributed Systems | 345–389 | <progress value="0" max="45"></progress> 0/45 | | |
| 10 | Consistency and Consensus | 401–443 | <progress value="0" max="43"></progress> 0/43 | | |
| 11 | Batch Processing | 451–482 | <progress value="0" max="32"></progress> 0/32 | | |
| 12 | Stream Processing | 487–531 | <progress value="0" max="45"></progress> 0/45 | | |
| 13 | A Philosophy of Streaming Systems | 539–580 | <progress value="0" max="42"></progress> 0/42 | | |
| 14 | Doing the Right Thing | 585–598 | <progress value="0" max="14"></progress> 0/14 | | |

---

## 🗓️ Session Log

| # | Date | Covered | Next |
|---|---|---|---|
| 0 | 2026-11-08 | Set up the study method, prompt, and tracker. Ch.1 preview | Read Ch.1 from p. 1 |
| 1 | 2026-11-09 | Ch.1 pp. 1–6: intro, operational vs. analytical, OLTP vs. OLAP, real-time analytics vs. traditional OLAP | Explain OLTP vs. OLAP back, then read "Data Warehousing" (p. 7) |
| 2 | 2026-11-21 | Two-week gap: full review of Ch.1 pp. 1–6 (data-intensive, building blocks, people & roles, operational vs. analytical, OLTP vs. OLAP table, real-time analytics). Recall: Q1 ✅ (3 good differences; said OLAP is read-only, but it gets bulk ETL writes), Q2 ✅ (missing: latency vs. throughput, continuous vs. batch ingest), Q3 ✅ (said "consistency"; the real reasons are performance + custom-SQL security). Then read pp. 7–9 up to "From data warehouse to data lake": why analysts don't query OLTP directly (data silos, schema fit, performance, network/security), ETL vs. ELT, SaaS connectors, HTAP, specialization. Recall on pp. 7–9 asked, answers pending | Answer the pp. 7–9 recall, then read from "From data warehouse to data lake" (p. 9) to "Systems of Record and Derived Data" (p. 10) |
| 3 | Date not reported | Listened to a Ch.1 summary in a study session. | Start Ch.2 on 2026-12-06 at printed p. 33 (PDF p. 57). |
| 4 | 2026-12-05 | Started Ch.2 at 20:00 Tehran time and read one page before a call from a friend interrupted the sitting. | Continue Ch.2 from the bookmark, likely printed p. 34 (PDF p. 58). |
| 5 | 2026-12-06 | Personal reading outside work, 17:30–19:00 Tehran time (90 minutes). Finished printed p. 36 of Ch.2, including the home timeline case study. | Read “Describing Performance” from printed p. 37 (PDF p. 61). |
| 6 | 2026-12-06 | DDIA reading group, 19:00–20:00 Tehran time (60 minutes). The group moved quickly and reached the end of printed p. 48 of Ch.2. | Continue personal reading from printed p. 37 (PDF p. 61). |
| 7 | 2026-12-09 | Personal reading outside work, after the rest ending at 18:30 until 20:15 Tehran time; exact start and elapsed reading time not reported. Read from printed p. 37 to p. 42, stopping before “Computing Percentiles”. | Read “Computing Percentiles” from printed p. 42 (PDF p. 66). |
| 8 | 2026-12-12 | Reading counted as company overtime, 18:00–19:30 Tehran time (90 minutes). Ch.2 pp. 42–48: finished “Computing Percentiles” and read “Reliability and Fault Tolerance” through the end of printed p. 48, stopping before “Scalability” (p. 49). Logged questions on SSD error rates (p. 44) and redundancy (p. 45). | Read “Scalability” from printed p. 49 (PDF p. 73). |
| 9 | 2026-12-13 | Personal reading until 19:00 Tehran time; start time and pages not reported. Reading group met 19:00–20:00; pages covered not reported. | See the later checkpoint below; the date of the additional reading is unconfirmed. |
| 10 | Date not reported | Personal reading reached the beginning of printed p. 52; pp. 49–51 are complete. The sitting and duration were not reported. | Read Principles for Scalability on printed p. 52 (PDF p. 76). |
| 11 | 2026-12-19 | Personal reading pp. 52–56: finished scalability, maintainability, and summary. Ch.2 reading complete; duration not reported. | Chapter reference saved: [[02 - Defining Nonfunctional Requirements]]. Answer the three Ch.2 explain-back questions later and update the reference. |
| 12 | 2026-12-25 | DDIA 2nd ed. personal reading pp. 65–68 through the start of the N+1 example. Ch.2 explain-back was deferred; its reference has since been saved. | Continue The Object-Relational Mismatch on pp. 69–71 (PDF 93–95). |
| 13 | 2026-12-26 | DDIA 2nd ed. personal reading pp. 69–73 and the first two paragraphs of p. 74. Finished The Object-Relational Mismatch and started Normalization, Denormalization, and Joins. | Resume at paragraph 3 of p. 74 and read through the timeline case study on p. 75 (PDF pp. 98–99). |

---

## 📝 Questions While Reading

| Chapter | Printed pages | Question | Short answer | Status |
|---|---|---|---|---|
| 2 | 53 | Why can good operations compensate for incomplete software, while good software cannot run reliably with bad operations? | Skilled operations can monitor, intervene, and use workarounds for some software limitations; even well-designed software depends on sound deployment, monitoring, recovery, and maintenance. | ✅ |
| 2 | 51 | How can cloud-native databases share storage without the scalability problems of traditional shared-disk systems? | They separate compute from a distributed storage service with a database-specific API, allowing the system to handle coordination and storage work differently from a shared filesystem or block device. | ✅ |
| 2 | 34–36 | How does the home timeline example work, and why materialize it? | Polling repeatedly rebuilds the feed from followed authors’ posts. Materializing it shifts work to publication, where each post updates its followers’ cached feeds. Posts from authors with very many followers can be merged at read time. | ✅ |
| 2 | 41 | Why did Amazon stop at p99.9 instead of optimizing p99.99? | p99.99 is a latency threshold exceeded by roughly one request in 10,000. The rare delays that influence that threshold can be hard and expensive to reduce, and Amazon judged the extra benefit too small for its purposes. | ✅ |
| 2 | 42 | Why can’t we average latency percentiles across machines or time windows? | A percentile is a rank in the combined request population. Add the counts from matching latency buckets, then estimate the percentile from the cumulative counts of the merged histogram. | ✅ |
| 2 | 44 | What is higher than magnetic hard drives — what does “this error rate” refer to? | The SSD’s uncorrectable bit-error rate is higher than HDDs’ — about once per year per drive, even when new — even though HDDs fail as whole drives more often (2–5%/yr vs 0.5–1% for SSDs). | ✅ |
| 2 | 45 | Explain redundancy in simple language. | Adding a duplicate or backup part so a spare takes over when one fails; this lowers the system’s failure rate, not the component’s, and works best when failures are independent. | ✅ |

---

## ❓ Open Questions

Questions that came up while reading, to answer in a later session or chapter.

- 🔁 **Chapter 2 explain-back pending (asked 2026-12-19):**
    1. Robot Market's checkout API has a p50 of 80 ms and a p99 of 2 seconds. What do these numbers tell you about user experience, and which measurements would help you investigate an increase in traffic?
    2. Two replicas of a Go service both crash when they receive the same unusual MQTT payload. Why did redundancy fail to keep the service reliable, and what would you change to prevent a recurrence?
    3. Your vending fleet is expected to grow tenfold. How would you decide when to scale up or scale out, and how would you design the system for operability, simplicity, and evolvability?

- 🔁 **Recall pending (asked 2026-11-21, on pp. 7–9):**
    1. A Robot Market manager wants a daily report: sales per vending machine, next to each machine's uptime. Sales live in the shop backend's Postgres, uptime in the MQTT backend's SQLite. Which of the book's four reasons for not querying the operational databases directly apply here, and what would you build instead?
    2. Every night you copy the raw SaleLog rows into the warehouse as they are, then clean and reshape them with SQL inside the warehouse. Is that ETL or ELT? Give one advantage of doing it that way. And what does a nightly dump cost you compared with a continuous stream of updates?
    3. Before approving a POS payment, you want to check that card's last 50 sales across all machines, within 100 ms. Why is this a good fit for HTAP, and why would the company still keep a separate data warehouse?
- 🔁 **Recheck later (from session 2 recall):**
    - OLAP is not "read-only" in every sense. Analysts only read, but the warehouse **is written to**, in **bulk** (ETL loads or an event stream), never one record at a time.
    - Running analytics on the OLTP primary is a **performance** problem (long scans compete for CPU, I/O and buffer cache; in Postgres they also hold back VACUUM), not a consistency one. The security reason is about **letting users run custom SQL**.
    - The OLTP vs. OLAP rows that were missed: latest state vs. history, many small vs. few complex queries, GB–TB vs. TB–PB.
