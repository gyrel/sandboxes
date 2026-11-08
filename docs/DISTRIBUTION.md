# Дистрибуция Rheic без Apple Developer Program

Статус: **принято** (2026-11-08). Владелец: release/distribution. Связано: M7, CLI install script, ADR-0007.

## Решение

Rheic распространяется как open source и **не использует Apple Developer Program**:
нет Developer ID, нет notarization, нет `.pkg`/`.dmg` с Apple-тикетом. Это
осознанное решение, а не незакрытый гейт. Мы не заявляем, что macOS-артефакты
«подписаны Apple» или «нотаризованы».

Доверие к артефактам строится на цепочке поставки, а не на Apple:

- `SHA256SUMS` в каждом GitHub Release;
- SLSA build provenance и SBOM-attestation (`gh attestation verify`);
- Go module sum и SBOM для библиотечных модулей;
- воспроизводимая сборка из тегированного commit в GitHub Actions;
- ad-hoc кодовая подпись macOS-бинарников (Go делает её для darwin/arm64
  автоматически; установщик дополнительно вызывает `codesign --force --sign -`).

## Поддерживаемые каналы установки (macOS)

1. **Официальный install-скрипт** (канонический путь):
   `scripts/install.sh` скачивает релизный ассет, проверяет `SHA256SUMS`,
   проверяет provenance через `gh attestation verify` (если `gh` доступен),
   делает ad-hoc подпись, удаляет `com.apple.quarantine` и атомарно ставит
   бинарь в `~/.local/bin`. Скрипт запускается пользователем из Terminal.
2. **Сборка из исходников** по инструкции `README`/`make` из тегированного
   commit. Это единственный путь для prebuilt runtime-компонентов, которые
   требуют hypervisor-entitlement (nerdbox shim собирается локально
   `scripts/build-nerdbox-shim.sh`).
3. **Ручное скачивание с проверкой** (Terminal): проверить checksum,
   `gh attestation verify`, затем при необходимости
   `xattr -dr com.apple.quarantine <file>`. Запуск из Finder для скачанного
   бинарника не поддерживается.
4. **Homebrew tap** — возможный будущий канал; формула должна сохранять
   проверку checksum/provenance. Пока не публикуется.

Linux-артефакты распространяются так же (checksums + provenance), без
Apple-специфики.

## Что это значит для пользователя

- CLI, запущенный из Terminal после install-скрипта или сборки из исходников,
  работает без диалогов Gatekeeper.
- Скачанный напрямую (браузер/curl) и запущенный через Finder бинарник
  **будет заблокирован Gatekeeper**: у нас нет Developer ID и notarization.
  Это известное ограничение, а не баг.
- Корпоративные политики/EDR, требующие notarized-приложение или
  подтверждённого Apple издателя, не поддерживаются.
- `.pkg`, `.dmg`, автообновление и MDM-раскатка не поддерживаются.
- Ad-hoc подпись не идентифицирует издателя; проверять происхождение нужно
  через checksum и provenance, а не через `codesign -dv`.

## Безопасность

- Нельзя рекомендовать `xattr -dr com.apple.quarantine` для произвольных
  файлов. Только после успешной проверки `SHA256SUMS` и
  `gh attestation verify` для конкретного релиза.
- Install-скрипт по умолчанию отказывается ставить ассет без `SHA256SUMS`;
  `RSBX_NO_VERIFY=1` предназначен только для offline-тестирования.
- Ad-hoc подпись и provenance не заменяют независимый security review; см.
  [SECURITY-REVIEW-2026-11-07.md](SECURITY-REVIEW-2026-11-07.md).

## Когда пересмотреть решение

Вернуться к Apple Developer Program ($99/год, Developer ID + notarization),
если появится хотя бы одно:

- упакованный macOS-инсталлятор (`.pkg`/`.dmg`) или GUI-приложение;
- автообновление;
- требование MDM/enterprise или EDR-политики заказчика;
- заметная доля пользователей, блокируемых Gatekeeper при не-Terminal запуске;
- требование «проверяемый издатель» от партнёров.

До этого notarization остаётся **вне scope**, а не блокером релиза; в
production-readiness таблице она отмечается как «out of scope by decision».

## Проверка

```sh
gh release download vX.Y.Z --repo rheic/sandboxes-cli --pattern SHA256SUMS
shasum -a 256 -c SHA256SUMS --ignore-missing
gh attestation verify rsbx-darwin-arm64 --repo rheic/sandboxes-cli
```
