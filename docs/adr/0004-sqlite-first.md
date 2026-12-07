# SQLite first, storage interface for later

The target deployment is a self-hosted site owner or agency with a single node, and the sample workload is around 31k events/day. SQLite with WAL, batched inserts, and precomputed rollups covers this with no external service, while a Postgres or ClickHouse deployment would add operational cost before it adds value. The query layer is kept behind store methods so a columnar backend can be added when volume reaches the millions-per-day range.
