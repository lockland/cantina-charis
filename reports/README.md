# Dashboard Cantina Charis

O dashboard lê o banco da aplicação em `%h/cantina-charis/cantina.db`. `%h` é a pasta home de quem executa `systemctl --user`.

## Instalação

É preciso Python 3.8+ com o módulo `venv`. O `deploy.sh` copia esta pasta para `%h/cantina-charis/reports`. Depois do deploy, a partir do repositório ou de `%h/cantina-charis/reports`:

```bash
bash install.sh
```

O instalador sempre usa `%h/cantina-charis/reports`: cria o ambiente virtual ao lado de `app.py` nesse caminho e grava `~/.config/systemd/user/cantina-dashboard.service`. No unit, o diretório de trabalho, o Streamlit e o `app.py` usam `%h/cantina-charis/reports`. O banco é `%h/cantina-charis/cantina.db`. O serviço escuta a porta `8501`.
