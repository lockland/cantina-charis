# Cantina Charis

A Cantina Charis é o software de gestão de vendas da cantina. Um dia de trabalho começa com a abertura do caixa, segue com os pedidos feitos naquele evento e termina quando o caixa é fechado. No mesmo processo estão a interface web e a API. Os relatórios do próprio sistema ficam dentro dessa interface. Quem quiser gráficos de um período maior abre um painel à parte, e quem precisa imprimir sem a caixa de diálogo do navegador usa um servidor local de impressão. A referência de onde o projeto partiu está neste vídeo: https://www.youtube.com/watch?v=QevhhM_QfbM&ab_channel=TomDoesTech

O banco é um arquivo SQLite. Em desenvolvimento o caminho padrão é `./cantina.db`, ao lado de onde o servidor foi iniciado. Na instalação, o serviço trabalha em `%h/cantina-charis` e o arquivo fica em `%h/cantina-charis/cantina.db`. A flag `-db` troca esse caminho.

## O dia no caixa

Enquanto nenhum evento está aberto, a página inicial pede o nome do evento, com pelo menos três caracteres, e o valor em dinheiro com que o caixa abre. O botão **Abrir caixa** cria o evento e a tela passa a ser a do caixa.

Com o evento aberto, a venda registra o cliente pelo nome. Se esse nome ainda não existe, o cliente é criado na hora. O pedido leva os produtos, a observação, o total em `order_amount` e o quanto a pessoa pagou na hora, em `customer_paid_value`. Esse valor pago pode ser menor que o total. A diferença fica como saldo do pedido e entra no débito do cliente.

A tela de pedidos mostra o que está em andamento naquele evento e recebe as mudanças na hora, por um WebSocket em `/api/ws/orders?event_id=`. Dali um pedido pode ser marcado como entregue ou cancelado. Quitar um pedido nessa tela paga o valor que ainda falta, de uma vez.

O botão **Fechar caixa**, na barra, encerra o evento aberto. A página inicial volta a pedir um caixa novo.

As outras telas do `admin` são estas:

- **Produtos** (`/products`) cadastra, edita, liga e desliga itens e apaga um produto.
- **Pedidos** (`/orders`) acompanha a fila do evento aberto.
- **Débitos** (`/customers-debits`) lista quem ainda deve e recebe um abatimento.
- **Relatórios** (`/reports`) reúne o sumário dos eventos, o balanço dos últimos sete dias, o consumo por cliente, os produtos vendidos e as despesas do evento.

Despesas do evento são lançadas à parte dos pedidos. Os relatórios da interface leem esses dados pela API. O painel Streamlit, descrito mais abaixo, lê o mesmo arquivo SQLite por conta própria.

## Trabalhar no código

O cliente fica na pasta `client` e as dependências estão no `yarn.lock`. Dentro dessa pasta, `yarn install` baixa os pacotes, `yarn dev` sobe o Vite na porta `5173` e `yarn build` gera a interface de produção em `client/dist`, que o servidor depois publica como `views`.

O `Makefile` da raiz junta as duas pontas:

- `make dev` sobe o servidor Go, com recarga ao salvar arquivos `.go`, e o Vite ao mesmo tempo.
- `make run` sobe só o servidor.
- `make client` sobe só o Vite.
- `make test` roda os testes do Go. O diretório temporário da compilação fica em `.gotmp`, na raiz do repositório.
- `make build` gera a interface e o executável Linux em `dist/cantina-charis`, com a pasta `views` ao lado.
- `make build-windows` gera o executável Windows em `dist/`.

O servidor de desenvolvimento escuta a porta `8080`. A flag `-port` e, na frente dela, a variável `API_PORT` trocam essa porta. Nesse modo a flag `-printer` fica desligada: o processo atende a cantina e deixa o servidor de impressão quieto.

## Instalar e deixar rodando

No computador de uso, a partir da raiz do repositório:

```bash
bash deploy.sh
```

O script entra na pasta em que ele mesmo está, faz `git pull` e `make build`, garante as pastas `$HOME/cantina-charis` e `$HOME/.config/systemd/user`, troca o executável e a pasta `views` pelos que acabaram de ser gerados e copia o restante de `dist/`. Em seguida grava `~/.config/systemd/user/cantina-charis.service`, recarrega o systemd do usuário, habilita o serviço, reinicia e mostra o status.

O unit usa `%h` no lugar do caminho da home. `%h` é a pasta home de quem executa `systemctl --user`, então o mesmo arquivo vale para qualquer conta. O processo trabalha em `%h/cantina-charis`, abre `%h/cantina-charis/cantina.db` e escuta a porta `8080`, salvo se `API_PORT` estiver definida no unit. O `ExecStart` inclui `-printer`, então a instalação de uso já sobe o servidor de impressão junto com a cantina. Se o processo cair, o systemd tenta de novo depois de cinco segundos.

As senhas ficam nesse unit, nas linhas `ADMIN_PASSWORD` e `VIEWER_PASSWORD`. O script grava as duas vazias. Cada execução reescreve o arquivo inteiro, então uma senha já colocada ali some na próxima atualização. Anote as duas, e também `SESSION_SECRET` ou `API_PORT` se você as tiver acrescentado, antes de rodar o `deploy.sh` outra vez. Um drop-in em `cantina-charis.service.d/` permanece, porque o script só substitui o arquivo principal.

Para ver o serviço depois:

```bash
systemctl --user status cantina-charis
journalctl --user -u cantina-charis -n 50 --no-pager
```

## Quem entra

O navegador abre o diálogo nativo de login. Existem dois usuários fixos, `admin` e `viewer`. A senha de cada um é o valor da variável correspondente. Uma senha vazia na variável aceita uma senha vazia no diálogo.

No primeiro acesso válido o servidor grava o cookie `session`, válido por 24 horas, com `HttpOnly` e `SameSite=Strict`. Em HTTPS o cookie também vai com `Secure`. A sessão segue nesse cookie e o endereço da página permanece limpo. `GET /api/auth/me` devolve o papel e o nome de quem está logado.

`SESSION_SECRET` assina o cookie. Quando a variável está ausente, o servidor usa um segredo fixo de desenvolvimento. Na máquina de uso, defina um segredo próprio no unit.

O `admin` percorre todas as telas e todas as rotas. O `viewer` fica na tela de pedidos: qualquer outro endereço da interface o devolve para `/orders`. Na API ele consulta `/api/auth/me`, a lista e o detalhe dos eventos, o WebSocket dos pedidos e os arquivos da interface, e pode marcar um pedido como entregue em `PUT /api/orders/:id/done`.

## Pedidos e débitos

O débito de um cliente é calculado na hora, a partir dos pedidos. Em cada pedido ainda em aberto entra a diferença entre `order_amount` e `paid_value`. A soma dessas diferenças é o valor devido. `GET /api/debits` devolve quem tem pelo menos um pedido nessa situação, com o total e, em cada pedido, o evento, a data, o total e o que já foi pago.

`PUT /api/orders/:id/pay` quita um pedido só. O corpo vai vazio e `paid_value` passa a ser igual a `order_amount`. Um pedido que já estava quitado é recusado.

Um pagamento que reparte valor entre vários pedidos vai em `PUT /api/debits/:customer_id/pay`, com o JSON `{ "paid_value": 10.00 }`. O valor percorre os pedidos em aberto do mais antigo para o mais novo e completa o saldo de cada um antes de seguir para o próximo. O que sobrar depois do último pedido fica sem pedido para receber. Um `paid_value` negativo é recusado. Um valor positivo para um cliente sem saldo em aberto também é recusado.

Na criação do pedido, `customer_paid_value` já pode ser menor que `order_amount`. Esse é o pagamento parcial feito no balcão, antes de existir um débito acumulado para abater.

## Impressão automática

A comanda da própria cantina sai pela impressão do navegador, na tela do pedido. O servidor de impressão cobre o outro caso: um sistema que imprime sozinho, sem abrir a caixa de diálogo. O gestor de pedidos web do iFood é um deles. Ele chama este processo direto, em `127.0.0.1`, e o navegador do gestor só consegue fazer isso porque o servidor libera a origem `https://gestordepedidos.ifood.com.br` e a de homologação `https://gestordepedidos-homologation.ifood.com.br`. As origens locais `localhost` e `127.0.0.1`, nas portas `4200`, `8080` e `5173`, também estão liberadas, para quem desenvolve na mesma máquina.

O servidor só sobe com a flag `-printer`. Ele escuta `http://127.0.0.1:4013`, ao lado da aplicação, e atende só a própria máquina. `PRINTER_PORT` troca a porta. O `deploy.sh` liga a flag. `make run` e `make dev` sobem a cantina sem ela, e nesse caso o processo escuta apenas a porta da aplicação.

A máquina precisa do CUPS e dos comandos `lpstat`, `lp` e `lpr`. `GET /` responde com a versão, hoje `0.0.1`. `GET /printers` lista os nomes que o `lpstat -p` devolve.

`POST /print` recebe o texto e a impressora:

```json
{
  "invoice": "texto da comanda",
  "printerConfig": {
    "printer": "nome-no-cups",
    "printerManufacturer": "Epson",
    "numberOfColumns": 32,
    "fontSize": 8
  }
}
```

`invoice` e `printerConfig.printer` são obrigatórios. `numberOfColumns` e `fontSize` aceitam um número JSON ou o mesmo número entre aspas. Zero, ou o campo ausente, vira 48 colunas e tamanho 8. O intervalo aceito é de 1 a 255 colunas e de 1 a 99 no tamanho.

Uma impressora térmica usa `lp` em modo raw, com papel `Custom.80x210mm`. O texto perde os acentos antes de ir para a impressora, e o fabricante escolhe os comandos de início e de corte. Os fabricantes aceitos são Bematech, Brother, Daruma, Diebold, Elgin, Epson, Gainscha, Sweda e Tanca. O nome da impressora precisa existir no CUPS. Quando o CUPS devolve o identificador do trabalho, a resposta inclui `jobId`.

A impressora de nome `PDF` segue outro caminho: o texto vai inteiro para o `lpr -P PDF`, com o acento preservado e sem os comandos de corte.

Cada requisição fica registrada com método, rota, status e duração. Uma falha registra o erro, o nome da impressora e o fabricante. O texto da comanda permanece só no trabalho enviado ao CUPS.

## Dashboard

O painel da pasta `reports` é outra leitura do mesmo movimento, feita no Streamlit, fora da interface da cantina. Ele abre direto o arquivo `%h/cantina-charis/cantina.db` e escuta a porta `8501`. A barra lateral escolhe a janela de análise, de 1 a 365 dias, começando em 90, e quantos itens entram nos rankings, de 1 a 50, começando em 10.

No alto aparecem o ticket médio, o lucro com a margem, o quanto ainda falta para cobrir a despesa do período e o valor em aberto, com a quantidade de pedidos nessa situação. Abaixo ficam a margem mês a mês, a tendência de almoços contra a média de sete dias, o fluxo de receita, despesa e lucro, a composição dos almoços, a média por dia da semana, os clientes e os produtos que mais venderam, os pares de produtos que mais saem juntos e as cinco maiores despesas. Almoço, nessa conta, é o produto cujo nome contém "ala" ou "prato". O cliente genérico e o produto genérico, os de id `1`, ficam de fora dos rankings. Uma despesa cuja descrição contém "retirada" fica de fora das cinco maiores.

A instalação pede Python 3.8 ou mais novo, com o módulo `venv`:

```bash
bash reports/install.sh
```

O script cria `reports/venv`, instala Streamlit, pandas e Plotly, grava `~/.config/systemd/user/cantina-dashboard.service` e inicia o serviço. Diretório de trabalho, executável do Streamlit e `app.py` usam `%h` quando estão dentro da home. O banco apontado pelo unit é `%h/cantina-charis/cantina.db`. Rodar o `app.py` à mão, sem o serviço, abre `cantina-dev.db` no diretório corrente, porque esse é o padrão do argumento `--db`.

O restante da instalação está em `reports/README.md`.
