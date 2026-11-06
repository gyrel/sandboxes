---
title: Rheic | Local sandboxes for coding agents
description: Explore Rheic, an early stage local sandbox control plane for coding agents. Learn its workspace, network, and security boundaries.
hide:
  - navigation
  - toc
  - path
  - footer
---

<main class="rheic-home" markdown>

<section class="hero" aria-labelledby="home-title">
<div class="hero-copy" markdown>
<p class="eyebrow"><span class="status-dot" aria-hidden="true"></span> Local development · Pre-alpha</p>

<h1 id="home-title">Isolated workspaces for coding agents.</h1>

Rheic is an early stage local sandbox control plane. A limited VM-backed CLI lifecycle passed live acceptance on macOS ARM64; complete interactive agent workflows and platform qualification remain open.

<div class="hero-actions">
<a class="button button-primary" href="quickstart/">Read the quick start <span aria-hidden="true">↗</span></a>
<a class="button button-secondary" href="architecture/">Explore the architecture</a>
</div>

<p class="hero-proof">macOS ARM64 · limited VM live acceptance · full agent workflow not qualified</p>
</div>

<div class="terminal-window hero-terminal" aria-label="Example local control plane commands">
<div class="terminal-titlebar"><span class="window-controls" aria-hidden="true"><i></i><i></i><i></i></span><span>Local control plane</span><span class="terminal-title-end">zsh</span></div>
<div class="terminal-body" markdown>
```sh
# Terminal 1 · start a state-only daemon
sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock"
```
</div>
<div class="terminal-caption"><span class="terminal-indicator" aria-hidden="true"></span> This state-only example does not boot a VM</div>
</div>
</section>

<section class="benefits section-shell" aria-labelledby="benefits-title">
<div class="section-intro">
<p class="eyebrow">A clearer way to inspect the system</p>
<h2 id="benefits-title">Know what is running, and where the boundary is.</h2>
</div>
<div class="benefit-grid">
<article class="benefit-card"><span class="benefit-index">01</span><h3>Inspect local state</h3><p>Check the control plane separately from VM startup; this example runs without a configured runtime.</p></article>
<article class="benefit-card"><span class="benefit-index">02</span><h3>Understand the boundary</h3><p>Follow how the CLI, daemon, runtime, guest, workspace, and network policy are intended to fit together.</p></article>
<article class="benefit-card"><span class="benefit-index">03</span><h3>Check each capability</h3><p>Guides distinguish implemented behavior, blocked paths, and work that still needs validation.</p></article>
</div>
</section>

<section class="tagline-section" aria-label="Rheic's approach">
<p class="tagline-reveal" data-reveal aria-label="A clear boundary for every agent workflow.">A clear boundary for every agent workflow.</p>
<p class="tagline-note">A narrow macOS live test validates one path; it does not replace full agent-session and platform checks.</p>
</section>

<section class="workflow section-shell" aria-labelledby="workflow-title">
<div class="section-intro section-intro-row">
<div><p class="eyebrow">Start here</p><h2 id="workflow-title">Three steps to inspect Rheic.</h2></div>
<p>Use the quick start for the exact prerequisites, binary paths, and limitations for your checkout.</p>
</div>
<ol class="workflow-steps">
<li><span class="step-number">1</span><div><h3>Build the local tools</h3><p>Prepare compatible CLI and daemon binaries with the pinned Go toolchain and runtime dependencies.</p></div></li>
<li><span class="step-number">2</span><div><h3>Start state-only mode</h3><p>Run the daemon with an isolated state directory and socket that belong to this development session.</p></div></li>
<li><span class="step-number">3</span><div><h3>Inspect the control plane</h3><p>Point the CLI at that socket and use <code>ls</code> or <code>diagnose</code> to check local state.</p></div></li>
</ol>
<div class="terminal-window workflow-terminal" aria-label="Inspect the local daemon from a second terminal">
<div class="terminal-titlebar"><span class="window-controls" aria-hidden="true"><i></i><i></i><i></i></span><span>Inspect daemon state</span><span class="terminal-title-end">zsh</span></div>
<div class="terminal-body" markdown>
```sh
rsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
rsbx --socket "$HOME/.sandboxes/sandboxesd.sock" diagnose
```
</div>
<div class="terminal-caption">These checks do not boot a guest or validate VM isolation.</div>
</div>
</section>

<section class="status-section" aria-labelledby="status-title">
<div class="status-content">
<div><p class="eyebrow">Current project status</p><h2 id="status-title">Pre-alpha, with platform-specific runtime support.</h2></div>
<p>A limited live acceptance with an owned daemon and VM passed on macOS ARM64. The state-only example above does not start a VM. The opt-in guest Docker daemon can start, but nested workload operations are blocked by guest <code>unshare</code> restrictions. The Windows WHPX backend is not wired, Linux KVM is not qualified, and full agent/TTY parity and release acceptance remain open.</p>
<a class="text-link" href="requirements/">Review platform requirements <span aria-hidden="true">→</span></a>
</div>
<div class="status-list" aria-label="Capability status">
<p><span class="status-mark status-mark-blue" aria-hidden="true"></span> Local control plane <strong>available for development</strong></p>
<p><span class="status-mark status-mark-amber" aria-hidden="true"></span> macOS ARM64 VM lifecycle <strong>limited validation passed</strong></p>
<p><span class="status-mark status-mark-muted" aria-hidden="true"></span> Nested Docker workloads <strong>blocked</strong></p>
</div>
</section>

<section class="faq-section section-shell" aria-labelledby="faq-title">
<div class="section-intro"><p class="eyebrow">Questions before you start</p><h2 id="faq-title">What Rheic can do today.</h2></div>
<div class="faq-list">
<details><summary>Can I run an agent inside a Rheic VM now?</summary><p>Runtime and daemon include exec/PTY paths, and one limited VM-backed CLI lifecycle test passed on macOS ARM64. This does not validate every agent or full interactive parity. The quick start below only runs the state-only control plane.</p></details>
<details><summary>How do I install Rheic?</summary><p>There is no general installer in this pre-alpha checkout. Follow the <a href="quickstart/">quick start</a> to build compatible local binaries and review runtime prerequisites.</p></details>
<details><summary>Does a successful CLI command prove that VM isolation works?</summary><p>No. A CLI response can confirm communication with the local daemon. VM isolation requires a separate live acceptance run and security evidence.</p></details>
<details><summary>Can I use Docker Engine inside the sandbox?</summary><p>The opt-in profile can start a guest Docker daemon, but nested <code>docker run/load/build</code> and Compose remain blocked by guest <code>unshare</code> restrictions. This does not mean the VM itself fails to start. See the <a href="docker/">Docker guide</a>.</p></details>
<details><summary>Which platform has a validated native VM path?</summary><p>A limited VM-backed CLI lifecycle acceptance passed on macOS with Apple silicon. The Windows WHPX runtime is not integrated and Linux KVM acceptance is absent; this is not release qualification.</p></details>
<details><summary>Where can I review network and workspace controls?</summary><p>Read the <a href="workspaces/">workspace guide</a>, <a href="networking/">network guide</a>, and <a href="security/">security model</a>. Each page lists known boundaries and open validation work.</p></details>
<details><summary>Are credentials passed directly into the guest?</summary><p>Do not assume so. Credential proxy and provider paths are incomplete. Review the <a href="credentials/">credential guide</a> before storing or using credentials.</p></details>
<details><summary>Where is the full command reference?</summary><p>Use the <a href="cli/">CLI reference</a> for documented syntax, then check <code>rsbx --help</code> for the exact options in your build.</p></details>
</div>
</section>

<section class="final-cta" aria-labelledby="final-title">
<div><p class="eyebrow">Explore the project</p><h2 id="final-title">Start with the facts and the quick start.</h2></div>
<a class="button button-primary" href="quickstart/">Open the quick start <span aria-hidden="true">↗</span></a>
</section>

</main>
