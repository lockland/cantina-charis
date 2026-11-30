#!/usr/bin/env bash
# Instala a aplicação em $HOME/cantina-charis e registra o serviço no systemd do usuário.
set -euo pipefail

cd "$(dirname "$0")"

git pull
make build

mkdir -p "$HOME/cantina-charis" "$HOME/.config/systemd/user"
rm -rf "$HOME/cantina-charis/cantina-charis" "$HOME/cantina-charis/views"
cp -a dist/. "$HOME/cantina-charis/"

# %h é a pasta home de quem executa o systemctl --user.
cat > "$HOME/.config/systemd/user/cantina-charis.service" <<'EOF'
[Unit]
Description=Software de gestão de vendas
After=network.target

[Service]
Environment="ADMIN_PASSWORD="
Environment="VIEWER_PASSWORD="
Type=simple
WorkingDirectory=%h/cantina-charis
ExecStart=%h/cantina-charis/cantina-charis -printer
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF

systemctl --user daemon-reload
systemctl --user enable cantina-charis
systemctl --user restart cantina-charis
systemctl --user --no-pager --full status cantina-charis
