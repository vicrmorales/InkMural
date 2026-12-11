package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// idioma da tela e das mensagens: pt, en, es ou zh. Vem da linha "idioma" do agendas.txt.
var idioma = "pt"

func definirIdioma(v string) bool {
	v = strings.ToLower(v)
	if len(v) > 2 { // aceita pt-BR, zh-CN, en_US
		v = v[:2]
	}
	if _, ok := nomesPorIdioma[v]; !ok {
		return false
	}
	idioma = v
	return true
}

// T traduz um texto escrito em português. Sem tradução, fica o português.
func T(s string) string {
	if t, ok := traducoes[idioma][s]; ok {
		return t
	}
	return s
}

func Tf(s string, a ...any) string { return fmt.Sprintf(T(s), a...) }

type nomesIdioma struct {
	semana, curta, iniciais, meses, mesesCurtos []string     // semana começa no domingo; meses em janeiro
	inicio                                      time.Weekday // primeira coluna do mês
}

func lista(s string) []string { return strings.Fields(s) }

var nomesPorIdioma = map[string]nomesIdioma{
	"pt": {lista("domingo segunda terça quarta quinta sexta sábado"), lista("dom seg ter qua qui sex sáb"), lista("D S T Q Q S S"),
		lista("janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro"),
		lista("jan fev mar abr mai jun jul ago set out nov dez"), time.Sunday},
	"en": {lista("Sunday Monday Tuesday Wednesday Thursday Friday Saturday"), lista("Sun Mon Tue Wed Thu Fri Sat"), lista("S M T W T F S"),
		lista("January February March April May June July August September October November December"),
		lista("Jan Feb Mar Apr May Jun Jul Aug Sep Oct Nov Dec"), time.Sunday},
	"es": {lista("domingo lunes martes miércoles jueves viernes sábado"), lista("dom lun mar mié jue vie sáb"), lista("D L M X J V S"),
		lista("enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre"),
		lista("ene feb mar abr may jun jul ago sep oct nov dic"), time.Monday},
	"zh": {lista("星期日 星期一 星期二 星期三 星期四 星期五 星期六"), lista("周日 周一 周二 周三 周四 周五 周六"), lista("日 一 二 三 四 五 六"),
		lista("1月 2月 3月 4月 5月 6月 7月 8月 9月 10月 11月 12月"), lista("1月 2月 3月 4月 5月 6月 7月 8月 9月 10月 11月 12月"), time.Monday},
}

func nomes() nomesIdioma { return nomesPorIdioma[idioma] }

// diaCurto é a data sem ano: 12/12, Dec 12, 12月12日.
func diaCurto(t time.Time) string {
	switch idioma {
	case "en":
		return fmt.Sprintf("%s %d", nomes().mesesCurtos[t.Month()-1], t.Day())
	case "zh":
		return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
	}
	return t.Format("02/01")
}

func ano(t time.Time) string {
	if idioma == "zh" {
		return fmt.Sprintf("%d年", t.Year())
	}
	return fmt.Sprint(t.Year())
}

// ehCJK diz se a letra é chinesa ou japonesa, onde dá para quebrar linha em qualquer ponto.
func ehCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) || (r >= 0x3000 && r <= 0x303F) || (r >= 0xFF00 && r <= 0xFFEF)
}

var traducoes = map[string]map[string]string{
	"en": {
		"hoje":                              "today",
		"amanhã":                            "Tomorrow",
		"dia todo":                          "all day",
		"até %s":                            "until %s",
		"até %s, %s":                        "until %s, %s",
		"mais 1 compromisso":                "1 more event",
		"mais %d compromissos":              "%d more events",
		"Nada marcado hoje":                 "Nothing scheduled today",
		"Nada marcado neste dia":            "Nothing scheduled for this day",
		"Nada marcado nos próximos %d dias": "Nothing scheduled in the next %d days",
		"toque à esquerda para voltar":      "tap left to go back",
		"atualizado %s":                     "updated %s",
		"bateria %d%% • %s":                 "battery %d%% • %s",
		"%s parou em %s":                    "%s: no updates since %s",
		"Compromisso particular":            "Private event",
		"(sem título)":                      "(no title)",
		"Ocupado":                           "Busy",
		"Falta configurar":                  "Setup needed",
		"Motivo: %s.":                       "Reason: %s.",
		"Corrija pelo computador e abra de novo. O Kindle volta ao normal em 1 minuto.": "Fix it on the computer and open it again. The Kindle goes back to normal in 1 minute.",
		"Buscando as agendas": "Loading calendars",
		"Toque à direita para ver mais dias e à esquerda para voltar.": "Tap the right side to see more days and the left side to go back.",
		"Para sair, segure o dedo na tela por 3 segundos e solte.":     "To exit, hold your finger on the screen for 3 seconds and let go.",

		"sem conexão":           "no connection",
		"download interrompido": "download interrupted",
		"link inválido":         "invalid link",
		"link recusado (%d)":    "link refused (%d)",
		"o link não é iCal":     "the link is not iCal",
		"a chave do Google está incompleta, baixe outra":                                      "the Google key is incomplete, download a new one",
		"a chave do Google está danificada, baixe outra":                                      "the Google key is damaged, download a new one",
		"a chave do Google não é do tipo esperado":                                            "the Google key is not the expected type",
		"o arquivo .json da pasta calendario não é a chave de uma conta de serviço do Google": "the .json file in the calendario folder is not a Google service account key",
		"falta o arquivo .json com a chave do Google na pasta calendario":                     "the .json file with the Google key is missing from the calendario folder",
		"chave do Google inválida":                                                            "invalid Google key",
		"Google fora do ar":                                                                   "Google is down",
		"chave do Google recusada":                                                            "Google key rejected",
		"endereço de agenda inválido":                                                         "invalid calendar address",
		"resposta estranha do Google":                                                         "unexpected reply from Google",
		"falta compartilhar":                                                                  "not shared yet",
		"falta ativar a Calendar API":                                                         "Calendar API not enabled",
		"Google recusou (%d)":                                                                 "Google refused (%d)",
		"agendas.txt, linha %d: use Nome = e-mail ou link":                                    "agendas.txt, line %d: use Name = email or link",
		"agendas.txt, linha %d: não entendi \"%s\"":                                           "agendas.txt, line %d: did not understand \"%s\"",
		"agendas.txt: o fuso \"%s\" não existe":                                               "agendas.txt: the time zone \"%s\" does not exist",
		"agendas.txt: o idioma \"%s\" não existe (use pt, en, es ou zh)":                      "agendas.txt: the language \"%s\" does not exist (use pt, en, es or zh)",
		"nenhuma agenda cadastrada no arquivo agendas.txt":                                    "no calendars listed in agendas.txt",
		"falta o arquivo agendas.txt":                                                         "the agendas.txt file is missing",
		"tela de %d px é menor que a de um Paperwhite de 300 ppi":                             "the %d px screen is smaller than a 300 ppi Paperwhite's",
		"o FBInk não informou o tamanho da tela":                                              "FBInk did not report the screen size",

		"relógio corrigido em %s":                   "clock corrected by %s",
		"sem resposta da rede":                      "no response from the network",
		"download: %v":                              "download: %v",
		"cache: %v":                                 "cache: %v",
		"%s: ok, compromissos: %d":                  "%s: ok, events: %d",
		"bateria %d%%":                              "battery %d%%",
		"entrada no Google: %d %s %s":               "Google sign-in: %d %s %s",
		"Google respondeu %d: %s":                   "Google replied %d: %s",
		"a agenda precisa ser compartilhada com %s": "the calendar must be shared with %s",
		"aparelho %s (%s), tela %dx%d, FBInk %s":    "device %s (%s), screen %dx%d, FBInk %s",
		"gravar imagem: %v":                         "save image: %v",
		"nenhum relógio aceitou o despertador":      "no clock accepted the wake-up alarm",
		"suspender: %v":                             "suspend: %v",
		"toque em %s, máximo %dx%d":                 "touch on %s, max %dx%d",
		"toque parou: %v":                           "touch stopped: %v",
		"tela de toque não encontrada":              "touch screen not found",
		"fuso desconhecido: %s":                     "unknown time zone: %s",
		"DTSTART inválido: %v":                      "invalid DTSTART: %v",
		"repetição não suportada (%s): %v":          "unsupported recurrence (%s): %v",
		"compromisso ilegível: %v":                  "unreadable event: %v",
		"data inválida: %s":                         "invalid date: %s",
		"cópia ilegível":                            "unreadable copy",
	},
	"es": {
		"hoje":                              "hoy",
		"amanhã":                            "mañana",
		"dia todo":                          "todo el día",
		"até %s":                            "hasta %s",
		"até %s, %s":                        "hasta %s, %s",
		"mais 1 compromisso":                "1 evento más",
		"mais %d compromissos":              "%d eventos más",
		"Nada marcado hoje":                 "Nada programado para hoy",
		"Nada marcado neste dia":            "Nada programado para este día",
		"Nada marcado nos próximos %d dias": "Nada programado en los próximos %d días",
		"toque à esquerda para voltar":      "toca a la izquierda para volver",
		"atualizado %s":                     "actualizado %s",
		"bateria %d%% • %s":                 "batería %d%% • %s",
		"%s parou em %s":                    "%s: sin actualizar desde %s",
		"Compromisso particular":            "Evento privado",
		"(sem título)":                      "(sin título)",
		"Ocupado":                           "Ocupado",
		"Falta configurar":                  "Falta configurar",
		"Motivo: %s.":                       "Motivo: %s.",
		"Corrija pelo computador e abra de novo. O Kindle volta ao normal em 1 minuto.": "Corrígelo en la computadora y ábrelo de nuevo. El Kindle vuelve a la normalidad en 1 minuto.",
		"Buscando as agendas": "Buscando los calendarios",
		"Toque à direita para ver mais dias e à esquerda para voltar.": "Toca a la derecha para ver más días y a la izquierda para volver.",
		"Para sair, segure o dedo na tela por 3 segundos e solte.":     "Para salir, mantén el dedo en la pantalla 3 segundos y suéltalo.",

		"sem conexão":           "sin conexión",
		"download interrompido": "descarga interrumpida",
		"link inválido":         "enlace inválido",
		"link recusado (%d)":    "enlace rechazado (%d)",
		"o link não é iCal":     "el enlace no es iCal",
		"a chave do Google está incompleta, baixe outra":                                      "la clave de Google está incompleta, descarga otra",
		"a chave do Google está danificada, baixe outra":                                      "la clave de Google está dañada, descarga otra",
		"a chave do Google não é do tipo esperado":                                            "la clave de Google no es del tipo esperado",
		"o arquivo .json da pasta calendario não é a chave de uma conta de serviço do Google": "el archivo .json de la carpeta calendario no es la clave de una cuenta de servicio de Google",
		"falta o arquivo .json com a chave do Google na pasta calendario":                     "falta el archivo .json con la clave de Google en la carpeta calendario",
		"chave do Google inválida":                                                            "clave de Google inválida",
		"Google fora do ar":                                                                   "Google no responde",
		"chave do Google recusada":                                                            "clave de Google rechazada",
		"endereço de agenda inválido":                                                         "dirección de calendario inválida",
		"resposta estranha do Google":                                                         "respuesta inesperada de Google",
		"falta compartilhar":                                                                  "falta compartir",
		"falta ativar a Calendar API":                                                         "falta activar la Calendar API",
		"Google recusou (%d)":                                                                 "Google rechazó (%d)",
		"agendas.txt, linha %d: use Nome = e-mail ou link":                                    "agendas.txt, línea %d: usa Nombre = correo o enlace",
		"agendas.txt, linha %d: não entendi \"%s\"":                                           "agendas.txt, línea %d: no entendí \"%s\"",
		"agendas.txt: o fuso \"%s\" não existe":                                               "agendas.txt: la zona horaria \"%s\" no existe",
		"agendas.txt: o idioma \"%s\" não existe (use pt, en, es ou zh)":                      "agendas.txt: el idioma \"%s\" no existe (usa pt, en, es o zh)",
		"nenhuma agenda cadastrada no arquivo agendas.txt":                                    "no hay calendarios en el archivo agendas.txt",
		"falta o arquivo agendas.txt":                                                         "falta el archivo agendas.txt",
		"tela de %d px é menor que a de um Paperwhite de 300 ppi":                             "la pantalla de %d px es más pequeña que la de un Paperwhite de 300 ppi",
		"o FBInk não informou o tamanho da tela":                                              "FBInk no informó el tamaño de la pantalla",

		"relógio corrigido em %s":                   "reloj corregido en %s",
		"sem resposta da rede":                      "sin respuesta de la red",
		"download: %v":                              "descarga: %v",
		"cache: %v":                                 "caché: %v",
		"%s: ok, compromissos: %d":                  "%s: ok, eventos: %d",
		"bateria %d%%":                              "batería %d%%",
		"entrada no Google: %d %s %s":               "inicio de sesión en Google: %d %s %s",
		"Google respondeu %d: %s":                   "Google respondió %d: %s",
		"a agenda precisa ser compartilhada com %s": "hay que compartir el calendario con %s",
		"aparelho %s (%s), tela %dx%d, FBInk %s":    "dispositivo %s (%s), pantalla %dx%d, FBInk %s",
		"gravar imagem: %v":                         "guardar imagen: %v",
		"nenhum relógio aceitou o despertador":      "ningún reloj aceptó la alarma para despertar",
		"suspender: %v":                             "suspender: %v",
		"toque em %s, máximo %dx%d":                 "pantalla táctil en %s, máximo %dx%d",
		"toque parou: %v":                           "la pantalla táctil se detuvo: %v",
		"tela de toque não encontrada":              "pantalla táctil no encontrada",
		"fuso desconhecido: %s":                     "zona horaria desconocida: %s",
		"DTSTART inválido: %v":                      "DTSTART inválido: %v",
		"repetição não suportada (%s): %v":          "repetición no compatible (%s): %v",
		"compromisso ilegível: %v":                  "evento ilegible: %v",
		"data inválida: %s":                         "fecha inválida: %s",
		"cópia ilegível":                            "copia ilegible",
	},
	"zh": {
		"hoje":                              "今天",
		"amanhã":                            "明天",
		"dia todo":                          "全天",
		"até %s":                            "到 %s",
		"até %s, %s":                        "到 %[2]s %[1]s",
		"mais 1 compromisso":                "还有 1 项",
		"mais %d compromissos":              "还有 %d 项",
		"Nada marcado hoje":                 "今天没有安排",
		"Nada marcado neste dia":            "这天没有安排",
		"Nada marcado nos próximos %d dias": "未来 %d 天没有安排",
		"toque à esquerda para voltar":      "点左侧返回",
		"atualizado %s":                     "%s 已更新",
		"bateria %d%% • %s":                 "电量 %d%% • %s",
		"%s parou em %s":                    "%s 自 %s 起未更新",
		"Compromisso particular":            "私人日程",
		"(sem título)":                      "（无标题）",
		"Ocupado":                           "忙碌",
		"Falta configurar":                  "需要设置",
		"Motivo: %s.":                       "原因：%s。",
		"Corrija pelo computador e abra de novo. O Kindle volta ao normal em 1 minuto.": "请在电脑上改好后重新打开。Kindle 会在 1 分钟后恢复正常。",
		"Buscando as agendas": "正在获取日历",
		"Toque à direita para ver mais dias e à esquerda para voltar.": "点右侧查看更多天，点左侧返回。",
		"Para sair, segure o dedo na tela por 3 segundos e solte.":     "退出：按住屏幕 3 秒后松开。",

		"sem conexão":           "无法连接",
		"download interrompido": "下载中断",
		"link inválido":         "链接无效",
		"link recusado (%d)":    "链接被拒绝 (%d)",
		"o link não é iCal":     "该链接不是 iCal",
		"a chave do Google está incompleta, baixe outra":                                      "Google 密钥不完整，请重新下载",
		"a chave do Google está danificada, baixe outra":                                      "Google 密钥已损坏，请重新下载",
		"a chave do Google não é do tipo esperado":                                            "Google 密钥类型不对",
		"o arquivo .json da pasta calendario não é a chave de uma conta de serviço do Google": "calendario 文件夹里的 .json 文件不是 Google 服务账号密钥",
		"falta o arquivo .json com a chave do Google na pasta calendario":                     "calendario 文件夹里缺少 Google 密钥 .json 文件",
		"chave do Google inválida":                                                            "Google 密钥无效",
		"Google fora do ar":                                                                   "Google 服务不可用",
		"chave do Google recusada":                                                            "Google 密钥被拒绝",
		"endereço de agenda inválido":                                                         "日历地址无效",
		"resposta estranha do Google":                                                         "Google 返回了异常数据",
		"falta compartilhar":                                                                  "尚未共享",
		"falta ativar a Calendar API":                                                         "未启用 Calendar API",
		"Google recusou (%d)":                                                                 "Google 拒绝了请求 (%d)",
		"agendas.txt, linha %d: use Nome = e-mail ou link":                                    "agendas.txt 第 %d 行：请按“名字 = 邮箱或链接”填写",
		"agendas.txt, linha %d: não entendi \"%s\"":                                           "agendas.txt 第 %d 行：无法识别“%s”",
		"agendas.txt: o fuso \"%s\" não existe":                                               "agendas.txt：时区“%s”不存在",
		"agendas.txt: o idioma \"%s\" não existe (use pt, en, es ou zh)":                      "agendas.txt：语言“%s”不存在（可用 pt、en、es 或 zh）",
		"nenhuma agenda cadastrada no arquivo agendas.txt":                                    "agendas.txt 里还没有日历",
		"falta o arquivo agendas.txt":                                                         "缺少 agendas.txt 文件",
		"tela de %d px é menor que a de um Paperwhite de 300 ppi":                             "%d 像素的屏幕小于 300 ppi 的 Paperwhite",
		"o FBInk não informou o tamanho da tela":                                              "FBInk 没有返回屏幕尺寸",

		"relógio corrigido em %s":                   "时钟已校正 %s",
		"sem resposta da rede":                      "网络无响应",
		"download: %v":                              "下载：%v",
		"cache: %v":                                 "缓存：%v",
		"%s: ok, compromissos: %d":                  "%s：正常，日程 %d 项",
		"bateria %d%%":                              "电量 %d%%",
		"entrada no Google: %d %s %s":               "Google 登录：%d %s %s",
		"Google respondeu %d: %s":                   "Google 返回 %d：%s",
		"a agenda precisa ser compartilhada com %s": "需要把日历共享给 %s",
		"aparelho %s (%s), tela %dx%d, FBInk %s":    "设备 %s (%s)，屏幕 %dx%d，FBInk %s",
		"gravar imagem: %v":                         "保存图像：%v",
		"nenhum relógio aceitou o despertador":      "没有时钟接受唤醒闹钟",
		"suspender: %v":                             "休眠：%v",
		"toque em %s, máximo %dx%d":                 "触摸屏 %s，最大 %dx%d",
		"toque parou: %v":                           "触摸停止：%v",
		"tela de toque não encontrada":              "未找到触摸屏",
		"fuso desconhecido: %s":                     "未知时区：%s",
		"DTSTART inválido: %v":                      "DTSTART 无效：%v",
		"repetição não suportada (%s): %v":          "不支持的重复规则 (%s)：%v",
		"compromisso ilegível: %v":                  "无法读取的日程：%v",
		"data inválida: %s":                         "日期无效：%s",
		"cópia ilegível":                            "副本无法读取",
	},
}
