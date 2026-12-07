# Truncate IPs by default, verify before truncation

IP addresses are personal data and exact addresses conflict with a privacy-forward default. Verification, however, requires the full address, so crawlog verifies against IP snapshots or rDNS first, then stores IPv4 `/24` or IPv6 `/48` plus a per-install HMAC of IP+UA for sessionisation. Operators who need exact addresses for blocking can set `ip_mode: raw`; the default is deliberately lossy. Raw noise events are kept for 7 days while daily noise counts live forever.
