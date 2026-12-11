# Calendário da Casa no Kindle Paperwhite

O programa roda dentro do Kindle. Ele baixa as agendas pelo Wi-Fi e desenha direto na tela, sem navegador, servidor ou computador ligado.

Feito para os Paperwhite 4 (2018), 5 (2021) e 6 (2024). A tela fica em português, inglês, espanhol ou chinês.

## Jeito mais fácil

No Windows, extraia o zip inteiro e abra o `SETUP.bat`. Escolha o idioma e siga. Ele abre cada página na hora certa, guarda a chave do Google, testa as agendas pelo computador e copia tudo para o Kindle. Pode parar no meio e voltar depois.

O resto deste arquivo explica os mesmos passos para fazer na mão.

## 1. Liberar o Kindle (jailbreak)

O Kindle de fábrica não abre programas de fora. Veja o modelo e o firmware em Configurações, Informações do dispositivo, e siga o assistente em https://kindlemodding.org/jailbreaking/ (site em inglês).

Antes de começar:
- Deixe em modo avião até o guia mandar ligar o Wi-Fi. Uma atualização automática pode fechar a brecha.
- É por sua conta e risco. Se for reiniciar de fábrica, leia o guia antes.

## 2. Conectar com o Google Agenda

O Kindle ganha um e-mail próprio no Google. Cada pessoa compartilha a agenda com esse e-mail, e ninguém precisa digitar senha no Kindle.

### Uma vez só, por quem for configurar

1. Entre em https://console.cloud.google.com com a sua conta pessoal e crie um projeto, por exemplo "Calendario da Casa".
2. Na busca do topo, procure **Google Calendar API** e clique em **Ativar**.
3. Vá em **IAM e administrador**, **Contas de serviço**, **Criar conta de serviço**. Dê o nome "kindle" e conclua sem escolher nenhum papel.
4. Copie o e-mail que apareceu. Ele termina em `iam.gserviceaccount.com`.
5. Clique na conta criada, aba **Chaves**, **Adicionar chave**, **Criar nova chave**, **JSON**. O navegador baixa um arquivo.
6. Coloque esse arquivo em `kindle/calendario`. Não precisa mudar o nome.

O arquivo é a chave do Kindle. Não mande para ninguém. Ela só lê as agendas que forem compartilhadas com ela, e você pode apagar a chave no mesmo lugar em que criou.

### Cada pessoa da casa, no computador

1. Abra o Google Agenda. Ao lado do nome da sua agenda, clique nos três pontos e em **Configurações e compartilhamento**.
2. Em **Compartilhar com pessoas ou grupos específicos**, adicione o e-mail do passo 4.
3. Escolha **Ver todos os detalhes do evento** e envie.

## 3. Configurar e copiar

1. No computador, abra `kindle/calendario/agendas.txt` e ponha uma linha por pessoa:

   ```
   Victor = victor@gmail.com
   Maria = maria@gmail.com
   ```

   Para uma agenda que não é a principal, use o "ID da agenda", que fica em Configurações e compartilhamento, Integrar agenda. Ela também precisa ser compartilhada.

2. Ligue o Kindle no USB e copie as pastas `calendario` e `documents` de dentro de `kindle` para a raiz dele. Se perguntar, mande juntar com a `documents` que já existe.
3. Ejete o Kindle e conecte no Wi-Fi.
4. Na biblioteca, abra o "livro" **Calendário da Casa**.

Alguém usa iPhone ou Outlook em vez do Google? No lugar do e-mail, ponha o link iCal:
- iPhone: app Calendário, Calendários, botão (i) da agenda, ligue Calendário Público, Compartilhar Link.
- Outlook: na web, Configurações, Calendário, Calendários compartilhados, Publicar um calendário, link ICS.

Quem tiver esse link lê a agenda inteira.

## Ajustes do agendas.txt

| Linha | O que faz |
|---|---|
| `idioma = pt` | Idioma da tela: `pt`, `en`, `es` ou `zh` |
| `fuso = America/Sao_Paulo` | Fuso horário da casa. Aceita também o nome que o Windows usa |
| `intervalo = 30` | Minutos entre uma busca e outra, no mínimo 5 |
| `luz = 0` | Luz da tela, de 0 (apagada) a 24 |

As mesmas linhas valem com os nomes em inglês: `language`, `timezone`, `interval` e `light`.

## 4. Usar

- Toque do lado direito: próximos dias. Do lado esquerdo: volta.
- Segure 3 segundos e solte: sai, e o Kindle volta ao normal.
- **Na tomada** (recomendado para a parede): o toque funciona sempre.
- **Na bateria**: ele dorme entre uma busca e outra. Aperte o botão para acordar e usar o toque por 1 minuto.

Comece na tomada. O modo bateria é o que mais varia de um modelo para outro.

## Bom saber

- O mesmo compromisso na agenda de duas pessoas aparece uma vez só, com as duas iniciais.
- O que estiver marcado como particular aparece só como "Compromisso particular".
- Emojis no título não aparecem. Caracteres chineses aparecem, inclusive os tradicionais mais usados.
- Se uma agenda falhar, fica a última cópia e o rodapé diz desde quando.
- Convite que a pessoa recusou e local de trabalho ("em casa", "no escritório") não aparecem.
- Depois de reiniciar ou acabar a bateria, é preciso abrir o livro de novo.

## Se der problema

O rodapé mostra o nome da pessoa e o motivo:

| Aviso | O que fazer |
|---|---|
| falta compartilhar | A pessoa não compartilhou com o e-mail do Kindle, ou o e-mail no `agendas.txt` está errado |
| falta ativar a Calendar API | Refaça o passo 2 no Google Cloud |
| chave do Google recusada | A chave foi apagada ou trocada. Crie outra e substitua o arquivo |
| parou em (data) | A agenda já funcionou e está falhando desde então. O motivo está no log |

- Tela travada: segure o botão por uns 40 segundos. O Kindle reinicia normal.
- O arquivo `calendario/log.txt` mostra o que aconteceu. Pode mandar só ele. O resto da pasta tem a chave do Google e cópia dos compromissos.

## Para remover

Saia do calendário e apague a pasta `calendario` e o arquivo `documents/calendario.sh`.
