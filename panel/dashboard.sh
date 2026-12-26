#!/bin/sh
# Lightweight console dashboard; no graphical session or external network.
set -eu
interval=5
once=0
plain=0
while [ "$#" -gt 0 ]; do
    case "$1" in
        --once) once=1 ;;
        --plain) plain=1 ;;
        --interval) shift; interval="${1:-5}"; case "$interval" in *[!0-9]*|'') exit 2;; esac; [ "$interval" -ge 2 ] && [ "$interval" -le 60 ] || exit 2 ;;
        *) echo "Usage: $0 [--once] [--plain] [--interval 2-60]" >&2; exit 2 ;;
    esac
    shift
done
[ -t 1 ] || plain=1
if [ "$plain" -eq 0 ]; then
    printf '\033[?25l'
    trap 'printf "\033[0m\033[?25h\n"' EXIT
    trap 'exit 130' INT
    trap 'exit 143' HUP TERM
fi
cpu_sample() { awk '/^cpu / {t=0;for(i=2;i<=9;i++)t+=$i;print t,$5+$6;exit}' /proc/stat; }
iface() { awk 'NR>1 && $2=="00000000" {print $1;exit}' /proc/net/route 2>/dev/null || :; }
net_sample() { awk -v dev="$1" '$1==dev":" {print $2,$10;exit}' /proc/net/dev; }
bar() {
    awk -v p="$1" 'BEGIN { if(p<0)p=0;if(p>100)p=100;n=int(p*24/100);printf "[";for(i=0;i<24;i++)printf "%s",i<n?"#":"-";printf "]" }'
}
lastcpu="$(cpu_sample)"
lastdev="$(iface)"
lastnet="$(net_sample "$lastdev")"
lasttime="$(date +%s)"
sleep 1
while :; do
    cpu="$(cpu_sample)"
    cpu_pct="$(awk -v old="$lastcpu" -v new="$cpu" 'BEGIN{split(old,a);split(new,b);d=b[1]-a[1];if(d>0)printf "%.1f",100*(d-(b[2]-a[2]))/d;else printf "0.0"}')"
    lastcpu="$cpu"
    set -- $(awk '/^MemTotal:/{t=$2}/^MemFree:/{f=$2}/^Buffers:/{b=$2}/^Cached:/{c=$2}/^SReclaimable:/{r=$2}END{u=t-f-b-c-r;if(u<0)u=0;printf "%.0f %.0f %.1f",u/1024,t/1024,(t>0?100*u/t:0)}' /proc/meminfo)
    ram_used="$1";ram_total="$2";ram_pct="$3"
    set -- $(df -kP / | awk 'NR==2{gsub(/%/,"",$5);printf "%.1f %.1f %s",$3/1048576,$2/1048576,$5}')
    disk_used="$1";disk_total="$2";disk_pct="$3"
    dev="$(iface)";net="$(net_sample "$dev")"; nowtime="$(date +%s)"; elapsed=$((nowtime-lasttime)); [ "$elapsed" -gt 0 ] || elapsed=1; lasttime="$nowtime"
    rate="$(awk -v prev="$lastnet" -v now="$net" -v period="$elapsed" -v olddev="$lastdev" -v dev="$dev" 'BEGIN{na=split(prev,a);nb=split(now,b);if(dev==""||dev!=olddev||na<2||nb<2){print "n/d";exit} rx=(b[1]-a[1])*8/period/1000000;tx=(b[2]-a[2])*8/period/1000000;if(rx<0||tx<0){print "n/d";exit}printf "RX %.2f / TX %.2f Mbps",rx,tx}')"
    lastdev="$dev";lastnet="$net"
    uptime="$(awk '{s=int($1);printf "%dd %02dh %02dm",int(s/86400),int(s/3600)%24,int(s/60)%60}' /proc/uptime)"
    batt="$(cat /sys/class/power_supply/battery/capacity 2>/dev/null || echo n/d)"
    temp="$(cat /sys/class/power_supply/battery/temp 2>/dev/null || echo n/d)"
    case "$temp" in *[!0-9-]*|'') temp="n/d";; *) temp="$(awk -v t="$temp" 'BEGIN{printf "%.1f C",t/10}')";; esac
    ip4="$(ip -4 -o addr show dev "$dev" 2>/dev/null | awk 'NR==1{print $4}' || :)"
    [ "$plain" -eq 1 ] || printf '\033[H\033[2J'
    printf '%s\n' '==============================================' '             A51 // LINUX SERVER             ' '=============================================='
    printf '\nCPU         %6s %%  %s\n' "$cpu_pct" "$(bar "$cpu_pct")"
    printf 'RAM         %6s %%  %s\n' "$ram_pct" "$(bar "$ram_pct")"
    printf '            %s / %s MiB\n' "$ram_used" "$ram_total"
    printf 'DISCO       %6s %%  %s\n' "$disk_pct" "$(bar "$disk_pct")"
    printf '            %s / %s GiB\n' "$disk_used" "$disk_total"
    printf '\nREDE        %s  %s\n' "${dev:-sem link}" "${ip4:-}"
    printf '            %s\n' "$rate"
    printf '\nBATERIA     %s %%   %s\n' "$batt" "$temp"
    printf 'UPTIME      %s\n' "$uptime"
    printf 'ATUALIZADO  %s\n' "$(date '+%H:%M:%S')"
    printf '\nMODO PAINEL | intervalo %ss\n' "$interval"
    printf '%s\n' 'Modo economico: pare o painel pelo controle.' '=============================================='
    [ "$once" -eq 0 ] || break
    sleep "$interval"
done
