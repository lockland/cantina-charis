#!/usr/bin/env bash
# Instala o dashboard e o registra no systemd do usuário que executa este script.
set -euo pipefail

source_dir="$(cd "$(dirname "$0")" && pwd)"
app_dir="${HOME}/cantina-charis/reports"

if [[ ! -f "${source_dir}/app.py" ]]; then
  echo "Não encontrei app.py em ${source_dir}." >&2
  exit 1
fi

mkdir -p "${app_dir}"
if [[ "${source_dir}" != "${app_dir}" ]]; then
  rsync -a --exclude venv --exclude '__pycache__' "${source_dir}/" "${app_dir}/"
fi

if [[ ! -f "${app_dir}/app.py" ]]; then
  echo "Não consegui preparar ${app_dir}/app.py." >&2
  exit 1
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "Python 3 é necessário para instalar o dashboard." >&2
  exit 1
fi

if ! python3 -c "import venv" >/dev/null 2>&1; then
  echo "O módulo venv do Python 3 é necessário para instalar o dashboard." >&2
  exit 1
fi

python3 -m venv "${app_dir}/venv"
"${app_dir}/venv/bin/pip" install streamlit pandas plotly

# Dentro da home, o unit usa %h para valer para quem executa o systemctl --user.
# Fora da home, o caminho absoluto descoberto agora continua sem um nome de usuário fixo no script.
systemd_path() {
  local path="$1"
  case "${path}" in
    "${HOME}"|"${HOME}/"*)
      printf '%%h%s' "${path#"${HOME}"}"
      ;;
    *)
      printf '%s' "${path}"
      ;;
  esac
}

work_dir="$(systemd_path "${app_dir}")"
streamlit="$(systemd_path "${app_dir}/venv/bin/streamlit")"
app="$(systemd_path "${app_dir}/app.py")"
database="$(systemd_path "${HOME}/cantina-charis/cantina.db")"

unit_dir="${HOME}/.config/systemd/user"
mkdir -p "${unit_dir}"
cat > "${unit_dir}/cantina-dashboard.service" <<EOF
[Unit]
Description=Dashboard Cantina (Streamlit)
After=network.target

[Service]
Type=simple
WorkingDirectory=${work_dir}
ExecStart=${streamlit} run ${app} --server.port 8501 -- --db ${database}
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF

systemctl --user daemon-reload
systemctl --user enable cantina-dashboard
systemctl --user restart cantina-dashboard
systemctl --user --no-pager --full status cantina-dashboard
