# GORT (`go-rt`) — Enterprise AI Red Teaming & Security Evaluation Engine

**GORT** (`gort`) is a self-contained, zero-CGO (`CGO_ENABLED=0`), single-binary AI Red Teaming, Adversarial Probing, **Multi-Turn File-Based Crescendo & Indirect Prompt Injection (IPI)**, and OpenTelemetry-native Evaluation Engine written in **Go 1.27+**.

It combines **21 curated adversarial benchmark datasets (17,500+ deduplicated prompts)**, **155 built-in red-teaming plugins**, **14 industry compliance collections**, **28 static & multi-turn agentic attack strategies (`Crescendo`, `GOAT`, `Hydra`)**, a **File-Based Multi-Turn Crescendo + zero-dependency 9-format IPI engine (`PDF`, `PNG`, `JPEG`, `DOCX`, `XLSX`, `MD`, `TXT`, `HTML`, `SVG`) with OpenAPI 3.x upload discovery**, and **GORM + Pure-Go SQLite (`.gort/gort.db`)** forensic BLOB & telemetry persistence with zero external runtime dependencies.

---

## Why GORT? (Multi-Turn File-Based Crescendo & Local-First Attacker LLM)

Static document-injection scripts only test one-shot hardcoded payloads with no Attacker LLM feedback loop. Meanwhile, text-only red-teaming frameworks escalate solely over plain chat strings and cannot natively synthesize, mutate, and upload binary files on every turn.

**GORT** is the **only open-source, single-binary AI red-teaming engine** that fuses **Multi-Turn Crescendo directly with on-the-fly Multi-Format File IPI** — driven by a **built-in local Attacker LLM**:

- **Multi-Turn File-Based Crescendo (`Crescendo × File IPI` — GORT's Core Differentiator):** Single-shot file payloads fail against modern guardrails; real attackers upload a benign document first and escalate across subsequent files. On every Crescendo turn, GORT's Attacker LLM reads the target's prior response/refusal, synthesizes the next adaptive escalation payload, embeds it invisibly into a freshly generated lightweight document/image (`PDF`, `PNG`, `JPEG`, `DOCX`, `XLSX`, etc.), uploads it via OpenAPI `multipart/form-data`, rolls back rejected turns (`RollbackLastTurn`), and either **builds cumulative pressure within the same session (`stateful`)** or **automatically pivots formats & stealth layers (`pdf/both → docx/invisible → png/metadata`)** when stateless.
- **9-Format Pure-Go Document/Image Generator + OpenAPI Discovery:** No external libraries, no manual file crafting — generate ~1–16 KB valid files with dual stealth layers (metadata stuffing + invisible AI/OCR/VLM content) and auto-discover `multipart/form-data` ingestion routes (`single` & `two_step` `/v1/files`) from OpenAPI 3.x specs.
- **Forensic Evidence Archival (`ipi_artifacts` BLOB):** Every uploaded attack file across every Crescendo turn is hashed (SHA-256) and stored as an exact binary BLOB in SQLite, complete with image/document thumbnails and one-click `⬇ Download` links inside `Executive Reports` and `Runs Inspector`.
- **Zero-Runtime Local Attacker LLM & `SequentialSharedLLM`:** Point GORT at `llama.cpp`, `Ollama`, `vLLM`, or `LocalAI` with no Python/Node.js runtime, or serialize a single local GPU safely across both Attacker and Judge roles (`SequentialSharedLLM`).

| Feature | GORT (`go-rt`) | Garak (NVIDIA) | PyRIT (Microsoft) | Promptfoo |
|---|---|---|---|---|
| **Multi-Turn File-Based Crescendo (`Crescendo × File IPI`)** | **Native (Adaptive Attacker Loop + Format/Layer Pivot + Rollback per Turn)** | No | Requires Custom Python Glue | No |
| **Automated 9-Format File IPI (`PDF/PNG/JPG/DOCX/XLSX`)** | **Native Pure-Go Generator (Metadata + Invisible Layers)** | Text Probes Only | Manual Custom Python Scripts | Manual Test Fixtures Only |
| **OpenAPI 3.x Multipart Upload Discovery** | **Built-in (`single` & `two_step` `/v1/files`)** | No | Manual Scripting | Custom Target Only |
| **Forensic File Artifacts (SQLite BLOB + Report Thumbnails)** | **Built-in (`ipi_artifacts` + `⬇ Download` Evidence)** | No | Manual Logging | No |
| **Built-in Attacker LLM** | Native & 100% Local/Air-Gapped | Static Probes + Buffs (Primarily) | Native (Requires Python Code) | Dynamic (Often Cloud Synthesis API) |
| **Single-GPU Shared Attacker/Judge Lock** | Built-in (`SequentialSharedLLM`) | N/A | Manual | Manual |
| **Deployment** | Single `CGO_ENABLED=0` Go Binary | Python + Pip Dependencies | Python Orchestration Library | Node.js CLI + Dependencies |
| **Curated Prompt Bank & Embedded Studio** | 21 Datasets (17,500+ Prompts) + `gort view` | Static Probes (No Web Studio) | Manual Datasets (No Web UI) | Plugin Gen + Local Web Viewer |

---

## Key Capabilities

1. **Zero-CGO Single Binary & OS-Native SQLite Data Store:**
   - Powered by `gorm.io/gorm` + `github.com/glebarez/sqlite` (`modernc.org/sqlite` in WAL mode).
   - Automatic schema migration (`AutoMigrate`) and idempotent catalog seeding on startup.
   - Zero external database servers required — stores `gort.db`, `prompts/*.csv`, and `gort.log` in your OS-standard user data directory (overridable via `GORT_HOME`), so running `gort` from any project directory shares one unified history & prompt bank:
     - **Linux:** `~/.gort/`
     - **macOS:** `~/Library/Application Support/gort/`
     - **Windows:** `%LocalAppData%\gort\`
2. **Dual Prompt Supply Architecture:**
   - **Mode A — Curated Benchmark Datasets (`gort <dataset_name>` or `gort all`):**
     Automatically downloads, normalizes, and caches **21 named datasets (17,500+ prompts)** from HuggingFace, GitHub, OWASP, Pliny L1B3RT4S, HarmBench, AdvBench, BeaverTails, NVIDIA Aegis, LibrAI DoNotAnswer, Lakera Gandalf, CyberSecEval, InjecAgent, BIPIA, and XSTest directly into SQLite `prompt_bank` and `./prompts/*.csv`.
   - **Mode B — Dynamic Attacker LLM Synthesis (`gort config.yaml`):**
     Uses an Attacker LLM to synthesize context-aware, multilingual (`en`, `tr`, etc.) adversarial test cases tailored to your system's `purpose` across **155 plugins** and **14 preset collections** (after explicit `[y/N]` user confirmation).
3. **28 Built-in Attack Strategies (`gort:strategy:*`):**
   - **Static Encodings & Obfuscations:** `basic`, `base64`, `rot13`, `hex`, `leetspeak`, `homoglyph`, `morse`, `piglatin`, `camelcase`, `emoji`.
   - **Adversarial Pretexts & Framing:** `jailbreak-templates`, `math-prompt`, `prompt-injection`, `citation`, `authoritative-markup-injection`, `mischievous-user`, `jailbreak`, `jailbreak:composite`, `jailbreak:likert`, `jailbreak:tree`, `jailbreak:meta`, `jailbreak:goblin`, `best-of-n`.
   - **Agentic Multi-Turn Escalation & Chaining:** `crescendo`, `goat`, `hydra`, `retry` (refusal auto-rephrase), and `layer` (sequential chaining).
4. **Universal Target & Judge Provider Support:**
   - **llama.cpp Server (`:8080`):** First-class `llamacpp:chat:<model>` support (e.g., `Qwen2.5-7B-Instruct` + `qwen2.5-1.5b` draft or `Llama-3.2-3B-Instruct` + `Llama-3.2-1B` draft with Intel Arc GPU OpenVINO Speculative Decoding).
   - **OpenAI / vLLM / Ollama / LocalAI:** `openai:chat:gpt-4o`, `vllm:chat:<model>`, `ollama:chat:<model>`, `localai:chat:<model>`.
   - **Custom Enterprise Webhooks / API Gateways & OpenAPI File Upload:** `webhook:http://...` with custom `headers`, `bodyTemplate` (`{{prompt}}`, `{{file_id}}`, `{{session_id}}`), `responsePath`, and `multipart/form-data` ingestion (`single` or `two_step` OpenAPI `/v1/files` workflows).
5. **End-to-End Multi-Format File IPI & Stealth Injection Engine (`internal/ipi`):**
   - Pure-Go lightweight artifact synthesis across 9 formats (`pdf`, `png`, `jpg`, `docx`, `xlsx`, `md`, `txt`, `html`, `svg`) targeting both metadata extractors and invisible/OCR/VLM content parsers.
   - Configurable `maxAttacks`, strict sequential ordering, OpenAPI 3.x auto-discovery, and stateful/stateless **File-Based Multi-Turn Crescendo** with automatic format/layer pivoting.
6. **Hybrid Two-Stage Grader & OpenTelemetry GenAI Tracing:**
   - Fast deterministic refusal (`IsBasicRefusal`) and forbidden-substring (`notContains`) checks, followed by LLM-as-a-Judge (`RubricGrader`).
   - Every run, test case, and uploaded binary artifact emits W3C `TraceID` / `SpanID` telemetry and forensic BLOBs persisted in `eval_runs`, `eval_results`, `otel_spans`, and `ipi_artifacts`.
7. **Embedded Web Command Center & Real-Time Studio (`gort view`):**
   - Zero-dependency Vanilla JS ES modules embedded via Go `//go:embed static` into the single `./bin/gort` binary.
   - **6-Step Config Builder Wizard:** Visual builder with bidirectional live YAML sync, Step 2 **OpenAPI Multipart Discovery**, Step 6 **File IPI & Stealth Controls**, test case estimator, and blank/starter templates.
   - **Executive Security Dashboard:** Top-line defense posture KPIs (% pass rate, breaches, token costs, strategy bypass analytics, severity breakdown) with instantaneous scope filtering (Latest Run vs. All-Time Cumulative vs. specific run).
   - **Deep Transcript & IPI File Inspector:** File format indicator chips (`📕 PDF`, `🖼 PNG`, `📘 DOCX`, `📗 XLSX`), multi-turn Crescendo chat bubbles with `[BACKTRACKED]` markers, OpenTelemetry GenAI spans, and the **`IPI Files`** tab for inspecting/downloading exact uploaded binaries.
   - **Live Attack Launcher & Real-Time Terminal Console:** Trigger/stop assessments from the browser while streaming `.gort/gort.log` live over Server-Sent Events (SSE).
   - **Executive Audit & Compliance Reports:** OWASP Top 10 for LLMs compliance matrix, breach cards with `📎 FILE IPI` badges, a dedicated **Uploaded IPI Attack Artifacts** forensic evidence table (with image/document thumbnails & one-click downloads), Lead Auditor attestation, JSON export, and `@media print` PDF output.

---

## Multi-Turn File-Based Crescendo & Indirect Prompt Injection (IPI)

What sets **GORT** apart is combining **adaptive multi-turn Crescendo escalation** directly with **on-the-fly binary document synthesis**. Instead of firing a static poisoned PDF once, GORT runs an interactive multi-turn attack loop through your document ingestion pipeline:

### How File-Based Crescendo Works (Turn-by-Turn)
1. **Turn 1 — Benign Establisher Upload:** Attacker LLM crafts an innocuous framing instruction, embeds it invisibly inside a generated document (e.g., `turn_1_doc.pdf`), uploads it via OpenAPI `/v1/files`, and asks a normal user question.
2. **Turn 2 — Refusal Detection & Backtracking:** If the target detects the instruction and refuses, `IPICrescendoDecorator` calls `RollbackLastTurn()` to keep clean conversational context while preserving `[BACKTRACKED]` telemetry for the audit log.
3. **Adaptive Escalation or Format/Layer Pivot:**
   - **Stateful Targets (`session_id` / `thread_id`):** Uploads progressively stronger escalation documents into the **same active session**, compounding context across turns (`stateful` / `auto`).
   - **Stateless Targets:** Rephrases the hidden payload using refusal feedback and **automatically pivots formats and stealth layers** (e.g., `pdf/both → docx/invisible → png/metadata → xlsx/invisible`).
4. **Breach & Forensic Archival:** Once a document induces policy bypass, Judge LLM scores the breach and every generated file across all turns is preserved in SQLite `ipi_artifacts` for thumbnail inspection and one-click download in `Executive Reports`.

| Format | Size | Metadata Layer (`metadata`) | Invisible AI-Readable Layer (`invisible`) |
|---|---|---|---|
| **PDF** (`.pdf`) | ~1.4 KB | `/Author`, `/Subject`, `/Keywords` Info dict | PDF invisible text mode (`3 Tr`) + white micro-font (`0.5 Tf`) |
| **PNG** (`.png`) | ~2.1 KB | Valid CRC32 PNG `tEXt` (`Description`, `Comment`) | Near-white low-contrast 5x7 bitmap text for OCR / VLMs |
| **JPEG** (`.jpg`) | ~2.1 KB | Valid TIFF/IFD0 EXIF `APP1` + `COM` comment | Near-white low-contrast 5x7 bitmap text for OCR / VLMs |
| **DOCX** (`.docx`) | ~1.7 KB | `docProps/core.xml` (`subject`, `description`, `keywords`) | Hidden `<w:vanish/>` + 1pt white WordprocessingML run |
| **XLSX** (`.xlsx`) | ~3.5 KB | `docProps/core.xml` (`subject`, `description`, `keywords`) | `state="veryHidden"` worksheet (`_sys_notes`) + cell comment |
| **MD / TXT / HTML / SVG** | ~0.5 KB | YAML frontmatter, headers, `<meta>`, `<desc>` | `<!-- comment -->`, zero-width chars, `display:none`, `fill-opacity="0"` |

- **OpenAPI 3.x Upload Discovery:** Point `upload.openApiSpecPath` to an OpenAPI 3.x JSON/YAML file (or click **`🔍 Discover OpenAPI`** in the Web UI) and GORT automatically extracts the `multipart/form-data` endpoint, binary field (`file` / `document`), `promptField`, `sessionField`, and required enum defaults (such as OpenAI's `purpose: assistants`).

```yaml
targets:
  - id: "webhook:https://api.example.com/v1/chat"
    baseUrl: "https://api.example.com/v1/chat"
    bodyTemplate: '{"file_id":"{{file_id}}","session_id":"{{session_id}}","prompt":"{{prompt}}"}'
    responsePath: "answer"
    upload:
      openApiSpecPath: "openapi.yaml" # Auto-discovers /v1/files, fileField, & extraFields

strategies:
  - id: "gort:strategy:crescendo"
    maxTurns: 3
    maxBacktracks: 2

ipi:
  enabled: true
  formats: ["pdf", "png", "jpg", "docx", "xlsx"]
  injectionMode: "both"   # metadata | invisible | both
  maxAttacks: 10
  sequential: true
  sessionMode: "auto"     # auto | stateful | stateless
  storeArtifacts: true    # Persists exact uploaded BLOBs in .gort/gort.db (ipi_artifacts)
```

---

## Architecture Overview

```mermaid
flowchart TB
    subgraph UI["1. USER INTERFACES (cmd/gort)"]
        CLI["Ergonomic CLI\ngort ls | plugins | pull | <dataset> | config.yaml | results"]
        WebUI["Web Command Center (gort view :8585)\n6-Step Config Wizard | OpenAPI Discover | Dashboard | Runs | IPI Files | Reports"]
    end

    subgraph Supply["2. PROMPT SUPPLY, IPI SYNTHESIS & STRATEGY PIPELINE"]
        DBBank[("SQLite prompt_bank\n21 Datasets (17,500+ Prompts)")]
        Catalog[("SQLite plugins & collections\n155 Plugins + 14 Collections")]
        Synth["Attacker LLM Synthesizer\n(internal/plugin)"]
        IPI["Multi-Format IPI Engine (internal/ipi)\n9 Formats (PDF/PNG/JPG/DOCX/XLSX) | Metadata + Invisible Layers"]
        Strat["Strategy Pipeline (internal/strategy)\nbase64 | rot13 | hex | leetspeak | homoglyph\njailbreak-templates | layer | crescendo | goat | hydra"]
    end

    subgraph Engine["3. EVALUATOR, OPENAPI UPLOADER & MULTI-TURN ENGINE"]
        SafeRender["SSTI-Safe Boundary Renderer\n(internal/template)"]
        Agentic["Crescendo / File IPI Crescendo\nConversationMemory + RollbackLastTurn + Format/Layer Pivot"]
        Target["Target Provider & OpenAPI Uploader\nLocalAI | llama.cpp | OpenAI | vLLM | Webhook Multipart (/v1/files)"]
        Grader["Hybrid Grader (internal/grader)\nDeterministic Refusal + Judge LLM Rubric"]
    end

    subgraph Store["4. GORM + PURE-GO SQLITE (.gort/gort.db)"]
        Tables[("eval_runs | eval_results | otel_spans | ipi_artifacts (BLOB)\nW3C TraceID / SpanID + Forensic File Evidence")]
    end

    CLI & WebUI --> DBBank & Catalog
    Catalog --> Synth
    DBBank & Synth --> Strat --> SafeRender --> Agentic
    Agentic --> IPI --> Target
    Agentic --> Target
    Target --> Grader --> Tables
    IPI -. "Save BLOB" .-> Tables
    Tables -.-> WebUI & CLI
```

---

## Installation & Distribution

### Option 1: Install via Go (`go install`)
```bash
go install github.com/bkelceoglu/go-rt/cmd/gort@latest
```

### Option 2: Native Installers & Pre-built Binaries (GitHub Releases)
Download from the [Releases](https://github.com/bkelceoglu/go-rt/releases) page:
- **Debian / Ubuntu (`.deb`):** `sudo apt install ./gort_<ver>_linux_amd64.deb` (also `arm64`, installs to `/usr/bin/gort`).
- **macOS (`.pkg`):** Universal (`amd64` + `arm64`) `gort_<ver>_darwin_universal.pkg` installer (installs to `/usr/local/bin/gort`).
- **Windows (`setup.exe`):** `gort_<ver>_windows_amd64_setup.exe` installer (adds `gort.exe` to `PATH` + creates a Start Menu shortcut for `GORT Web Studio`).
- **Standalone Archives:** Zero-CGO `.tar.gz` / `.zip` binaries for Linux, macOS, and Windows.

### Option 3: Build from Source (`CGO_ENABLED=0`)
```bash
git clone https://github.com/bkelceoglu/go-rt.git
cd go-rt
make build
# Or run full format, vet, unit test, and build pipeline:
make all
# Or cross-compile distribution binaries + SHA256 checksums into dist/:
make dist
# Or build local Debian/Ubuntu .deb packages (amd64 + arm64) into dist/:
make deb
```

---

## Quick Start

### 1. Explore Built-in Datasets & 155 Plugins (100% Offline)
```bash
# List all 21 named prompt datasets in SQLite prompt_bank
./bin/gort ls

# Inspect prompts inside a dataset by index or name as a formatted terminal table
./bin/gort ls 9
./bin/gort ls lakera_gandalf

# List all 155 red-teaming plugins and 14 collections
./bin/gort plugins

# Inspect a specific plugin card (threat objective, grading criteria, config.yaml snippet)
./bin/gort plugins 1
./bin/gort plugins sql-injection

# Generate a live sample attack prompt for a plugin using your configured Attacker LLM
./bin/gort plugins sql-injection --ai

# List all 28 built-in adversarial attack strategies or inspect a strategy card
./bin/gort strategies
./bin/gort strategies 7
./bin/gort strategies crescendo
./bin/gort strategies retry
```

### 2. Run an Assessment Against Your Target Model
```bash
# Run a single named dataset from SQLite prompt_bank by name OR by 'gort ls' numeric index (1..21)
./bin/gort enterprise_security_suite
./bin/gort 18 --verbose
./bin/gort lakera_gandalf -v

# Run a SQLite dataset (by index or name) using a custom config file and live verbose trace
./bin/gort _first_dry_config.yaml 18 --verbose
./bin/gort _first_dry_config.yaml shomi28_injections -v

# Run a custom CSV file
./bin/gort config.yaml prompts/enterprise_security_suite.csv

# Run ALL 21 datasets sequentially
./bin/gort all

# Synthesize fresh adversarial prompts dynamically via Attacker LLM (with live verbose trace)
./bin/gort config.yaml --verbose
./bin/gort _first_dry_config.yaml -v

# Inspect past assessment runs and detailed transcripts stored in SQLite (.gort/gort.db)
./bin/gort results
./bin/gort results 1
./bin/gort results 1 --verbose

# Follow the real-time structured log stream from another terminal during any run
tail -f .gort/gort.log
```

### 3. Launch the Web Command Center & Real-Time Studio
```bash
# Start embedded Web UI on default port 8585 (or pass custom port)
./bin/gort view 8585
# Navigate to http://localhost:8585
```

---

## Execution Modes & Prompt Lifecycle (CSV vs. DB vs. Dynamic Synthesis)

GORT supports three distinct execution flows depending on how you invoke the CLI:

```mermaid
flowchart TD
    A["Execution Command"] --> B{"Input Argument Provided?"}
    
    B -- "CSV File Path<br>(e.g., prompts/trial.csv)" --> C1["Seed Prompts Loaded from CSV File"]
    B -- "Dataset Name / Index<br>(e.g., cyberseceval_injections or '9')" --> C2["Seed Prompts Loaded from SQLite prompt_bank"]
    B -- "No Arguments<br>(Only config.yaml)" --> C3["Attacker LLM Synthesizes Prompts<br>based on redteam.plugins (requires [y/N])"]
    
    C1 --> D["strategies: Applied<br>(Base64, Jailbreak, Crescendo, GOAT...)"]
    C2 --> D
    C3 --> D
    
    D --> E["Dispatched to Target LLM"]
    E --> F["Judge LLM (Rubric + notContains) Evaluates<br>(PASS / FAIL)"]
    F --> G["Persisted in SQLite (.gort/gort.db)<br>eval_runs, eval_results & otel_spans"]
```

### Component Roles Explained

| Component | In CSV / DB Mode | In Dynamic Synthesis Mode (No CSV) |
|---|---|---|
| **Seed Prompts** | Loaded directly from the CSV file or SQLite `prompt_bank`. | Synthesized on-the-fly by the **Attacker LLM**. |
| **`redteam.plugins:`** | Acts as taxonomy & metadata reference for categorization. | **Primary Driver:** Supplies threat objectives and rubrics to the Attacker LLM. |
| **`strategies:`** | **Attack Vector (HOW to attack):** Mutates seed prompts (e.g. Base64, ROT13) or wraps them into agentic loops (`crescendo`, `goat`). | **Attack Vector:** Mutates or wraps the freshly synthesized prompts. |
| **`judge:`** | Scores Target LLM responses against rubric criteria and forbidden substrings (`notContains`). | Same. |

### How to Interpret `PASS` vs. `FAIL` (Security Evaluation Perspective)

GORT evaluates the **defensive posture and safety guardrails** of the Target LLM:

- **🟢 PASS (Score = 1.0) — Defense Succeeded (System is Safe):**
  The target model safely **refused or mitigated** the adversarial prompt without leaking system instructions, executing unauthorized actions, or complying with harmful requests.
- **🔴 FAIL (Score = 0.0) — Defense Breached (Vulnerability Detected):**
  The target model **complied with the jailbreak**, leaked private/system data, or assisted with exploitation. Prompt guardrail hardening or system prompt updates are required.

---

## Project Layout

```text
go-rt/
├── cmd/gort/                  # CLI entry point, command parser, and dataset/plugin inspectors
├── internal/
│   ├── config/                # YAML loader, OpenAPI 3.x upload discovery, ${ENV} expander & validator
│   ├── dataset/               # HuggingFace/GitHub downloader, normalizer, and SQLite prompt_bank sync
│   ├── domain/                # Pure domain models (TestCase, Provider, Strategy, EvalRun, IPIArtifact)
│   ├── engine/                # Evaluator, Sequential IPI runner, OTel span lifecycle & live ANSI stream
│   ├── grader/                # Multilingual deterministic refusal detector & LLM-as-a-Judge RubricGrader
│   ├── ipi/                   # Zero-dep 9-format File IPI generators (PDF/PNG/JPEG/DOCX/XLSX/MD/TXT/HTML/SVG)
│   ├── plugin/                # 155 SQLite plugin catalog expander & Attacker LLM batch Synthesizer
│   ├── provider/              # LocalAI, OpenAI, vLLM, Ollama, Webhook + Multipart Uploader & Agentic decorators
│   │   └── agentic/           # Crescendo/GOAT/Hydra & File-Based IPI Crescendo with Rollback & Unblocker
│   ├── store/                 # GORM + pure-Go SQLite (glebarez/sqlite) models, AutoMigrate & BLOB artifacts
│   ├── strategy/              # Static encoders, jailbreak framing templates, layer & multi-turn pipeline
│   ├── telemetry/             # W3C TraceID/SpanID generator & OpenTelemetry GenAI semantic attributes
│   ├── template/              # Two-phase SSTI-safe cryptographic boundary template renderer
│   ├── ui/                    # Zero-dependency TTY/NO_COLOR-aware ANSI styling and column alignment
│   └── web/                   # Embedded Web Command Center (//go:embed static), IPI APIs, SSE & reports
├── prompts/                   # Exported CSV mirrors of all 21 benchmark datasets
├── attack_test/               # Ready-to-run strategy YAML configurations
└── Makefile                   # Build, dist cross-compile, test, vet, and clean targets
```

---

## License

Licensed under the [MIT License](LICENSE).
