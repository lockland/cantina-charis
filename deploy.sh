#!/usr/bin/env bash
# Instala a aplicação em $HOME/cantina-charis e registra o serviço no systemd do usuário.
set -euo pipefail

# Cria o cantina.env com as variáveis que o processo lê, nos valores que o código usa quando o ambiente está vazio.
# Arquivo existente fica como está.
ensure_service_env() {
  local env_path="$1"
  if [[ -f "$env_path" ]]; then
    return 0
  fi

  mkdir -p "$(dirname "$env_path")"
  cat > "$env_path" <<'EOF'
ADMIN_PASSWORD=
VIEWER_PASSWORD=
SESSION_SECRET=dev-secret-change-in-production
API_PORT=8080
PRINTER_PORT=4013
EOF
  chmod 600 "$env_path"
}

write_service_unit() {
  local unit_path="$1"
  mkdir -p "$(dirname "$unit_path")"
  cat > "$unit_path" <<'EOF'
[Unit]
Description=Software de gestão de vendas
After=network.target

[Service]
EnvironmentFile=%h/cantina-charis/cantina.env
Type=simple
WorkingDirectory=%h/cantina-charis
ExecStart=%h/cantina-charis/cantina-charis -printer
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF
}

install_app() {
  cd "$(dirname "$0")"

  git pull
  make deps
  make build

  mkdir -p "$HOME/cantina-charis" "$HOME/.config/systemd/user"
  rm -rf "$HOME/cantina-charis/cantina-charis" "$HOME/cantina-charis/views"
  cp -a dist/. "$HOME/cantina-charis/"
  mkdir -p "$HOME/cantina-charis/reports"
  rsync -a --exclude venv --exclude '__pycache__' reports/. "$HOME/cantina-charis/reports/"

  ensure_service_env "$HOME/cantina-charis/cantina.env"
  write_service_unit "$HOME/.config/systemd/user/cantina-charis.service"

  systemctl --user daemon-reload
  systemctl --user enable cantina-charis
  systemctl --user restart cantina-charis
  systemctl --user --no-pager --full status cantina-charis
}

install_app
