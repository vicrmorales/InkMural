# Calendario Familiar en un Kindle Paperwhite

El programa funciona dentro del Kindle. Descarga los calendarios por Wi-Fi y los dibuja directo en la pantalla, sin navegador, servidor ni computadora encendida.

Hecho para los Paperwhite 4 (2018), 5 (2021) y 6 (2024). La pantalla puede estar en español, portugués, inglés o chino.

## La forma más fácil

En Windows, extrae el zip completo y abre `SETUP.bat`. Elige el idioma y sigue los pasos. Abre cada página en el momento justo, guarda la clave de Google, prueba los calendarios desde la computadora y copia todo al Kindle. Puedes parar a la mitad y volver después.

El resto de este archivo explica los mismos pasos para hacerlos a mano.

## 1. Liberar el Kindle (jailbreak)

El Kindle de fábrica no abre programas externos. Revisa el modelo y el firmware en Configuración, Información del dispositivo, y sigue la guía en https://kindlemodding.org/jailbreaking/ (sitio en inglés).

Antes de empezar:
- Deja el modo avión activado hasta que la guía diga que actives el Wi-Fi. Una actualización automática puede cerrar la brecha.
- Es bajo tu propio riesgo. Lee la guía antes de restablecer de fábrica.

## 2. Conectar con Google Calendar

El Kindle recibe su propio correo de Google. Cada persona comparte su calendario con ese correo, y nadie escribe contraseñas en el Kindle.

### Una sola vez, quien lo configure

1. Entra a https://console.cloud.google.com con tu cuenta personal y crea un proyecto, por ejemplo "Calendario Familiar".
2. En la búsqueda de arriba, busca **Google Calendar API** y haz clic en **Habilitar**.
3. Ve a **IAM y administración**, **Cuentas de servicio**, **Crear cuenta de servicio**. Ponle el nombre "kindle" y termina sin elegir ningún rol.
4. Copia el correo que aparece. Termina en `iam.gserviceaccount.com`.
5. Haz clic en la cuenta creada, pestaña **Claves**, **Agregar clave**, **Crear clave nueva**, **JSON**. El navegador descarga un archivo.
6. Pon ese archivo en `kindle/calendario`. No hace falta cambiarle el nombre.

El archivo es la clave del Kindle. No se lo envíes a nadie. Solo lee los calendarios que se compartan con ella, y puedes borrarla en el mismo lugar donde la creaste.

### Cada persona de la casa, en la computadora

1. Abre Google Calendar. Junto al nombre de tu calendario, haz clic en los tres puntos y en **Configuración y uso compartido**.
2. En **Compartir con personas o grupos específicos**, agrega el correo del paso 4.
3. Elige **Ver todos los detalles del evento** y envía.

## 3. Configurar y copiar

1. En la computadora, abre `kindle/calendario/agendas.txt` y escribe una línea por persona:

   ```
   Lucía = lucia@gmail.com
   Pedro = pedro@gmail.com
   ```

   Para un calendario que no es el principal, usa su "ID del calendario", que está en Configuración y uso compartido, Integrar el calendario. También tiene que estar compartido.

   En el mismo archivo, cambia `idioma = pt` por `idioma = es` y pon tu zona horaria en `fuso`, por ejemplo `fuso = America/Mexico_City`.

2. Conecta el Kindle por USB y copia las carpetas `calendario` y `documents` que están dentro de `kindle` a la raíz del Kindle. Si pregunta, combínala con la carpeta `documents` que ya existe.
3. Expulsa el Kindle y conéctalo al Wi-Fi.
4. En la biblioteca, abre el "libro" **Calendário da Casa**. Para verlo como Calendario Familiar, copia `setup/calendario-es.sh` sobre `documents/calendario.sh` antes del paso 2.

¿Alguien usa iPhone u Outlook en lugar de Google? En lugar del correo, pon el enlace iCal:
- iPhone: app Calendario, Calendarios, botón (i) del calendario, activa Calendario público, Compartir enlace.
- Outlook: en la web, Configuración, Calendario, Calendarios compartidos, Publicar un calendario, enlace ICS.

Quien tenga ese enlace puede leer todo el calendario.

## Ajustes de agendas.txt

| Línea | Qué hace |
|---|---|
| `idioma = es` | Idioma de la pantalla: `es`, `pt`, `en` o `zh` |
| `zona = America/Mexico_City` | Zona horaria de la casa. También acepta el nombre que usa Windows |
| `intervalo = 30` | Minutos entre una búsqueda y otra, mínimo 5 |
| `luz = 0` | Luz de la pantalla, de 0 (apagada) a 24 |

El archivo viene con `fuso` en lugar de `zona`. Las dos funcionan.

## 4. Usar

- Toca a la derecha: próximos días. A la izquierda: volver.
- Mantén 3 segundos y suelta: sale, y el Kindle vuelve a la normalidad.
- **Enchufado** (recomendado para la pared): el toque funciona siempre.
- **Con batería**: duerme entre una búsqueda y otra. Presiona el botón para despertarlo y usar el toque por 1 minuto.

Empieza enchufado. El modo batería es lo que más cambia de un modelo a otro.

## Bueno saber

- Un evento que está en el calendario de dos personas aparece una sola vez, con las dos iniciales.
- Lo que esté marcado como privado aparece solo como "Evento privado".
- Los emojis en el título no aparecen. Los caracteres chinos sí, incluidos los tradicionales más usados.
- Si un calendario falla, queda la última copia y el pie de pantalla dice desde cuándo.
- Las invitaciones rechazadas y la ubicación de trabajo ("en casa", "en la oficina") no aparecen.
- Después de reiniciar o de agotarse la batería, hay que abrir el libro de nuevo.

## Si algo falla

El pie de pantalla muestra el nombre de la persona y el motivo:

| Aviso | Qué hacer |
|---|---|
| falta compartir | La persona no compartió con el correo del Kindle, o el correo en `agendas.txt` está mal |
| falta activar la Calendar API | Repite el paso 2 en Google Cloud |
| clave de Google rechazada | La clave se borró o se cambió. Crea otra y reemplaza el archivo |
| sin actualizar desde (fecha) | El calendario funcionaba y falla desde entonces. El motivo está en el log |

- Pantalla congelada: mantén el botón unos 40 segundos. El Kindle se reinicia normalmente.
- El archivo `calendario/log.txt` muestra lo que pasó. Puedes enviar solo ese. El resto de la carpeta tiene la clave de Google y una copia de los eventos.

## Para quitarlo

Sal del calendario y borra la carpeta `calendario` y el archivo `documents/calendario.sh`.
