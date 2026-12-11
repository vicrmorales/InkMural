<div align="center">

# InkMural

**Your family's calendars on a Kindle Paperwhite, hanging on the wall.**

No server. No Raspberry Pi. No browser. The Kindle does it all by itself.

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](src/BUILD.md)
[![Kindle Paperwhite](https://img.shields.io/badge/Kindle-Paperwhite%204%20%C2%B7%205%20%C2%B7%206-232F3E)](#supported-devices)
[![Languages](https://img.shields.io/badge/languages-EN%20%C2%B7%20PT%20%C2%B7%20ES%20%C2%B7%20%E4%B8%AD%E6%96%87-6f42c1)](#four-languages)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

Install guide: [English](docs/install/en.md) · [Português](docs/install/pt-BR.md) · [Español](docs/install/es.md) · [中文](docs/install/zh-CN.md)

<img src="docs/images/hero.png" alt="Kindle Paperwhite on a shelf showing today's family events, the next days and a month view" width="760">

</div>

## Why InkMural

Most e-ink dashboards need a computer somewhere rendering images for the screen. That box has to stay on, and the Kindle has to keep waking up to fetch from it.

InkMural is a small program that runs on the Kindle. It talks to Google Calendar, draws the page and goes back to sleep. Nothing else in the house needs to be on.

- **Everyone in one place.** Each person shares their own Google Calendar. iPhone and Outlook users can join with an iCal link.
- **No passwords on the Kindle.** It gets its own read-only Google account. People share with it like they would with a friend.
- **Shared events show once.** A dinner on two calendars appears one time, with both initials.
- **Private stays private.** Events marked private show only as "Private event".
- **Made for e-ink.** Big type, high contrast, and a full refresh only when the schedule changes.
- **Works offline.** If a calendar fails, the last copy stays and the footer says since when.
- **Runs on battery or plugged in.** On battery it sleeps between updates and wakes up on its own.
- **Guided setup on Windows.** A step-by-step assistant creates the Google access, tests every calendar from your PC and copies the files to the Kindle.

## See it in action

<table>
<tr>
<td width="42%"><img src="docs/images/paging.gif" alt="Tapping the right side shows the next days, tapping the left side goes back"></td>
<td>

**Today at a glance.** Times, places and who is involved, with a month view in the corner.

**Tap right** to see the next days. **Tap left** to go back. After a minute alone it returns to today.

**Hold for 3 seconds** to exit. The Kindle goes back to being a Kindle.

Updates every 30 minutes and always right after midnight, so the date on the wall is never stale.

</td>
</tr>
</table>

## Four languages

The whole thing speaks English, Portuguese, Spanish and Chinese: the screen, the error messages, the setup assistant and the guides. Chinese covers nearly 9,000 characters, simplified and the most used traditional ones.

<img src="docs/images/languages.png" alt="The same family calendar in English, Portuguese, Spanish and Chinese" width="100%">

## How it works

```mermaid
flowchart LR
    G["Google Calendar<br/>each person shares<br/>with the Kindle"] -- "HTTPS, read only" --> K
    I["iCal links<br/>iPhone, Outlook"] -- HTTPS --> K
    K["Kindle Paperwhite<br/>InkMural + FBInk"] --> S["E-ink screen<br/>every 30 min"]
```

The program is written in Go with no outside libraries and draws the page itself. [FBInk](https://github.com/NiLuJe/FBInk) puts it on the screen. Google access uses a service account with read-only scope, so the key on the Kindle can't change anything.

## Quick start

1. **Jailbreak your Kindle.** A stock Kindle doesn't run outside programs. The [KindleModding guide](https://kindlemodding.org/jailbreaking/) shows which method fits your model and firmware.
2. **Download** the zip from the [latest release](../../releases/latest) and extract it.
3. **On Windows, open `SETUP.bat`** and pick your language. It walks you through the Google part, tests the calendars and copies everything to the Kindle.
4. **On the Kindle**, connect to Wi-Fi and open the book *Family Calendar*. Its name follows the language you picked.

No Windows? Every step can be done by hand. See the [install guide](docs/install/en.md).

## Supported devices

| Model | Year | Screen |
|---|---|---|
| Kindle Paperwhite 6 | 2024 | 1264 × 1680 |
| Kindle Paperwhite 5 | 2021 | 1236 × 1648 |
| Kindle Paperwhite 4 | 2018 | 1072 × 1448 |

Older models may not start. The device needs a jailbreak. Whether yours can have one depends on the firmware, so check before you update it.

## Configuration

Everything lives in one text file on the Kindle, `calendario/agendas.txt`:

```ini
Dad  = dad@gmail.com
Mom  = mom@gmail.com
Emma = emma@gmail.com
Leo  = webcal://p01-caldav.icloud.com/published/2/...

language = en
timezone = America/New_York
interval = 30
light = 0
```

| Setting | What it does |
|---|---|
| `Name = email` | A person and their Google Calendar. Repeat a name to merge two calendars |
| `Name = link` | A person and an iCal link (iPhone, Outlook, any `.ics`) |
| `language` | `en`, `pt`, `es` or `zh` |
| `timezone` | Time zone of the house. Windows names work too |
| `interval` | Minutes between updates, at least 5 |
| `light` | Front light, from 0 (off) to 24 |

## Project status

InkMural is new. The code is tested on the computer, including a simulated Kindle that goes through a full night on battery. It has not been run on many real devices yet.

If you try it, please [open an issue](../../issues) with your model, firmware and how it went. A photo of it on your wall is very welcome too.

## Build from source

```sh
cd src
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o agenda .
```

Preview a screen on any computer, no Kindle needed:

```sh
go run . -pasta FOLDER_WITH_AGENDAS_TXT -imagem screen.png -tela 1236x1648
```

More in [src/BUILD.md](src/BUILD.md).

## Credits

- [FBInk](https://github.com/NiLuJe/FBInk) by NiLuJe draws on the e-ink screen (GPLv3).
- [KindleModding](https://kindlemodding.org) keeps the jailbreak guides.
- Fonts: Roboto, Anton and Noto Sans CJK (SIL Open Font License).

## License

MIT for InkMural. FBInk, shipped in the release, is GPLv3.

Kindle and Kindle Paperwhite are trademarks of Amazon. This project is not affiliated with Amazon. Jailbreaking is at your own risk.
