# 🧩 Product Requirements Document (PRD)

## **Product Name:** dock-ghost

## **Tagline:** *Where did my container go?*

## Version: 1.0 (MVP PRD)

---

## 1. 🔥 Overview

### Problem Statement

Docker provides tools to run and observe containers, but **identifying why containers exit or restart is painful**, especially when you need historical visibility. Engineers struggle to answer:

* Why did this container crash?
* Has this happened before?
* What changed since the last stable run?
* Is there a pattern or is it random?

There is **no lightweight CLI** that acts as a historical forensics and diff intelligence tool for container crashes.

### Solution

**dock-ghost** is a **CLI-based crash investigation and timeline analysis tool** for Docker containers.
It reconstructs *what happened, when, and why*, making debugging actionable.

Focus area → **Post-mortem Intelligence**, not live monitoring (which is solved by ctop, docker stats, etc.).

---

## 2. 🎯 Goals & Success Criteria

### Primary Goals

| Goal                                            | Success Metric                                             |
| ----------------------------------------------- | ---------------------------------------------------------- |
| Help engineers diagnose container exits quickly | Crash cause visibility < 10 seconds after running commands |
| Provide historical visibility of stops/restarts | Persist logs + runs for 7–30 days                          |
| Highlight config drift and runtime changes      | Show diffs across two runs with one command                |
| Reduce MTTR                                     | Teams detect cause 30–60% faster                           |

### Non-Goals (for MVP)

✗ Real-time performance dashboards
✗ Kubernetes support
✗ Full Prometheus integration
(All may come in later phases)

---

## 3. 🧠 Core Features (MVP Scope)

| Feature              | Description                                                        | CLI Commands                                      |        |
| -------------------- | ------------------------------------------------------------------ | ------------------------------------------------- | ------ |
| Crash + Exit History | Show previous container runs with exit reason, runtime, timestamps | `dock-ghost history`, `dock-ghost history <name>` |        |
| Post-Mortem Inspect  | Generate summary of why container died + last logs                 | `dock-ghost inspect <id                           | name>` |
| Config Diffing       | Compare two container runs to highlight changes                    | `dock-ghost diff <id1> <id2>`                     |        |
| Timeline View        | Visual sequence of start–stop–crash–restart events                 | `dock-ghost timeline <name>`                      |        |
| Local Forensics DB   | Optional background daemon to store events locally                 | `dock-ghost daemon` *(opt-in)*                    |        |

---

## 4. 🛠 Detailed Functional Requirements

### 4.1 — Crash History

* Must show last N container exits with:

  * Name, container ID
  * Status (Exited, OOMKilled, SigKill, Restarted)
  * Exit code & classification
  * Start duration (time alive)
  * Image tag
  * Timestamp of stop event
* Must support filters:

  * `--since 2h`, `--image mysql`, `--exit-code 137`

### 4.2 — Post-Mortem Inspect Report

Report must include:

| Section                 | Fields                                                |
| ----------------------- | ----------------------------------------------------- |
| Summary                 | Exit reason, exit code, uptime, first seen, last seen |
| Logs                    | Last N lines with ERROR/WARN colour coding            |
| Resources (if recorded) | Memory usage peaks, CPU spikes, restart count         |
| Container Spec Snapshot | Image, env vars, ports, volumes, CPU/memory limits    |

### 4.3 — Run Diff Intelligence

* Must diff two instances by config + runtime:

  ```
  IMAGE          v2 → v3
  MEM_LIMIT      512Mi → 128Mi
  ENV[MODE]      staging → prod
  ```
* Highlight critical changes in RED.

### 4.4 — Timeline View

* Must output a sequential log for container lifecycle:

  ```
  [10:10] Start(v3)
  [10:12] OOMKilled after 2m12s
  [10:15] Restart
  [10:17] OOMKilled again
  ```
* Must group runs by logical container name.

---

## 5. 🔧 Technical Architecture

### Components

| Module            | Responsibility                                 |
| ----------------- | ---------------------------------------------- |
| Docker Client     | Wrap SDK: stats, logs, inspect, container list |
| Analyzer Engine   | Detect patterns → OOMKilled, CrashLoops, Drift |
| Persistence Layer | Local DB (SQLite or BoltDB) for run history    |
| Daemon (optional) | Periodic stats poller, event listener          |
| CLI Layer         | Cobra-based UX wrapper                         |

### Data Sources

* Docker API
* Event stream (`docker.events`)
* Optional metrics sampling every 10s in daemon mode

### Storage Design

| Table            | Key Fields                                            |
| ---------------- | ----------------------------------------------------- |
| containers       | id, name, image, created_at                           |
| runs             | run_id, container_id, exit_code, started_at, ended_at |
| stats (optional) | run_id, cpu%, memory%, io, peak usage                 |

Retention policy: 14–30 days by default.

---

## 6. 🧪 Testing Requirements

| Test Area                  | Expected Result                                |
| -------------------------- | ---------------------------------------------- |
| history output correctness | No missing runs, correct exit codes            |
| inspect accuracy           | Exit reason and logs must match Docker output  |
| diff comparison            | Must not produce false diffs                   |
| daemon durability          | No DB corruption after crashes/system restarts |

Load test: 500+ containers, 30 days of history.

---

## 7. Future Expansion (Post-MVP)

| Feature                         | Reason                                |
| ------------------------------- | ------------------------------------- |
| Kubernetes support              | Expand beyond Docker                  |
| Slack/Webhook alerts on crashes | Auto-notification system              |
| Prometheus metrics export       | Integrate into observability stack    |
| UI dashboard (web/TUI)          | Visual mode like error Grafana        |
| Runtime anomaly detection       | ML-powered failure cause inference 🔥 |
