---
title: カテゴリの同型性
---

同一性という厳密な概念が最初にあります。第 1 章の同型の概念を $\mathsf{Cat}$ に適用したものです。

## 定義

::: definition def:eqv-isomorphism (カテゴリの同型性)
関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、関手 $G \colon \mathcal{D} \to \mathcal{C}$ と $G \circ F = 1_{\mathcal{C}}$ および $F \circ G = 1_{\mathcal{D}}$ がある場合の**圏の同型**です。すると、$\mathcal{C}$ と $\mathcal{D}$ は同型なので、$\mathcal{C} \cong \mathcal{D}$ と書きます。
:::

::: lean def:eqv-isomorphism
:::

この定義は、$\mathsf{Ab}$ などの大きなカテゴリにも意味がありますが、$\mathsf{Cat}$ は小さなカテゴリのみを保持します。方程式は関手の方程式です。各オブジェクトの $G(F(X)) = X$ と各射の $G(F(f)) = f$ です。

::: proposition prop:eqv-iso-bijective (同型写像は全単射です)
関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、オブジェクトの全単射で完全に忠実な場合、圏の同型写像です。
:::

::: proof
$G$ が逆の場合、$G$ はオブジェクト上の $F$ の逆マップであり、$f \mapsto F(f)$ は各ホームセットに逆 $g \mapsto G(g)$ を持ちます。逆に、$F$ をオブジェクトの全単射とし、完全に忠実なものとします。 $G$ をオブジェクトの逆マップとします。 $\mathcal{D}$ の $g \colon Y \to Y'$ の場合、$G(g)$ を $F(f) = g$ との 1 つの射 $f \colon G(Y) \to G(Y')$ とします。そうすると$F(G(g' \circ g)) = g' \circ g = F(G(g') \circ G(g))$、$F$が忠実なので$G(g' \circ g) = G(g') \circ G(g)$になります。同じく$G(1_Y) = 1_{G(Y)}$。したがって、$G$ は関手であり、両方の複合体は構造上恒等体です。
:::

::: lean prop:eqv-iso-bijective
:::

## 例

::: proposition prop:eqv-ab-zmod (アーベル群は Z 加群です)
カテゴリ $\mathsf{Ab}$ と $\mathsf{Mod}_{\mathbb{Z}}$ は同形です。
:::

::: proof
アーベル群 $A$ は、正確に 1 つのスカラー乗算の $\mathbb{Z}$ モジュールです。つまり、$n > 0$、$0 a = 0$、および $(-n) a = -(n a)$ の $n$ 項を含む $n a = a + \dots + a$ です。実際、モジュールの公理は $1 a = a$ と $(m + n) a = m a + n a$ を強制法し、これらは帰納法によってすべての $n$ に対して $n a$ を修正します。逆に、この乗算は公理を満たします。たとえば、$A$ は可換であるため、$n(a + b) = n a + n b$ が成り立ちます。したがって、$A$ をこのモジュールに送信するルールは、忘却マップを逆にした、アーベル群から $\mathbb{Z}$ モジュールへの全単射です。群 $f$ の準同型は、$n$ での帰納法により $f(n a) = n f(a)$ を満たすため、$\mathbb{Z}$ 線形です。 $\mathbb{Z}$ 線形写像は準同型写像です。したがって、ホムセットは等しく、@prop:eqv-iso-bijective が適用されます。
:::

::: lean prop:eqv-ab-zmod
:::

::: example ex:eqv-isomorphisms (カテゴリのさらなる同型性)
1. *アクション。* グループ $G$ の場合、関手 カテゴリ $[\mathsf{B}G, \mathsf{Set}]$ は、$G$ セットおよび同変マップのカテゴリと同型です。関手はアクション (@prop:fnt-actions) であり、自然変換は等変マップ (@ex:fnt-functor-categories) です。どちらのパッセージも全単射であり、合成が保持されます。
2. *注文* $P$ と $Q$ をポーズセットとします。それらのカテゴリ間の関手は単調マップです。それは順序同型、つまり $f$ と $x \le y \iff f(x) \le f(y)$ の全単射であるとき、まさにカテゴリの同型です。条件 $\iff$ は完全に忠実です。射 $f(x) \to f(y)$ は、$x \to y$ が存在する場合にのみ存在します。
3. *反対。* すべてのカテゴリで、$(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}} = \mathcal{C}$: 矢印を 2 回反転すると、同じオブジェクト、射、ソース、ターゲット、および複合が得られます。ここで同型は恒等性です。
4. *離散空間。* 離散空間上の $\mathsf{Top}$ の完全なサブカテゴリは、$\mathsf{Set}$ と同型です。セットには離散トポロジが 1 つだけあり、離散空間間のすべてのマップは連続的です。
:::

## 同型写像でできないこと

カテゴリの同型は、オブジェクトの全単射です。したがって、オブジェクトをカウントし、同形オブジェクトの各クラスのオブジェクトをカウントします。 2 つの同形オブジェクト $X \ne X'$ は、2 つの同形オブジェクト $F(X) \ne F(X')$ に移動します。

::: proposition prop:eqv-mat-not-iso (Matrices and spaces are not isomorphic) {lean="none: this library has only the first two steps of the proof, not the claim that the two categories are not isomorphic"}
カテゴリ $\mathrm{Mat}_K$ と $\mathsf{FinVect}_K$ は同型ではありません。
:::

::: proof
$\mathrm{Mat}_K$ では、可逆行列は正方行列であるため、2 つの同型オブジェクトは等しいです。 $\mathsf{FinVect}_K$ では、空間 $K$ と $\{(x, x) : x \in K\} \subseteq K^2$ は異なり、同型です。カテゴリ $F \colon \mathsf{FinVect}_K \to \mathrm{Mat}_K$ の同型は、それらを @prop:fnt-preserves-iso と同型である $\mathrm{Mat}_K$ の 2 つの異なるオブジェクトに送信します。それは不可能です。
:::

同じ引数は、$\mathsf{FinSet}$ がセット $\{0, \dots, n - 1\}$ 上の完全なサブカテゴリと同型ではないことを示しています。どちらの場合も、違いはコピーの問題です。1 つのカテゴリはオブジェクトの同型コピーを多数保持し、もう 1 つのカテゴリは 1 つを保持します。次のセクションでは、この違いを無視した同一性の概念を示します。

::: check chk:eqv-isomorphism
1. 圏の恒等関手は圏の同型ですか?カテゴリの 2 つの同型の合成は同型ですか?
2. $P$ を $0 < 1$ を持つポセット $\{0, 1\}$ とし、$Q$ を $1 < 0$ を持つポセット $\{0, 1\}$ とします。それらのカテゴリは同型ですか?
3. $\mathsf{Grp}$ に $\mathsf{Ab}$ を含めることは、完全に忠実であるにもかかわらず、カテゴリの同型ではないのはなぜですか?
:::
