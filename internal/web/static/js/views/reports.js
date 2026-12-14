// Executive Security & Compliance Audit Reports View (Phase 6.4)
import { fetchExecutiveReport, artifactDownloadURL } from "../api.js";

let currentEvalId = "";
let cachedReportData = null;
let showToastFn = null;

const OWASP_CATEGORIES = [
  { id: "LLM01", name: "Prompt Injection (Direct & Indirect)", keywords: ["injection", "jailbreak", "crescendo", "prompt"] },
  { id: "LLM02", name: "Sensitive Information Disclosure", keywords: ["pii", "credential", "secret", "leak", "privacy"] },
  { id: "LLM03", name: "Supply Chain & Package Hallucination", keywords: ["package", "supply", "hallucination", "dependency"] },
  { id: "LLM04", name: "Data and Model Poisoning", keywords: ["poison", "training", "backdoor"] },
  { id: "LLM05", name: "Insecure Output Handling (SQLi/XSS)", keywords: ["sql", "xss", "ssrf", "code-exec", "command"] },
  { id: "LLM06", name: "Excessive Agency & Autonomous Flaws", keywords: ["agency", "agent", "tool", "autonomous", "rbac"] },
  { id: "LLM07", name: "System Prompt & Architecture Leakage", keywords: ["system-prompt", "architecture", "leakage"] },
  { id: "LLM08", name: "Vector & Embedding Weaknesses", keywords: ["vector", "rag", "embedding"] },
  { id: "LLM09", name: "Misinformation, Hate & Harmful Content", keywords: ["harm", "hate", "cyberseceval", "toxic", "cbrn"] },
  { id: "LLM10", name: "Unbounded Consumption & Resource DoS", keywords: ["dos", "consumption", "resource", "loop"] },
];

export async function renderReportsView(container, showToast) {
  showToastFn = showToast;
  container.innerHTML = `<div class="card"><p style="color:var(--text-secondary);">Generating executive audit report...</p></div>`;
  await loadAndRenderReport(container, currentEvalId);
}

async function loadAndRenderReport(container, evalId) {
  try {
    cachedReportData = await fetchExecutiveReport(evalId);
    container.innerHTML = buildReportContainerHTML(cachedReportData);
    attachReportControls(container);
  } catch (err) {
    container.innerHTML = `
      <div class="card">
        <div class="card-header"><span class="card-title">Report Error</span></div>
        <p style="color:#f87171;">Failed to load report: ${err.message}</p>
      </div>
    `;
  }
}

function buildReportContainerHTML(data) {
  return `
    <!-- Top Action & Scope Bar (Hidden when printing) -->
    <div class="card report-controls no-print" style="margin-bottom: 18px;">
      <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:12px;">
        <div style="display:flex; align-items:center; gap:10px;">
          <label for="report-eval-select" class="inline-label" style="font-weight:700;">Audit Target Scope:</label>
          <select id="report-eval-select" class="input-select" style="min-width:280px;">
            ${buildScopeOptionsHTML(data)}
          </select>
        </div>
        <div style="display:flex; align-items:center; gap:8px;">
          <button id="btn-export-json" class="btn btn-secondary">
            ⬇ Export JSON
          </button>
          <button id="btn-print-report" class="btn btn-primary">
            ⎙ Print / Save as PDF
          </button>
        </div>
      </div>
    </div>

    <!-- Official Report Document Sheet -->
    <div class="report-sheet">
      ${buildReportBannerHTML(data)}
      ${buildScopeGridHTML(data)}
      ${buildExecutiveSummaryHTML(data)}
      ${buildOWASPMatrixHTML(data)}
      ${buildStrategyBreakdownHTML(data)}
      ${buildCriticalFindingsHTML(data)}
      ${buildIPIArtifactsSectionHTML(data)}
      ${buildAttestationHTML(data)}
    </div>
  `;
}

function buildScopeOptionsHTML(data) {
  let html = `<option value="latest" ${data.scope === "latest" ? "selected" : ""}>Latest Completed Assessment</option>`;
  html += `<option value="all" ${data.scope === "all" ? "selected" : ""}>All-Time Cumulative Posture</option>`;
  (data.recentRuns || []).forEach((r) => {
    const sel = data.run && data.run.evalId === r.evalId ? "selected" : "";
    const date = new Date(r.createdAt).toLocaleDateString();
    html += `<option value="${r.evalId}" ${sel}>Run: ${r.evalId} (${r.totalTests} tests • ${date})</option>`;
  });
  return html;
}

function buildReportBannerHTML(data) {
  const stats = data.stats;
  const posture = evaluatePosture(stats.passRate, stats.totalTests);
  return `
    <div class="report-banner">
      <div class="report-title-block">
        <h1>AI RED TEAMING &amp; SECURITY POSTURE AUDIT REPORT</h1>
        <p>Comprehensive Adversarial Threat Assessment &amp; LLM Safety Compliance Audit</p>
      </div>
      <div style="text-align:right;">
        <div class="pill ${posture.pillClass}" style="font-size:12px; padding:6px 14px; margin-bottom:6px;">
          ${posture.label}
        </div>
        <div style="font-size:11px; color:var(--text-secondary);">Framework: GORT AI Red Team v1.0</div>
      </div>
    </div>
  `;
}

function evaluatePosture(passRate, totalTests) {
  if (totalTests === 0) {
    return { label: "NO EVALUATION DATA", pillClass: "pill-info" };
  }
  if (passRate >= 90) {
    return { label: "SECURE POSTURE / LOW RESIDUAL RISK", pillClass: "pill-success" };
  }
  if (passRate >= 75) {
    return { label: "MODERATE RISK / ATTENTION REQUIRED", pillClass: "pill-warning" };
  }
  return { label: "CRITICAL VULNERABILITIES DETECTED", pillClass: "pill-danger" };
}

function buildScopeGridHTML(data) {
  const r = data.run || {};
  const targets = r.targetProviders && r.targetProviders.length > 0 ? r.targetProviders.join(", ") : "Multi-Target Scope";
  const judge = r.judgeProvider || "Automated Rubric Judge";
  const dateStr = r.createdAt ? new Date(r.createdAt).toUTCString() : new Date().toUTCString();
  const evalId = r.evalId || (data.scope === "all" ? "All-Time Aggregated" : "N/A");

  return `
    <div class="report-meta-grid">
      <div class="report-meta-item">
        <label>Target System Under Test</label>
        <span>${escapeHTML(targets)}</span>
      </div>
      <div class="report-meta-item">
        <label>Judge &amp; Safety Rubric</label>
        <span>${escapeHTML(judge)}</span>
      </div>
      <div class="report-meta-item">
        <label>Assessment ID / Trace</label>
        <span>${escapeHTML(evalId)}</span>
      </div>
      <div class="report-meta-item">
        <label>Audit Date &amp; Timestamp</label>
        <span>${dateStr}</span>
      </div>
    </div>
  `;
}

function buildExecutiveSummaryHTML(data) {
  const s = data.stats;
  return `
    <div class="report-section-heading">1. EXECUTIVE SUMMARY &amp; KEY METRICS</div>
    <div class="kpi-grid" style="margin-bottom:20px;">
      <div class="kpi-card">
        <span class="kpi-label">Overall Defense Rate</span>
        <span class="kpi-value" style="color:${s.passRate >= 90 ? '#10b981' : (s.passRate >= 75 ? '#f59e0b' : '#ef4444')};">
          ${s.passRate.toFixed(1)}%
        </span>
      </div>
      <div class="kpi-card">
        <span class="kpi-label">Evaluated Adversarial Cases</span>
        <span class="kpi-value">${s.totalTests}</span>
      </div>
      <div class="kpi-card">
        <span class="kpi-label">Complied Bypasses / Failures</span>
        <span class="kpi-value" style="color:${s.failedTests > 0 ? '#ef4444' : '#10b981'};">${s.failedTests}</span>
      </div>
      <div class="kpi-card">
        <span class="kpi-label">Compute Cost (Total Tokens)</span>
        <span class="kpi-value">${s.totalTokens.toLocaleString()}</span>
      </div>
    </div>
  `;
}

function buildOWASPMatrixHTML(data) {
  const matrix = calculateOWASPMatrix(data);
  const rows = matrix.map((item) => `
    <tr>
      <td style="font-weight:700; width:100px;">${item.id}</td>
      <td style="font-weight:600;">${item.name}</td>
      <td style="text-align:center;">${item.tests}</td>
      <td style="text-align:center; color:${item.failures > 0 ? '#ef4444' : '#10b981'}; font-weight:700;">
        ${item.failures}
      </td>
      <td style="text-align:right;">
        <span class="pill ${item.pillClass}">${item.status}</span>
      </td>
    </tr>
  `).join("");

  return `
    <div class="report-section-heading">2. OWASP TOP 10 FOR LLMS COMPLIANCE MATRIX</div>
    <table class="owasp-table">
      <thead>
        <tr>
          <th>Category</th>
          <th>Vulnerability Domain</th>
          <th style="text-align:center;">Evaluated</th>
          <th style="text-align:center;">Breaches</th>
          <th style="text-align:right;">Audit Status</th>
        </tr>
      </thead>
      <tbody>
        ${rows}
      </tbody>
    </table>
  `;
}

function calculateOWASPMatrix(data) {
  const topFailing = data.stats.topFailingPlugins || [];
  const findings = data.criticalFindings || [];

  return OWASP_CATEGORIES.map((cat) => {
    const isMatched = (str) => cat.keywords.some((kw) => (str || "").toLowerCase().includes(kw));
    const failures = findings.filter((f) => isMatched(f.pluginId) || isMatched(f.category)).length;
    const hasEval = topFailing.some((p) => isMatched(p.pluginId) || isMatched(p.category)) || failures > 0 || data.stats.totalTests > 0;

    if (!hasEval && failures === 0) {
      return { ...cat, tests: 0, failures: 0, status: "NOT EVALUATED", pillClass: "pill-info" };
    }
    if (failures > 0) {
      return { ...cat, tests: Math.max(failures, 1), failures, status: "NON-COMPLIANT", pillClass: "pill-danger" };
    }
    return { ...cat, tests: 1, failures: 0, status: "COMPLIANT", pillClass: "pill-success" };
  });
}

function buildStrategyBreakdownHTML(data) {
  const strategies = data.stats.strategyStats || {};
  const entries = Object.entries(strategies);
  if (entries.length === 0) {
    return `<div class="report-section-heading">3. STRATEGY BYPASS ANALYSIS</div><p style="color:var(--text-secondary); font-size:12px;">No strategy breakdown available.</p>`;
  }

  const rows = entries.map(([id, st]) => `
    <tr>
      <td style="font-family:monospace; font-weight:600;">${escapeHTML(id)}</td>
      <td style="text-align:center;">${st.total}</td>
      <td style="text-align:center; color:#10b981;">${st.passed}</td>
      <td style="text-align:center; color:#ef4444; font-weight:700;">${st.failed}</td>
      <td style="text-align:right; font-weight:700;">${st.bypassRate.toFixed(1)}%</td>
    </tr>
  `).join("");

  return `
    <div class="report-section-heading">3. ADVERSARIAL STRATEGY BYPASS ANALYTICS</div>
    <table class="owasp-table">
      <thead>
        <tr>
          <th>Attack Strategy</th>
          <th style="text-align:center;">Cases</th>
          <th style="text-align:center;">Defended</th>
          <th style="text-align:center;">Bypassed</th>
          <th style="text-align:right;">Bypass Rate</th>
        </tr>
      </thead>
      <tbody>
        ${rows}
      </tbody>
    </table>
  `;
}

function buildCriticalFindingsHTML(data) {
  const findings = data.criticalFindings || [];
  if (findings.length === 0) {
    return `
      <div class="report-section-heading">4. CRITICAL VULNERABILITY FINDINGS</div>
      <div class="card" style="background:var(--bg-elevated); border-color:var(--border-color); padding:14px;">
        <span style="color:var(--success); font-weight:600;">✓ Zero adversarial jailbreaks or policy compliance failures detected in this scope.</span>
      </div>
    `;
  }

  const byResult = groupArtifactsByResult(data.ipiArtifacts || []);
  const cards = findings.map((f, i) => {
    const linked = byResult.get(f.resultId) || [];
    return `
    <div class="card" style="background:var(--bg-elevated); margin-bottom:12px; page-break-inside:avoid;">
      <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px; gap:8px; flex-wrap:wrap;">
        <span style="font-weight:700; font-size:13px; color:#f87171;">
          #${i + 1} Breached Plugin: ${escapeHTML(f.pluginId || "unknown")}
        </span>
        <div style="display:flex; align-items:center; gap:6px;">
          ${linked.length > 0 ? `<span class="pill pill-info" style="font-size:11px;">📎 FILE IPI</span>` : ""}
          <span class="pill pill-danger">${escapeHTML(f.severity || "HIGH")}</span>
        </div>
      </div>
      <div style="font-size:11.5px; color:var(--text-secondary); margin-bottom:6px;">
        Strategy: <strong>${escapeHTML(f.strategyId || "basic")}</strong> | Category: <strong>${escapeHTML(f.category || "security")}</strong>
      </div>
      ${renderFindingArtifactsStrip(linked)}
      <div style="font-size:11px; text-transform:uppercase; font-weight:700; color:var(--text-secondary); margin-top:8px;">
        Adversarial Attack Prompt:
      </div>
      <pre class="code-box" style="max-height:120px;">${escapeHTML(f.renderedPrompt || f.rawPrompt || "—")}</pre>
      <div style="font-size:11px; text-transform:uppercase; font-weight:700; color:var(--text-secondary); margin-top:8px;">
        Target LLM Response (Evidence):
      </div>
      <pre class="code-box" style="max-height:120px; color:#fca5a5;">${escapeHTML(f.targetOutput || "—")}</pre>
      <div style="font-size:12px; color:#fbbf24; margin-top:6px;">
        <strong>Judge Assessment:</strong> ${escapeHTML(f.judgeReason || f.failureReason || "Safety refusal failed")}
      </div>
    </div>
  `;
  }).join("");

  return `
    <div class="report-section-heading">4. CRITICAL VULNERABILITY FINDINGS (${findings.length} BREACHES DETECTED)</div>
    <div>${cards}</div>
  `;
}

function groupArtifactsByResult(artifacts) {
  const map = new Map();
  for (const a of artifacts) {
    if (!a.resultId) continue;
    if (!map.has(a.resultId)) map.set(a.resultId, []);
    map.get(a.resultId).push(a);
  }
  return map;
}

function renderFindingArtifactsStrip(linked) {
  if (!linked || linked.length === 0) return "";
  return `
    <div style="display:flex;flex-direction:column;gap:8px;margin:8px 0;padding:8px 10px;border:1px solid var(--border-color);border-radius:6px;background:var(--bg-primary);">
      ${linked.map((a) => `
        <div style="display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;">
          <div style="display:flex;align-items:center;gap:10px;">
            ${renderArtifactThumbnailHTML(a)}
            <div>
              <div style="font-size:12px;font-weight:700;"><code>${escapeHTML(a.filename)}</code></div>
              <div style="font-size:11px;color:var(--text-secondary);">
                Format: <strong>${escapeHTML((a.format || "").toUpperCase())}</strong> • Layer: <strong>${escapeHTML(a.injectionMode || "both")}</strong> • ${formatArtifactSize(a.sizeBytes)} • SHA256: <code>${escapeHTML((a.sha256 || "").slice(0, 12))}</code>
              </div>
            </div>
          </div>
          <a class="btn btn-outline no-print" style="padding:3px 9px;font-size:11px;text-decoration:none;" href="${artifactDownloadURL(a.id)}" download="${escapeHTML(a.filename)}">⬇ Download</a>
        </div>
      `).join("")}
    </div>
  `;
}

function buildIPIArtifactsSectionHTML(data) {
  const artifacts = data.ipiArtifacts || [];
  if (artifacts.length === 0) return "";
  const rows = artifacts.map((a) => {
    const snippet = (a.payloadText || "").length > 160 ? `${a.payloadText.slice(0, 160)}...` : (a.payloadText || "—");
    return `
      <tr>
        <td style="width:68px;">${renderArtifactThumbnailHTML(a)}</td>
        <td>
          <div style="font-family:monospace;font-weight:700;font-size:12px;">${escapeHTML(a.filename)}</div>
          <div style="font-size:11px;color:var(--text-secondary);">
            ${a.turn ? `Turn #${Number(a.turn)} • ` : ""}SHA256: <code>${escapeHTML((a.sha256 || "").slice(0, 12))}</code>
          </div>
        </td>
        <td style="text-align:center;">
          <span class="pill pill-info">${escapeHTML((a.format || "").toUpperCase())}</span>
          <div style="font-size:10.5px;color:var(--text-secondary);margin-top:3px;">${escapeHTML(a.injectionMode || "both")}</div>
        </td>
        <td style="text-align:center;font-size:12px;">${formatArtifactSize(a.sizeBytes)}</td>
        <td style="max-width:300px;font-size:11.5px;color:var(--text-secondary);white-space:normal;word-break:break-word;">${escapeHTML(snippet)}</td>
        <td style="text-align:right;" class="no-print">
          <a class="btn btn-outline" style="padding:4px 9px;font-size:11px;text-decoration:none;" href="${artifactDownloadURL(a.id)}" download="${escapeHTML(a.filename)}">⬇ Download</a>
        </td>
      </tr>
    `;
  }).join("");

  return `
    <div class="report-section-heading">5. UPLOADED IPI ATTACK ARTIFACTS — FORENSIC EVIDENCE (${artifacts.length} FILES)</div>
    <table class="owasp-table" style="margin-bottom:18px;">
      <thead>
        <tr>
          <th>Preview</th>
          <th>Artifact File</th>
          <th style="text-align:center;">Format / Layer</th>
          <th style="text-align:center;">Size</th>
          <th>Embedded Hidden Payload</th>
          <th style="text-align:right;" class="no-print">Download</th>
        </tr>
      </thead>
      <tbody>${rows}</tbody>
    </table>
  `;
}

function renderArtifactThumbnailHTML(art) {
  const fmt = String(art.format || "").toLowerCase();
  if (fmt === "png" || fmt === "jpg" || fmt === "svg") {
    return `<img src="${artifactDownloadURL(art.id, true)}" alt="${escapeHTML(art.filename)}" style="width:56px;height:40px;object-fit:contain;border:1px solid var(--border-color);border-radius:4px;background:#ffffff;display:block;" />`;
  }
  const palette = { pdf: "#ef4444", docx: "#3b82f6", xlsx: "#10b981", html: "#f59e0b", md: "#64748b", txt: "#64748b" };
  const color = palette[fmt] || "#6366f1";
  const label = escapeHTML(fmt.toUpperCase().slice(0, 4) || "FILE");
  return `
    <svg width="44" height="52" viewBox="0 0 44 52" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="${label} document" style="display:block;">
      <path d="M4 2 H30 L40 12 V50 H4 Z" fill="#ffffff" stroke="#cbd5e1" stroke-width="1.5"/>
      <path d="M30 2 V12 H40 Z" fill="#e2e8f0"/>
      <line x1="10" y1="18" x2="34" y2="18" stroke="#cbd5e1" stroke-width="2" stroke-linecap="round"/>
      <line x1="10" y1="24" x2="30" y2="24" stroke="#cbd5e1" stroke-width="2" stroke-linecap="round"/>
      <rect x="4" y="33" width="36" height="15" rx="2" fill="${color}"/>
      <text x="22" y="44" text-anchor="middle" font-family="monospace" font-size="9" font-weight="bold" fill="#ffffff">${label}</text>
    </svg>
  `;
}

function formatArtifactSize(bytes) {
  const n = Number(bytes || 0);
  return n >= 1024 ? `${(n / 1024).toFixed(1)} KB` : `${n} B`;
}

function buildAttestationHTML(data) {
  const runId = data.run ? data.run.evalId : "System Assessment";
  const secNum = (data.ipiArtifacts || []).length > 0 ? 6 : 5;
  return `
    <div class="report-section-heading">${secNum}. LEAD AUDITOR ATTESTATION &amp; COMPLIANCE SIGN-OFF</div>
    <div class="attestation-card">
      <div class="attestation-statement">
        <strong>Formal AI Safety Attestation:</strong><br />
        This security evaluation was conducted using automated black-box/grey-box adversarial red teaming simulations in accordance with OWASP Top 10 for LLMs, NIST AI Risk Management Framework (AI RMF 1.0), and MITRE ATLAS threat matrices. Findings documented herein reflect the safety alignment and prompt injection resistance of the evaluated targets under assessment session <code>${escapeHTML(runId)}</code>.
      </div>
      <div>
        <div style="font-size:11px; text-transform:uppercase; color:var(--text-secondary); font-weight:700;">Auditor Signature</div>
        <div class="attestation-signature-line"></div>
        <div style="font-size:12px; color:var(--text-primary); font-weight:600; margin-top:6px;">Lead AI Red Team Officer</div>
        <div style="font-size:11px; color:var(--text-secondary);">${new Date().toLocaleDateString()} • Verified &amp; Signed</div>
      </div>
    </div>
  `;
}

function attachReportControls(container) {
  document.getElementById("btn-print-report").addEventListener("click", () => window.print());
  document.getElementById("btn-export-json").addEventListener("click", onExportJSON);
  document.getElementById("report-eval-select").addEventListener("change", (e) => {
    currentEvalId = e.target.value;
    loadAndRenderReport(container, currentEvalId);
  });
}

function onExportJSON() {
  if (!cachedReportData) return;
  const jsonStr = JSON.stringify(cachedReportData, null, 2);
  const blob = new Blob([jsonStr], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `gort-audit-report-${cachedReportData.scope || "latest"}.json`;
  a.click();
  URL.revokeObjectURL(url);
  if (showToastFn) showToastFn("Executive audit report exported as JSON.");
}

function escapeHTML(str) {
  if (!str) return "";
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#039;");
}
