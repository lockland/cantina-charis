# cantina-charis

Ref: https://www.youtube.com/watch?v=QevhhM_QfbM&ab_channel=TomDoesTech

## Autenticação (Basic Auth + cookie)

O servidor usa Basic Auth com dois usuários fixos: `admin` e `viewer`. A senha de cada um é definida por variáveis de ambiente. O viewer só pode acessar a tela de pedidos (`/orders`) e as APIs necessárias (GET events, GET events/:id/orders, etc.). O login é o diálogo nativo do navegador; credenciais não são enviadas na URL (sessão via cookie).

Variáveis de ambiente:

- **ADMIN_PASSWORD** – senha do usuário `admin`
- **VIEWER_PASSWORD** – senha do usuário `viewer`
- **SESSION_SECRET** (opcional) – segredo para assinar o cookie de sessão; se não definido, usa um valor padrão de desenvolvimento

## Cliente (front-end)

Use **Yarn** para dependências e scripts do diretório `client`. Não use `npm install` no client (evita `package-lock.json` em paralelo ao `yarn.lock`).

```bash
cd client
yarn install    # instalar dependências
yarn dev        # Vite em desenvolvimento
yarn build      # build de produção (também usado pelo Makefile)
```

O `Makefile` na raiz já chama `yarn build` dentro de `client`.

## Serviço (systemd)

O `deploy.sh` atualiza o repositório, instala a aplicação em `%h/cantina-charis` e grava o serviço no systemd do usuário. `%h` é a pasta home de quem executa `systemctl --user`.

```bash
bash deploy.sh
```

O processo sobe com `-printer`. O unit gerado usa `%h/cantina-charis` como diretório de trabalho e como caminho do executável. As senhas ficam nesse unit.

## Dashboard

Na pasta `reports`, o script de instalação cria o ambiente virtual, grava o serviço no systemd do usuário atual e o inicia. Dentro da home, os caminhos do unit usam `%h`.

```bash
bash reports/install.sh
```

O Streamlit escuta a porta `8501` e abre o banco da aplicação em `%h/cantina-charis/cantina.db`.

## API de pedidos e débitos

- O débito por cliente é **calculado** a partir dos pedidos: soma de `order_amount - paid_value` onde ainda há saldo.
- **`PUT /api/orders/:id/pay`** quita **sempre o pedido inteiro** (define `paid_value = order_amount`). Não há pagamento parcial incremental por essa rota; use criação do pedido com valor pago parcial ou **`PUT /api/debits/:customer_id/pay`** para repartir um pagamento entre pedidos em aberto.

## Impressão local

O servidor de impressão oferece impressão automática para sistemas que não querem depender do navegador, como o gestor de pedidos web do iFood.

Com a flag `-printer`, o servidor disponibiliza as rotas de impressão CUPS em `http://localhost:4013`, em paralelo ao servidor principal da aplicação. Sem essa flag, o processo escuta apenas a porta da aplicação.

- `GET /` verifica o serviço e informa a versão.
- `GET /printers` lista as impressoras instaladas no CUPS.
- `POST /print` envia o campo `invoice` à impressora indicada em `printerConfig`, aceitando os fabricantes Bematech, Brother, Daruma, Diebold, Elgin, Epson, Gainscha, Sweda e Tanca. A impressora `PDF` usa `lpr`.

O serviço requer CUPS e os comandos `lpstat`, `lp` e `lpr` instalados. A porta pode ser alterada pela variável `PRINTER_PORT`; o front-end aceita uma URL alternativa pela variável de build `VITE_PRINTER_API_URL`. A configuração escolhida fica salva no perfil do app, mas a impressão é enviada diretamente à rota local e não abre a caixa de impressão.

As requisições HTTP são registradas com método, rota, status e duração. Falhas de impressão também registram o erro e a impressora selecionada, sem registrar o conteúdo da comanda. `numberOfColumns` e `fontSize` aceitam inteiros JSON ou strings numéricas.