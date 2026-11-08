# Rheic documentation site

<img src="docs/assets/rheic-shark.png" alt="Rheic shark logo" width="180">

This directory contains reader-facing documentation in English and Russian. Internal implementation notes remain in the parent `docs/` directory.

## Run and check locally

```sh
./docs/site/dev.sh
```

The script creates a local virtual environment and installs the pinned dependencies on first run, then serves a live preview at `http://127.0.0.1:8000`. If this Rheic preview is already running on the selected port, it reports that address; if another process owns the port, it picks the next available port. Run `./docs/site/dev.sh check` to build both languages with strict warnings and verify their output pages. The check uses a temporary directory and leaves no generated site in the repository. Set `DOCS_HOST` or `DOCS_PORT` to choose the starting address.

The i18n plugin emits English at the site root and Russian under `/ru/`; keep the same page set in both locale directories.

## Visual direction

The site takes visual cues from Fedora's calm blue palette, clear hierarchy, editorial spacing, and grouped cards, using Rheic copy and local brand assets. It does not reuse Fedora artwork or logos. Documentation uses a persistent topic tree inspired by Docker Sandboxes docs: start here, task guides, then architecture and reference topics. The homepage points to these sections and makes pre-alpha limitations visible. The site uses system fonts and local assets so it does not fetch fonts or images from third parties. Technical guide pages keep a quieter reading surface.

English and Russian pages must keep matching paths and section structure. Test language switching from a guide page as well as the home page; the switch should stay on the matching topic. Keep paired hero actions the same width so Russian labels wrap without shifting the layout. Check mobile, tablet, and desktop widths before changing the shared stylesheet.
