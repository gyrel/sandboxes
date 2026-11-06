---
title: Rheic | Локальные sandbox для coding-агентов
description: Rheic — ранняя версия локальной control plane для coding-агентов. Изучите архитектуру, границы workspace, сети и безопасности.
hide:
  - navigation
  - toc
  - path
  - footer
---

<main class="rheic-home" markdown>

<section class="hero" aria-labelledby="home-title">
<div class="hero-copy" markdown>
<p class="eyebrow"><span class="status-dot" aria-hidden="true"></span> Локальная разработка · Pre-alpha</p>

<h1 id="home-title">Изолированные workspace для coding-агентов.</h1>

Rheic — ранняя версия локальной control plane для sandbox. На macOS ARM64 прошла ограниченная live-проверка запуска VM и CLI lifecycle; полная работа интерактивных agent-сессий и платформенная квалификация ещё не завершены.

<div class="hero-actions">
<a class="button button-primary" href="quickstart/">Открыть быстрый старт <span aria-hidden="true">↗</span></a>
<a class="button button-secondary" href="architecture/">Изучить архитектуру</a>
</div>

<p class="hero-proof">macOS ARM64 · ограниченная VM live acceptance · полный agent workflow ещё не квалифицирован</p>
</div>

<div class="terminal-window hero-terminal" aria-label="Пример команд локальной control plane">
<div class="terminal-titlebar"><span class="window-controls" aria-hidden="true"><i></i><i></i><i></i></span><span>Локальная control plane</span><span class="terminal-title-end">zsh</span></div>
<div class="terminal-body" markdown>
```sh
# Терминал 1 · запуск daemon без VM
sandboxesd \
  --state "$HOME/.sandboxes" \
  --socket "$HOME/.sandboxes/sandboxesd.sock"
```
</div>
<div class="terminal-caption"><span class="terminal-indicator" aria-hidden="true"></span> Этот state-only пример не запускает VM</div>
</div>
</section>

<section class="benefits section-shell" aria-labelledby="benefits-title">
<div class="section-intro">
<p class="eyebrow">Понятные границы системы</p>
<h2 id="benefits-title">Видно, что запущено и где проходит граница.</h2>
</div>
<div class="benefit-grid">
<article class="benefit-card"><span class="benefit-index">01</span><h3>Состояние под контролем</h3><p>Проверяйте control plane отдельно от запуска VM; этот пример явно работает без настроенного runtime.</p></article>
<article class="benefit-card"><span class="benefit-index">02</span><h3>Понятная архитектура</h3><p>Проследите, как связаны CLI, daemon, runtime, guest, workspace и сетевые правила.</p></article>
<article class="benefit-card"><span class="benefit-index">03</span><h3>Статус каждой возможности</h3><p>В руководствах отдельно указаны реализованные функции, заблокированные сценарии и непроверенные части.</p></article>
</div>
</section>

<section class="tagline-section" aria-label="Подход Rheic">
<p class="tagline-reveal" data-reveal aria-label="Чёткая граница для каждого workflow агента.">Чёткая граница для каждого workflow агента.</p>
<p class="tagline-note">Ограниченный live-тест macOS подтверждает только конкретный путь; он не заменяет полную проверку agent-сессий и платформ.</p>
</section>

<section class="workflow section-shell" aria-labelledby="workflow-title">
<div class="section-intro section-intro-row">
<div><p class="eyebrow">Начало работы</p><h2 id="workflow-title">Три шага для знакомства с Rheic.</h2></div>
<p>В быстром старте указаны точные требования, расположение бинарников и ограничения текущей сборки.</p>
</div>
<ol class="workflow-steps">
<li><span class="step-number">1</span><div><h3>Соберите локальные инструменты</h3><p>Подготовьте совместимые CLI и daemon с закреплённым Go toolchain и runtime-зависимостями.</p></div></li>
<li><span class="step-number">2</span><div><h3>Запустите state-only режим</h3><p>Используйте отдельные каталог состояния и сокет, принадлежащие этой сессии разработки.</p></div></li>
<li><span class="step-number">3</span><div><h3>Проверьте control plane</h3><p>Подключите CLI к сокету и изучите состояние командами <code>ls</code> или <code>diagnose</code>.</p></div></li>
</ol>
<div class="terminal-window workflow-terminal" aria-label="Проверка состояния daemon из второго терминала">
<div class="terminal-titlebar"><span class="window-controls" aria-hidden="true"><i></i><i></i><i></i></span><span>Проверка состояния daemon</span><span class="terminal-title-end">zsh</span></div>
<div class="terminal-body" markdown>
```sh
rsbx --socket "$HOME/.sandboxes/sandboxesd.sock" ls
rsbx --socket "$HOME/.sandboxes/sandboxesd.sock" diagnose
```
</div>
<div class="terminal-caption">Эти проверки не запускают guest и не подтверждают VM-изоляцию.</div>
</div>
</section>

<section class="status-section" aria-labelledby="status-title">
<div class="status-content">
<div><p class="eyebrow">Статус проекта</p><h2 id="status-title">Pre-alpha: поддержка зависит от платформы.</h2></div>
<p>На macOS ARM64 пройдена ограниченная live acceptance с owned daemon и VM. Показанный выше state-only режим VM не запускает. Опциональный guest Docker daemon запускается, но вложенные workload-команды блокирует <code>unshare</code>. Windows WHPX backend пока не подключён, Linux KVM не квалифицирован; полная agent/TTY parity и release acceptance открыты.</p>
<a class="text-link" href="requirements/">Требования к платформе <span aria-hidden="true">→</span></a>
</div>
<div class="status-list" aria-label="Статус возможностей">
<p><span class="status-mark status-mark-blue" aria-hidden="true"></span> Локальная control plane <strong>доступна для разработки</strong></p>
<p><span class="status-mark status-mark-amber" aria-hidden="true"></span> macOS ARM64 VM lifecycle <strong>ограниченно проверен</strong></p>
<p><span class="status-mark status-mark-muted" aria-hidden="true"></span> Вложенные Docker workloads <strong>заблокированы</strong></p>
</div>
</section>

<section class="faq-section section-shell" aria-labelledby="faq-title">
<div class="section-intro"><p class="eyebrow">Перед началом</p><h2 id="faq-title">Что Rheic умеет сейчас.</h2></div>
<div class="faq-list">
<details><summary>Можно ли уже запустить агента внутри Rheic VM?</summary><p>Runtime и daemon содержат exec/PTY пути, а на macOS ARM64 прошёл один ограниченный VM-backed CLI lifecycle test. Это не подтверждает все agent-сценарии или полную интерактивную parity. Быстрый старт ниже запускает только state-only control plane.</p></details>
<details><summary>Как установить Rheic?</summary><p>В этой pre-alpha версии нет общего установщика. В <a href="quickstart/">быстром старте</a> описаны сборка совместимых бинарников и требования runtime.</p></details>
<details><summary>Успешная команда CLI подтверждает VM-изоляцию?</summary><p>Нет. Ответ CLI может подтвердить связь с локальным daemon. VM-изоляцию подтверждают отдельный сквозной запуск и security evidence.</p></details>
<details><summary>Работает ли Docker Engine внутри sandbox?</summary><p>Опциональный профиль запускает guest Docker daemon, но вложенные <code>docker run/load/build</code> и Compose пока блокируются ограничениями <code>unshare</code>. Это не означает, что сама VM не запускается. Подробности — в <a href="docker/">руководстве Docker</a>.</p></details>
<details><summary>Для какой платформы проверен нативный VM-путь?</summary><p>На macOS с Apple silicon прошла ограниченная live acceptance конкретного VM-backed CLI lifecycle. Windows WHPX runtime не интегрирован, Linux KVM acceptance отсутствует; ни один из этих фактов не означает release qualification.</p></details>
<details><summary>Где изучить сеть и workspace?</summary><p>Читайте руководства по <a href="workspaces/">workspace</a>, <a href="networking/">сети</a> и <a href="security/">безопасности</a>. В них отмечены границы реализации и незакрытые проверки.</p></details>
<details><summary>Credentials напрямую передаются в guest?</summary><p>Не рассчитывайте на это. Proxy для credentials и сценарии provider пока реализованы не полностью. Перед работой с секретами изучите <a href="credentials/">руководство</a>.</p></details>
<details><summary>Где посмотреть полный список команд?</summary><p>Синтаксис описан в <a href="cli/">справочнике CLI</a>. Точный набор опций вашей сборки покажет команда <code>rsbx --help</code>.</p></details>
</div>
</section>

<section class="final-cta" aria-labelledby="final-title">
<div><p class="eyebrow">Изучите проект</p><h2 id="final-title">Начните с проверенных фактов и быстрого старта.</h2></div>
<a class="button button-primary" href="quickstart/">Открыть быстрый старт <span aria-hidden="true">↗</span></a>
</section>

</main>
