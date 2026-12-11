#!/bin/sh
# Name: Calendário da Casa
# Author: Agenda da família
# DontUseFBInk

PASTA=/mnt/us/calendario
LOG=$PASTA/log.txt
export PATH=/usr/local/bin:/usr/bin:/bin:/usr/local/sbin:/usr/sbin:/sbin:$PATH

if [ "$1" != solto ]; then
    # Roda de uma cópia, solta da interface do Kindle, que vai ser desligada logo abaixo.
    cp -f "$0" /var/tmp/calendario.sh
    $(command -v setsid) sh /var/tmp/calendario.sh solto </dev/null >/dev/null 2>&1 &
    exit 0
fi

mkdir /var/tmp/calendario.aberto 2>/dev/null || exit 0 # já está rodando

[ -f "$LOG" ] && [ "$(wc -c <"$LOG")" -gt 300000 ] && rm -f "$LOG"
exec >>"$LOG" 2>&1
echo "--- $(date) kernel $(uname -r) $(cat /etc/prettyversion.txt)"

cp -f "$PASTA/fbink" /var/tmp/calendario-fbink
chmod 755 /var/tmp/calendario-fbink

# Desligar a interface manda TERM para quem foi aberto por ela.
trap '' TERM HUP
sleep 2
stop lab126_gui
sleep 2
trap - TERM
killall -STOP volumd # senão um computador na USB tomaria a pasta do programa

tentativas=1
until "$PASTA/agenda" -fbink /var/tmp/calendario-fbink; do
    echo "o programa caiu (tentativa $tentativas)"
    [ $tentativas -ge 5 ] && break
    tentativas=$((tentativas + 1))
    sleep 30
done

# Devolve o Kindle como estava.
killall -CONT volumd
lipc-set-prop -i com.lab126.powerd preventScreenSaver 0
lipc-set-prop -i com.lab126.cmd wirelessEnable 1
start lab126_gui
rmdir /var/tmp/calendario.aberto
