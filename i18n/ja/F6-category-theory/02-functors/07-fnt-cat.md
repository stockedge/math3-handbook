---
title: カテゴリのカテゴリ
---

関手が構成され、各カテゴリには恒等関手があります。したがって、カテゴリは順番にカテゴリのオブジェクトになります。このセクションでは、ある場所では反変で、別の場所では共変である $\operatorname{Hom}$ などの 2 つの変数の関手も受け取ります。

## 猫

**小カテゴリのカテゴリ** $\mathsf{Cat}$ は、オブジェクトとして小カテゴリを持ち、射としてそれらの間の関子を持ちます。関手の合成は @sec:fnt-functors の合成であり、$\mathcal{C}$ の単位は単位関手 $1_{\mathcal{C}}$ です。 $H(G(F(f)))$ は読み方に依存しないため、構成は連想的です。 $\mathsf{Cat}$ が局所的に小さくなるためには、カテゴリが小さくなければなりません。2 つの小さなカテゴリ間の関手がセットを形成します。

$\mathsf{Cat}$ は大きいため、それ自身のオブジェクトの 1 つではありません。その内部では、同型は関手 $F$ と関手 $G$ であり、$G \circ F$ と $F \circ G$ は恒等関手になります。 @prop:fnt-mat-vect の関手 $\mathrm{Mat}_K \to \mathsf{Vect}_K$ は、有限次元の空間に限定されている場合でも、圏の同型ではありません。第 3 章では、方程式 $G \circ F = 1$ と $F \circ G = 1$ を自然同型写像に置き換えます。

第 1 章の一部の構造は、$\mathsf{Cat}$ の関手です。関手 $F \colon \mathcal{C} \to \mathcal{D}$ は関手 $\mathcal{C}^{\mathrm{op}} \to \mathcal{D}^{\mathrm{op}}$ でもあるため、反対のカテゴリでは関手 $\mathsf{Cat} \to \mathsf{Cat}$ が得られます。ルール $\mathcal{C} \mapsto \operatorname{ob} \mathcal{C}$ は忘却関手 $\mathsf{Cat} \to \mathsf{Set}$ です。ルール $M \mapsto \mathsf{B}M$ は関手 $\mathsf{Mon} \to \mathsf{Cat}$ であり、@ex:fnt-functors のパート 4 では完全に忠実です。

## 2 つの変数の関数

2 つの変数の関手は積カテゴリの関手 $F \colon \mathcal{C} \times \mathcal{D} \to \mathcal{E}$ であり、バイ関手とも呼ばれます。射のペア $(f, g)$ から $F(f, g)$ を送信します。一方の変数を固定すると、もう一方の変数に関手が与えられます。$F(X, -) \colon \mathcal{D} \to \mathcal{E}$ は $g$ を $F(1_X, g)$ に送信します。 The main example is $\operatorname{Hom}$.

::: example ex:fnt-hom-bifunctor (ホム二関関数)
Let $\mathcal{C}$ be locally small.ルール
$$ (X, Y) \mapsto \operatorname{Hom}(X, Y) , \qquad (f, g) \mapsto \bigl(h \mapsto g \circ h \circ f\bigr) $$
関手 $\operatorname{Hom} \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathsf{Set}$ です。ここでは、$f \colon X' \to X$ と $g \colon Y \to Y'$ なので、$g \circ h \circ f$ は $X'$ から $Y'$ になります。 $X$ を固定すると @def:fnt-hom-functors のホム関手 $\operatorname{Hom}(X, -)$ が得られ、$Y$ を固定すると $\operatorname{Hom}(-, Y)$ が得られます。
:::

@fig:fnt-hom-bifunctorは前後の構図として$\operatorname{Hom}(f, g)$を描画します。

::: figure fig:fnt-hom-bifunctor {fig=f6-fnt-hom-bifunctor width=0.75}
マップ $\operatorname{Hom}(f, g)$ は、$h \colon X \to Y$ を $g \circ h \circ f \colon X' \to Y'$ に送信します。$f$ は $h$ の前に構成され、$g$ はその後に構成されます。プログラムは、最大 2 つの要素を持つセット間のすべてのマップについて、$\operatorname{Hom} \colon \mathsf{Set}^{\mathrm{op}} \times \mathsf{Set} \to \mathsf{Set}$ の関手の法則をチェックします。
:::

2 つの変数の関手は、1 つの変数の関手の 2 つのファミリーによって固定されます。次の定理は、どの族が関数から由来するかを示します。

::: theorem thm:fnt-bifunctor (2 つの変数の関数)
Let $\mathcal{C}$, $\mathcal{D}$ and $\mathcal{E}$ be categories. $\mathcal{C}$ の各オブジェクト $X$ に対して関手 $L_X \colon \mathcal{D} \to \mathcal{E}$ があり、$\mathcal{D}$ の各オブジェクト $Y$ に対して関手 $M_Y \colon \mathcal{C} \to \mathcal{E}$ があり、$L_X(Y) = M_Y(X)$ があるとします。 Suppose that for all $f \colon X \to X'$ and $g \colon Y \to Y'$
$$ L_{X'}(g) \circ M_Y(f) = M_{Y'}(f) \circ L_X(g) . $$
次に、すべての $X$ および $Y$ に対して、$F(X, -) = L_X$ および $F(-, Y) = M_Y$ を持つ関手 $F \colon \mathcal{C} \times \mathcal{D} \to \mathcal{E}$ が 1 つだけ存在します。 $F(f, g) = L_{X'}(g) \circ M_Y(f)$ によって与えられます。
:::

::: proof
$\mathcal{C} \times \mathcal{D}$、$(f, g) = (f, 1_{Y'}) \circ (1_X, g) = (1_{X'}, g) \circ (f, 1_Y)$で。したがって、指定された制限を持つ関手 $F$ には $F(X, Y) = L_X(Y)$ と $F(f, g) = L_{X'}(g) \circ M_Y(f)$ が必要で、$F$ は一意です。 $F$をこのように定義します。次に、$F(1_X, g) = L_X(g) \circ M_Y(1_X) = L_X(g)$ と $F(f, 1_Y) = L_{X'}(1_Y) \circ M_Y(f) = M_Y(f)$、つまり $F$ には所定の制限があり、$F(1_X, 1_Y) = 1$ になります。 $(f_2, g_2) \circ (f_1, g_1)$、$f_1 \colon X \to X'$、$f_2 \colon X' \to X''$、$g_1 \colon Y \to Y'$、$g_2 \colon Y' \to Y''$の場合、
$$ F(f_2, g_2) \circ F(f_1, g_1) = L_{X''}(g_2) \circ M_{Y'}(f_2) \circ L_{X'}(g_1) \circ M_Y(f_1) . $$
$f_2$ と $g_1$ の仮説は、中央のペアを $L_{X''}(g_1) \circ M_Y(f_2)$ に置き換えます。次に、$L_{X''}$ と $M_Y$ の法則により、$L_{X''}(g_2 \circ g_1) \circ M_Y(f_2 \circ f_1) = F(f_2 \circ f_1, g_2 \circ g_1)$ が得られます。
:::

::: lean thm:fnt-bifunctor
:::

$\operatorname{Hom}$ の場合、仮説は結合性です。後は $g$、前は $f$ と合成することは、どちらの順序でも行うことができます。定理には自然変換の仲間があります。 $F, G \colon \mathcal{C} \times \mathcal{D} \to \mathcal{E}$ を関手とし、$\alpha_{X, Y} \colon F(X, Y) \to G(X, Y)$ を射の族とする。 If $\alpha$ is natural in $X$ for each fixed $Y$, and natural in $Y$ for each fixed $X$, then it is natural as a transformation $F \Rightarrow G$.証明の因数分解により、$(f, g)$ の正方形は、$(1, g)$ の正方形の隣に $(f, 1)$ の正方形として分割されます。したがって、「各変数における自然」と「自然」は同じ意味です。

::: check chk:fnt-cat
1. $\mathsf{2}$ から $\mathsf{2}$ までの関手はいくつありますか? $\mathsf{Cat}$ の同型写像はどれですか?
2. $\mathcal{C} = \mathsf{Set}$ の場合、$f \colon \{0\} \to \{0, 1\}$、$f(0) = 1$、$g = 1_{\mathbb{N}}$、および $h \colon \{0, 1\} \to \mathbb{N}$、$h(x) = x + 5$ の $\operatorname{Hom}(f, g)(h)$ を計算します。
3. 積 $(X, Y) \mapsto X \times Y$ は関手 $\mathsf{Set} \times \mathsf{Set} \to \mathsf{Set}$ ですか?マップのペアにどのような影響を与えるのでしょうか?
:::
