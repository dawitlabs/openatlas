# Architecture

Discovery -> durable checkpoint -> metadata normalization -> license evidence -> multi-label classification -> storage -> search.

Start with a single Go process and local durable storage. Introduce distributed queues and search shards only after measurement. Repository IDs are stable keys; names can change. Track source, observed_at, taxonomy version and classifier version. Use idempotent upserts and atomic checkpoint advancement. Never bypass provider rate limits. Unknown licenses remain unknown.
