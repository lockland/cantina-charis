# Cantina Charis

A Cantina Charis é o software de gestão de vendas da cantina. O caixa abre um evento, registra pedidos, despesas e pagamentos, e acompanha quem ainda deve. A interface e a API ficam no mesmo endereço. Os relatórios do dia a dia estão nessa interface. Um painel separado mostra o movimento de um período maior. A impressão da comanda da cantina usa o navegador. Um servidor local, na mesma máquina, imprime sozinho para sistemas como o gestor de pedidos web do iFood.

A referência de onde o projeto partiu está neste vídeo: https://www.youtube.com/watch?v=QevhhM_QfbM&ab_channel=TomDoesTech

## Instalação

No computador de uso, a partir da pasta do repositório:

```bash
bash deploy.sh
```

O script atualiza o repositório, carrega o Node do nvm quando existir, instala as dependências do Yarn e do Go, gera a aplicação com `make build` e a copia para `cantina-charis` dentro da home de quem executa o comando. Em seguida grava o serviço `cantina-charis` no systemd desse usuário, habilita, reinicia e mostra o status.

O serviço vale para qualquer conta. Onde o unit escreve `%h`, o systemd coloca a home de quem executa `systemctl --user`. A aplicação trabalha em `%h/cantina-charis`, guarda os dados em `%h/cantina-charis/cantina.db` e abre em `http://localhost:8080`. Para usar outra porta, coloque `API_PORT` em `%h/cantina-charis/cantina.env`.

O serviço instalado já inclui a impressão automática. A máquina precisa do CUPS e dos comandos `lpstat`, `lp` e `lpr`. O servidor de impressão escuta `http://127.0.0.1:4013` e atende só a própria máquina. `PRINTER_PORT` em `cantina.env` troca essa porta.

As variáveis do processo ficam em `%h/cantina-charis/cantina.env`. O unit só aponta para esse arquivo, com `EnvironmentFile=%h/cantina-charis/cantina.env`. Quando o arquivo não existe, o `deploy.sh` cria estes valores, que são os mesmos que o programa usa com o ambiente vazio:

```
ADMIN_PASSWORD=
VIEWER_PASSWORD=
SESSION_SECRET=dev-secret-change-in-production
API_PORT=8080
PRINTER_PORT=4013
```

Senha vazia aceita o login com senha vazia. Na máquina de uso, troque `ADMIN_PASSWORD`, `VIEWER_PASSWORD` e `SESSION_SECRET` nesse arquivo. Se o `cantina.env` já existe, o deploy não mexe nele. Um arquivo extra em `cantina-charis.service.d/` permanece.

Quando a senha enviada não confere com a do ambiente do serviço, o processo registra `senha incorreta` no journal, com o usuário e sem o valor da senha. No arranque, o journal também diz se `admin_definida` e `viewer_definida` estão presentes. As duas falsas indicam senha vazia no ambiente do serviço.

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

O `install.sh` copia o código do dashboard para `%h/cantina-charis/reports`, cria o ambiente virtual ali, instala o que o painel precisa, grava o serviço `cantina-dashboard` no systemd do usuário e o inicia. O passo a passo está em `reports/README.md`. Abrir o `app.py` à mão, fora do serviço, lê `cantina-dev.db` na pasta corrente.

## Acesso

O navegador abre o diálogo nativo de login. Existem dois usuários, `admin` e `viewer`. A sessão dura 24 horas.

O `admin` vê o menu inteiro: Caixa, Pedidos, Produtos, Em Aberto e Relatórios. Com um caixa aberto, a barra também mostra **Fechar caixa**.

O `viewer` vê só **Pedidos**. Qualquer outro endereço da interface volta para essa tela. Ele consulta os eventos e a fila, ouve os pedidos novos e marca um pedido como pronto.

## Telas

### Caixa

Enquanto não há evento aberto, a tela pede o nome do evento, com pelo menos três caracteres, e o valor em dinheiro com que o caixa abre. **Abrir caixa** começa o expediente.

Com o caixa aberto, um lado lista os pedidos daquele evento e o outro é o lançamento. O lançamento escolhe o cliente, o produto e a quantidade. O resumo mostra total, valor pago e troco. **Registrar Pedido** abre um passo curto: **Levar**, **Troco vira crédito** (só se houver troco), observação opcional e **Registrar**. Se **valor pago** ficar em zero, o saldo de crédito do cliente cobre esse pedido novo na hora (até o total dele), sem mexer nos débitos antigos. Se houver qualquer pagamento neste lançamento, o crédito não entra sozinho — use **Em Aberto**. Só o troco marcado vira saldo novo.

**Registrar despesa** lança uma saída do caixa: a descrição, escolhida entre as que já existem ou criada na hora, e o valor. A despesa fica ligada ao evento aberto.

Cada pedido do caixa mostra o cliente, a hora, o valor e a observação. **Pagar** quita o que ainda falta naquele pedido. **Pronto** marca a entrega. O menu do cartão oferece **Exibir itens**, **Imprimir** (comanda renderizada no navegador e enviada ao serviço local em `127.0.0.1:4013`, com fallback para a caixa de diálogo do navegador se o serviço falhar), **Excluir pedido** e, quando há mais de um pedido do mesmo cliente, **Agrupar pedidos do cliente**. Excluir pede a palavra `DELETE`. **Pagar todas** quita, de uma vez, os pedidos em aberto daquele cliente.

Em **Configurações**, o operador escolhe impressora, fabricante, colunas, tamanho da fonte e o formato PDF ou PNG da comanda. Esses dados ficam no `localStorage` deste navegador, no mesmo espírito do gestor do iFood.

**Fechar caixa** encerra o evento. A tela volta a pedir um caixa novo.

### Pedidos

A tela de pedidos é a fila do evento aberto, em cartões. Cada cartão traz o cliente, o valor, a observação e a tabela de produtos. **Pronto** tira o pedido da fila.

Um toque ou clique na página libera o som de pedido novo. O navegador exige esse gesto antes de tocar o aviso.

### Produtos

A tela lista os produtos com nome e preço. Dá para incluir um produto, editar identificador, nome e valor, e ligar ou desligar a presença no cardápio. O interruptor diz **Remover do cardápio** ou **Adicionar ao cardápio**. Excluir pede a palavra `DELETE`. Um produto fora do cardápio deixa de aparecer no caixa.

### Em Aberto

A tela lista quem ainda deve e também quem tem crédito disponível sem pedido em aberto. **TOTAL** é o que falta; quem só tem saldo mostra **Sem débito em aberto** e a etiqueta **Crédito** ao lado do nome. No menu **⋯** de cada linha com débito, **Quitar débito** ou **Quitar com crédito** abrem um modal para informar o valor (só a segunda aparece quando há saldo e débito). O abatimento segue do pedido mais antigo para o mais novo.

Saldo novo só entra pelo caixa, com **Troco vira crédito** na confirmação do pedido, somando em `credit_balance` do cliente.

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

O **crédito** fica só em `credit_balance` na tabela de clientes, no mesmo espírito do débito calculado pelos pedidos: o saldo é do cliente; o que o pedido mostra é `paid_value` (dinheiro + crédito já aplicado).

Formas de pagar e usar crédito:

- No caixa, **valor pago zero** no pedido novo: o crédito cobre esse pedido automaticamente (quem já devia de antes continua em aberto até quitar em **Em Aberto**).
- No caixa, **qualquer valor pago** neste pedido: crédito não abate sozinho; o que faltar fica em aberto ou você quita depois em **Em Aberto**.
- **Pagar** em um pedido no caixa quita esse pedido inteiro. Um pedido já quitado não é pago de novo.
- **Quitar débito** em Em Aberto reparte dinheiro entre os pedidos em aberto do cliente, do mais antigo para o mais novo.
- **Quitar com crédito** em Em Aberto (menu ⋯) abate o saldo de crédito nos pedidos em aberto, do mais antigo ao mais novo, no valor que você confirmar.
- **Troco vira crédito** no passo de confirmação do caixa guarda o troco como saldo novo.

A comanda do caixa usa o template da tela, vira PDF ou PNG no navegador e segue para o CUPS pelo serviço local. A impressão automática por texto é outro recurso: um sistema de fora envia o texto pronto para a máquina local, sem abrir a caixa de diálogo. O gestor de pedidos web do iFood é o caso principal. O navegador dele é aceito a partir de `https://gestordepedidos.ifood.com.br` e de `https://gestordepedidos-homologation.ifood.com.br`. Na mesma máquina, também valem `localhost` e `127.0.0.1` nas portas `4200`, `8080` e `5173`.

Uma impressora térmica precisa estar no CUPS e o fabricante precisa ser um destes: Bematech, Brother, Daruma, Diebold, Elgin, Epson, Gainscha, Sweda ou Tanca. A impressora de nome `PDF` imprime o texto como documento. O registro de uma falha traz o erro e a impressora escolhida. O texto da comanda fica só no trabalho enviado à impressora.

A comanda em PNG/PDF usa largura útil de **48 mm** e **203 dpi** no PNG. O serviço local envia `print-scaling=fit` e, quando recebe a altura da página, seleciona mídia contínua `Custom.58x{altura}mm` (arredondada para cima), em vez de fixar o comprimento em 297 mm. Assim, PDFs e imagens mais compridos recebem papel suficiente sem reservar uma folha de 297 mm para cada comanda. Sem altura informada, mantém a mídia `X48MMY297MM` para compatibilidade. A impressão bruta usa essa mídia em vez de um tamanho fixo de 80 mm. Se `lpoptions` estiver igual nas máquinas e o tamanho ainda divergir, compare `printer-type`, `diff` dos PPD em `/etc/cups/ppd/` e as versões de `cups` e `cups-filters`.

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
- `GET /api/credits/balance?customer_name=` devolve o saldo ainda não usado desse cliente. Nome desconhecido devolve zero.
- `POST /api/credits/:customer_id/use` usa o saldo nos pedidos em aberto. O corpo é `{ "amount": 10.00 }`. Um valor maior que o saldo é recusado. Sem pedido em aberto, também.

### Relatórios

- `GET /api/reports/summaries` alimenta o sumário de eventos.
- `GET /api/reports/balance/:lastDays` alimenta o balanço do período.
- `GET /api/reports/consumption/:customer_id` alimenta o consumo de um cliente.
- `GET /api/reports/outgoings` alimenta as despesas.

### Impressão automática

Estas rotas ficam em `http://127.0.0.1:4013`. `GET /` responde que o serviço está no ar e devolve a versão `0.0.2`. `GET /printers` lista as impressoras do CUPS.

`POST /print` aceita **texto** (integrações como iFood) ou **documento** (caixa Cantina):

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

```json
{
  "document": {
    "contentType": "application/pdf",
    "base64": "...",
    "pageHeightMm": 78
  },
  "printerConfig": {
    "printer": "nome-no-cups",
    "printerManufacturer": "Epson",
    "numberOfColumns": 48,
    "fontSize": 8
  }
}
```

Informe `invoice` **ou** `document`, não ambos. `printerConfig.printer` é obrigatório. Para `document`, `contentType` deve ser `application/pdf` ou `image/png`. Colunas e tamanho aceitam um número ou o mesmo número entre aspas. Sem esses campos, valem 48 colunas e tamanho 8. O intervalo é de 1 a 255 colunas e de 1 a 99 no tamanho. O nome da impressora precisa existir no CUPS. Quando o CUPS devolve o identificador do trabalho, a resposta inclui `jobId`.

Para impressão térmica de documentos, `document.pageHeightMm` é opcional e informa a altura física da página. Quando presente, o serviço arredonda para cima e escolhe mídia contínua do tamanho necessário, até 3276 mm. Sem esse campo, usa o tamanho padrão de 297 mm.
