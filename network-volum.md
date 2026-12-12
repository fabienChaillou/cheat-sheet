# Aide-mémoire shell : réseau et volumes (macOS / Linux)

Dec 12, 2026 · @fagood

## Interfaces, IP, routes et DNS

macOS garde les outils BSD (`ifconfig`, `netstat`, `route`) ; Linux moderne passe par `ip` et `ss`. `sudo` est souvent nécessaire.

| Besoin | macOS | Linux |
| --- | --- | --- |
| Lister les interfaces et IP | `ifconfig` · `ifconfig en0` | `ip a` · `ip -br a` |
| IP d'une interface | `ipconfig getifaddr en0` | `ip -4 a show eth0` |
| IP publique | `curl ifconfig.me` | `curl ifconfig.me` |
| Table de routage | `netstat -rn` | `ip route` · `ip r get 8.8.8.8` |
| Passerelle par défaut | `route -n get default` | `ip route show default` |
| Ports matériels / services réseau | `networksetup -listallhardwareports` | `nmcli device status` |
| Table ARP (voisins) | `arp -a` | `ip neigh` |
| Config DNS active | `scutil --dns` | `resolvectl status` · `cat /etc/resolv.conf` |
| Résoudre un nom | `dig example.com` · `dig +short example.com` | idem · `host example.com` |
| Résoudre via le système (respecte /etc/hosts) | `dscacheutil -q host -a name example.com` | `getent hosts example.com` |
| Interroger un DNS précis | `dig @1.1.1.1 example.com` | idem |
| Vider le cache DNS | `sudo dscacheutil -flushcache; sudo killall -HUP mDNSResponder` | `sudo resolvectl flush-caches` |
| Fichier hosts | `/etc/hosts` | `/etc/hosts` |

## Ports, connexions et sockets

`lsof` marche partout et c'est le plus fiable sur macOS pour savoir quel process tient un port.

| Besoin | macOS | Linux |
| --- | --- | --- |
| Ports en écoute (TCP) | `sudo lsof -nP -iTCP -sTCP:LISTEN` | `sudo ss -tlnp` |
| Ports en écoute (UDP) | `sudo lsof -nP -iUDP` | `sudo ss -ulnp` |
| Qui utilise le port 8080 ? | `sudo lsof -nP -i :8080` | `sudo ss -tlnp 'sport = :8080'` · `sudo fuser 8080/tcp` |
| Connexions établies | `netstat -an -p tcp \| grep ESTABLISHED` | `ss -tn state established` |
| Connexions d'un process | `lsof -nP -a -i -p <PID>` | `ss -tnp \| grep <PID>` |
| Compter les états TCP | `netstat -an -p tcp \| awk '{print $6}' \| sort \| uniq -c` | `ss -s` |
| Tuer ce qui tient un port | `kill $(lsof -t -i :8080)` | `fuser -k 8080/tcp` |
| Stats par interface | `netstat -ib` | `ip -s link` |
| Pare-feu | `sudo pfctl -sr` · `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate` | `sudo iptables -L -n -v` · `sudo nft list ruleset` · `sudo ufw status` |

Options utiles de `lsof` : `-n` pas de résolution DNS, `-P` ports en chiffres, `-t` PID seul (pratique pour `kill`).

## Tests de connectivité et HTTP

On remonte les couches : ping (IP) → traceroute (chemin) → nc (port TCP) → curl (application).

| Besoin | Commande (macOS et Linux sauf mention) |
| --- | --- |
| Joignable en ICMP | `ping -c 4 10.0.0.1` |
| Chemin réseau | `traceroute example.com` · `mtr example.com` (brew install mtr) |
| Port TCP ouvert ? | `nc -vz host 5432` · `nc -vz -w 3 host 443` |
| Plage de ports | `nc -vz host 8000-8010` · `nmap -p 1-1024 host` |
| Réponse HTTP (en-têtes seuls) | `curl -I https://example.com` |
| Requête détaillée (TLS, en-têtes) | `curl -v https://example.com` |
| Code HTTP seul | `curl -s -o /dev/null -w '%{http_code}\n' https://example.com` |
| Temps par étape | `curl -s -o /dev/null -w 'dns:%{time_namelookup} connect:%{time_connect} tls:%{time_appconnect} total:%{time_total}\n' https://example.com` |
| Forcer l'IP d'un nom | `curl --resolve example.com:443:1.2.3.4 https://example.com` |
| Tester un endpoint JSON | `curl -s -X POST -H 'Content-Type: application/json' -d '{"a":1}' http://localhost:8080/api \| jq` |
| Certificat TLS d'un serveur | `openssl s_client -connect example.com:443 -servername example.com </dev/null \| openssl x509 -noout -dates -subject -issuer` |
| Proxy configuré | macOS : `scutil --proxy` · partout : `env \| grep -i proxy` |
| Débit entre deux machines | `iperf3 -s` d'un côté, `iperf3 -c <ip>` de l'autre |

## Capture et analyse de trafic

`tcpdump` est présent sur les deux systèmes ; sur macOS l'interface principale est en général `en0`, sur Linux `eth0` ou `ens*` (`any` capture tout).

| Besoin | Commande |
| --- | --- |
| Lister les interfaces capturables | `tcpdump -D` |
| Trafic sur un port | `sudo tcpdump -i en0 -nn port 443` |
| Trafic vers/depuis un hôte | `sudo tcpdump -i any -nn host 10.0.0.5` |
| Voir le contenu HTTP en clair | `sudo tcpdump -i lo0 -A -s0 port 8080` (Linux : `-i lo`) |
| Requêtes DNS | `sudo tcpdump -i any -nn port 53` |
| Enregistrer pour Wireshark | `sudo tcpdump -i en0 -w capture.pcap port 5432` |
| Relire une capture | `tcpdump -nn -r capture.pcap` |
| Seulement les SYN (nouvelles connexions) | `sudo tcpdump -nn 'tcp[tcpflags] & tcp-syn != 0'` |

Options clés : `-nn` sans résolution des noms ni des ports, `-c 100` s'arrête après 100 paquets, `-v`/`-vv` plus de détails.

## Disques, partitions et montage

Sur macOS tout passe par `diskutil` (disques `disk0`, `disk3s1`…) ; sur Linux par `lsblk`, `blkid` et `mount` (disques `sda`, `nvme0n1p1`…).

| Besoin | macOS | Linux |
| --- | --- | --- |
| Lister disques et partitions | `diskutil list` | `lsblk -f` · `sudo fdisk -l` |
| Détail d'un volume | `diskutil info /` · `diskutil info disk3s1` | `sudo blkid /dev/sda1` · `lsblk -o NAME,SIZE,FSTYPE,UUID,MOUNTPOINT` |
| Conteneurs APFS / LVM | `diskutil apfs list` | `sudo pvs` · `sudo vgs` · `sudo lvs` |
| Ce qui est monté | `mount` | `findmnt` · `mount \| column -t` |
| Monter un volume | `diskutil mount disk4s1` | `sudo mount /dev/sdb1 /mnt/data` |
| Démonter | `diskutil unmount /Volumes/X` · `diskutil eject disk4` | `sudo umount /mnt/data` |
| Démontage refusé (busy) : qui bloque ? | `lsof +D /Volumes/X` | `sudo lsof +D /mnt/data` · `sudo fuser -vm /mnt/data` |
| Montage au démarrage | `/etc/fstab` (via `sudo vifs`) | `/etc/fstab` puis `sudo mount -a` pour tester |
| Partage NFS / SMB | `showmount -e server` · `mount_smbfs //user@server/share /path` | `showmount -e server` · `sudo mount -t cifs //server/share /mnt -o user=x` |
| Vérifier un système de fichiers | `diskutil verifyVolume /` | `sudo fsck -n /dev/sdb1` (volume démonté) |
| Santé du disque (SMART) | `diskutil info disk0 \| grep SMART` | `sudo smartctl -a /dev/sda` |
| I/O en temps réel | `iostat -w 1` · `sudo fs_usage -f filesys` | `iostat -xz 1` · `sudo iotop` |

## Espace disque et fichiers ouverts

Un disque « plein » peut l'être en octets, en inodes, ou à cause de fichiers supprimés mais encore ouverts par un process.

| Besoin | macOS | Linux |
| --- | --- | --- |
| Espace libre par volume | `df -h` | `df -h` · `df -hT` (avec le type) |
| Inodes restants | `df -i` | `df -i` |
| Taille d'un dossier | `du -sh ~/Library/Caches` | `du -sh /var/log` |
| Plus gros sous-dossiers | `du -h -d 1 . \| sort -h` | `du -h --max-depth=1 . \| sort -h` |
| Explorer interactivement | `ncdu /` (brew install ncdu) | `ncdu /` |
| Plus gros fichiers | `find . -type f -size +500M -exec ls -lh {} +` | `find / -xdev -type f -size +500M -exec ls -lh {} +` |
| Fichiers supprimés encore ouverts | `lsof +L1` | `sudo lsof +L1` |
| Fichiers ouverts par un process | `lsof -p <PID>` | `lsof -p <PID>` · `ls -l /proc/<PID>/fd` |
| Quel process ouvre ce fichier ? | `lsof /chemin/fichier` | `lsof /chemin/fichier` · `fuser -v /chemin/fichier` |
| Snapshots Time Machine locaux | `tmutil listlocalsnapshots /` | — |
| Purger le journal systemd | — | `journalctl --disk-usage` · `sudo journalctl --vacuum-size=500M` |
| Permissions et propriétaire | `ls -le` (ACL) · `stat fichier` | `ls -l` · `stat fichier` · `namei -l /chemin/complet` |

## Docker : réseau et volumes

Sur macOS, Docker tourne dans une VM Linux : `localhost` d'un conteneur n'est pas celui du Mac, utilise `host.docker.internal` pour joindre l'hôte.

| Besoin | Commande |
| --- | --- |
| Réseaux existants | `docker network ls` |
| Conteneurs et IP d'un réseau | `docker network inspect <réseau>` |
| IP d'un conteneur | `docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}} {{end}}' <ctr>` |
| Ports publiés | `docker port <ctr>` · `docker ps --format '{{.Names}}\t{{.Ports}}'` |
| Outils réseau dans le namespace d'un conteneur | `docker run --rm -it --network container:<ctr> nicolaka/netshoot` |
| Volumes existants | `docker volume ls` |
| Emplacement et détails d'un volume | `docker volume inspect <volume>` |
| Montages d'un conteneur | `docker inspect -f '{{json .Mounts}}' <ctr> \| jq` |
| Espace utilisé par Docker | `docker system df -v` |
| Nettoyer (avec confirmation) | `docker volume prune` · `docker system prune` |

## Scénarios de debug rapides

**« Connection refused » sur un service**

1. Le service écoute-t-il ? `sudo lsof -nP -iTCP:8080 -sTCP:LISTEN`
2. Sur quelle adresse ? `127.0.0.1` n'accepte que le local, `0.0.0.0` ou `*` accepte tout.
3. Le port répond-il depuis le client ? `nc -vz host 8080`
4. Un pare-feu filtre-t-il ? Timeout = souvent filtré, refused = rien n'écoute.

**Un nom ne se résout pas ou pointe au mauvais endroit**

1. `dig +short nom` (DNS pur) vs `dscacheutil -q host -a name nom` (système, inclut /etc/hosts).
2. Comparer avec un DNS public : `dig @1.1.1.1 nom`.
3. Vider le cache DNS, vérifier `/etc/hosts` et un VPN actif (`scutil --dns`).

**Requête lente**

1. `curl -w` avec les temps par étape (section HTTP) pour isoler DNS, TCP, TLS ou serveur.
2. `mtr host` pour voir les pertes sur le chemin.

**« No space left on device »**

1. `df -h` puis `df -i` (octets ou inodes ?).
2. `du -h -d 1 / 2>/dev/null | sort -h` en descendant dans le plus gros dossier.
3. `lsof +L1` si `df` et `du` ne concordent pas : un process garde un fichier supprimé, redémarre-le.

**Impossible de démonter un volume**

1. `lsof +D /point/de/montage` pour trouver le process.
2. Le fermer, ou en dernier recours `diskutil unmount force /Volumes/X` (Linux : `umount -l`).
