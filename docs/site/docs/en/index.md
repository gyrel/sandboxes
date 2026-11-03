---
title: Lickren — isolated workspaces for coding agents
hide:
  - navigation
  - toc
  - path
  - footer
---

<div class="docs-home" markdown>

<section class="home-hero" aria-labelledby="home-title">
<div class="home-hero-copy" markdown>
<p class="home-eyebrow">Local agent sandbox project · pre-alpha</p>

<h1 id="home-title">Build isolated agent workflows.</h1>

Explore Lickren’s local sandbox control plane, runtime architecture, and current security boundaries. The interactive VM workflow is still under development.

<div class="home-actions">
<a href="quickstart/">Explore the quick guide</a>
<a href="architecture/">Understand the architecture</a>
</div>

<p class="home-status">Pre-alpha · VM validation targets macOS on Apple silicon; interactive runtime support remains incomplete.</p>
</div>

<div class="home-hero-command" aria-label="Command to inspect the local CLI">
<p>START WITH THE LOCAL CLI</p>
<pre><code>lsbx --help</code></pre>
<small>Review the commands available in your build. Runtime and platform support varies.</small>
</div>
</section>

<section class="home-section" aria-labelledby="start-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Get started</p><h2 id="start-heading">Start with the basics.</h2></div>
<p>Build the local tools, inspect the control plane, and review current runtime support before using a sandbox workflow.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">Before you begin</span><h3>System requirements</h3><p>Check the supported host, Go toolchain, and VM runtime components. Lickren does not yet ship a general installer.</p><a class="card-link" href="requirements/">Review requirements <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">First steps</span><h3>Quick start</h3><p>Build the tools and inspect the local control plane, with current runtime limits called out.</p><a class="card-link" href="quickstart/">Open the guide <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">CLI reference</span><h3>Commands and limits</h3><p>Review the local control-plane commands and the current runtime implementation boundary.</p><a class="card-link" href="cli/">Browse commands <span aria-hidden="true">→</span></a></article>
</div>
</section>

<section class="home-section" aria-labelledby="guides-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Guides</p><h2 id="guides-heading">Choose what you want to do.</h2></div>
<p>Each guide covers one part of the workflow and makes the current support level clear.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">Workflows</span><h3>Agents</h3><p>See which built-in agents are available, in preview, or unsupported.</p><a class="card-link" href="agents/">Explore agents <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Files</span><h3>Workspaces and files</h3><p>Mount project folders, use read-only inputs, and copy files across the VM boundary.</p><a class="card-link" href="workspaces/">Manage files <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Access</span><h3>Network and ports</h3><p>Understand default-deny egress, destination rules, and loopback-only port publishing.</p><a class="card-link" href="networking/">Configure access <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Container workflows</span><h3>Docker</h3><p>Separate Docker account sign-in from Docker Engine inside a sandbox and see the current blocker.</p><a class="card-link" href="docker/">Read Docker status <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Credentials</span><h3>Credentials and sign-in</h3><p>Learn what stays in the host vault and which provider or registry flows are not connected yet.</p><a class="card-link" href="credentials/">Review credential flows <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Reusable setup</span><h3>Kits</h3><p>Inspect local YAML kit files and understand the limits of the current format.</p><a class="card-link" href="kits/">Use local kits <span aria-hidden="true">→</span></a></article>
</div>
<div class="status-note"><p><strong>Interactive VM execution remains incomplete.</strong> The current daemon runtime backend does not yet support exec/PTY, and nested Docker is separately blocked.</p><a href="architecture/">Review current limits →</a></div>
</section>

<section class="home-section" aria-labelledby="reference-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Understand the platform</p><h2 id="reference-heading">Find the details.</h2></div>
<p>Read how the local pieces fit together, review known security boundaries, and look up configuration or troubleshooting steps.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">System design</span><h3>Architecture</h3><p>Follow the CLI, daemon, VM runtime, guest, and network gateway.</p><a class="card-link" href="architecture/">View architecture <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Trust boundaries</span><h3>Security</h3><p>Review isolation assumptions, safe operating practices, and open validation work.</p><a class="card-link" href="security/">Read the security guide <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Reference</span><h3>Settings and troubleshooting</h3><p>Configure local defaults and diagnose common daemon, runtime, and network issues.</p><a class="card-link" href="settings/">Open settings <span aria-hidden="true">→</span></a></article>
</div>
</section>

</div>
