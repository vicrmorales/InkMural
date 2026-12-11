#!/usr/bin/env python3
"""Gera o assistente de instalação do Windows nos quatro idiomas.

Uso: gerar_assistente.py <pasta do pacote>
Escreve SETUP.bat (escolha do idioma), setup/<idioma>.bat e setup/calendario-<idioma>.sh,
este a partir de kindle/documents/calendario.sh, trocando o nome do livro.
"""
import re
import sys
import unicodedata
from pathlib import Path

T = {}

T["pt"] = dict(
    CP="850", SN="SN", TECLAS_TESTE="T23P", codigo="pt", chave_idioma="idioma", chave_fuso="fuso", livro="Calendário da Casa",
    janela="Calendário da Casa",
    titulo="Calendário da Casa no Kindle",
    intro="Vou guiar você do começo ao fim. Pode parar e voltar depois.",
    etapa1="Ver se o Kindle serve", etapa2="Criar o acesso no Google", etapa3="Cadastrar as pessoas e compartilhar",
    etapa4="Testar a conexão", etapa5="Jailbreak do Kindle", etapa6="Copiar para o Kindle",
    qual_etapa="Digite o número da etapa para começar. Sugiro a %SUGESTAO%:",
    sem_arquivos="""Não achei os arquivos do calendário ao lado deste programa.
Extraia o zip inteiro: botão direito nele, Extrair tudo.
Depois abra o SETUP.bat da pasta extraída.""",
    t1="1 de 6: ver se o seu Kindle serve",
    modelo="""Qual é o seu Paperwhite?

  1  2024, 12a geração, tela de 7 polegadas
  2  2021, 11a geração, tela de 6,8 polegadas
  3  2018, 10a geração, tela de 6 polegadas, à prova de água
  4  Mais antigo""",
    digite_numero="Digite o número:",
    modelo_antigo="Atenção: nos mais antigos o programa pode não abrir.",
    firmware="""No Kindle:
  a) Ligue o modo avião agora. Uma atualização pode impedir o jailbreak.
  b) Em Configurações, abra Informações do dispositivo e anote o firmware.

O site que vai abrir diz se esse modelo e firmware têm jailbreak.
O site é em inglês. Por enquanto só consulte.
O jailbreak fica para a etapa 5.""",
    tem_jailbreak="O site mostrou um jailbreak para o seu Kindle? S ou N:",
    sem_jailbreak="""Sem jailbreak o calendário não roda nele.
Deixe o Kindle em modo avião e olhe o site de novo mais para frente.""",
    continuar_assim="Quer continuar com a parte do Google mesmo assim? S ou N:",
    t2="2 de 6: criar o acesso do Kindle no Google",
    ja_existe_chave="Já existe uma chave guardada, da conta:",
    usar_essa="Usar essa? S ou N:",
    cloud_intro="""São 4 passos no site do Google Cloud. Use a sua conta pessoal.
Conta de empresa costuma bloquear.""",
    passo1="""Passo 1: criar o projeto
  Se pedir, aceite os termos.
  Nome: Calendario da Casa. Clique em Criar.""",
    passo2="""Passo 2: ativar a Google Calendar API
  Confira no topo da página se o projeto é o Calendario da Casa.
  Clique em Ativar.""",
    passo3="""Passo 3: criar a conta de serviço
  Escolha o projeto, se pedir.
  Nome: kindle. Clique em Criar e continuar.
  Não escolha nenhum papel. Vá até o fim e clique em Concluir.""",
    passo4="""Passo 4: baixar a chave
  Clique no e-mail da conta kindle e abra a aba Chaves.
  Adicionar chave, Criar nova chave, JSON, Criar.
  O navegador baixa um arquivo para a pasta Downloads.""",
    nao_achei_chave="""Não achei a chave na pasta Downloads.
Salvou em outro lugar? Arraste o arquivo para esta janela e aperte ENTER.
Ainda vai baixar? Baixe e aperte só ENTER para eu procurar de novo.""",
    arquivo="Arquivo:", achei="Achei o arquivo", conta="Conta:",
    e_essa_conta="É a conta que você acabou de criar? S ou N:",
    chave_guardada="""[OK] Chave guardada na pasta do calendário. Ela saiu de onde estava.
Não mande esse arquivo para ninguém.""",
    erro_chave="Não consegui mover o arquivo. Copie você mesmo para esta pasta:",
    erro_chave_nome="com o nome google-key.json",
    t3="3 de 6: pessoas da casa",
    pessoas="""Vou abrir o arquivo agendas.txt no Bloco de Notas.
Escreva uma linha por pessoa, com o nome e o e-mail do Google:""",
    exemplo1="Ana = ana@gmail.com", exemplo2="Pedro = pedro@gmail.com",
    pessoas2="""Não ponha # no começo da linha. Salve com Ctrl+S e feche.
Quem usa iPhone ou Outlook: veja no LEIA-ME como pegar o link.""",
    tecla_abrir="Aperte uma tecla para abrir.",
    ninguem="""Ainda não há ninguém no arquivo.
Confira se salvou e se a linha não começa com #.""",
    compartilhar="Agora cada pessoa compartilha a própria agenda com o e-mail do Kindle:",
    copiado="Esse e-mail já está copiado. É só colar com Ctrl+V.",
    agenda_passos="""No Google Agenda, pelo computador:
  a) Na esquerda, clique no nome da sua agenda.
  b) Em Compartilhar com pessoas ou grupos específicos, adicione o e-mail.
  c) Escolha Ver todos os detalhes do evento e clique em Enviar.""",
    mande_para_outros="Mande o e-mail e esses passos para os outros da casa também.",
    falta_chave="Falta a chave do Google. Vamos criar agora e depois voltar aqui.",
    t4="4 de 6: testar a conexão com o Google",
    buscando="Buscando as agendas pelo computador...",
    teste_ok="[OK] Todas as agendas responderam. Vou abrir a prévia da tela.",
    teste_falhou="""Ainda falta algo. O que cada aviso quer dizer:

  falta compartilhar
     A pessoa não compartilhou, ou o e-mail no agendas.txt está errado.
  falta ativar a Calendar API
     Refaça o passo 2 da etapa 2.
  chave do Google recusada
     Baixe outra chave na etapa 2.
  sem conexão
     Rede de empresa pode bloquear. Tente na internet de casa.

Acabou de mudar algo no Google? Espere um ou dois minutos.
Se o antivírus bloqueou o testar.exe, pule esta etapa.
O Kindle mostra os mesmos avisos.""",
    teste_opcoes="T testa de novo, 2 ou 3 volta para essa etapa, P pula:",
    t5="5 de 6: jailbreak do Kindle",
    ja_tem_jailbreak="O seu Kindle já está com jailbreak? S ou N:",
    jailbreak="""Siga o guia do site, sem pular nada. Cada firmware tem um método.

  Fique em modo avião até o guia mandar ligar o Wi-Fi.
  Não reinicie de fábrica sem ler a parte do guia sobre isso.
  É por sua conta e risco.

Pode fechar esta janela. Depois abra de novo e escolha a etapa 5.""",
    t6="6 de 6: copiar para o Kindle",
    sem_pessoas="Ainda não há ninguém cadastrado. Vamos para a etapa 3.",
    ligar_cabo="""Ligue o Kindle no computador pelo cabo USB e desbloqueie a tela.
Se o calendário já estiver aberto nele, saia antes:
segure o dedo na tela por 3 segundos e solte.""",
    kindle_em="Kindle encontrado em %DISCO%: Copiando...",
    copiado_ok="Tudo copiado e conferido.",
    copia_falhou="A cópia não ficou completa. Vamos fazer na mão.",
    na_mao="""Os Paperwhite de 2021 e 2024 aparecem no Windows como um celular.
Neles a cópia é na mão. Vou abrir duas janelas:

  a) Na janela Este Computador, entre no Kindle e no armazenamento interno.
  b) Da outra janela, arraste as pastas calendario e documents para lá.
  c) Se perguntar, aceite juntar as pastas e substituir os arquivos.

O Kindle não apareceu? Troque o cabo, alguns só carregam.""",
    pronto_titulo="Pronto. Agora no Kindle",
    pronto="""  1. Ejete e tire o cabo do computador.
  2. Conecte no Wi-Fi de casa.
  3. Na biblioteca, abra o livro Calendário da Casa.
  4. Deixe na tomada nos primeiros dias.

Toque à direita: mais dias. Toque à esquerda: volta.
Segure 3 segundos e solte: sai.

Se algo falhar, o motivo fica no arquivo calendario\\log.txt do Kindle.""",
    tecla_continuar="Quando terminar, aperte uma tecla para continuar.",
    tecla_abrir_url="Aperte uma tecla para abrir:",
)

T["en"] = dict(
    CP="850", SN="YN", TECLAS_TESTE="T23S", codigo="en", chave_idioma="language", chave_fuso="timezone", livro="Family Calendar",
    janela="Family Calendar",
    titulo="Family Calendar on the Kindle",
    intro="I will guide you from start to finish. You can stop and come back later.",
    etapa1="Check that the Kindle works", etapa2="Create the Google access", etapa3="Add the people and share",
    etapa4="Test the connection", etapa5="Jailbreak the Kindle", etapa6="Copy to the Kindle",
    qual_etapa="Type the stage number to start. I suggest %SUGESTAO%:",
    sem_arquivos="""I could not find the calendar files next to this program.
Extract the whole zip: right-click it, Extract All.
Then open SETUP.bat in the extracted folder.""",
    t1="1 of 6: check that your Kindle works",
    modelo="""Which Paperwhite do you have?

  1  2024, 12th generation, 7 inch screen
  2  2021, 11th generation, 6.8 inch screen
  3  2018, 10th generation, 6 inch screen, waterproof
  4  Older""",
    digite_numero="Type the number:",
    modelo_antigo="Warning: the program may not open on older models.",
    firmware="""On the Kindle:
  a) Turn on airplane mode now. An update could block the jailbreak.
  b) In Settings, open Device Info and write down the firmware.

The site that opens tells you if that model and firmware have a jailbreak.
For now, just check. The jailbreak itself is stage 5.""",
    tem_jailbreak="Did the site show a jailbreak for your Kindle? Y or N:",
    sem_jailbreak="""Without a jailbreak the calendar does not run on it.
Keep the Kindle in airplane mode and check the site again later.""",
    continuar_assim="Continue with the Google part anyway? Y or N:",
    t2="2 of 6: create the Kindle's access in Google",
    ja_existe_chave="There is already a saved key, for the account:",
    usar_essa="Use this one? Y or N:",
    cloud_intro="""There are 4 steps on the Google Cloud site. Use your personal account.
Work accounts are often blocked.""",
    passo1="""Step 1: create the project
  If asked, accept the terms.
  Name: Family Calendar. Click Create.""",
    passo2="""Step 2: enable the Google Calendar API
  Check at the top of the page that the project is Family Calendar.
  Click Enable.""",
    passo3="""Step 3: create the service account
  Pick the project, if asked.
  Name: kindle. Click Create and continue.
  Do not choose any role. Go to the end and click Done.""",
    passo4="""Step 4: download the key
  Click the email of the kindle account and open the Keys tab.
  Add key, Create new key, JSON, Create.
  The browser downloads a file to the Downloads folder.""",
    nao_achei_chave="""I could not find the key in the Downloads folder.
Saved it somewhere else? Drag the file into this window and press ENTER.
Not downloaded yet? Download it, then just press ENTER so I look again.""",
    arquivo="File:", achei="Found the file", conta="Account:",
    e_essa_conta="Is this the account you just created? Y or N:",
    chave_guardada="""[OK] Key saved in the calendar folder. It was moved from where it was.
Do not send this file to anyone.""",
    erro_chave="I could not move the file. Copy it yourself to this folder:",
    erro_chave_nome="with the name google-key.json",
    t3="3 of 6: people at home",
    pessoas="""I will open the agendas.txt file in Notepad.
Write one line per person, with the name and the Google email:""",
    exemplo1="Anna = anna@gmail.com", exemplo2="Peter = peter@gmail.com",
    pessoas2="""Do not put # at the start of the line. Save with Ctrl+S and close.
Someone uses iPhone or Outlook? The README shows how to get their link.""",
    tecla_abrir="Press any key to open it.",
    ninguem="""There is nobody in the file yet.
Check that you saved it and that the line does not start with #.""",
    compartilhar="Now each person shares their own calendar with the Kindle's email:",
    copiado="This email is already copied. Just paste it with Ctrl+V.",
    agenda_passos="""In Google Calendar, on the computer:
  a) On the left, click the name of your calendar.
  b) Under Share with specific people or groups, add the email.
  c) Choose See all event details and click Send.""",
    mande_para_outros="Send the email and these steps to the others at home too.",
    falta_chave="The Google key is missing. Let us create it now and come back here.",
    t4="4 of 6: test the connection with Google",
    buscando="Fetching the calendars from the computer...",
    teste_ok="[OK] All calendars answered. I will open a preview of the screen.",
    teste_falhou="""Something is still missing. What each message means:

  not shared yet
     The person did not share, or the email in agendas.txt is wrong.
  Calendar API not enabled
     Redo step 2 of stage 2.
  Google key rejected
     Download another key in stage 2.
  no connection
     Work networks may block it. Try on your home internet.

Just changed something in Google? Wait a minute or two.
If the antivirus blocked testar.exe, skip this stage.
The Kindle shows the same messages.""",
    teste_opcoes="T tries again, 2 or 3 goes back to that stage, S skips:",
    t5="5 of 6: jailbreak the Kindle",
    ja_tem_jailbreak="Is your Kindle already jailbroken? Y or N:",
    jailbreak="""Follow the guide on the site without skipping anything.
Each firmware has its own method.

  Stay in airplane mode until the guide says to turn on Wi-Fi.
  Do not factory reset before reading the guide's part about it.
  It is at your own risk.

You can close this window. Then open it again and choose stage 5.""",
    t6="6 of 6: copy to the Kindle",
    sem_pessoas="Nobody has been added yet. Let us go to stage 3.",
    ligar_cabo="""Connect the Kindle to the computer with the USB cable and unlock it.
If the calendar is already open on it, exit first:
hold your finger on the screen for 3 seconds and let go.""",
    kindle_em="Kindle found at %DISCO%: Copying...",
    copiado_ok="Everything copied and checked.",
    copia_falhou="The copy is not complete. Let us do it by hand.",
    na_mao="""The 2021 and 2024 Paperwhites show up in Windows like a phone.
On them the copy is done by hand. I will open two windows:

  a) In the This PC window, open the Kindle and its internal storage.
  b) From the other window, drag the calendario and documents folders.
  c) If asked, agree to merge the folders and replace the files.

The Kindle did not show up? Try another cable, some only charge.""",
    pronto_titulo="Done. Now on the Kindle",
    pronto="""  1. Eject it and unplug the cable.
  2. Connect it to your home Wi-Fi.
  3. In the library, open the book Family Calendar.
  4. Keep it plugged in for the first few days.

Tap right: more days. Tap left: back.
Hold for 3 seconds and let go: exit.

If something fails, the reason is in calendario\\log.txt on the Kindle.""",
    tecla_continuar="When you are done, press any key to continue.",
    tecla_abrir_url="Press any key to open:",
)

T["es"] = dict(
    CP="850", SN="SN", TECLAS_TESTE="P23S", codigo="es", chave_idioma="idioma", chave_fuso="zona", livro="Calendario Familiar",
    janela="Calendario Familiar",
    titulo="Calendario Familiar en el Kindle",
    intro="Te voy a guiar de principio a fin. Puedes parar y volver después.",
    etapa1="Ver si el Kindle sirve", etapa2="Crear el acceso en Google", etapa3="Agregar a las personas y compartir",
    etapa4="Probar la conexión", etapa5="Jailbreak del Kindle", etapa6="Copiar al Kindle",
    qual_etapa="Escribe el número de la etapa para empezar. Te sugiero la %SUGESTAO%:",
    sem_arquivos="""No encontré los archivos del calendario junto a este programa.
Extrae el zip completo: clic derecho sobre él, Extraer todo.
Luego abre el SETUP.bat de la carpeta extraída.""",
    t1="1 de 6: ver si tu Kindle sirve",
    modelo="""¿Cuál es tu Paperwhite?

  1  2024, 12.a generación, pantalla de 7 pulgadas
  2  2021, 11.a generación, pantalla de 6,8 pulgadas
  3  2018, 10.a generación, pantalla de 6 pulgadas, resistente al agua
  4  Más antiguo""",
    digite_numero="Escribe el número:",
    modelo_antigo="Atención: en los más antiguos el programa puede no abrir.",
    firmware="""En el Kindle:
  a) Activa el modo avión ahora. Una actualización puede impedir
     el jailbreak.
  b) En Configuración, abre Información del dispositivo y anota
     el firmware.

El sitio que se va a abrir dice si ese modelo y firmware tienen jailbreak.
El sitio está en inglés. Por ahora solo consulta.
El jailbreak es la etapa 5.""",
    tem_jailbreak="¿El sitio mostró un jailbreak para tu Kindle? S o N:",
    sem_jailbreak="""Sin jailbreak el calendario no funciona en él.
Deja el Kindle en modo avión y revisa el sitio de nuevo más adelante.""",
    continuar_assim="¿Quieres seguir con la parte de Google de todas formas? S o N:",
    t2="2 de 6: crear el acceso del Kindle en Google",
    ja_existe_chave="Ya hay una clave guardada, de la cuenta:",
    usar_essa="¿Usar esta? S o N:",
    cloud_intro="""Son 4 pasos en el sitio de Google Cloud. Usa tu cuenta personal.
Las cuentas de empresa suelen estar bloqueadas.""",
    passo1="""Paso 1: crear el proyecto
  Si lo pide, acepta los términos.
  Nombre: Calendario Familiar. Haz clic en Crear.""",
    passo2="""Paso 2: activar la Google Calendar API
  Revisa arriba en la página que el proyecto sea Calendario Familiar.
  Haz clic en Habilitar.""",
    passo3="""Paso 3: crear la cuenta de servicio
  Elige el proyecto, si lo pide.
  Nombre: kindle. Haz clic en Crear y continuar.
  No elijas ningún rol. Ve hasta el final y haz clic en Listo.""",
    passo4="""Paso 4: descargar la clave
  Haz clic en el correo de la cuenta kindle y abre la pestaña Claves.
  Agregar clave, Crear clave nueva, JSON, Crear.
  El navegador descarga un archivo a la carpeta Descargas.""",
    nao_achei_chave="""No encontré la clave en la carpeta Descargas.
¿La guardaste en otro lugar? Arrastra el archivo a esta ventana
y presiona ENTER. ¿Todavía no la descargaste? Descárgala y presiona
solo ENTER para que la busque de nuevo.""",
    arquivo="Archivo:", achei="Encontré el archivo", conta="Cuenta:",
    e_essa_conta="¿Es la cuenta que acabas de crear? S o N:",
    chave_guardada="""[OK] Clave guardada en la carpeta del calendario. Se movió de donde estaba.
No envíes este archivo a nadie.""",
    erro_chave="No pude mover el archivo. Cópialo tú a esta carpeta:",
    erro_chave_nome="con el nombre google-key.json",
    t3="3 de 6: personas de la casa",
    pessoas="""Voy a abrir el archivo agendas.txt en el Bloc de notas.
Escribe una línea por persona, con el nombre y el correo de Google:""",
    exemplo1="Ana = ana@gmail.com", exemplo2="Pedro = pedro@gmail.com",
    pessoas2="""No pongas # al principio de la línea. Guarda con Ctrl+S y cierra.
¿Alguien usa iPhone u Outlook? En LEEME está cómo obtener el enlace.""",
    tecla_abrir="Presiona una tecla para abrirlo.",
    ninguem="""Todavía no hay nadie en el archivo.
Revisa que lo guardaste y que la línea no empiece con #.""",
    compartilhar="Ahora cada persona comparte su calendario con el correo del Kindle:",
    copiado="Este correo ya está copiado. Solo pégalo con Ctrl+V.",
    agenda_passos="""En Google Calendar, en la computadora:
  a) A la izquierda, haz clic en el nombre de tu calendario.
  b) En Compartir con personas o grupos específicos, agrega el correo.
  c) Elige Ver todos los detalles del evento y haz clic en Enviar.""",
    mande_para_outros="Envía el correo y estos pasos a los demás de la casa también.",
    falta_chave="Falta la clave de Google. Vamos a crearla ahora y luego volvemos aquí.",
    t4="4 de 6: probar la conexión con Google",
    buscando="Buscando los calendarios desde la computadora...",
    teste_ok="""[OK] Todos los calendarios respondieron.
Voy a abrir una vista previa de la pantalla.""",
    teste_falhou="""Todavía falta algo. Qué significa cada aviso:

  falta compartir
     La persona no compartió, o el correo en agendas.txt está mal.
  falta activar la Calendar API
     Repite el paso 2 de la etapa 2.
  clave de Google rechazada
     Descarga otra clave en la etapa 2.
  sin conexión
     Las redes de empresa pueden bloquearlo. Prueba en casa.

¿Acabas de cambiar algo en Google? Espera uno o dos minutos.
Si el antivirus bloqueó testar.exe, salta este paso.
El Kindle muestra los mismos avisos.""",
    teste_opcoes="P prueba de nuevo, 2 o 3 vuelve a esa etapa, S salta:",
    t5="5 de 6: jailbreak del Kindle",
    ja_tem_jailbreak="¿Tu Kindle ya tiene jailbreak? S o N:",
    jailbreak="""Sigue la guía del sitio sin saltarte nada. Cada firmware tiene un método.

  Quédate en modo avión hasta que la guía diga que actives el Wi-Fi.
  No restablezcas de fábrica sin leer la parte de la guía sobre eso.
  Es bajo tu propio riesgo.

Puedes cerrar esta ventana. Luego ábrela de nuevo y elige la etapa 5.""",
    t6="6 de 6: copiar al Kindle",
    sem_pessoas="Todavía no hay nadie agregado. Vamos a la etapa 3.",
    ligar_cabo="""Conecta el Kindle a la computadora con el cable USB y desbloquéalo.
Si el calendario ya está abierto en él, sal antes:
mantén el dedo en la pantalla 3 segundos y suéltalo.""",
    kindle_em="Kindle encontrado en %DISCO%: Copiando...",
    copiado_ok="Todo copiado y revisado.",
    copia_falhou="La copia no quedó completa. Vamos a hacerlo a mano.",
    na_mao="""Los Paperwhite de 2021 y 2024 aparecen en Windows como un teléfono.
En ellos la copia es a mano. Voy a abrir dos ventanas:

  a) En la ventana Este equipo, abre el Kindle y su almacenamiento.
  b) Desde la otra ventana, arrastra las carpetas calendario y documents.
  c) Si pregunta, acepta combinar las carpetas y reemplazar los archivos.

¿No apareció el Kindle? Cambia el cable, algunos solo cargan.""",
    pronto_titulo="Listo. Ahora en el Kindle",
    pronto="""  1. Expúlsalo y desconecta el cable.
  2. Conéctalo al Wi-Fi de casa.
  3. En la biblioteca, abre el libro Calendario Familiar.
  4. Déjalo enchufado los primeros días.

Toca a la derecha: más días. Toca a la izquierda: volver.
Mantén 3 segundos y suelta: salir.

Si algo falla, el motivo queda en calendario\\log.txt dentro del Kindle.""",
    tecla_continuar="Cuando termines, presiona una tecla para continuar.",
    tecla_abrir_url="Presiona una tecla para abrir:",
)

T["zh"] = dict(
    CP="65001", SN="YN", TECLAS_TESTE="T23S", codigo="zh", chave_idioma="language", chave_fuso="timezone", livro="家庭日历",
    janela="家庭日历",
    titulo="Kindle 家庭日历",
    intro="我会一步步带你完成设置。随时可以停下，之后再继续。",
    etapa1="检查 Kindle 能不能用", etapa2="在 Google 创建访问权限", etapa3="添加家人并共享日历",
    etapa4="测试连接", etapa5="Kindle 越狱", etapa6="复制到 Kindle",
    qual_etapa="输入要开始的步骤编号，建议从 %SUGESTAO% 开始：",
    sem_arquivos="""在这个程序旁边找不到日历文件。
请解压整个 zip：右键点击它，选择“全部解压缩”。
然后打开解压后文件夹里的 SETUP.bat。""",
    t1="第 1 步（共 6 步）：检查你的 Kindle 能不能用",
    modelo="""你的 Paperwhite 是哪一款？

  1  2024 年，第 12 代，7 英寸屏幕
  2  2021 年，第 11 代，6.8 英寸屏幕
  3  2018 年，第 10 代，6 英寸屏幕，防水
  4  更早的型号""",
    digite_numero="输入编号：",
    modelo_antigo="注意：更早的型号可能打不开这个程序，它不是为这些型号做的。",
    firmware="""在 Kindle 上：
  a) 现在打开飞行模式。系统更新可能会让越狱无法进行。
  b) 在设置里打开设备信息，记下固件版本。

接下来打开的网站会告诉你这个型号和固件能否越狱。
网站是英文的。现在只需要查看，越狱在第 5 步。""",
    tem_jailbreak="网站上有适合你的 Kindle 的越狱方法吗？是按 Y，否按 N：",
    sem_jailbreak="""不越狱的话，日历无法在这台 Kindle 上运行。
请让 Kindle 保持飞行模式，过段时间再看看这个网站。""",
    continuar_assim="仍然继续设置 Google 部分吗？是按 Y，否按 N：",
    t2="第 2 步（共 6 步）：在 Google 为 Kindle 创建访问权限",
    ja_existe_chave="已经保存了一个密钥，对应的账号是：",
    usar_essa="使用这个吗？是按 Y，否按 N：",
    cloud_intro="""在 Google Cloud 网站上共 4 个小步骤。请用你的个人账号，
公司账号通常会被限制。""",
    passo1="""小步骤 1：创建项目
  如果要求，请接受条款。
  名称：Family Calendar，然后点击创建。""",
    passo2="""小步骤 2：启用 Google Calendar API
  在页面顶部确认当前项目是 Family Calendar。
  点击启用。""",
    passo3="""小步骤 3：创建服务账号
  如果要求，请选择项目。
  名称：kindle，点击创建并继续。
  不要选择任何角色，一直到最后点击完成。""",
    passo4="""小步骤 4：下载密钥
  点击 kindle 账号的邮箱地址，打开密钥标签页。
  依次点击添加密钥、创建新密钥、JSON、创建。
  浏览器会把一个文件下载到“下载”文件夹。""",
    nao_achei_chave="""在“下载”文件夹里没有找到密钥。
存到别的地方了？把文件拖到这个窗口里，然后按回车。
还没下载？下载后直接按回车，我会再找一次。""",
    arquivo="文件：", achei="找到文件", conta="账号：",
    e_essa_conta="这是你刚刚创建的账号吗？是按 Y，否按 N：",
    chave_guardada="""[OK] 密钥已保存到日历文件夹，原位置的文件已移走。
不要把这个文件发给任何人。""",
    erro_chave="无法移动文件。请自己把它复制到这个文件夹：",
    erro_chave_nome="文件名改为 google-key.json",
    t3="第 3 步（共 6 步）：家里的人",
    pessoas="""我会用记事本打开 agendas.txt 文件。
每人写一行，包括名字和 Google 邮箱：""",
    exemplo1="爸爸 = baba@gmail.com", exemplo2="妈妈 = mama@gmail.com",
    pessoas2="""行首不要加 #。按 Ctrl+S 保存后关闭。
有人用 iPhone 或 Outlook？README-ZH 里有获取链接的方法。""",
    tecla_abrir="按任意键打开。",
    ninguem="""文件里还没有任何人。
请确认已经保存，并且行首没有 #。""",
    compartilhar="现在每个人把自己的日历共享给 Kindle 的邮箱：",
    copiado="这个邮箱已经复制好了，按 Ctrl+V 粘贴即可。",
    agenda_passos="""在电脑上打开 Google 日历：
  a) 在左侧点击你的日历名称。
  b) 在“与特定用户或群组共享”中添加这个邮箱。
  c) 选择“查看所有活动详情”，然后点击发送。""",
    mande_para_outros="也把这个邮箱和这些步骤发给家里其他人。",
    falta_chave="还没有 Google 密钥。我们先去创建，然后再回到这里。",
    t4="第 4 步（共 6 步）：测试与 Google 的连接",
    buscando="正在通过电脑获取日历……",
    teste_ok="[OK] 所有日历都有响应。接下来打开屏幕预览图。",
    teste_falhou="""还有问题没解决。各条提示的意思：

  尚未共享
     这个人还没共享，或者 agendas.txt 里的邮箱写错了。
  未启用 Calendar API
     重做第 2 步里的小步骤 2。
  Google 密钥被拒绝
     在第 2 步重新下载一个密钥。
  无法连接
     公司网络可能会拦截，请在家里的网络下试试。
     在中国大陆需要能访问 Google 的网络。

刚在 Google 上改过设置？等一两分钟再试。
如果杀毒软件拦截了 testar.exe，可以跳过。Kindle 也会显示同样的提示。""",
    teste_opcoes="T 重新测试，2 或 3 回到那一步，S 跳过：",
    t5="第 5 步（共 6 步）：Kindle 越狱",
    ja_tem_jailbreak="你的 Kindle 已经越狱了吗？是按 Y，否按 N：",
    jailbreak="""按照网站上的指南操作，不要跳过任何步骤。
每个固件版本的方法不同。

  在指南让你打开 Wi-Fi 之前，一直保持飞行模式。
  没读完指南里相关的部分之前，不要恢复出厂设置。
  风险由你自己承担。

可以先关掉这个窗口，之后重新打开并选择第 5 步。""",
    t6="第 6 步（共 6 步）：复制到 Kindle",
    sem_pessoas="还没有添加任何人。我们先去第 3 步。",
    ligar_cabo="""用 USB 线把 Kindle 连到电脑上，并解锁屏幕。
如果 Kindle 上已经打开了日历，请先退出：
按住屏幕 3 秒后松开。""",
    kindle_em="在 %DISCO%: 找到 Kindle，正在复制……",
    copiado_ok="已全部复制并核对完毕。",
    copia_falhou="复制不完整，我们改为手动复制。",
    na_mao="""2021 和 2024 年的 Paperwhite 在 Windows 里显示为手机，
需要手动复制。我会打开两个窗口：

  a) 在“此电脑”窗口里打开 Kindle 和它的内部存储。
  b) 从另一个窗口把 calendario 和 documents 文件夹拖进去。
  c) 如果询问，选择合并文件夹并替换文件。

Kindle 没出现？换一根线试试，有些线只能充电。""",
    pronto_titulo="完成。接下来在 Kindle 上操作",
    pronto="""  1. 弹出 Kindle 并拔掉数据线。
  2. 连接家里的 Wi-Fi。
  3. 在书库里打开“家庭日历”这本书。
  4. 头几天请一直插着电源。

点右侧：查看更多天。点左侧：返回。
按住 3 秒后松开：退出。

如果出了问题，原因记录在 Kindle 的 calendario\\log.txt 文件里。""",
    tecla_continuar="完成后，按任意键继续。",
    tecla_abrir_url="按任意键打开：",
)

ESCOLHA = """@echo off
chcp 65001 >nul
title Calendar
cls
echo.
echo   1  Português
echo   2  English
echo   3  Español
echo   4  中文
echo.
choice /c 1234 /n /m "  1-4: "
if errorlevel 4 call "%~dp0setup\\zh.bat" & exit /b
if errorlevel 3 call "%~dp0setup\\es.bat" & exit /b
if errorlevel 2 call "%~dp0setup\\en.bat" & exit /b
call "%~dp0setup\\pt.bat"
"""


def colunas(s):
    return sum(2 if unicodedata.east_asian_width(c) in "WF" else 1 for c in s)


def gerar(modelo, textos):
    saida, faltam, usadas = [], set(), set()
    for linha in modelo.split("\n"):
        if linha.startswith("@@"):
            chave = linha[2:].strip()
            usadas.add(chave)
            if chave not in textos:
                faltam.add(chave)
                continue
            saida += ["echo   " + l if l else "echo." for l in textos[chave].split("\n")]
            continue
        for chave in re.findall(r"\{\{(\w+)\}\}", linha):
            usadas.add(chave)
            if chave not in textos:
                faltam.add(chave)
        saida.append(re.sub(r"\{\{(\w+)\}\}", lambda m: textos.get(m.group(1), ""), linha))
    sobram = set(textos) - usadas - {"livro"}
    assert not faltam and not sobram, (textos["codigo"], faltam, sobram)
    return saida


def conferir(idioma, linhas):
    """Pega o que quebraria o cmd: caractere especial num echo, % solto, linha larga demais, rótulo inexistente."""
    rotulos = {l[1:].lower() for l in linhas if re.match(r":\w", l)}
    for n, l in enumerate(linhas, 1):
        onde = f"{idioma}.bat linha {n}: {l}"
        if l.startswith("echo") or "choice" in l or "set /p" in l:
            texto = l.split('"')[1] if "choice" in l or "set /p" in l else l[4:]
            assert not re.search(r"[&|<>^]", texto) or l.startswith("echo {{") or "%NOVA%" in l, onde
            assert not re.sub(r"%(SUGESTAO|EMAIL|PASTA|DISCO|~1|~nx1|1)%?", "", texto).count("%"), onde
            assert colunas(texto) <= 78, f"{onde} ({colunas(texto)} colunas)"
        assert not re.search(r"^\s*\(|\)\s*$", l) or l.startswith("rem") or "echo" in l, onde
        for alvo in re.findall(r"(?:goto|call)\s+:?([\w%]+)", l):
            if l.startswith("rem") or "%" in alvo:
                continue
            assert alvo.lower() in rotulos | {"eof"}, onde
    for alvo in ("etapa1", "etapa6", "modelo4"):
        assert alvo in rotulos


def main():
    pacote = Path(sys.argv[1])
    modelo = (Path(__file__).parent / "assistente.bat.tpl").read_text(encoding="utf-8")
    livro = (pacote / "kindle/documents/calendario.sh").read_text(encoding="utf-8")
    (pacote / "setup").mkdir(exist_ok=True)
    for idioma, textos in T.items():
        linhas = gerar(modelo, textos)
        conferir(idioma, linhas)
        codificacao = "utf-8" if textos["CP"] == "65001" else "cp" + textos["CP"]
        (pacote / "setup" / f"{idioma}.bat").write_bytes(("\r\n".join(linhas)).encode(codificacao))
        sh = re.sub(r"^# Name: .*$", "# Name: " + textos["livro"], livro, count=1, flags=re.M)
        assert sh != livro or idioma == "pt"
        (pacote / "setup" / f"calendario-{idioma}.sh").write_bytes(sh.encode("utf-8"))
    (pacote / "SETUP.bat").write_bytes(ESCOLHA.replace("\n", "\r\n").encode("utf-8"))
    print("assistente gerado:", ", ".join(T))


if __name__ == "__main__":
    main()
