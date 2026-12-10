#!/usr/bin/env bash
# Confere a criação do cantina.env com os valores padrão e a preservação de um arquivo existente.
set -euo pipefail

root="$(cd "$(dirname "$0")" && pwd)"
# Carrega as funções sem executar install_app, que instala e reinicia o serviço.
# shellcheck source=deploy.sh
source <(grep -v '^install_app$' "$root/deploy.sh")

failures=0

expect_eq() {
  local label="$1"
  local got="$2"
  local want="$3"
  if [[ "$got" != "$want" ]]; then
    echo "FALHOU: $label"
    printf '  obtido: %q\n' "$got"
    printf '  esperado: %q\n' "$want"
    failures=$((failures + 1))
  fi
}

tmp="$(mktemp -d)"
env_file="$tmp/cantina.env"
unit="$tmp/cantina-charis.service"

ensure_service_env "$env_file"
expect_eq "modo" "$(stat -c %a "$env_file")" "600"
expect_eq "conteúdo inicial" "$(cat "$env_file")" "$(cat <<'EOF'
ADMIN_PASSWORD=
VIEWER_PASSWORD=
SESSION_SECRET=dev-secret-change-in-production
API_PORT=8080
PRINTER_PORT=4013
EOF
)"

printf '%s\n' 'ADMIN_PASSWORD=fica' 'OUTRA=ignorada' > "$env_file"
ensure_service_env "$env_file"
expect_eq "arquivo existente" "$(cat "$env_file")" "$(printf '%s\n' 'ADMIN_PASSWORD=fica' 'OUTRA=ignorada')"

write_service_unit "$unit"
grep -q 'EnvironmentFile=%h/cantina-charis/cantina.env' "$unit"
if grep -q '^Environment=' "$unit"; then
  echo "FALHOU: o unit não deve definir Environment="
  failures=$((failures + 1))
fi

deps_line="$(awk '/make deps/{ print NR; exit }' "$root/deploy.sh")"
build_line="$(awk '/make build/{ print NR; exit }' "$root/deploy.sh")"
if [[ -z "$deps_line" || -z "$build_line" || "$deps_line" -ge "$build_line" ]]; then
  echo "FALHOU: deploy.sh precisa chamar make deps antes de make build"
  failures=$((failures + 1))
fi

recipe="$(make -nC "$root" deps)"
if ! grep -q 'yarn install --frozen-lockfile --check-files' <<<"$recipe"; then
  echo "FALHOU: make deps precisa instalar as dependências do client com yarn"
  failures=$((failures + 1))
fi
if ! grep -q 'go mod download' <<<"$recipe"; then
  echo "FALHOU: make deps precisa baixar os módulos Go"
  failures=$((failures + 1))
fi
if ! grep -q 'go mod verify' <<<"$recipe"; then
  echo "FALHOU: make deps precisa verificar os módulos Go"
  failures=$((failures + 1))
fi

if grep -qE 'rsync.*reports|reports/\.' "$root/deploy.sh"; then
  echo "FALHOU: deploy.sh não deve copiar a pasta reports"
  failures=$((failures + 1))
fi

reports_install="$root/reports/install.sh"
if ! grep -q 'rsync -a --exclude venv' "$reports_install"; then
  echo "FALHOU: reports/install.sh precisa copiar os arquivos para cantina-charis/reports"
  failures=$((failures + 1))
fi

rm -rf "$tmp"

if [[ "$failures" -ne 0 ]]; then
  echo "$failures verificação(ões) falharam"
  exit 1
fi

echo "cantina.env nasce com os padrões e um arquivo existente permanece"
