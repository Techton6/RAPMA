# Personal Finance & Portfolio Analytics Platform — Product Plan
### (Working title — TUI, Nigeria-first, analysis & tracking only)

---

## 1. Vision

A terminal-based (TUI) companion app that helps someone go from **"I know nothing about investing"** to **"I understand what I own and why"** — starting with Nigerian Exchange (NGX) listed stocks, with an AI agent woven through every screen to explain, summarize, and answer questions in plain language.

**This is explicitly not a trading platform.** It never places orders, never touches money, and never holds securities. It is a read-only analysis, tracking, and portfolio-management tool. Users still buy/sell through their existing bank/brokerage (Stanbic, Meristem, Chaka, Cowrywise, etc.) — this app just helps them understand and manage what they hold.

Why this constraint matters beyond the obvious: Nigeria's SEC has a specific regulatory category for "Robo Advisers" — automated tools that give personalized investment recommendations — which requires registration as a licensed Investment Adviser. By staying descriptive/educational rather than prescriptive ("here's what your portfolio looks like" vs. "you should buy X"), and never executing trades, we stay outside that regulatory perimeter for v1. This should shape the AI agent's behavior from day one, not get bolted on later.

---

## 2. Target Users

| Persona | Profile | Core need |
|---|---|---|
| **Chidi — Complete Novice** | 24, first job, has never invested, doesn't know what a dividend is | Hand-holding, plain-language education, low intimidation |
| **Amaka — Self-Directed, Underserved** | 31, already has a brokerage account, but no good way to see her full picture | Consolidated tracking, real analytics, sector/risk visibility |
| **Future: Global-Curious Investor** | Wants NGX + international stocks in one view | Multi-market portfolio, currency-aware reporting |

Design for Chidi and Amaka first. Everything about global markets is Phase 4+.

---

## 3. Scope

### In scope (v1)
- Manual portfolio entry (self-reported holdings — no brokerage integration exists yet)
- NGX stock lookup: price, history, fundamentals, corporate actions, news
- Watchlists
- Portfolio analytics: value, gain/loss, allocation, concentration flags, dividend log
- AI agent embedded throughout (chat + contextual explanations)
- Education/glossary content
- CSV export

### Explicitly out of scope (always, not just v1)
- ❌ No trade execution or order placement of any kind
- ❌ No brokerage integration for buying/selling
- ❌ No custody of funds or securities — the app never touches money
- ❌ No personalized "buy this / sell this now" directives from the AI agent, framed as advice
- ❌ No guaranteed-return language, ever

This boundary should be enforced in the architecture (there is literally no "place order" capability to misuse) **and** in the AI agent's system prompt (no prescriptive recommendations), not just in a disclaimer users skip past.

---

## 4. System Overview

```
┌─────────────────────────┐
│   TUI Client             │  (Textual/Bubble Tea/ratatui — terminal app)
│   - Dashboard             │
│   - Stock lookup          │
│   - Portfolio             │
│   - Watchlist             │
│   - AI agent chat pane    │
└───────────┬───────────────┘
            │ REST/WebSocket
┌───────────▼───────────────┐
│   Backend API              │
│   - Auth                   │
│   - Portfolio service      │
│   - Analytics engine        │
│   - AI agent orchestration │  ← calls LLM, gives it tools to fetch
│   - Alerts (later)          │    live prices/portfolio data, not
└───────┬─────────┬─────────┘    free-floating guesses
        │         │
┌───────▼───┐ ┌───▼─────────────┐
│ Postgres   │ │ Market data     │
│ (users,    │ │ adapter layer   │──▶ NGX Official API / Mansa Markets /
│ holdings)  │ │ + Redis cache   │    other providers (swappable)
└────────────┘ └─────────────────┘
```

Key architectural decision: the **market data adapter layer is provider-agnostic** from day one. NGX's official API is credible but has real subscription cost; third-party aggregators exist at different price/reliability points. You don't want the whole app rewritten if you switch vendors later.

---

## 5. Functional Requirements

### 5.1 Onboarding & Profile
- **FR-1.1** User creates a profile (name, base currency NGN, self-declared experience level: beginner/intermediate).
- **FR-1.2** First-run guided walkthrough explaining core concepts (what is a stock, a dividend, a portfolio) before dropping the user into the dashboard.
- **FR-1.3** Experience level tunes *how much the AI agent explains*, not what data it shows — a beginner and an expert see the same numbers, just different framing.

### 5.2 Stock Lookup / Market Data
- **FR-2.1** Search NGX-listed stocks by ticker or company name.
- **FR-2.2** View current/delayed price, day range, 52-week range, volume, "as of" timestamp.
- **FR-2.3** Historical price chart rendered in-terminal (ASCII/sparkline/block chart).
- **FR-2.4** Fundamentals: P/E, EPS, dividend yield, market cap, sector.
- **FR-2.5** Recent corporate actions (dividends, bonus issues, AGMs) and headlines.
- **FR-2.6** Side-by-side comparison of 2+ stocks.

### 5.3 Portfolio Tracking
- **FR-3.1** Add/edit/remove holdings manually (ticker, quantity, price paid, date, optional note).
- **FR-3.2** Auto-calculated current value, unrealized gain/loss (₦ and %).
- **FR-3.3** Portfolio dashboard: total value, day change, allocation by stock/sector.
- **FR-3.4** Dividend income log.
- **FR-3.5** CSV import/export.

### 5.4 Watchlists
- **FR-4.1** Create/manage multiple named watchlists.
- **FR-4.2** Compact price/day-change table view.

### 5.5 Analytics
- **FR-5.1** Concentration flags — e.g. "62% of your portfolio is in banking stocks" — descriptive, not "you should sell."
- **FR-5.2** Portfolio value over time chart.
- **FR-5.3** Basic risk indicators: volatility (return std. dev), max drawdown — shown as data, not verdicts.

### 5.6 AI Agent (the connective tissue across everything above)
- **FR-6.1** Persistent chat pane, callable from any screen with context (e.g. "ask AI about this stock" shortcut on the stock detail screen).
- **FR-6.2** Explains concepts in plain language, adapted to declared experience level.
- **FR-6.3** Summarizes a looked-up stock or the user's portfolio in plain English, **grounded in retrieved data** (via tool calls to the backend), never invented numbers.
- **FR-6.4** Flags diversification/concentration observations descriptively.
- **FR-6.5** Cannot place trades — no such tool exists for it to call.
- **FR-6.6** System prompt explicitly forbids prescriptive "buy/sell X now" language; reframes toward *how to think about it* ("P/E is often used to compare valuation within a sector — here's how this one compares") rather than a directive.
- **FR-6.7** Surfaces a plain, non-repetitive disclaimer (educational/informational, not licensed advice) on first use per session, not on every single message.
- **FR-6.8** Every factual claim it makes about a price/fundamental is timestamped to the data's freshness.

### 5.7 Alerts (Phase 1.5)
- **FR-7.1** Price/percentage-move threshold alerts, delivered in-TUI and optionally by email.

### 5.8 Education
- **FR-8.1** Glossary of terms.
- **FR-8.2** Short guided lessons ("Investing 101": what is a stock exchange, how dividends work, what P/E means).

---

## 6. Non-Functional Requirements

| Category | Requirement |
|---|---|
| **Performance** | Local TUI navigation <200ms; stock lookup <2s p95 including network round-trip |
| **Reliability** | Graceful degradation if the data provider is down — serve last-cached data with a visible "stale" indicator, never silently show old data as live |
| **Data freshness/accuracy** | Every price shown has an explicit "as of" timestamp; delayed-data tiers (e.g. 15-30 min delay) must be labeled as such, never implied to be real-time |
| **Security** | Encrypt portfolio data at rest, TLS in transit, hashed credentials (argon2/bcrypt), token-based auth |
| **Privacy** | Portfolio holdings are sensitive financial PII — never sold or shared with third parties; clear data policy |
| **Compliance** | AI agent outputs logged for auditability; no prescriptive advice language; disclaimers present; legal review before ever adding personalized recommendations |
| **Usability/Accessibility** | Must work over plain SSH sessions and common terminal widths (80-col minimum); keyboard-only navigation; avoid relying on true-color where avoidable |
| **Low-bandwidth tolerance** | Nigeria has real data-cost sensitivity — minimize payload sizes, support a "low-data mode" |
| **Portability** | Cross-platform terminal support (Linux/macOS/Windows Terminal) |
| **Scalability/extensibility** | Data model includes `exchange` and `currency` fields from day one, even though only NGX is populated — this is what makes Phase 4 (global expansion) additive instead of a rewrite |
| **Provider independence** | Market data adapter interface so vendors can be swapped without touching core app logic |
| **Observability** | Logging/metrics on data pipeline health, AI agent usage, error rates |
| **Cost discipline** | Architecture shouldn't hard-lock to one data vendor, given real price differences between official and third-party sources |

---

## 7. Data Sources for NGX (what actually exists today)

| Source | Notes |
|---|---|
| **NGX Official Market Data API** | Real-time/delayed/EOD, JSON & XML. Credible and official, but a paid commercial product with tiered/subscription pricing — worth contacting NGX directly for current rates before committing. |
| **Third-party pan-African aggregators** | At least one vendor offers unified access to NGX plus other African exchanges (Ghana, Kenya, South Africa) through a single API — useful precisely because it lines up with your "Nigeria first, global later" roadmap. |
| **Independent/smaller providers** | A couple of independent data vendors also cover NGX, with varying documentation quality and reliability — treat as secondary/fallback, not primary, until proven in production. |
| **Community/open-source scrapers** | Exist but are fragile (subject to breaking when source sites change) and sit in legally grey territory — fine for early prototyping, not for a product you're shipping to real users. |

**Recommendation:** prototype against a paid aggregator or the official NGX delayed-data tier rather than scraping, specifically because portfolio/analytics accuracy is the entire value proposition — bad data undermines trust fast, especially with beginners who won't know to question a wrong number.

---

## 8. AI Agent — Design & Guardrails (this deserves its own section since it's central to the product)

**What it should do:**
- Teach concepts on demand, calibrated to the user's stated experience level
- Summarize what's already true (a stock's fundamentals, a portfolio's composition) in plain language
- Answer "what does this mean" questions contextually, wherever the user is in the app
- Flag descriptive facts (concentration, volatility) without telling the user what to do about them

**What it must never do:**
- Issue personalized buy/sell directives
- Promise or imply guaranteed returns
- Fabricate a number it hasn't actually retrieved from the data layer

**Why this matters beyond good practice:** Nigeria's SEC has a defined "Robo Adviser" category — automated, algorithm-driven investment advisory with little human involvement — and requires such services to register as licensed Investment Advisers, with obligations around suitability and disclosure that don't relax just because a machine is doing the talking. Staying descriptive/educational rather than prescriptive is what keeps this a tool people use to *understand* their own decisions, rather than a product that has quietly become a regulated financial adviser without a license. If the business ever wants to move into "here's what you should buy," that's a deliberate, separate decision involving legal registration — not a feature you drift into.

**Implementation note:** give the agent tool-calling access to the backend's live data (portfolio, prices, fundamentals) rather than letting it answer from its own training data — this is both a data-accuracy requirement and a trust requirement, since financial numbers that are even slightly wrong are worse than no numbers at all.

---

## 9. TUI Screens

- **Login/Onboarding** — first-run walkthrough for total beginners
- **Dashboard** — portfolio summary, today's movers, AI agent shortcut
- **Stock Lookup** — search + detail view (chart, fundamentals, news, "ask AI" shortcut)
- **Portfolio** — holdings table, add/edit, allocation breakdown
- **Watchlist** — compact multi-stock table
- **AI Agent Chat** — full-screen or persistent side pane
- **Learn** — glossary + guided lessons
- **Settings**

---

## 10. Suggested Tech Stack (a starting point, not a commitment)

| Layer | Option |
|---|---|
| TUI framework | Python + Textual (rich widget ecosystem, async-friendly) *or* Go + Bubble Tea (single-binary distribution, fast) |
| Backend API | FastAPI (Python) or Node/Express — keeps the door open for a future web/mobile client reusing the same backend |
| Database | Postgres (users, holdings, transactions) |
| Cache | Redis (market data quotes, rate-limit protection against the data vendor) |
| Data ingestion | Adapter-per-provider pattern; background jobs refresh quotes on the delay tier your subscription allows |
| AI agent | Claude API with tool-use so it fetches live data before answering, plus a system prompt that encodes the guardrails in Section 8 |
| Auth | JWT tokens, argon2/bcrypt password hashing |
| Distribution | Installable CLI (pip/npm) for technical early users; SSH gateway later if you want non-technical users to reach it without a local install |

---

## 11. Roadmap

1. **Phase 0 — Foundations:** pick a data provider, backend skeleton, auth, bare TUI shell
2. **Phase 1 — MVP:** NGX stock lookup + manual portfolio tracking + watchlists (no AI yet — prove the data layer is solid first)
3. **Phase 2 — AI Agent:** education + descriptive stock/portfolio summarization, grounded in real data
4. **Phase 3 — Depth:** alerts, richer risk analytics, guided lessons/quizzes
5. **Phase 4 — Global expansion:** add exchange/currency abstraction, new data providers, multi-market portfolios
6. **Phase 5 (optional, long-term):** only if the business wants to, evaluate formal Investment Adviser / Robo-Adviser registration to allow personalized recommendations — a deliberate legal decision, not a default

---

## 12. Open Questions

- **TUI audience tension:** a terminal interface is comfortable for technical users but a real barrier for a total beginner like Chidi. Worth deciding now whether v1 targets technically-comfortable early adopters (fine as pure TUI/SSH), with a wrapped/web-terminal or GUI layer considered later for mainstream reach — or whether that's a non-issue for your actual target audience.
- **Data provider choice:** official NGX API vs. a third-party aggregator — mainly a cost/reliability trade-off worth pricing out before committing.
- **Auth model:** local single-user tool vs. multi-user hosted service (changes the security/infra requirements significantly).
- **Alerts delivery:** in-TUI only (simplest) vs. also email/push (adds infra).

---

## 13. Risks

- **Data quality/reliability** — a wrong price or stale-looking-live data breaks trust fast, especially with beginners who can't sanity-check it themselves.
- **Regulatory drift** — the AI agent gradually becoming more prescriptive over time without anyone deciding that on purpose. Worth a periodic prompt/output audit.
- **Vendor lock-in** — mitigated by the adapter-layer requirement in Section 6, but only if it's actually enforced in code review, not just written down here.
- **TUI adoption ceiling** — see open question above.
