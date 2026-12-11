# Family Calendar on a Kindle Paperwhite

The program runs on the Kindle itself. It downloads the calendars over Wi-Fi and draws them straight on the screen, with no browser, server or computer left on.

Made for the Paperwhite 4 (2018), 5 (2021) and 6 (2024). The screen can be in English, Portuguese, Spanish or Chinese.

## Easiest way

On Windows, extract the whole zip and open `SETUP.bat`. Pick your language and follow along. It opens each page at the right time, stores the Google key, tests the calendars from the computer and copies everything to the Kindle. You can stop halfway and come back later.

The rest of this file explains the same steps to do by hand.

## 1. Unlock the Kindle (jailbreak)

A stock Kindle does not run outside programs. Check the model and firmware in Settings, Device Info, and follow the guide at https://kindlemodding.org/jailbreaking/

Before you start:
- Stay in airplane mode until the guide says to turn on Wi-Fi. An automatic update can close the hole.
- It is at your own risk. Read the guide before any factory reset.

## 2. Connect to Google Calendar

The Kindle gets its own Google email address. Each person shares their calendar with that address, and nobody types a password on the Kindle.

### Once, by whoever sets it up

1. Go to https://console.cloud.google.com with your personal account and create a project, for example "Family Calendar".
2. In the search bar at the top, look for **Google Calendar API** and click **Enable**.
3. Go to **IAM & Admin**, **Service Accounts**, **Create service account**. Name it "kindle" and finish without choosing any role.
4. Copy the email address it shows. It ends in `iam.gserviceaccount.com`.
5. Click the new account, **Keys** tab, **Add key**, **Create new key**, **JSON**. The browser downloads a file.
6. Put that file in `kindle/calendario`. No need to rename it.

The file is the Kindle's key. Do not send it to anyone. It only reads calendars that were shared with it, and you can delete the key in the same place you created it.

### Each person at home, on a computer

1. Open Google Calendar. Next to the name of your calendar, click the three dots and **Settings and sharing**.
2. Under **Share with specific people or groups**, add the email from step 4.
3. Choose **See all event details** and send.

## 3. Configure and copy

1. On the computer, open `kindle/calendario/agendas.txt` and add one line per person:

   ```
   Victor = victor@gmail.com
   Maria = maria@gmail.com
   ```

   For a calendar that is not the main one, use its "Calendar ID", found in Settings and sharing, Integrate calendar. It also has to be shared.

   In the same file, change `idioma = pt` to `idioma = en` and set `fuso` to your time zone, for example `fuso = America/New_York`.

2. Connect the Kindle by USB and copy the `calendario` and `documents` folders from inside `kindle` to its root. If asked, merge with the existing `documents` folder.
3. Eject the Kindle and connect it to Wi-Fi.
4. In the library, open the "book" named **Calendário da Casa**. To see it named Family Calendar, copy `setup/calendario-en.sh` over `documents/calendario.sh` before step 2.

Someone uses iPhone or Outlook instead of Google? Put their iCal link in place of the email:
- iPhone: Calendar app, Calendars, (i) next to the calendar, turn on Public Calendar, Share Link.
- Outlook: on the web, Settings, Calendar, Shared calendars, Publish a calendar, ICS link.

Anyone with that link can read the whole calendar.

## Settings in agendas.txt

| Line | What it does |
|---|---|
| `language = en` | Screen language: `en`, `pt`, `es` or `zh` |
| `timezone = America/New_York` | Time zone of the house. The Windows name also works |
| `interval = 30` | Minutes between updates, at least 5 |
| `light = 0` | Front light, from 0 (off) to 24 |

The file ships with the Portuguese names (`idioma`, `fuso`, `intervalo`, `luz`). Both work.

## 4. Use

- Tap the right side: next days. Left side: back.
- Hold for 3 seconds and let go: exit, and the Kindle goes back to normal.
- **Plugged in** (best for the wall): touch always works.
- **On battery**: it sleeps between updates. Press the power button to wake it and use touch for 1 minute.

Start plugged in. Battery mode is what varies most between models.

## Good to know

- An event in two people's calendars shows once, with both initials.
- Events marked private show only as "Private event".
- Emojis in titles do not show. Chinese characters do, including the most used traditional ones.
- If a calendar fails, the last good copy stays and the footer says since when.
- Declined invitations and working location entries ("home", "office") do not show.
- After a restart or a dead battery, open the book again.

## If something goes wrong

The footer shows the person's name and the reason:

| Message | What to do |
|---|---|
| not shared yet | The person did not share with the Kindle's email, or the email in `agendas.txt` is wrong |
| Calendar API not enabled | Redo step 2 in Google Cloud |
| Google key rejected | The key was deleted or replaced. Create another and swap the file |
| no updates since (date) | The calendar used to work and has been failing since then. The reason is in the log |

- Screen frozen: hold the power button for about 40 seconds. The Kindle restarts normally.
- The file `calendario/log.txt` shows what happened. It is safe to send on its own. The rest of the folder holds the Google key and a copy of the events.

## To remove

Exit the calendar and delete the `calendario` folder and the `documents/calendario.sh` file.
