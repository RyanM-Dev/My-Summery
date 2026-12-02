# 📘 Designing Data-Intensive Applications (2nd Ed.)

> Martin Kleppmann & Chris Riccomini · O'Reilly · 14 chapters
>
> Studied with Claude, one session a week. Rules: [[System Design/Designing Data-Intensive Applications/AI Prompt - DDIA|AI Prompt - DDIA]]

---

## 📊 Progress

**Overall:** <progress value="8" max="518"></progress> `8 / 518 pages · 2%`

**📍 Current position:** Ch.1, "From data warehouse to data lake" (p. 9)

**🎤 Presenting:** Ch.1 (tentative)

---

## 📖 Current Chapter: Ch.1 Trade-Offs in Data Systems Architecture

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
| 2 | Defining Nonfunctional Requirements | 33–57 | <progress value="0" max="25"></progress> 0/25 | | |
| 3 | Data Models and Query Languages | 65–108 | <progress value="0" max="44"></progress> 0/44 | | |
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

---

## ❓ Open Questions

Questions that came up while reading, to answer in a later session or chapter.

- 🔁 **Recall pending (asked 2026-11-21, on pp. 7–9):**
    1. A Robot Market manager wants a daily report: sales per vending machine, next to each machine's uptime. Sales live in the shop backend's Postgres, uptime in the MQTT backend's SQLite. Which of the book's four reasons for not querying the operational databases directly apply here, and what would you build instead?
    2. Every night you copy the raw SaleLog rows into the warehouse as they are, then clean and reshape them with SQL inside the warehouse. Is that ETL or ELT? Give one advantage of doing it that way. And what does a nightly dump cost you compared with a continuous stream of updates?
    3. Before approving a POS payment, you want to check that card's last 50 sales across all machines, within 100 ms. Why is this a good fit for HTAP, and why would the company still keep a separate data warehouse?
- 🔁 **Recheck later (from session 2 recall):**
    - OLAP is not "read-only" in every sense. Analysts only read, but the warehouse **is written to**, in **bulk** (ETL loads or an event stream), never one record at a time.
    - Running analytics on the OLTP primary is a **performance** problem (long scans compete for CPU, I/O and buffer cache; in Postgres they also hold back VACUUM), not a consistency one. The security reason is about **letting users run custom SQL**.
    - The OLTP vs. OLAP rows that were missed: latest state vs. history, many small vs. few complex queries, GB–TB vs. TB–PB.
