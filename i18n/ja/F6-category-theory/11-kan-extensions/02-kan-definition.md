---
title: 左右のカン拡張
---

このセクションでは、Kan 拡張機能をその普遍的なプロパティによって定義します。これは、それらが制限の随伴物であり、コリミット、制限、および @sec:kan-induced の $G$ セットが Kan 拡張であることを示しています。

## 定義

$K \colon \mathcal{C} \to \mathcal{D}$ と $F \colon \mathcal{C} \to \mathcal{E}$ を関手とします。 $K$ に沿った制限により、関手 $S \colon \mathcal{D} \to \mathcal{E}$ が $K^\ast S = S \circ K$ に送信され、自然変換 $\beta \colon S \Rightarrow S'$ が @def:fnt-horizontal のひげ $K^\ast \beta = \beta K$ に、コンポーネント $\beta_{K(c)}$ とともに送信されます。 $L \circ K$ が $F$ に近づくような関手 $L \colon \mathcal{D} \to \mathcal{E}$ を探します。

::: definition def:kan-left (左カン延長)
$K$ に沿った $F$ の **左 Kan 拡張** は、次の特性を持つ自然変換 $\eta \colon F \Rightarrow L \circ K$ を持つ関手 $L \colon \mathcal{D} \to \mathcal{E}$ です。各関手 $S \colon \mathcal{D} \to \mathcal{E}$ および各 $\alpha \colon F \Rightarrow S \circ K$ には、次の $\beta \colon L \Rightarrow S$ が 1 つだけ存在します。
$$ \alpha = \beta K \circ \eta . $$ {#eq:kan-left}
$L$ を $\operatorname{Lan}_K F$ と書き、$\eta$ をユニットと呼びます。
:::

::: lean def:kan-left
:::

::: definition def:kan-right (右カン延長)
$K$ に沿った $F$ の **右 Kan 拡張** は、自然変換 $\varepsilon \colon R \circ K \Rightarrow F$ を伴う関手 $R \colon \mathcal{D} \to \mathcal{E}$ であり、各関手 $S \colon \mathcal{D} \to \mathcal{E}$ および各 $\alpha \colon S \circ K \Rightarrow F$ に対して、$\alpha = \varepsilon \circ \beta K$ を持つ $\beta \colon S \Rightarrow R$ が 1 つだけ存在します。 $R$ を $\operatorname{Ran}_K F$ と書き、$\varepsilon$ をカウントと呼びます。
:::

::: lean def:kan-right
:::

@fig:kan-left は、左 Kan 拡張の三角形と、$\mathcal{D}$ が恒等ではない 1 つの射 $0 \to 1$ を持つ圏 $\mathsf{2}$ であるインスタンスを描画します。

::: figure fig:kan-left {fig=f6-kan-left width=0.95}
$K$ に沿った $F$ の左 Kan 拡張、および $\mathcal{C} = \mathsf{1}$ と $\mathcal{D} = \mathsf{2}$ のインスタンス。左: 関手 $F \colon \mathcal{C} \to \mathcal{E}$ は、変換 $\eta \colon F \Rightarrow (\operatorname{Lan}_K F) K$ を使用して $K \colon \mathcal{C} \to \mathcal{D}$ に沿って $\operatorname{Lan}_K F \colon \mathcal{D} \to \mathcal{E}$ まで拡張され、各 $\alpha \colon F \Rightarrow S K$ は 1 つの $\beta$ に対して $(\beta K) \eta$ になります。右: オブジェクト $0$ を選択する $K \colon \mathsf{1} \to \mathsf{2}$ と、値 $A = \{a_1, a_2, a_3\}$ を持つ $F$ の場合、左の Kan 拡張は射 $0 \to 1$ 上の $A$ の恒等マップです。プログラムは、最大 $3$ 要素のセットを持つすべての $60$ 関手 $S \colon \mathsf{2} \to \mathsf{Set}$ に対してユニバーサル プロパティをチェックします。いずれの場合も、両側に $|S(0)|^3$ 変換があります。
:::

ペア $(L, \eta)$ は、$F$ から関手 $K^\ast$ (@def:adj-universal-arrow) へのユニバーサル アローです。したがって、$K$ に沿った $F$ の 2 つの左 Kan 拡張 $(L, \eta)$ および $(L', \eta')$ は、$\beta K \circ \eta = \eta'$ との 1 つの同型 $\beta \colon L \Rightarrow L'$ によって関連付けられており、同じことが右 Kan 拡張にも当てはまります。単位 $\eta$ は同型である必要はないため、$L$ は拡張子の最良の近似にすぎません。 @sec:kan-pointwise は、$K$ が完全に忠実で拡張が点単位である場合、$\eta$ が同型であることを示しています。

@fig:kan-right のインスタンスの右側の Kan 拡張には、$1$ に 1 つのポイント セットがあります。 1 つの関手の左右の Kan 拡張は、完全に忠実な $K$ に沿っていても異なる場合があります。

::: figure fig:kan-right {fig=f6-kan-right width=0.95}
$K$ に沿った $F$ の右 Kan 拡張、および $\mathcal{C} = \mathsf{1}$ と $\mathcal{D} = \mathsf{2}$ の同じインスタンス。左: 関手 $\operatorname{Ran}_K F \colon \mathcal{D} \to \mathcal{E}$ には変換 $\varepsilon \colon (\operatorname{Ran}_K F) K \Rightarrow F$ が付属しており、各 $\alpha \colon S K \Rightarrow F$ は 1 つの $\beta$ に対して $\varepsilon (\beta K)$ になります。右: オブジェクト $0$ を選択する $K \colon \mathsf{1} \to \mathsf{2}$ と、値 $A = \{a_1, a_2, a_3\}$ を持つ $F$ の場合、右の Kan 拡張は、$A$ から 1 つの要素を持つセットへのマップです。プログラムは、同じ $60$ 関手 $S$ に対してユニバーサル プロパティをチェックし、それぞれのケースで両側に $3^{|S(0)|}$ 変換があります。
:::

## 随伴としての Kan 拡張

$K$ に沿ったすべての左 Kan 拡張が存在する場合、それらは関手を形成します。

::: theorem thm:kan-adjoint (Kan 拡張子は制限に隣接しています)
$K \colon \mathcal{C} \to \mathcal{D}$ を小カテゴリ間の関手とし、$\mathcal{E}$ を各 $F \colon \mathcal{C} \to \mathcal{E}$ が $K$ に沿った左カン拡張 $(\operatorname{Lan}_K F, \eta_F)$ を持つようなカテゴリとする。次に、$\eta$ が $F$ で自然になるように、$F \mapsto \operatorname{Lan}_K F$ を関手 $\operatorname{Lan}_K \colon [\mathcal{C}, \mathcal{E}] \to [\mathcal{D}, \mathcal{E}]$ にする方法が 1 つだけあります。この関手を使用すると、
$$ \operatorname{Lan}_K \dashv K^\ast , $$ {#eq:kan-adjoint}
$\eta$というユニットで。二重に、各 $F$ が $K$ に沿って右 Kan 拡張子を持つ場合は、係数 $\varepsilon$ を持つ $K^\ast \dashv \operatorname{Ran}_K$ になります。
:::

::: proof
変換 $\alpha \colon F \Rightarrow K^\ast S$ の場合、変換 $\beta \colon \operatorname{Lan}_K F \Rightarrow S$ と $K^\ast \beta \circ \eta_F = \alpha$ は、まさに @eq:kan-left の $\beta$ になります。したがって、$(\operatorname{Lan}_K F, \eta_F)$ は $F$ から $K^\ast$ (@def:adj-universal-arrow) への普遍的な矢印であり、@thm:adj-universal-arrows は関手と付加物を与えます。右カン拡張に関する声明は二重声明です。
:::

::: lean thm:kan-adjoint
:::

逆に、付加の単位は普遍的な矢印です。したがって、$K^\ast$ にユニット $\eta$ との左随伴 $L$ がある場合、各 $(L(F), \eta_F)$ は、$K$ に沿った $F$ の左 Kan 拡張になります。

包含 $i \colon \mathsf{B}H \to \mathsf{B}G$ の場合、@thm:kan-induced は $i^\ast$ の両方の随伴を与えます。つまり、$\operatorname{Lan}_i X = G \times_H X$ (単位 $x \mapsto [e, x]$)、および $\operatorname{Ran}_i X = \operatorname{Hom}_H(G, X)$ (単位 $\varphi \mapsto \varphi(e)$) となります。

## 限界と制限

$\mathsf{1}$ を 1 つのオブジェクトと 1 つの射を持つ圏とし、$! \colon \mathcal{C} \to \mathsf{1}$ を唯一の関手とします。関手 $\mathsf{1} \to \mathcal{E}$ は $\mathcal{E}$ のオブジェクト $T$ であり、制限 $!^\ast T$ は値 $T$ を持つ定数関手 $\Delta T$ です。

::: proposition prop:kan-limits (Kan 拡張としての限界と制限)
$F \colon \mathcal{C} \to \mathcal{E}$ を関数とします。オブジェクト $T$ と変換 $\eta \colon F \Rightarrow \Delta T$ のペア $(T, \eta)$ は、まさに射 $\eta_c \colon F(c) \to T$ が $F$ のコリミットを形成するとき、$! \colon \mathcal{C} \to \mathsf{1}$ に沿った $F$ の左 Kan 拡張です。二重に、$!$ に沿った $F$ の右 Kan 拡張は、$F$ の制限です。
:::

::: proof
変換 $\alpha \colon F \Rightarrow \Delta S$ は、頂点 $S$ (@def:lim-cone) を持つココネです。関手 $\mathsf{1} \to \mathcal{E}$ の変換 $T \Rightarrow S$ は 1 つの射 $\beta \colon T \to S$ であり、$\beta ! \circ \eta$ は成分 $\beta \circ \eta_c$ を持ちます。したがって、@eq:kan-left は、各ココネが $\eta$ をちょうど 1 つの $\beta$ だけ因数分解することを示します。これは、コリミット (@def:lim-limit) の定義です。二重引数は制限を与えます。
:::

::: lean prop:kan-limits
:::

@thm:kan-adjoint の場合、命題は、形状 $\mathcal{C}$ のすべてのコリミットと極限が存在する場合、$\operatorname{colim} \dashv \Delta \dashv \lim$ になると述べています。 @exr:lim-kan における Kan による制限の説明です。 3 つの形状から 3 つのインスタンスが得られます。

1. *2 つのオブジェクト。* 2 つのオブジェクトを含む個別カテゴリの場合、$\operatorname{Lan}_! F$ は共積 $F(0) \sqcup F(1)$ であり、$\operatorname{Ran}_! F$ は積 $F(0) \times F(1)$ です。
2. *並列ペア。* 2 つの射 $u, v \colon 0 \to 1$ を持つカテゴリの場合、$\operatorname{Lan}_! F$ は $F(u)$ と $F(v)$ の等化器であり、$\operatorname{Ran}_! F$ は等化器です。
3. *オブジェクトはありません。* 空のカテゴリの場合、$\operatorname{Lan}_! F$ は $\mathcal{E}$ の初期オブジェクトであり、$\operatorname{Ran}_! F$ は終端オブジェクトです。

::: check chk:kan-definition
1. $K \colon \mathcal{C} \to \mathcal{D}$ を圏の同型とする。恒等変換を使用した $F \circ K^{-1}$ が、$K$ に沿った $F$ の左右の Kan 拡張であることを示します。
2. $\mathcal{C}$ を空のカテゴリとし、$\mathcal{E}$ に初期オブジェクト $0$ を持たせます。値 $0$ を持つ定数関手が、各 $K \colon \mathcal{C} \to \mathcal{D}$ に沿った空の関手の左 Kan 拡張であることを示します。
3. カテゴリとして $\mathcal{E}$ をチェーン $0 < 1 < 2$ とし、$K \colon \mathsf{1} \to \mathsf{2}$ でオブジェクト $0$ を選択します。値 $1$ を持つ関手 $F$ の $\operatorname{Ran}_K F$ を検索します。
:::
