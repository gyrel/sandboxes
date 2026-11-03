---
title: Lickren — изолированные среды для coding-агентов
hide:
  - navigation
  - toc
  - path
  - footer
---

<div class="docs-home" markdown>

<section class="home-hero" aria-labelledby="home-title">
<div class="home-hero-copy" markdown>
<p class="home-eyebrow">Проект локальных sandbox для агентов · pre-alpha</p>

<h1 id="home-title">Локальные sandbox для агентов.</h1>

Изучите локальную control plane Lickren, архитектуру runtime и текущие границы безопасности. Интерактивный VM workflow ещё в разработке.

<div class="home-actions">
<a href="quickstart/">Открыть быстрый старт</a>
<a href="architecture/">Изучить архитектуру</a>
</div>

<p class="home-status">Pre-alpha · VM-путь проверяется на macOS с Apple silicon; интерактивный runtime пока не завершён.</p>
</div>

<div class="home-hero-command" aria-label="Команда для просмотра CLI">
<p>НАЧНИТЕ С ЛОКАЛЬНОГО CLI</p>
<pre><code>lsbx --help</code></pre>
<small>Проверьте команды своей сборки. Runtime и поддержка платформ зависят от версии.</small>
</div>
</section>

<section class="home-section" aria-labelledby="start-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Начало работы</p><h2 id="start-heading">Начните с основ.</h2></div>
<p>Соберите локальные инструменты, изучите control plane и проверьте поддержку runtime.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">Перед началом</span><h3>Системные требования</h3><p>Проверьте поддерживаемую host-систему, Go и компоненты VM-runtime. Общего установщика Lickren пока нет.</p><a class="card-link" href="requirements/">Проверить требования <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Первые шаги</span><h3>Быстрый старт</h3><p>Соберите инструменты и проверьте локальную control plane с описанием ограничений runtime.</p><a class="card-link" href="quickstart/">Открыть руководство <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Справочник CLI</span><h3>Команды и ограничения</h3><p>Изучите команды control plane и границы реализации runtime.</p><a class="card-link" href="cli/">Посмотреть команды <span aria-hidden="true">→</span></a></article>
</div>
</section>

<section class="home-section" aria-labelledby="guides-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Руководства</p><h2 id="guides-heading">Выберите задачу.</h2></div>
<p>Каждое руководство описывает отдельную часть workflow и текущий уровень её поддержки.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">Workflow</span><h3>Агенты</h3><p>Посмотрите, какие встроенные агенты доступны, находятся в preview или не поддерживаются.</p><a class="card-link" href="agents/">Выбрать агента <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Файлы</span><h3>Workspace и файлы</h3><p>Подключайте каталоги проекта, используйте данные только для чтения и копируйте файлы через границу VM.</p><a class="card-link" href="workspaces/">Работать с файлами <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Доступ</span><h3>Сеть и порты</h3><p>Разберитесь в запрете исходящих подключений по умолчанию и публикации портов только на loopback.</p><a class="card-link" href="networking/">Настроить доступ <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Контейнеры</span><h3>Docker</h3><p>Чем вход в Docker account отличается от Docker Engine в песочнице и почему Engine сейчас заблокирован.</p><a class="card-link" href="docker/">Статус Docker <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Credentials</span><h3>Credentials и вход</h3><p>Узнайте, что хранится в host vault и какие provider- и registry-сценарии ещё не подключены.</p><a class="card-link" href="credentials/">Проверить сценарии <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Повторяемая настройка</span><h3>Kits</h3><p>Проверяйте локальные YAML-файлы и ограничения текущего формата kit.</p><a class="card-link" href="kits/">Использовать kit <span aria-hidden="true">→</span></a></article>
</div>
<div class="status-note"><p><strong>Интерактивное выполнение в VM ещё не завершено.</strong> Runtime backend daemon пока не поддерживает exec/PTY; nested Docker заблокирован отдельно.</p><a href="architecture/">Посмотреть ограничения →</a></div>
</section>

<section class="home-section" aria-labelledby="reference-heading">
<div class="home-section-heading">
<div><p class="section-eyebrow">Устройство платформы</p><h2 id="reference-heading">Найдите подробности.</h2></div>
<p>Изучите компоненты runtime, границы безопасности, параметры daemon и способы диагностики.</p>
</div>
<div class="doc-grid">
<article class="doc-card"><span class="card-type">Устройство системы</span><h3>Архитектура</h3><p>Как связаны CLI, daemon, VM-runtime, guest и сетевой gateway.</p><a class="card-link" href="architecture/">Открыть схему <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Границы доверия</span><h3>Безопасность</h3><p>Модель изоляции, безопасная практика и незакрытые проверки.</p><a class="card-link" href="security/">Читать о безопасности <span aria-hidden="true">→</span></a></article>
<article class="doc-card"><span class="card-type">Справочник</span><h3>Настройки и решение проблем</h3><p>Локальные параметры и диагностика daemon, runtime и сети.</p><a class="card-link" href="settings/">Открыть настройки <span aria-hidden="true">→</span></a></article>
</div>
</section>

</div>
