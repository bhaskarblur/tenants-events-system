Problem Statement
Build a small, production-ready system that ingests events for multiple tenants and
displays them in a real-time dashboard.
The goal is not to build a perfect product, but to demonstrate how you think, structure
code, and make trade-offs.

Backend (Required – Golang)
Functional Requirements
1. Tenant Management
○ Create tenants
○ Each tenant is isolated from others
2. Event Ingestion API

Endpoint to ingest events:
{
"tenant_id": "string",
"event_type": "string",
"timestamp": "ISO8601",
"metadata": {}
}

3. Real-Time Streaming
○ WebSocket endpoint that streams events in real time
○ Events should only be visible to the correct tenant

4. Persistence
○ Store tenants and events
○ Any relational or non-relational database is acceptable
5. Authentication
○ Simple auth (API key or JWT)
6. Rate limiting
Frontend (Required – React + TypeScript)
Functional Requirements
● Tenant selector
● Live event feed (via WebSocket)
● Add your preferred features (highlight these features in README file)
On Deployment
● Docker setup
● Basic CI/CD configuration
Bonus (Optional)
● Webhook delivery on specific events
● LLM-based event summarization
● RAG-style search over event metadata
Submission Guidelines
● Share a live working URL of this project (can use free platforms like Render, Vercel, ... to
deploy)
● A GitHub repository containing:
○ Backend and frontend code
○ README with:
■ Setup instructions
■ Architecture overview
■ Trade-offs and assumptions
■ An overview of your application