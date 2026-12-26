---
title: 構造物
---

言語は記号のリストです。構造はシンボルに意味を与えます。これには、範囲を広げる変数のオブジェクトのセットと、各シンボルの要素、関数、または関係が含まれます。このセクションでは構造を定義し、この章の残りの部分で使用する例を示します。

## 言語の構造

::: definition def:fol-structure (構造)
$\mathcal{L}$ を言語とします。 $\mathcal{L}$-**構造** $\mathfrak{A}$ は次のもので構成されます。

1. 空ではないセット $A$、$\mathfrak{A}$ の *ユニバース*。
2. $\mathcal{L}$ の各定数シンボル $c$ に対して、要素 $c^{\mathfrak{A}} \in A$。
3. 各 $n$ 項関数シンボル $f$ または $\mathcal{L}$、関数 $f^{\mathfrak{A}} \colon A^n \to A$。
4. 各 $n$ 項関係シンボル $R$ または $\mathcal{L}$、関係 $R^{\mathfrak{A}} \subseteq A^n$。

要素 $c^{\mathfrak{A}}$、関数 $f^{\mathfrak{A}}$、リレーション $R^{\mathfrak{A}}$ は、$\mathfrak{A}$ の $c$、$f$、$R$ の *解釈* です。
:::

::: lean def:fol-structure
:::

ここで、$A^n$ は、$A$ (@def:cartesian-product) の $n$ コピーのデカルト積です。関数$A^n \to A$は@def:functionと同様の関数であり、$R^{\mathfrak{A}} \subseteq A^n$は$n$位とF1(@def:relation)の関係です。構造はフラクトゥール文字 $\mathfrak{A}$、$\mathfrak{B}$、$\mathfrak{N}$ で書き、その宇宙はラテン文字 $A$、$B$、$N$ で書きます。言語が有限の場合、$\mathfrak{A} = (A, c^{\mathfrak{A}}, f^{\mathfrak{A}}, R^{\mathfrak{A}})$ のように構造をタプルとしてリストし、$f^{\mathfrak{A}}$ や $R^{\mathfrak{A}}$ の代わりに通常の関数名や関係名を書くことがよくあります。

定義内の 2 つのルールは選択です。まず、宇宙は空ではありません。各構造には要素があるため、文 $\exists x \, (x = x)$ は各構造で true となり、@lem:fol-prenex-rules はこれを必要とします。次に、$=$ には解釈がありません。等号記号は論理記号であり、各構造において要素の等しいことを意味します。

## 例

::: example ex:fol-structures (構造物)
1. *算術の標準モデル* $\mathfrak{N} = (\mathbb{N}, 0, S, +, \cdot, <)$ は、ユニバース $\mathbb{N}$ を持つ $\mathcal{L}_{\mathrm{ar}}$ 構造であり、$0^{\mathfrak{N}}$ は数値 $0$、$S^{\mathfrak{N}}(n) = n + 1$、および $+$ であり、$\cdot$ と $<$ は通常の意味を持ちます。
2. 言語 $\{0, 1, +, \cdot\}$ の場合、構造 $\mathbb{Z}_5$ は、F1、セクション 6.5、および第 9 章にあるように、$5$ を法とする剰余のユニバース $\{0, 1, 2, 3, 4\}$ を持ち、加算と乗算は $5$ を法とします。構造 $\mathbb{Z}_6$ は、法 $6$ と同じです。
3. 言語 $\{<\}$ の場合、構造体 $(\mathbb{N}, <)$、$(\mathbb{Z}, <)$、$(\mathbb{Q}, <)$、$(\mathbb{R}, <)$、および $(\{0, 1, 2, 3\}, <)$ は、$<$ を通常の順序として解釈します。構造 $(\{1, 2, \dots, 6\}, \mid)$ は、$<$ を関係「分割」として解釈します。
4. 言語 $\{E\}$ の場合、構造は関係 $E^{\mathfrak{G}} \subseteq G^2$ を持つ集合 $G$ です。つまり、$(a, b) \in E^{\mathfrak{G}}$ のときに $a$ から $b$ までのエッジを持つ有向グラフです。 @fig:fol-digraph-structure の構造 $\mathfrak{G}$ には、ユニバース $\{a, b, c, d\}$ とエッジ $(a, b)$、$(b, c)$、$(c, a)$、$(d, a)$ があります。
5. 言語 $\{c, f, R\}$ の場合、@fig:fol-structure-tables の構造 $\mathfrak{A}$ には、$c^{\mathfrak{A}} = 0$ を含むユニバース $\{0, 1, 2, 3\}$、$0 \mapsto 1$、$1 \mapsto 2$、$2 \mapsto 3$、および $3 \mapsto 1$ を含む関数 $f^{\mathfrak{A}}$ があり、
$$
R^{\mathfrak{A}} = \{(0, 1), (0, 3), (1, 2), (2, 2), (2, 3), (3, 1)\} 。
$$
:::

::: figure fig:fol-structure-tables {fig=f2-fol-structure-tables width=0.95}
言語 $\{c, f, R\}$ の構造 $\mathfrak{A}$ (テーブルで指定)。定数 $c^{\mathfrak{A}}$ は 1 つの要素であり、関数 $f^{\mathfrak{A}}$ は 1 行のテーブルです。リレーション $R^{\mathfrak{A}}$ は、$(a, b) \in R^{\mathfrak{A}}$ の場合、行 $a$、列 $b$ に $1$ があるテーブルです。右側の部分は、図と同じデータを描画します。$R^{\mathfrak{A}}$ の場合は矢印、$f^{\mathfrak{A}}$ の場合は破線の矢印です。
:::

::: figure fig:fol-digraph-structure {fig=f2-fol-digraph-structure width=0.7}
ユニバース $\{a, b, c, d\}$ と 4 つのエッジを持つ、言語 $\{E\}$ の構造 $\mathfrak{G}$。 1 つの二項関係記号の構造は有向グラフであり、$\{E\}$ の構造は有向グラフです。
:::

有限構造は有限量のデータです。 $A$ に $n$ 要素がある場合、ユニバース $A$ を持つ $\{c, f, R\}$ の構造は、$c$ に対して $n$ 要素の 1 つ、$f$ に対して $n^n$ 関数の 1 つ、$R$ に対して $2^{n^2}$ リレーションの 1 つを選択します。したがって、そのうちの $n \cdot n^n \cdot 2^{n^2}$ は、$n = 4$ の $67\,108\,864$ です。これらの構造の多くは、要素の名前が異なるだけです。 @sec:fol-isomorphism は同型までカウントします。

## 1 つのセットで多くの構造

構造は単なる宇宙ではありません。セット $\{0, 1, 2, 3\}$ は、順序構造 $(\{0, 1, 2, 3\}, <)$、$\{c, f, R\}$ の構造 $\mathfrak{A}$、および $\{<\}$ の $2^{16}$ 構造を、その各リレーションごとに 1 つずつ保持します。また、同じ言語でもさまざまな種類の構造があり、命令言語 $\{<\}$ には $(\mathbb{Q}, <)$ と $(\{1, \dots, 6\}, \mid)$ があり、それぞれの有向グラフも $E$ の代わりに $<$ と読み込まれます。言語の文はこれらの構造のそれぞれについて語り、@sec:fol-satisfaction はそれぞれの構造の真実を定義します。

言語 $\mathcal{L}'$ の構造は、より小さな言語 $\mathcal{L} \subseteq \mathcal{L}'$ ごとに構造を与えます。$\mathcal{L}$ の世界とシンボルの解釈を保持し、残りは忘れてください。これは、構造を $\mathcal{L}$ に *縮小* したものです。たとえば、$(\mathbb{N}, <)$ は、$\mathfrak{N}$ を $\{<\}$ に縮小したものです。逆に、新しいシンボルの解釈によって構造を拡張できます。第 7 章では、要素ごとに 1 つずつ、新しい定数シンボルによって構造を拡張します。

パッケージexamples/F2/folでは、タイプ`Structure`はユニバース$\{0, 1, \dots, n - 1\}$の有限構造を格納します。サイズは $n$ で、関数および関係シンボルから要素リストの Go 関数にマップされます。定数シンボルは引数のない関数シンボルです。テストでは、この方法で $\mathbb{Z}_5$、構造 $\mathfrak{A}$、グラフ $\mathfrak{G}$、および 4 つの要素の順序を構築します。

::: check chk:fol-structures
1. $\mathfrak{A}$ で、$f^{\mathfrak{A}}(f^{\mathfrak{A}}(c^{\mathfrak{A}}))$ を計算し、要素 $b$ と $(b, 2) \in R^{\mathfrak{A}}$ をリストします。
2. 言語 $\{<\}$ の構造体にはユニバース $\{0, 1, 2\}$ がいくつありますか? $<$ を厳密な合計命令として解釈する人は何人いますか?
3. ユニバース $\varnothing$ を持つ $\{c, f, R\}$ の構造はありますか? 1つの要素で？
:::
