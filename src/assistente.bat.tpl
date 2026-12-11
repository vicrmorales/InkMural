@echo off
chcp {{CP}} >nul
setlocal
title {{janela}}
rem Gerado por gerar_assistente.py a partir de assistente.bat.tpl. Editar o modelo, nao este arquivo.
for %%i in ("%~dp0..") do set "RAIZ=%%~fi\"
set "COPIAR=%RAIZ%kindle"
set "PASTA=%COPIAR%\calendario"
set "LIVRO=%COPIAR%\documents\calendario.sh"
set "LISTA=%PASTA%\agendas.txt"
set "CHAVE=%PASTA%\google-key.json"
set "TESTAR=%~dp0testar.exe"
set "PREVIA=%RAIZ%preview.png"
set "GUIA=https://kindlemodding.org/jailbreaking/"
set "TELA=1236x1648"

if not exist "%LISTA%" goto sem_arquivos
if not exist "%LIVRO%" goto sem_arquivos
call :definir_idioma

set "SUGESTAO=1"
call :chave_atual
call :tem_pessoas
if defined CHAVE_ATUAL set "SUGESTAO=3"
if defined CHAVE_ATUAL if "%PESSOAS%"=="sim" set "SUGESTAO=4"

call :titulo "{{titulo}}"
@@intro
echo.
echo     1  {{etapa1}}
echo     2  {{etapa2}}
echo     3  {{etapa3}}
echo     4  {{etapa4}}
echo     5  {{etapa5}}
echo     6  {{etapa6}}
echo.
choice /c 123456 /n /m "  {{qual_etapa}} "
goto etapa%errorlevel%

:sem_arquivos
echo.
@@sem_arquivos
echo.
pause
exit /b 1


:etapa1
call :titulo "{{t1}}"
@@modelo
echo.
choice /c 1234 /n /m "  {{digite_numero}} "
goto modelo%errorlevel%
:modelo1
set "TELA=1264x1680"
goto firmware
:modelo2
set "TELA=1236x1648"
goto firmware
:modelo3
set "TELA=1072x1448"
goto firmware
:modelo4
set "TELA=1072x1448"
echo.
@@modelo_antigo

:firmware
echo.
@@firmware
call :abrir "%GUIA%"
choice /c {{SN}} /n /m "  {{tem_jailbreak}} "
if errorlevel 2 goto sem_jailbreak
goto etapa2

:sem_jailbreak
echo.
@@sem_jailbreak
echo.
choice /c {{SN}} /n /m "  {{continuar_assim}} "
if errorlevel 2 exit /b 0


:etapa2
call :titulo "{{t2}}"
call :chave_atual
if not defined CHAVE_ATUAL goto criar_chave
call :ler_email "%CHAVE_ATUAL%"
@@ja_existe_chave
echo   %EMAIL%
echo.
choice /c {{SN}} /n /m "  {{usar_essa}} "
if errorlevel 2 goto criar_chave
goto etapa3

:criar_chave
@@cloud_intro
echo.
@@passo1
call :abrir "https://console.cloud.google.com/projectcreate"
call :espera
@@passo2
call :abrir "https://console.cloud.google.com/apis/library/calendar-json.googleapis.com"
call :espera
@@passo3
call :abrir "https://console.cloud.google.com/iam-admin/serviceaccounts/create"
call :espera
@@passo4
call :abrir "https://console.cloud.google.com/iam-admin/serviceaccounts"
call :espera

:procurar_chave
set "ACHADA="
for /f "delims=" %%f in ('dir /b /a-d /o-d "%USERPROFILE%\Downloads\*.json" 2^>nul') do call :candidata "%USERPROFILE%\Downloads\%%f"
if defined ACHADA goto guardar_chave
echo.
@@nao_achei_chave
echo.
set "ARQUIVO="
set /p "ARQUIVO=  {{arquivo}} "
if not defined ARQUIVO goto procurar_chave
set "ARQUIVO=%ARQUIVO:"=%"
call :candidata "%ARQUIVO%"
if not defined ACHADA goto procurar_chave

:guardar_chave
move /y "%ACHADA%" "%CHAVE%" >nul
if errorlevel 1 goto erro_chave
rem O programa usa a primeira chave que encontrar, entao fica so uma.
for %%f in ("%PASTA%\*.json") do if /i not "%%~nxf"=="google-key.json" move /y "%%f" "%RAIZ%old-key-%%~nxf" >nul
echo.
@@chave_guardada
call :espera
goto etapa3

:erro_chave
echo.
@@erro_chave
echo   %PASTA%
@@erro_chave_nome
call :espera
call :chave_atual
if not defined CHAVE_ATUAL goto procurar_chave
goto etapa3


:etapa3
call :titulo "{{t3}}"
@@pessoas
echo.
echo     {{exemplo1}}
echo     {{exemplo2}}
echo.
@@pessoas2
echo.
echo   {{tecla_abrir}}
pause >nul
start "" notepad.exe "%LISTA%"
call :espera
call :tem_pessoas
if "%PESSOAS%"=="sim" goto compartilhar
@@ninguem
call :espera
goto etapa3

:compartilhar
call :chave_atual
if not defined CHAVE_ATUAL goto falta_chave
call :ler_email "%CHAVE_ATUAL%"
@@compartilhar
echo.
echo     %EMAIL%
echo.
<nul set /p "=%EMAIL%" | clip
@@copiado
echo.
@@agenda_passos
echo.
@@mande_para_outros
call :abrir "https://calendar.google.com/calendar/r/settings"
call :espera
goto etapa4

:falta_chave
@@falta_chave
call :espera
goto etapa2


:etapa4
call :titulo "{{t4}}"
@@buscando
echo.
"%TESTAR%" -pasta "%PASTA%" -imagem "%PREVIA%" -tela %TELA%
if errorlevel 1 goto teste_falhou
echo.
@@teste_ok
start "" "%PREVIA%"
call :espera
goto etapa5

:teste_falhou
echo.
@@teste_falhou
echo.
choice /c {{TECLAS_TESTE}} /n /m "  {{teste_opcoes}} "
if errorlevel 4 goto etapa5
if errorlevel 3 goto etapa3
if errorlevel 2 goto etapa2
goto etapa4


:etapa5
call :titulo "{{t5}}"
choice /c {{SN}} /n /m "  {{ja_tem_jailbreak}} "
if errorlevel 2 goto fazer_jailbreak
goto etapa6

:fazer_jailbreak
echo.
@@jailbreak
call :abrir "%GUIA%"
call :espera
goto etapa5


:etapa6
call :titulo "{{t6}}"
call :tem_pessoas
if "%PESSOAS%"=="sim" goto ligar_cabo
@@sem_pessoas
call :espera
goto etapa3

:ligar_cabo
@@ligar_cabo
call :espera
set "DISCO="
for %%d in (D E F G H I J K L M N O P Q R S T U V W X Y Z) do call :ver_disco %%d
if not defined DISCO goto copiar_na_mao
echo   [OK] {{kindle_em}}
xcopy "%PASTA%" "%DISCO%:\calendario" /e /i /y /q >nul
copy /y "%LIVRO%" "%DISCO%:\documents\calendario.sh" >nul
fc /b "%PASTA%\agenda" "%DISCO%:\calendario\agenda" >nul 2>nul
if errorlevel 1 goto copia_falhou
fc /b "%LISTA%" "%DISCO%:\calendario\agendas.txt" >nul 2>nul
if errorlevel 1 goto copia_falhou
fc /b "%LIVRO%" "%DISCO%:\documents\calendario.sh" >nul 2>nul
if errorlevel 1 goto copia_falhou
echo   [OK] {{copiado_ok}}
call :espera
goto fim

:copia_falhou
@@copia_falhou
echo.

:copiar_na_mao
@@na_mao
echo.
echo   {{tecla_abrir}}
pause >nul
start "" explorer.exe shell:MyComputerFolder
start "" explorer.exe "%COPIAR%"
call :espera

:fim
call :titulo "{{pronto_titulo}}"
@@pronto
echo.
pause
exit /b 0


rem ---------- partes usadas em varias etapas ----------

:titulo
cls
echo.
echo  ================================================================
echo   %~1
echo  ================================================================
echo.
exit /b

:espera
echo.
echo   {{tecla_continuar}}
pause >nul
echo.
exit /b

:abrir
echo.
echo   {{tecla_abrir_url}} %~1
pause >nul
start "" "%~1"
echo.
exit /b

rem Grava o idioma no agendas.txt e poe o nome do livro no idioma escolhido.
rem Na primeira vez, o fuso vem do Windows. Depois, fica o que estiver no arquivo.
:definir_idioma
copy /y "%~dp0calendario-{{codigo}}.sh" "%LIVRO%" >nul
set "NOVA=%LISTA%.novo"
>"%NOVA%" echo {{chave_idioma}} = {{codigo}}
call :tem_pessoas
if "%PESSOAS%"=="sim" goto manter_fuso
for /f "delims=" %%z in ('tzutil /g') do >>"%NOVA%" echo {{chave_fuso}} = %%z
findstr /v /r /i /c:"^ *idioma *=" /c:"^ *language *=" /c:"^ *fuso *=" /c:"^ *timezone *=" /c:"^ *zona *=" "%LISTA%" >>"%NOVA%"
goto trocar_lista
:manter_fuso
findstr /v /r /i /c:"^ *idioma *=" /c:"^ *language *=" "%LISTA%" >>"%NOVA%"
:trocar_lista
move /y "%NOVA%" "%LISTA%" >nul
exit /b

rem Acha a chave do Google na pasta pelo conteudo, qualquer que seja o nome.
:chave_atual
set "CHAVE_ATUAL="
for %%f in ("%PASTA%\*.json") do call :e_chave "%%~f"
exit /b

:e_chave
if defined CHAVE_ATUAL exit /b
findstr /m /c:"service_account" "%~1" >nul 2>nul
if not errorlevel 1 set "CHAVE_ATUAL=%~1"
exit /b

rem Le o e-mail da conta dentro do arquivo da chave.
:ler_email
set "EMAIL="
for /f tokens^=4^ delims^=^" %%a in ('findstr /c:"client_email" "%~1"') do set "EMAIL=%%a"
exit /b

rem Confirma se um .json e a chave certa. Pode haver chaves de outros projetos em Downloads.
:candidata
if defined ACHADA exit /b
if not exist "%~1" exit /b
findstr /m /c:"service_account" "%~1" >nul 2>nul
if errorlevel 1 exit /b
call :ler_email "%~1"
if not defined EMAIL exit /b
echo.
echo   {{achei}} %~nx1
echo   {{conta}} %EMAIL%
choice /c {{SN}} /n /m "  {{e_essa_conta}} "
if errorlevel 2 exit /b
set "ACHADA=%~1"
exit /b

:tem_pessoas
set "PESSOAS=nao"
findstr /v /b /c:"#" "%LISTA%" | findstr /c:"@" /c:"://" >nul
if not errorlevel 1 set "PESSOAS=sim"
exit /b

rem Ate 2018 o Kindle aparece como pen drive com o nome Kindle.
:ver_disco
if defined DISCO exit /b
if not exist "%1:\documents" exit /b
vol %1: 2>nul | find /i "Kindle" >nul
if errorlevel 1 exit /b
set "DISCO=%1"
exit /b
