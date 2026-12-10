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

# O deploy costuma rodar fora do shell interativo; sem isso yarn/node do nvm não entram no PATH.
load_node_toolchain() {
  export NVM_DIR="${NVM_DIR:-${HOME}/.nvm}"
  if [[ -s "${NVM_DIR}/nvm.sh" ]]; then
    # shellcheck disable=SC1091
    . "${NVM_DIR}/nvm.sh"
  fi
}

require_build_command() {
  local name="$1"
  local hint="$2"
  if ! command -v "${name}" >/dev/null 2>&1; then
    echo "${hint}" >&2
    exit 1
  fi
}

install_build_dependencies() {
  local repo_root="$1"

  load_node_toolchain

  require_build_command yarn "Yarn é necessário para gerar o frontend. Instale o Yarn (ou ative o nvm) e execute de novo."
  require_build_command go "Go é necessário para gerar o servidor. Instale o Go e execute de novo."
  require_build_command gcc "gcc é necessário para o SQLite (cgo). Instale um compilador C e execute de novo."

  (cd "${repo_root}/client" && yarn install --frozen-lockfile --check-files)
  (
    cd "${repo_root}"
    go mod download
    go mod verify
  )
}

install_app() {
  local repo_root
  repo_root="$(cd "$(dirname "$0")" && pwd)"
  cd "${repo_root}"

  git pull
  install_build_dependencies "${repo_root}"
  make build

  mkdir -p "$HOME/cantina-charis" "$HOME/.config/systemd/user"
  rm -rf "$HOME/cantina-charis/cantina-charis" "$HOME/cantina-charis/views"
  cp -a dist/. "$HOME/cantina-charis/"

  ensure_service_env "$HOME/cantina-charis/cantina.env"
  write_service_unit "$HOME/.config/systemd/user/cantina-charis.service"

  systemctl --user daemon-reload
  systemctl --user enable cantina-charis
  systemctl --user restart cantina-charis
  systemctl --user --no-pager --full status cantina-charis
}

install_app