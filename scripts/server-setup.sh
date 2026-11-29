#!/bin/sh
# Einmalige Einrichtung eines frischen Debian-Servers. Als root im Projektordner ausführen.
set -eu

PROJEKT=$(pwd)

if [ "$(id -u)" != 0 ]; then
	echo "Bitte als root ausführen."
	exit 1
fi

echo "== Pakete installieren"
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -yq \
	docker.io docker-cli docker-compose docker-buildx git make openssl cron ufw unattended-upgrades

echo "== Docker: Logs begrenzen"
mkdir -p /etc/docker
echo '{ "log-driver": "local", "log-opts": { "max-size": "5m", "max-file": "2" } }' >/etc/docker/daemon.json
systemctl restart docker

echo "== 2 GB Swap, damit der Build mit wenig RAM durchläuft"
if [ ! -f /swapfile ]; then
	fallocate -l 2G /swapfile
	chmod 600 /swapfile
	mkswap /swapfile
	swapon /swapfile
	echo '/swapfile none swap sw 0 0' >>/etc/fstab
fi

echo "== Firewall: von außen nur SSH, die Website kommt durch den Tunnel"
ufw allow 22/tcp
ufw --force enable

echo "== Sicherheitsupdates automatisch, Neustart nachts wenn nötig"
cat >/etc/apt/apt.conf.d/20auto-upgrades <<'EOF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
EOF
cat >/etc/apt/apt.conf.d/52azuber <<'EOF'
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "04:00";
EOF

echo "== Anmeldung nur noch mit SSH-Schlüssel, kein Passwort mehr"
if [ -s /root/.ssh/authorized_keys ]; then
	cat >/etc/ssh/sshd_config.d/00-azuber.conf <<'EOF'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin prohibit-password
EOF
	sshd -t
	systemctl reload ssh
	usermod -p '*' root
else
	echo "Übersprungen: Erst einen SSH-Schlüssel in /root/.ssh/authorized_keys eintragen."
fi

echo "== Tägliches Backup um 03:00 Uhr"
echo "0 3 * * * root cd $PROJEKT && make backup >/var/log/azuber-backup.log 2>&1" >/etc/cron.d/azuber

echo "Fertig. Weiter mit: make env"
