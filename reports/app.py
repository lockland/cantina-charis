import streamlit as st
import pandas as pd
import sqlite3
import argparse
import unicodedata
import re
import plotly.express as px
import plotly.graph_objects as go
from datetime import datetime, timedelta
from itertools import combinations

# --- CONFIGURAÇÃO ---
st.set_page_config(page_title="Dashboard Cantina", layout="wide")

ID_CLIENTE_GENERICO = 1
ID_PRODUTO_GENERICO = 1


def normalizar_nome(texto):
    if not isinstance(texto, str):
        return ""
    sem_acento = (
        unicodedata.normalize("NFKD", texto).encode("ascii", "ignore").decode("utf-8")
    )
    return re.sub(r"\s+", " ", sem_acento.lower()).strip()


def eh_almoco(nome):
    base = normalizar_nome(nome)
    if not base:
        return False
    palavras = set(re.findall(r"[a-z0-9]+", base))
    # Evita falsos positivos como "bala fini"
    if "bala" in palavras or "fini" in palavras:
        return False
    compacto = re.sub(r"[^a-z0-9]", "", base)
    return (
        "prato do dia" in base
        or "prato bariatrico" in base
        or "bariatrico" in palavras
        or base.startswith("ala ")
        or "ala " in base
        or "a la minuta" in base
        or "alaminuta" in compacto
    )


def get_db_path():
    parser = argparse.ArgumentParser(description="Dashboard Cantina")
    parser.add_argument(
        "--db", help="Caminho para o arquivo sqlite", default="cantina-dev.db"
    )
    args, unknown = parser.parse_known_args()
    return args.db


def carregar_dados(path):
    conn = sqlite3.connect(path)

    orders = pd.read_sql_query("SELECT * FROM orders", conn)
    outgoings = pd.read_sql_query("SELECT * FROM outgoings", conn)
    order_products = pd.read_sql_query("SELECT * FROM order_products", conn)
    products = pd.read_sql_query("SELECT * FROM products", conn)
    customers = pd.read_sql_query("SELECT * FROM customers", conn)

    conn.close()

    for df in [orders, outgoings]:
        df["created_at_dt"] = pd.to_datetime(
            df["created_at"].str[:19],
            errors="coerce",
            format="%Y-%m-%d %H:%M:%S",
        ).dt.tz_localize(None)

    orders["order_amount"] = pd.to_numeric(orders["order_amount"], errors="coerce")
    orders["paid_value"] = pd.to_numeric(orders["paid_value"], errors="coerce")
    outgoings["amount"] = pd.to_numeric(outgoings["amount"], errors="coerce")
    return orders, outgoings, order_products, products, customers


orders, outgoings, order_products, products, customers = carregar_dados(get_db_path())

# --- FILTROS E PROCESSAMENTO GLOBAL ---
dias_filtro = st.sidebar.slider("Janela de Análise (Dias)", 1, 365, 365)
top_x = st.sidebar.slider("Itens no Top", 1, 50, 10)

data_limite = datetime.now() - timedelta(days=dias_filtro)

orders_f = orders[orders["created_at_dt"] >= data_limite].copy()
outgoings_f = outgoings[outgoings["created_at_dt"] >= data_limite].copy()
order_products_f = order_products[
    order_products["order_id"].isin(orders_f["id"])
].copy()

orders_f["mes"] = orders_f["created_at_dt"].dt.to_period("M").astype(str)
outgoings_f["mes"] = outgoings_f["created_at_dt"].dt.to_period("M").astype(str)

orders_f["valor_em_aberto"] = orders_f.apply(
    lambda row: max(
        0.0, float(row["order_amount"] or 0.0) - float(row["paid_value"] or 0.0)
    )
    if pd.notna(row["paid_value"])
    else float(row["order_amount"] or 0.0),
    axis=1,
)
total_em_aberto = float(orders_f["valor_em_aberto"].sum())

df_fin = (
    pd.DataFrame(
        {
            "Receita": orders_f.groupby("mes")["order_amount"].sum(),
            "Despesa": outgoings_f.groupby("mes")["amount"].sum(),
        }
    )
    .fillna(0.0)
    .sort_index()
)
df_fin["Lucro"] = df_fin["Receita"] - df_fin["Despesa"]
df_fin["Margem (%)"] = df_fin.apply(
    lambda row: (row["Lucro"] / row["Receita"] * 100.0) if row["Receita"] > 0 else 0.0,
    axis=1,
)
df_fin["media_movel_3m"] = df_fin["Margem (%)"].rolling(window=3).mean()

total_receita_periodo = float(df_fin["Receita"].sum())
total_despesa_periodo = float(df_fin["Despesa"].sum())
lucro_periodo = total_receita_periodo - total_despesa_periodo

margem_lucro = (
    (lucro_periodo / total_receita_periodo * 100.0)
    if total_receita_periodo > 0
    else 0.0
)

# Filtro de almoços (Prato do dia, Prato bariátrico, Alas e À la minuta)
df_alm = orders_f.merge(order_products_f, left_on="id", right_on="order_id").merge(
    products, left_on="product_id", right_on="id"
)
df_alm = df_alm[df_alm["name"].apply(eh_almoco)]

# --- DASHBOARD ---
st.title("📊 Dashboard Operacional Cantina")

c1, c2, c3, c4 = st.columns(4)
ticket_medio_val = (
    float(orders_f["order_amount"].mean())
    if not orders_f.empty and orders_f["order_amount"].notna().any()
    else 0.0
)
c1.metric("Ticket Médio", f"R$ {ticket_medio_val:.2f}")
c2.metric(
    "Lucro Total",
    f"R$ {lucro_periodo:.2f}",
    delta=f"{margem_lucro:.1f}%",
    help=f"A margem de lucro atual é de {margem_lucro:.1f}%",
)
c3.metric(
    "Meta Break-even",
    f"R$ {max(0.0, total_despesa_periodo - total_receita_periodo):.2f}",
)
c4.metric(
    "Valor em Aberto",
    f"R$ {total_em_aberto:.2f}",
    delta=f"{orders_f[orders_f['valor_em_aberto'] > 0].shape[0]} pedidos",
    delta_color="inverse",
)

# Linha 1: Margem e Tendência de Almoços
r1 = st.columns(2)
with r1[0]:
    df_margem_plot = df_fin.reset_index().rename(columns={"index": "mes"})
    fig_margem = go.Figure()
    fig_margem.add_trace(
        go.Bar(
            x=df_margem_plot["mes"],
            y=df_margem_plot["Margem (%)"],
            name="Margem Mensal (%)",
            text=df_margem_plot["Margem (%)"],
            texttemplate="%{text:.1f}%",
            textposition="outside",
        )
    )
    fig_margem.add_trace(
        go.Scatter(
            x=df_margem_plot["mes"],
            y=df_margem_plot["media_movel_3m"],
            name="Média Móvel 3m (%)",
            mode="lines+markers",
        )
    )
    fig_margem.update_layout(
        title="Evolução da Margem de Lucro (Margem vs Média 3m)",
        xaxis_title="Mês",
        yaxis_title="Margem (%)",
    )
    st.plotly_chart(fig_margem, use_container_width=True)

with r1[1]:
    if not df_alm.empty:
        df_tend = (
            df_alm.groupby(df_alm["created_at_dt"].dt.date)["product_quantity"]
            .sum()
            .reset_index()
        )
        df_tend["media_movel"] = df_tend["product_quantity"].rolling(window=7).mean()
        fig_t = px.line(
            df_tend,
            x="created_at_dt",
            y=["product_quantity", "media_movel"],
            title="Tendência de Almoços (Venda vs Média 7d)",
            labels={
                "created_at_dt": "Data",
                "value": "Quantidade",
                "variable": "Métrica",
            },
        )
        st.plotly_chart(fig_t, use_container_width=True)
    else:
        st.info("Sem dados de almoços para a janela selecionada.")

# Linha 2: Fluxo Financeiro Mensal
st.markdown("---")
fig_fin = go.Figure(
    [
        go.Bar(
            x=df_fin.index,
            y=df_fin["Receita"],
            name="Receita",
            text=df_fin["Receita"],
            texttemplate="R$ %{text:,.2f}",
            textposition="outside",
        ),
        go.Scatter(
            x=df_fin.index,
            y=df_fin["Despesa"],
            name="Despesa",
            mode="lines+markers",
        ),
        go.Scatter(
            x=df_fin.index,
            y=df_fin["Lucro"],
            name="Lucro",
            mode="lines+markers",
        ),
    ]
)
fig_fin.update_layout(
    title="Fluxo Financeiro Mensal", xaxis_title="Período", yaxis_title="Valor (R$)"
)
st.plotly_chart(fig_fin, use_container_width=True)

# Linha 3: Composição e Sazonalidade de Almoços
r2 = st.columns(2)
with r2[0]:
    if not df_alm.empty:
        df_comp = (
            df_alm.groupby([df_alm["created_at_dt"].dt.date, "name"])[
                "product_quantity"
            ]
            .sum()
            .reset_index()
        )
        fig_comp = px.bar(
            df_comp,
            x="created_at_dt",
            y="product_quantity",
            color="name",
            title="Composição de Almoços por Tipo",
            labels={
                "created_at_dt": "Data",
                "product_quantity": "Quantidade",
                "name": "Produto",
            },
        )
        st.plotly_chart(fig_comp, use_container_width=True)
    else:
        st.info("Sem composição de almoços para a janela selecionada.")

with r2[1]:
    if not df_alm.empty:
        mapa_dias = {
            "Monday": "Segunda",
            "Tuesday": "Terça",
            "Wednesday": "Quarta",
            "Thursday": "Quinta",
            "Friday": "Sexta",
            "Saturday": "Sábado",
            "Sunday": "Domingo",
        }
        df_diario = (
            df_alm.groupby(df_alm["created_at_dt"].dt.date)["product_quantity"]
            .sum()
            .reset_index()
        )
        df_diario["dia_semana"] = (
            pd.to_datetime(df_diario["created_at_dt"]).dt.day_name().map(mapa_dias)
        )
        df_diario["dia_semana"] = pd.Categorical(
            df_diario["dia_semana"], categories=mapa_dias.values(), ordered=True
        )
        df_sazonalidade = (
            df_diario.groupby("dia_semana", observed=False)["product_quantity"]
            .mean()
            .reset_index()
        )
        df_sazonalidade["product_quantity"] = (
            df_sazonalidade["product_quantity"].fillna(0).astype(int)
        )
        fig_sazonal = px.bar(
            df_sazonalidade,
            x="dia_semana",
            y="product_quantity",
            title="Média de Almoços Vendidos por Dia da Semana",
            labels={
                "dia_semana": "Dia da Semana",
                "product_quantity": "Média de Vendas",
            },
            color="product_quantity",
            color_continuous_scale="Blues",
            text_auto="d",
        )
        fig_sazonal.update_layout(
            xaxis_title="Dia da Semana", yaxis_title="Quantidade Média"
        )
        st.plotly_chart(fig_sazonal, use_container_width=True)
    else:
        st.info("Sem dados diários de almoços para a janela selecionada.")

# Linha 4: Tops, Combinações e Despesas
r3 = st.columns([1, 1, 1])
with r3[0]:
    orders_f_filtrado = orders_f[orders_f["customer_id"] != ID_CLIENTE_GENERICO]
    top_c = (
        orders_f_filtrado.groupby("customer_id")["order_amount"]
        .sum()
        .nlargest(top_x)
        .reset_index()
        .merge(customers, left_on="customer_id", right_on="id")
    )
    fig_c = px.bar(
        top_c.sort_values("order_amount", ascending=False),
        x="name",
        y="order_amount",
        title=f"Top {top_x} Clientes (R$)",
        labels={"name": "Cliente", "order_amount": "Valor Total (R$)"},
    )
    st.plotly_chart(fig_c, use_container_width=True)

with r3[1]:
    order_products_f_filtrado = order_products_f[
        order_products_f["product_id"] != ID_PRODUTO_GENERICO
    ]
    top_p = (
        order_products_f_filtrado.groupby("product_id")["product_quantity"]
        .sum()
        .nlargest(top_x)
        .reset_index()
        .merge(products, left_on="product_id", right_on="id")
    )
    fig_p = px.bar(
        top_p.sort_values("product_quantity", ascending=False),
        x="name",
        y="product_quantity",
        title=f"Top {top_x} Produtos (Qtd)",
        labels={"name": "Produto", "product_quantity": "Quantidade Vendida"},
    )
    st.plotly_chart(fig_p, use_container_width=True)

with r3[2]:
    st.markdown("**Combinações Mais Frequentes**")
    order_baskets = order_products_f.groupby("order_id")["product_id"].apply(list)
    combs = [
        pair
        for basket in order_baskets
        if len(basket) > 1
        for pair in combinations(sorted(basket), 2)
    ]

    if combs:
        df_combs = (
            pd.DataFrame(combs, columns=["prod1", "prod2"])
            .value_counts()
            .head(5)
            .reset_index(name="count")
        )
        prod_map = dict(zip(products["id"], products["name"]))
        df_combs["prod1"] = df_combs["prod1"].map(prod_map)
        df_combs["prod2"] = df_combs["prod2"].map(prod_map)
        df_combs.columns = ["Produto 1", "Produto 2", "Frequência"]
        st.table(df_combs)
    else:
        st.write("Dados insuficientes.")

    st.markdown("---")
    st.markdown("**Top 5 Despesas por Descrição**")
    df_despesas = outgoings_f.groupby("description")["amount"].sum().reset_index()
    df_despesas = df_despesas[
        ~df_despesas["description"].str.contains("retirada", case=False, na=False)
    ]
    df_despesas = df_despesas.sort_values("amount", ascending=False).head(5)
    df_despesas.columns = ["Descrição", "Valor Gasto (R$)"]
    df_despesas["Valor Gasto (R$)"] = df_despesas["Valor Gasto (R$)"].apply(
        lambda x: f"R$ {x:,.2f}"
    )
    st.table(df_despesas)

# --- ITEM 5: CICLO DE FEEDBACK CONTÍNUO (GRÁFICOS DE CALIBRAÇÃO) ---
st.markdown("---")
st.subheader("Ciclo de Feedback Contínuo — Calibração com Dados Reais")
st.caption(
    "Acompanhamento contínuo para calibrar premissas: participação por semana do mês "
    "e relação semanal entre faturamento, valores recebidos e saídas."
)

orders_sem = orders_f.copy()
orders_sem["semana_mes"] = ((orders_sem["created_at_dt"].dt.day - 1) // 7) + 1
mapa_semanas = {
    1: "1ª Sem (01-07)",
    2: "2ª Sem (08-14)",
    3: "3ª Sem (15-21)",
    4: "4ª Sem (22-28)",
    5: "5ª Sem (29-31)",
}
orders_sem["periodo_semana"] = orders_sem["semana_mes"].map(mapa_semanas)

resumo_semanas = (
    orders_sem.groupby(["semana_mes", "periodo_semana"])
    .agg(
        pedidos=("id", "count"),
        faturamento=("order_amount", "sum"),
        ticket_medio=("order_amount", "mean"),
    )
    .reset_index()
    .sort_values("semana_mes")
)
if total_receita_periodo > 0:
    resumo_semanas["participacao_pct"] = (
        resumo_semanas["faturamento"] / total_receita_periodo
    ) * 100.0
else:
    resumo_semanas["participacao_pct"] = 0.0

if not resumo_semanas.empty:
    fig_sem_fb = px.bar(
        resumo_semanas,
        x="periodo_semana",
        y="participacao_pct",
        text="participacao_pct",
        hover_data={
            "pedidos": True,
            "faturamento": ":.2f",
            "ticket_medio": ":.2f",
            "participacao_pct": ":.1f",
        },
        title="Participação no Faturamento por Semana do Mês (%)",
        labels={
            "periodo_semana": "Semana do Mês",
            "participacao_pct": "Participação (%)",
        },
    )
    fig_sem_fb.update_traces(texttemplate="%{text:.1f}%", textposition="outside")
    st.plotly_chart(fig_sem_fb, use_container_width=True)
else:
    st.write("Sem dados de semanas para o período selecionado.")

orders_f_fb = orders_f.copy()
orders_f_fb["semana_rel"] = orders_f_fb["created_at_dt"].dt.to_period("W").astype(str)
outgoings_f_fb = outgoings_f.copy()
outgoings_f_fb["semana_rel"] = (
    outgoings_f_fb["created_at_dt"].dt.to_period("W").astype(str)
)

df_fb_semanal = (
    pd.DataFrame(
        {
            "Receita": orders_f_fb.groupby("semana_rel")["order_amount"].sum(),
            "Pago": orders_f_fb.groupby("semana_rel")["paid_value"].sum(),
            "Saidas": outgoings_f_fb.groupby("semana_rel")["amount"].sum(),
        }
    )
    .fillna(0.0)
    .sort_index()
)

if not df_fb_semanal.empty:
    fig_fb_w = go.Figure()
    fig_fb_w.add_trace(
        go.Bar(
            x=df_fb_semanal.index,
            y=df_fb_semanal["Receita"],
            name="Receita Semanal (R$)",
        )
    )
    fig_fb_w.add_trace(
        go.Scatter(
            x=df_fb_semanal.index,
            y=df_fb_semanal["Pago"],
            name="Recebido / Pago (R$)",
            mode="lines+markers",
        )
    )
    fig_fb_w.add_trace(
        go.Scatter(
            x=df_fb_semanal.index,
            y=df_fb_semanal["Saidas"],
            name="Saídas / Despesas (R$)",
            mode="lines+markers",
        )
    )
    fig_fb_w.update_layout(
        title="Controle Semanal de Caixa: Receita vs. Recebido vs. Saídas",
        xaxis_title="Semana",
        yaxis_title="Valor (R$)",
    )
    st.plotly_chart(fig_fb_w, use_container_width=True)
