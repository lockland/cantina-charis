# Cantina Charis

A Cantina Charis é o software de gestão de vendas da cantina. O caixa abre um evento, registra pedidos, despesas e pagamentos, e acompanha quem ainda deve. A interface e a API ficam no mesmo endereço. Os relatórios do dia a dia estão nessa interface. Um painel separado mostra o movimento de um período maior. A impressão da comanda da cantina usa o navegador. Um servidor local, na mesma máquina, imprime sozinho para sistemas como o gestor de pedidos web do iFood.

A referência de onde o projeto partiu está neste vídeo: https://www.youtube.com/watch?v=QevhhM_QfbM&ab_channel=TomDoesTech

## Instalação

No computador de uso, a partir da pasta do repositório:

```bash
bash deploy.sh
```

O script atualiza o repositório, gera a aplicação e a copia para `cantina-charis` dentro da home de quem executa o comando. Em seguida grava o serviço `cantina-charis` no systemd desse usuário, habilita, reinicia e mostra o status.

O serviço vale para qualquer conta. Onde o unit escreve `%h`, o systemd coloca a home de quem executa `systemctl --user`. A aplicação trabalha em `%h/cantina-charis`, guarda os dados em `%h/cantina-charis/cantina.db` e abre em `http://localhost:8080`. Para usar outra porta, coloque `API_PORT` no unit.

O serviço instalado já inclui a impressão automática. A máquina precisa do CUPS e dos comandos `lpstat`, `lp` e `lpr`. O servidor de impressão escuta `http://127.0.0.1:4013` e atende só a própria máquina. `PRINTER_PORT` troca essa porta.

As senhas ficam no unit, em `~/.config/systemd/user/cantina-charis.service`, nas variáveis `ADMIN_PASSWORD` e `VIEWER_PASSWORD`. A instalação grava as duas vazias, e uma senha vazia aceita o login com senha vazia. `SESSION_SECRET` assina a sessão. Sem essa variável, vale um segredo de desenvolvimento. Na máquina de uso, defina um segredo próprio.

Cada execução do `deploy.sh` reescreve o unit inteiro. Anote as senhas, o `SESSION_SECRET` e a `API_PORT` antes de atualizar. Um arquivo extra em `cantina-charis.service.d/` permanece.

Se o processo cair, o systemd tenta de novo depois de cinco segundos. Para acompanhar:

```bash
systemctl --user status cantina-charis
journalctl --user -u cantina-charis -n 50 --no-pager
```

### Dashboard

O painel da pasta `reports` é outra leitura do mesmo movimento, no Streamlit, na porta `8501`. Ele usa o banco `%h/cantina-charis/cantina.db`. A instalação pede Python 3.8 ou mais novo, com o módulo `venv`:

```bash
bash reports/install.sh
```

O script cria o ambiente, instala o que o painel precisa, grava o serviço `cantina-dashboard` no systemd do usuário e o inicia. O passo a passo dessa pasta está em `reports/README.md`. Abrir o `app.py` à mão, fora do serviço, lê `cantina-dev.db` na pasta corrente.

## Acesso

O navegador abre o diálogo nativo de login. Existem dois usuários, `admin` e `viewer`. A sessão dura 24 horas.

O `admin` vê o menu inteiro: Caixa, Pedidos, Produtos, Em Aberto, Crédito e Relatórios. Com um caixa aberto, a barra também mostra **Fechar caixa**.

O `viewer` vê só **Pedidos**. Qualquer outro endereço da interface volta para essa tela. Ele consulta os eventos e a fila, ouve os pedidos novos e marca um pedido como pronto.

## Telas

### Caixa

Enquanto não há evento aberto, a tela pede o nome do evento, com pelo menos três caracteres, e o valor em dinheiro com que o caixa abre. **Abrir caixa** começa o expediente.

Com o caixa aberto, um lado lista os pedidos daquele evento e o outro é o lançamento. O lançamento escolhe o cliente, o produto e a quantidade. Um nome novo de cliente pode ser criado ali mesmo, com **Adicionar**. Só entram produtos que estão no cardápio. O resumo mostra o total, o valor pago e o troco. Se a pessoa não pagou nada, o valor pago fica em zero e a diferença vira débito. Antes de gravar, uma janela pede a observação, que pode ficar vazia.

**Registrar despesa** lança uma saída do caixa: a descrição, escolhida entre as que já existem ou criada na hora, e o valor. A despesa fica ligada ao evento aberto.

Cada pedido do caixa mostra o cliente, a hora, o valor e a observação. **Pagar** quita o que ainda falta naquele pedido. **Pronto** marca a entrega. O menu do cartão oferece **Exibir itens**, **Imprimir** pela caixa de diálogo do navegador, **Excluir pedido** e, quando há mais de um pedido do mesmo cliente, **Agrupar pedidos do cliente**. Excluir pede a palavra `DELETE`. **Pagar todas** quita, de uma vez, os pedidos em aberto daquele cliente.

**Fechar caixa** encerra o evento. A tela volta a pedir um caixa novo.

### Pedidos

A tela de pedidos é a fila do evento aberto, em cartões. Cada cartão traz o cliente, o valor, a observação e a tabela de produtos. **Pronto** tira o pedido da fila.

Um toque ou clique na página libera o som de pedido novo. O navegador exige esse gesto antes de tocar o aviso.

### Produtos

A tela lista os produtos com nome e preço. Dá para incluir um produto, editar identificador, nome e valor, e ligar ou desligar a presença no cardápio. O interruptor diz **Remover do cardápio** ou **Adicionar ao cardápio**. Excluir pede a palavra `DELETE`. Um produto fora do cardápio deixa de aparecer no caixa.

### Em Aberto

A tela lista quem ainda deve. Cada cliente abre um bloco com o total e, pedido por pedido, o evento, a data, o total, o que já foi pago e o que resta. **Quitar débito** pergunta o valor do abatimento. O valor percorre os pedidos daquele cliente, do mais antigo para o mais novo, e completa um antes de passar ao seguinte. Quando o total chega a zero, o cliente sai da lista.

### Crédito

A tela mostra o adiantamento de quem já recebeu crédito. O saldo é a soma do que foi lançado menos o que já foi usado em pedidos. Ele não fica gravado na ficha do cliente. Um cliente pode aparecer nas três situações ao mesmo tempo.

- **Sem consumo** mostra o nome e o saldo que ainda não foi para nenhum pedido.
- **Consumiu e já pagou** mostra o pedido quitado em que parte do pagamento saiu do crédito: cliente, evento, total e quanto saiu do crédito.
- **Consumiu e não pagou** mostra quem já recebeu crédito e ainda tem pedido em aberto, com o saldo que ainda pode ser usado e o que falta em cada pedido. **Usar crédito** pergunta o valor e percorre esses pedidos, do mais antigo para o mais novo. Quando o pedido chega a zero, ele passa para **Consumiu e já pagou**. O que sobra continua em **Sem consumo**.

**Lançar crédito** pede um cliente já cadastrado e o valor. Só funciona com o caixa aberto. Sem caixa aberto, o botão fica desligado e a tela pede para abrir o caixa. O valor entra no caixa daquele evento e ainda não é venda. O lançamento de pedido no caixa não usa esse saldo sozinho.

O sumário de eventos ganha a coluna **Créditos recebidos**, a soma do que foi lançado naquele evento. O total bruto e o total líquido continuam sendo a venda menos a despesa.

### Relatórios

A página inicial oferece cinco consultas:

- **Sumário de eventos**
- **Balanço últimos 7 dias**
- **Consumo por cliente**
- **Produtos vendidos**
- **Despesas do evento**

Essas consultas leem o movimento pela própria aplicação. O painel Streamlit, descrito abaixo, é outra tela, em outra porta.

## Recursos

O débito de um cliente é a soma do que ainda falta em cada pedido: total do pedido menos o que já foi pago. Ele é calculado na hora, a partir dos pedidos.

Há quatro formas de pagar:

- No caixa, o **Valor pago** pode ser menor que o total. O restante fica em aberto.
- **Pagar** em um pedido quita esse pedido inteiro. Um pedido já quitado não é pago de novo.
- **Quitar débito** reparte um valor entre os pedidos em aberto do cliente, do mais antigo para o mais novo.
- **Usar crédito** abate o adiantamento do cliente nos pedidos em aberto, do mais antigo para o mais novo. O que passa do que ainda falta permanece como saldo.

A comanda impressa no caixa sai pela impressão do navegador. A impressão automática é outro recurso: um sistema de fora envia o texto pronto para a máquina local, sem abrir a caixa de diálogo. O gestor de pedidos web do iFood é o caso principal. O navegador dele é aceito a partir de `https://gestordepedidos.ifood.com.br` e de `https://gestordepedidos-homologation.ifood.com.br`. Na mesma máquina, também valem `localhost` e `127.0.0.1` nas portas `4200`, `8080` e `5173`.

Uma impressora térmica precisa estar no CUPS e o fabricante precisa ser um destes: Bematech, Brother, Daruma, Diebold, Elgin, Epson, Gainscha, Sweda ou Tanca. A impressora de nome `PDF` imprime o texto como documento. O registro de uma falha traz o erro e a impressora escolhida. O texto da comanda fica só no trabalho enviado à impressora.

O dashboard, em `http://localhost:8501`, mostra o período escolhido na barra lateral. A janela começa em 90 dias e pode ir de 1 a 365. Os rankings começam com 10 itens e podem ir de 1 a 50. No alto estão o ticket médio, o lucro com a margem, o quanto ainda falta para cobrir a despesa e o valor em aberto. Abaixo ficam a margem mês a mês, a tendência de almoços contra a média de sete dias, o fluxo de receita, despesa e lucro, a composição dos almoços, a média por dia da semana, os clientes e os produtos que mais venderam, os pares de produtos que mais saem juntos e as cinco maiores despesas. Almoço, nessa conta, é o produto cujo nome contém "ala" ou "prato". O cliente e o produto de id `1` ficam de fora dos rankings. Uma despesa cuja descrição contém "retirada" fica de fora das cinco maiores.

## API

Todas as rotas abaixo, salvo as de impressão, ficam em `http://localhost:8080` e pedem o login. O `viewer` alcança a consulta de autenticação, os eventos, a fila, o aviso de pedido novo e a marcação de pronto.

### Sessão

- `GET /api/auth/me` devolve o usuário e o papel de quem está logado.

### Caixa e eventos

- `POST /api/events` abre um caixa. O corpo leva `event_name` e `open_amount`.
- `GET /api/events` lista os eventos.
- `GET /api/events/:id` devolve um evento.
- `PUT /api/events/:id/close` fecha o caixa.
- `GET /api/events/:id/orders` lista os pedidos do evento.
- `GET /api/events/:id/orders/pending` lista os que ainda não foram marcados como prontos.
- `GET /api/events/:id/orders/active` lista os pedidos ativos do evento.
- `GET /api/events/:id/outgoings` lista as despesas do evento.
- `GET /api/ws/orders?event_id=` avisa a tela quando a fila daquele evento muda.

### Pedidos

- `POST /api/orders` registra a venda. O corpo leva `event_id`, `customer_name`, `customer_paid_value`, `observation`, `order_amount` e `products`.
- `GET /api/orders` lista os pedidos.
- `GET /api/orders/active?event_id=` lista os pedidos ativos do caixa aberto.
- `PUT /api/orders/:id/pay` quita o pedido inteiro. O corpo vai vazio.
- `PUT /api/orders/:id/done` marca o pedido como pronto.
- `DELETE /api/orders/:id` cancela o pedido.

### Produtos

- `POST /api/products` cria um produto.
- `GET /api/products` lista todos.
- `GET /api/products/enabled` lista os que estão no cardápio.
- `GET /api/products/:id` devolve um produto.
- `PUT /api/products` atualiza um produto.
- `PUT /api/products/:id/toggle` tira ou devolve o produto ao cardápio.
- `DELETE /api/products/:id` exclui o produto.

### Clientes, despesas e débitos

- `GET /api/customers` lista os clientes.
- `POST /api/outgoings` lança uma despesa no evento aberto.
- `GET /api/outgoings` lista as descrições já usadas.
- `GET /api/debits` lista quem tem saldo, com o total e os pedidos em aberto.
- `PUT /api/debits/:customer_id/pay` abate um valor. O corpo é `{ "paid_value": 10.00 }`. Um valor negativo é recusado. Um valor positivo para quem não deve também é recusado.
- `GET /api/credits` lista as três situações de quem já recebeu crédito: `unused`, `consumed_paid` e `consumed_unpaid`.
- `POST /api/credits` lança crédito no caixa aberto. O corpo é `{ "customer_id": 1, "amount": 10.00 }`. Sem caixa aberto, ou com valor menor ou igual a zero, a chamada é recusada.
- `POST /api/credits/:customer_id/use` usa o saldo nos pedidos em aberto. O corpo é `{ "amount": 10.00 }`. Um valor maior que o saldo é recusado. Sem pedido em aberto, também.

### Relatórios

- `GET /api/reports/summaries` alimenta o sumário de eventos.
- `GET /api/reports/balance/:lastDays` alimenta o balanço do período.
- `GET /api/reports/consumption/:customer_id` alimenta o consumo de um cliente.
- `GET /api/reports/outgoings` alimenta as despesas.

### Impressão automática

Estas rotas ficam em `http://127.0.0.1:4013`. `GET /` responde que o serviço está no ar e devolve a versão `0.0.1`. `GET /printers` lista as impressoras do CUPS.

`POST /print` envia a comanda:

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

`invoice` e `printerConfig.printer` são obrigatórios. Colunas e tamanho aceitam um número ou o mesmo número entre aspas. Sem esses campos, valem 48 colunas e tamanho 8. O intervalo é de 1 a 255 colunas e de 1 a 99 no tamanho. O nome da impressora térmica precisa existir no CUPS. Quando o CUPS devolve o identificador do trabalho, a resposta inclui `jobId`.
