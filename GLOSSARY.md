# crawlog

Access-log analytics for AI crawlers, agents, and AI app visitors.

## Language

### Traffic

**Site**:
A configured group of hostnames that share a report. Unconfigured hosts become their own site.
_Avoid_: Domain, property, tenant

**Hit**:
A single request in an access log.
_Avoid_: Visit, view

**Pageview**:
A content request by GET/HEAD with a 2xx/3xx status, excluding static assets, API paths, and noise.
_Avoid_: Hit, impression

**Session**:
A group of hits from the same site and visitor identity with no gap longer than 30 minutes. Bots get crawl sessions; apps can have asset-only sessions.
_Avoid_: Visit, user

**Noise**:
Monitoring or health-check traffic that is excluded from metrics but retained briefly as raw events.
_Avoid_: Bot traffic, junk

**Self Traffic**:
Requests made by the operator, matched by configured IPs, CIDRs, or User-Agents.
_Avoid_: Internal traffic, test traffic

**Visitor**:
A distinct salted IP+UA identity within a report range. The raw IP is not required to count visitors.
_Avoid_: User, person

### AI clients

**AI Crawler**:
An automated crawler that collects pages for model training or an index.
_Avoid_: AI traffic, bot

**AI Fetcher**:
A crawler that fetches a page because a user asked a question, rather than to build an index.
_Avoid_: AI crawler, scraper

**AI Agent**:
A tool-calling client acting on a user's behalf, often through an MCP endpoint.
_Avoid_: Crawler, bot

**AI In-App Browser**:
A human using a browser embedded in an AI application, such as Doubao.
_Avoid_: AI crawler, referral

**AI Referral**:
A visit whose source is an AI product, identified by Referer host or UTM source. It is a property of the source, not of the client.
_Avoid_: AI traffic, AI app

**Unknown WebView**:
An in-app browser that exposes generic WebView signals but cannot be attributed to a specific app.
_Avoid_: Unknown bot, AI app

### Evidence

**Client Kind**:
The classification of the client into one of: AI crawler, AI fetcher, AI agent, AI in-app browser, other in-app browser, other bot, human, unknown.
_Avoid_: Bot flag, AI flag

**Referral Source**:
The product or search engine that referred the visit, derived from Referer host or `utm_source`.
_Avoid_: Channel, medium

**Claimed**:
An identity supported only by the User-Agent string.
_Avoid_: Verified, detected

**Verified**:
An identity additionally matched against a published IP range or a verified reverse-DNS suffix.
_Avoid_: Confirmed, proven

**First-Party**:
An identity supported by a signal the site itself collected, such as a JS beacon. Not part of v0.1.
_Avoid_: Verified

**IP Range Snapshot**:
A locally stored copy of a vendor's published crawler IP ranges, used for offline verification.
_Avoid_: IP list, allowlist

**Ruleset**:
The versioned collection of matching rules and their sources.
_Avoid_: Config, signatures

### Reports

**Landing Page**:
The first content page of a session. For asset-only app sessions it falls back to the path of the normalized Referer.
_Avoid_: Entry page, first hit

**Rollup**:
A precomputed hourly or daily aggregate derived from events. Rollups are retained longer than raw events.
_Avoid_: Summary, cache
