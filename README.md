# pg-mini-planner

A miniature PostgreSQL-inspired query planner in Go. Companion to the talk «PostgreSQL изнутри: математика, генетика и ошибки планировщика».

```sh
go test ./...
go run ./cmd/demo v0
go run ./cmd/demo v8
```

| Stage | Concept | PostgreSQL 18 source (src/backend) |
|---|---|---|
| v0 | Seq Scan | optimizer/path/allpaths.c |
| v1 | Cost model | optimizer/path/costsize.c |
| v2 | Alternative paths | optimizer/util/pathnode.c |
| v3 | MCV | utils/adt/selfuncs.c |
| v4 | Independence | optimizer/path/clausesel.c |
| v5 | Dependencies | statistics/dependencies.c |
| v6 | Join algorithms and exhaustive left-deep search | optimizer/path/joinpath.c |
| v7 | Subset DP | optimizer/path/joinrels.c |
| v8 | Genetic search | optimizer/geqo/geqo_main.c |
| v9 | Custom vs generic policy | utils/cache/plancache.c |

[Original PostgreSQL source](https://github.com/postgres/postgres/tree/REL_18_STABLE/src/backend)

Educational model, not a SQL parser or executor. Each demo selects a stage in the same codebase; the lecture branch preserves the incremental commit history; Git tags are not yet created. Cost formulas, index I/O, shared-key joins and genetic search are deliberately simplified. No histogram implementation, merge join, physical path properties, real plan cache or PostgreSQL integration yet. SQL scripts are intended for an isolated PostgreSQL 18 instance and have not been executed here. No third-party dependencies.
