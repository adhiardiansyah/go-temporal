# 🛠 Workflow Automation Backend with Temporal (Golang)

This is a **Temporal.io Golang** backend for executing workflow automation pipelines.  
It supports conditional branching using [expr-lang/expr](https://github.com/expr-lang/expr) and can reference outputs from any previous node.

## 📌 Features

- Execute workflows defined as **nodes** and **edges**
- Run predefined **activities**:
  - HTTP request (`HTTP`)
  - Delay (`Delay`)
- Conditional branching (`Condition`) with expressions
- Expressions can reference **outputs from previous nodes**:
  ```expr
  results["nodeID"].len > 100 && results["otherNodeID"].success
  ```

* Extensible design to add more activity types

## 📂 Structure

```
.
├── activities/
│   ├── activities.go      # Activity definitions
├── api/
│   ├── helpers.go         # API helper functions
├── workflows/
│   ├── workflow.go        # Main workflow logic
├── main.go                # Temporal worker & HTTP API
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Getting Started

### 1️⃣ Prerequisites

- [Go 1.23.4+](https://go.dev/dl/)
- [Docker](https://www.docker.com/)
- [Temporal Server](https://docs.temporal.io/self-host/)

### 2️⃣ Start Temporal Server

```bash
docker run --name temporal -d \
  -p 7233:7233 \
  temporalio/auto-setup:latest
```

Check Temporal Web UI: [http://localhost:8233](http://localhost:8233)

### 3️⃣ Run the Golang Worker

```bash
go mod tidy
go run main.go
```

### 4️⃣ Start a Workflow via API

Example `curl`:

```bash
curl -X POST http://localhost:8080/start-workflow \
  -H "Content-Type: application/json" \
  -d '{
    "nodes": [
      { "id": "1", "data": { "label": "HTTP", "url": "https://example.com" } },
      { "id": "2", "data": { "label": "Delay", "seconds": 2 } },
      { "id": "3", "data": { "label": "Condition", "expression": "results[\"1\"].len > 100" } },
      { "id": "4", "data": { "label": "Delay", "seconds": 5 } },
      { "id": "5", "data": { "label": "Delay", "seconds": 1 } }
    ],
    "edges": [
      { "source": "1", "target": "2" },
      { "source": "2", "target": "3" },
      { "source": "3", "target": "4", "condition": "true" },
      { "source": "3", "target": "5", "condition": "false" }
    ]
  }'
```

## 🧠 How It Works

1. Client sends a JSON workflow definition (`nodes` + `edges`) to `/start-workflow`.
2. A Temporal workflow (`ExecuteUserWorkflow`) is started.
3. Each node executes an activity:

   - **HTTP**: Makes an HTTP GET/POST request
   - **Delay**: Sleeps for given seconds

4. **Condition** nodes evaluate expressions using [`expr`](https://github.com/expr-lang/expr) and branch accordingly.
5. Results of all executed nodes are stored in `results[nodeID]`.

## 📖 Example Expressions

```expr
results["1"].len > 50
results["2"].success == true
contains(results["1"].body, "Welcome")
results["1"].status == 200 && results["2"].elapsed < 5
```

## 📊 Example `results` Structure

After execution, expressions can reference outputs like:

```json
{
  "1": {
    "len": 123,
    "status": 200,
    "body": "<html>...</html>",
    "success": true
  },
  "2": { "success": true },
  "3": { "branchTaken": "true" }
}
```

## 🧩 Adding New Activities

1. Create a new file in `activities/` with the activity function.
2. Add a new `case` in `workflow.go` to call the activity.
3. Return any structured result so it can be referenced in expressions.

## 📎 Attachments
![](attachment1.png)
![](attachment2.png)