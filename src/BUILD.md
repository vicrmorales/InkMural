# Building

Everything is Go 1.24 with no third-party modules.

| What | Command |
|---|---|
| Kindle program | `CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o agenda .` |
| Windows tester used by the setup | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o testar.exe .` |
| Preview a screen on any computer | `go run . -pasta FOLDER_WITH_AGENDAS_TXT -imagem screen.png -tela 1236x1648` |
| Tests | `go test ./...` |

Generated files, committed so the build needs nothing else:

- `fontes/*.png`, `fontes/*.json`, `gerado.go`: run `python3 gerar.py` (Pillow, fontTools, tzlocal, Roboto, Anton and Noto Sans CJK). Run it again after changing any Chinese text in `idioma.go`. `go test` fails if a character is missing.
- Setup assistants: `python3 gerar_assistente.py PACKAGE_FOLDER` writes `SETUP.bat`, `setup/*.bat` and `setup/calendario-*.sh` from `assistente.bat.tpl`. It also checks every line for things that break `cmd`.

FBInk (draws on the screen, GPLv3): https://github.com/NiLuJe/FBInk, commit bab62e96716ef978dab52048eb4d1c79a8eecfa7, submodules `stb` and `font8x8`, built with Zig 0.13 by `compilar-fbink.sh`.

README images: `IMAGENS_README=/tmp/screens go test -run ImagensReadme .` then `python3 imagens_readme.py /tmp/screens ../docs/images`.

Release zip: copy `package/` to a new folder, put `agenda` and `fbink` in `kindle/calendario/`, `testar.exe` in `setup/`, the guides from `docs/install/` at the top (as `README.md`, `LEIA-ME.md`, `LEEME.md`, `README-ZH.md`), then run `python3 src/gerar_assistente.py FOLDER` and zip it.

Package layout (the release zip):

```
SETUP.bat                 language menu for the Windows setup
LEIA-ME.md README.md LEEME.md README-ZH.md
kindle/calendario/        agenda, fbink, agendas.txt
kindle/documents/         calendario.sh (the "book" that starts it)
setup/                    pt/en/es/zh .bat, testar.exe, calendario-*.sh
```

Third-party: Roboto, Anton and Noto Sans CJK fonts (SIL OFL 1.1), root certificates from certifi (MPL 2.0), FBInk (GPLv3).
