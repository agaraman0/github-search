# github-search

A gRPC service built on top of the GitHub Code Search API. Send a search term and an optional GitHub username — get back matching file URLs and their repositories.

---

## How it works

```
client → gRPC → SearchService → GitHub API → results
```

The service exposes a single RPC:

```protobuf
service GithubSearchService {
    rpc Search(SearchRequest) returns (SearchResponse);
}

message SearchRequest {
    string search_term = 1;  // what to search for
    string user        = 2;  // optional: scope to a specific GitHub user
}

message SearchResponse {
    repeated Result results = 1;
}

message Result {
    string file_url = 1;  // direct link to the file on GitHub
    string repo     = 2;  // full repo name, e.g. "torvalds/linux"
}
```

---

## Requirements

- Go 1.21+
- `protoc` — only needed if you change the proto file
- A GitHub personal access token ([create one here](https://github.com/settings/tokens)) — unauthenticated requests are rate-limited to 10/min

---

## Setup

**1. Clone the repo**

```bash
git clone git@github.com:agaraman0/github-search.git
cd github-search
```

**2. Install dependencies**

```bash
go mod tidy
```

**3. Set your GitHub token**

```bash
export GITHUB_TOKEN=ghp_your_token_here
```

**4. Run the server**

```bash
go run ./cmd/server
# → listening on :50051
```

---

## Testing with grpcurl

Install grpcurl if you don't have it:

```bash
brew install grpcurl
```

**Search across all of GitHub:**

```bash
grpcurl -plaintext \
  -d '{"search_term": "gRPC server Go"}' \
  localhost:50051 github.search.v1.GithubSearchService/Search
```

**Filter results to a specific user:**

```bash
grpcurl -plaintext \
  -d '{"search_term": "gRPC server Go", "user": "agaraman0"}' \
  localhost:50051 github.search.v1.GithubSearchService/Search
```

**Example response:**

```json
{
  "results": [
    {
      "fileUrl": "https://github.com/some-user/some-repo/blob/main/server.go",
      "repo": "some-user/some-repo"
    }
  ]
}
```

---

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `GITHUB_TOKEN` | Recommended | — | GitHub PAT for higher rate limits |
| `PORT` | No | `50051` | gRPC listen port |

---

## Project structure

```
├── cmd/
│   └── server/
│       └── main.go          # entry point — starts the gRPC server
├── internal/
│   ├── github/
│   │   └── client.go        # GitHub REST API client
│   └── service/
│       └── search.go        # gRPC service implementation
├── pb/
│   ├── search.pb.go         # generated — message types
│   └── search_grpc.pb.go    # generated — server/client interfaces
├── proto/
│   └── search.proto         # source of truth for the API contract
├── Makefile
└── go.mod
```

---

## Regenerating proto files

Only needed if you modify `proto/search.proto`:

```bash
brew install protobuf   # if protoc is not installed
make proto
```

---

## Notes

- Results are capped at 30 per request (one page). GitHub's code search API requires authentication for most queries.
- An empty `search_term` returns an empty result set without hitting the API.
- gRPC reflection is enabled — grpcurl works without needing the proto file locally.
