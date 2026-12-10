#!/usr/bin/env bash
# Confere que o install.sh publica app.py em $HOME/cantina-charis/reports sem subir o serviço.
set -euo pipefail

reports_dir="$(cd "$(dirname "$0")" && pwd)"
repo_root="$(cd "${reports_dir}/.." && pwd)"
fake_home="$(mktemp -d)"
fake_bin="$(mktemp -d)"
trap 'rm -rf "$fake_home" "$fake_bin"' EXIT

cat >"${fake_bin}/systemctl" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "${fake_bin}/systemctl"

export HOME="${fake_home}"
export PATH="${fake_bin}:${PATH}"

# Evita criar venv e baixar pacotes Python neste teste.
python3() {
  if [[ "${1:-}" == -m && "${2:-}" == venv ]]; then
    mkdir -p "${HOME}/cantina-charis/reports/venv/bin"
    printf '%s\n' '#!/usr/bin/env bash' 'exit 0' >"${HOME}/cantina-charis/reports/venv/bin/pip"
    chmod +x "${HOME}/cantina-charis/reports/venv/bin/pip"
    return 0
  fi
  command python3 "$@"
}

export -f python3

bash "${reports_dir}/install.sh"

if [[ ! -f "${HOME}/cantina-charis/reports/app.py" ]]; then
  echo "FALHOU: app.py não foi copiado para cantina-charis/reports"
  exit 1
fi

if ! grep -q 'cantina-charis/reports' "${HOME}/.config/systemd/user/cantina-dashboard.service"; then
  echo "FALHOU: unit do dashboard não aponta para cantina-charis/reports"
  exit 1
fi

echo "install.sh copia o dashboard para a home e grava o unit em cantina-charis/reports"