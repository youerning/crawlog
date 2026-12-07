# Keep per-request events, not only aggregates

GoAccess-style tools keep the statistics but discard the requests, which makes historical drill-down and rule reclassification impossible. crawlog keeps every normalized request for a retention window (90 days by default) and derives sessions plus hourly/daily rollups from it. The trade-off is storage and ingest work, but the observed volume is tiny relative to SQLite's capacity, and the payoff is the project's main differentiator: "which paths did this crawler read yesterday?" is answerable.
