# 01 - AI Context Management

## Background
The current pipeline is stateless between runs. When the `orchestrator` runs the `facebook_echo` flow, it fetches the latest post, analyzes it, and generates a response. However, it has no "memory" of previous interactions, the evolving "voice" of the page, or past responses that worked well.

As we scale to more users and more frequent postings, the AI needs to maintain a consistent persona and context across a series of interactions without exceeding the LLM's context window (the "context wall").

## Problem Statement
We need a service that acts as the "Short-Term and Long-Term Memory" for the AI agent.

Specific challenges:
- **Context Wall**: LLMs have limited context windows. We can't feed the entire history every time.
- **State Persistence**: The orchestrator needs to know "what happened last" for each user/platform combination.
- **Consistency**: Generations should remain consistent with past behavior (tone, style, facts).

## Questions and Answers

**Q: What is the "Context Wall" strategy for this service?**
A: We will use a **Sliding Window + Summarization** approach. The service will store raw interaction logs but provide the Orchestrator with a "Compressed Context" (System Prompt snippet + Summary of the last 5 interactions + Metadata about the current state).

**Q: How do we identify a "User"?**
A: We'll use the `Platform` and `UserAccountID` (e.g., `facebook` + `page_id`) as the composite key for the context.

**Q: Where will the data be stored?**
A: **Local CSV (Phase 1)**: As requested, we will use a human-readable local directory structure for persistence:
- Path: `user-context/user_<id>/<timestamp>_design-log.csv`
- This makes the context itself part of the "Design Log" history, allowing for manual auditing and simple implementation.

A: **Postgres / Vector DB (Future)**: As we scale, we can add a persistent adapter for Postgres or a Vector Database for semantic retrieval.

**Q: How does this service handle multi-modality?**
A: It stores context for "media resources". This includes metadata about images, videos, or links shared in previous posts.

**Q: What exactly is in a `UserContext`?**
A: 
- `LastInteractedAt`: Timestamp of the last activity.
- `StateSummary`: A prose description of the current "vibe" or ongoing thread.
- `KeyFacts`: A list of things the AI should "remember" about this specific page/user.
- `InteractionHistory`: The last N messages exchanged.

## Design

### API Definition: `aicontext.proto`

```proto
syntax = "proto3";
package aicontext;

service AIContextService {
  rpc GetUserContext(GetUserContextRequest) returns (UserContext);
  rpc UpdateUserContext(UpdateUserContextRequest) returns (UpdateUserContextResponse);
}

message User {
  string platform = 1; // e.g., "facebook"
  string user_id = 2;  // e.g., Page ID
}

message GetUserContextRequest {
  User user = 1;
}

message UserContext {
  User user = 2;
  string summary = 3;              // AI-generated summary of the current state
  map<string, string> key_facts = 4; // Permanent knowledge for the user
  repeated Interaction history = 5; // Last few interactions
  string last_post_id = 6;
}

message Interaction {
  string timestamp = 1;
  string post_id = 2;
  string direction = 3; // "inbound" or "outbound"
  string content = 4;
  string analysis_summary = 5;
}

message UpdateUserContextRequest {
  User user = 1;
  Interaction new_interaction = 2;
}

message UpdateUserContextResponse {
  bool success = 1;
}
```

### Local Storage Format (CSV)
File: `user-context/user_<id>/<timestamp>_design-log.csv`

The CSV will store the interaction history and state transitions.
Columns: `Timestamp`, `Direction`, `PostID`, `Content`, `AnalysisSummary`, `NewStateSummary`

## Implementation Plan

### Phase 1: Service Skeleton & Local Storage
- [ ] Define Protobuf and generate Go code
- [ ] Setup `aicontext` microservice structure
- [ ] Implement `LocalCSVStorage` adapter
  - Auto-create directories: `user-context/user_<id>/`
  - Append interaction records to timestamped CSV files
- [ ] Implement `GetLatestContext` by scanning the latest directory files

### Phase 2: Context Logic
- [ ] Implement "Context Compression" logic (using Gemini to summarize if history gets too long)
- [ ] Implement fact extraction (auto-updating `key_facts` based on interactions)

### Phase 3: Orchestrator Integration
- [ ] Update `orchestrator` to call `GetUserContext` before `creator`
- [ ] Inject context into the `creator.Generate` prompt
- [ ] Call `UpdateUserContext` after a successful publication

## Examples

### ✅ Good: Compressed Context
The `AIContext` service returns:
"You are a friendly health assistant. Last post was about Green Smoothies. The audience asked about sugar content. Keep the tone helpful but firm on no added sugars."

### ❌ Bad: Sending Raw Logs
Sending the last 50 raw JSON blobs of posts to the LLM every time. This hits the "Context Wall" quickly and wastes tokens.

## Trade-offs

### Chosen Approach: Local CSV + File-based State
**Pros:**
- Immutable history (follows Project Rules)
- Extremely easy to audit/edit by a human
- No database dependency for MVP
- Decouples state from business logic

**Cons:**
- Slower retrieval (file scanning) compared to DB
- Manual management of file growth
- Not suitable for high-concurrency writing (needs file locks)

## Implementation Results

### 1. Service Implementation
- **Files**: `aicontext/pkg/storage/csv.go`, `aicontext/internal/service/aicontext.go`
- **Result**: Successfully implemented gRPC service with the requested Local CSV storage backend.

### 2. CSV Structure
Verified the structure: `user-context/user_<id>/<timestamp>_design-log.csv`
- Created timestamped files for each interaction.
- Columns match the design: `Timestamp, Direction, PostID, Content, AnalysisSummary, NewStateSummary`.

### 3. Orchestrator Integration
- **Files**: `orchestrator/internal/service/orchestrator.go`, `orchestrator/cmd/server/main.go`
- **Logic**: Integrated AIContext client into the `facebook_echo` flow. Added Fetch -> Analyze -> GetContext -> Create -> Publish -> UpdateContext cycle.

### 4. Verification
- **Test Client**: `aicontext/cmd/test-client/main.go` verified successful state retrieval and update.
- **Docker**: Service added to `docker-compose.yml` and running on port `50057`.

### Summary
The `aicontext` service provides a foundation for long-term memory. By using the "Design Log" methodology for user context, we maintain a transparent and immutable history of the AI's evolution for each user/page.
