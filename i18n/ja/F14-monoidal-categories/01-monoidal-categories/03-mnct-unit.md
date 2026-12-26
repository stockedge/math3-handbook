---
title: The unit
---

ベクトル空間の場合、$\lambda_K$ と $\rho_K$ は両方ともマップ $K \otimes K \to K$、$c \otimes d \mapsto cd$ です。セットの場合、$(1 \times A) \times B$ から $A \times B$ までの 2 つの方法があります。ポイントを一度に削除するか、最初に括弧を移動します。
$$ ((\ast, a), b) \mapsto (a, b) , \qquad ((\ast, a), b) \mapsto (\ast, (a, b)) \mapsto (a, b) . $$
The results agree.モノイダル圏の定義には、どちらの事実についても公理がありません。何かを追加する必要がありますか、それとも続きますか?

## The unit forgets nothing

方程式を証明するには、それに $I$ を掛けて、最後にこの係数を削除します。

::: lemma lem:mnct-cancel (Cancellation of the unit)
$f, g \colon A \to B$ をモノイダル圏の射とする。

1. $1_I \otimes f = 1_I \otimes g$の場合は$f = g$。
2. $f \otimes 1_I = g \otimes 1_I$の場合は$f = g$。

したがって、関手 $I \otimes -$ と $- \otimes I$ は忠実です。
:::

::: proof
$\lambda$ の自然性は $f \circ \lambda_A = \lambda_B \circ (1_I \otimes f)$ となります。 $\lambda_A$は同型なので、$f = \lambda_B \circ (1_I \otimes f) \circ \lambda_A^{-1}$。したがって、$1_I \otimes f$ は $f$ を決定します。パート 2 では、同様に $\rho$ を使用します。
:::

$I$ の代わりにオブジェクト $X$ がある場合、これは false です。 $K$ スペースのカテゴリでは、$X = 0$ を使用します。次に、すべての $f$ に対して $1_X \otimes f = 0$。

## Kelly's theorem

::: theorem thm:mnct-kelly (単位に関するケリーの定理)
$A$ と $B$ をモノイダル圏のオブジェクトとする。それから
$$ \lambda_{A \otimes B} \circ \alpha_{I, A, B} = \lambda_A \otimes 1_B , $$ {#eq:mnct-ケリー-左}
$$ \rho_{A \otimes B} = (1_A \otimes \rho_B) \circ \alpha_{A, B, I} , $$ {#eq:mnct-ケリー-右}
$$ \lambda_I = \rho_I . $$ {#eq:mnct-ケリー-ユニット}
:::

三角形は中央からユニットを 1 つ削除し、@eq:mnct-kelly-left は左端から 1 つ削除します。そこで、ユニットを中央に持ってきます。@fig:mnct-kelly が示すように、左側のもう 1 つのオブジェクト $X$ を乗算し、$X, I, A, B$ に五角形を使用します。次に、$X = I$ を取得してキャンセルします。

::: figure fig:mnct-kelly {fig=f14-mnct-kelly width=0.95}
ケリーの定理の最初の方程式の証明。外側の矢印は、$X$、$I$、$A$、$B$ の五角形を形成し、$X \otimes A$ の場合は $XA$ と書かれます。内部の 2 つのオブジェクトには単位がありません。 「triangle」とマークされた面は三角形の公理によって交換され、「nat」とマークされた面は $\alpha$ の自然性によって交換されます。なので、疑問符の付いた顔も通勤しています。最初の式に適用される $1_X \otimes -$ です。
:::

::: proof
*最初の方程式* $X$ を任意のオブジェクトとします。 $X, I, A, B$の五角形は
$$ (1_X \otimes \alpha_{I, A, B}) \circ \alpha_{X, I \otimes A, B} \circ (\alpha_{X, I, A} \otimes 1_B) = \alpha_{X, I, A \otimes B} \circ \alpha_{X \otimes I, A, B} . $$ {#eq:mnct-ケリー-ペンタゴン}
両面を$1_X \otimes \lambda_{A \otimes B}$で構成します。右側で計算します
$$ \begin{aligned} (1_X \otimes \lambda_{A \otimes B}) \circ \alpha_{X, I, A \otimes B} \circ \alpha_{X \otimes I, A, B} &= (\rho_X \otimes 1_{A \otimes B}) \circ \alpha_{X \otimes I, A, B} \\ &= \alpha_{X, A, B} \circ ((\rho_X \otimes 1_A) \otimes 1_B) \\ &= \alpha_{X, A, B} \circ ((1_X \otimes \lambda_A) \otimes 1_B) \circ (\alpha_{X, I, A} \otimes 1_B) \\ &= (1_X \otimes (\lambda_A \otimes 1_B)) \circ \alpha_{X, I \otimes A, B} \circ (\alpha_{X, I, A} \otimes 1_B) . \end{aligned} $$
最初のステップは、$X$ と $A \otimes B$ の三角形です。 2 番目のステップは、$1_{A \otimes B} = 1_A \otimes 1_B$ を使用した、$\rho_X$、$1_A$、および $1_B$ に対する $\alpha$ の自然性です。 3 番目のステップは、$X$ と $A$ の三角形に $1_B$ を掛けたものです。最後のステップは、$1_X$、$\lambda_A$、および $1_B$ の $\alpha$ の自然性です。

新しい方程式の両辺は、右側の同型写像 $\alpha_{X, I \otimes A, B} \circ (\alpha_{X, I, A} \otimes 1_B)$ で終わります。 We cancel it and get
$$ 1_X \otimes (\lambda_{A \otimes B} \circ \alpha_{I, A, B}) = 1_X \otimes (\lambda_A \otimes 1_B) . $$
これは各 $X$ に当てはまります。 $X = I$ の場合、@lem:mnct-cancel のパート 1 により @eq:mnct-kelly-left が得られます。

*2 番目の方程式* $A, B, I, X$ の五角形は次のとおりです。
$$ (1_A \otimes \alpha_{B, I, X}) \circ \alpha_{A, B \otimes I, X} \circ (\alpha_{A, B, I} \otimes 1_X) = \alpha_{A, B, I \otimes X} \circ \alpha_{A \otimes B, I, X} . $$
両面を$1_A \otimes (1_B \otimes \lambda_X)$で構成します。右辺では、$\alpha$ の自然性と $A \otimes B$ および $X$ の三角形は次のようになります。
$$ \alpha_{A, B, X} \circ (1_{A \otimes B} \otimes \lambda_X) \circ \alpha_{A \otimes B, I, X} = \alpha_{A, B, X} \circ (\rho_{A \otimes B} \otimes 1_X) . $$
左側では、$B$ と $X$ の三角形と、$\alpha$ の自然性が得られます。
$$ (1_A \otimes (\rho_B \otimes 1_X)) \circ \alpha_{A, B \otimes I, X} \circ (\alpha_{A, B, I} \otimes 1_X) = \alpha_{A, B, X} \circ \bigl( ((1_A \otimes \rho_B) \circ \alpha_{A, B, I}) \otimes 1_X \bigr) . $$
左側の $\alpha_{A, B, X}$ をキャンセルし、$X = I$ を取得し、@lem:mnct-cancel のパート 2 を使用します。 @eq:mnct-kelly-rightです。

*3 番目の方程式* 射 $\lambda_I \colon I \otimes I \to I$ に対する $\lambda$ の自然性は $\lambda_I \circ \lambda_{I \otimes I} = \lambda_I \circ (1_I \otimes \lambda_I)$ となります。 $\lambda_I$は同型なので、$\lambda_{I \otimes I} = 1_I \otimes \lambda_I$。次に、@eq:mnct-kelly-left を $A = B = I$ と組み合わせて使用し、次に三角形を使用します。
$$ \lambda_I \otimes 1_I = \lambda_{I \otimes I} \circ \alpha_{I, I, I} = (1_I \otimes \lambda_I) \circ \alpha_{I, I, I} = \rho_I \otimes 1_I . $$
@lem:mnct-cancel、$\lambda_I = \rho_I$ のパート 2 による。
:::

ケリーは 1964 年 [@kelly1964] でこれを示しました。私たちにとって、これは作業の軽減を意味します。新しい例では、五角形と三角形のチェックが必要であり、他には何も必要ありません。

*注意。* 別のオブジェクト $A$ の場合、$\lambda_A$ は $I \otimes A$ で始まり、$\rho_A$ は $A \otimes I$ で始まるため、方程式 $\lambda_A = \rho_A$ は意味を持ちません。

## ユニットは何台ありますか?

モノイドには中立要素が 1 つだけあります。そのうちの 2 つは $e = e e' = e'$ であるためです。モノイダル圏の場合、同じ引数により同型 $I \cong I \otimes I' \cong I'$ が得られます。この種の同型写像はいくつありますか?

::: proposition prop:mnct-unit-unique (ユニットがユニークです)
$\mathcal{C}$ を関手 $\otimes$ とアソシエーター $\alpha$ を持つカテゴリとする。 $(I, \lambda, \rho)$ と $(I', \lambda', \rho')$ の両方によりモノイド カテゴリになるとします。したがって、すべての $A$ に対して、$\lambda'_A \circ (u \otimes 1_A) = \lambda_A$ を持つ射 $u \colon I \to I'$ が 1 つだけ存在します。これは同型写像であり、すべての $A$ に対して $\rho'_A \circ (1_A \otimes u) = \rho_A$ も満たします。
:::

::: proof
*一意性* $A = I$ の場合、条件は $u \otimes 1_I = \lambda_I'^{-1} \circ \lambda_I$ となります。 @lem:mnct-cancel では、そのような $u$ は最大でも 1 つあります。

*存在* $u = \lambda_{I'} \circ \rho_I'^{-1} \colon I \to I \otimes I' \to I'$としましょう。同型写像です。 $u$ の条件は、マップ $(I \otimes I') \otimes A \to A$ の方程式である $\lambda'_A \circ (\lambda_{I'} \otimes 1_A) = \lambda_A \circ (\rho'_I \otimes 1_A)$ と同等です。それ以来保持されています
$$ \begin{aligned} \lambda'_A \circ (\lambda_{I'} \otimes 1_A) &= \lambda'_A \circ \lambda_{I' \otimes A} \circ \alpha_{I, I', A} \\ &= \lambda_A \circ (1_I \otimes \lambda'_A) \circ \alpha_{I, I', A} = \lambda_A \circ (\rho'_I \otimes 1_A) . \end{aligned} $$
ステップは、ユニット $I$ の場合は @eq:mnct-kelly-left、$\lambda'_A$ の場合は $\lambda$ の自然性、ユニット $I'$ の場合は三角形です。

2 番目の条件は、$A \otimes (I \otimes I')$ の $\rho'_A \circ (1_A \otimes \lambda_{I'}) = \rho_A \circ (1_A \otimes \rho'_I)$ と同等です。同型写像$\alpha_{A, I, I'}$で合成します。左辺は$I$の三角形により$\rho'_A \circ (\rho_A \otimes 1_{I'})$となります。ユニット $I'$ の場合、右側は @eq:mnct-kelly-right により $\rho_A \circ \rho'_{A \otimes I}$ になります。これらは、$\rho_A$ に対する $\rho'$ の自然さにより等しいです。
:::

$K \to K$ の同型が多数存在するのと同様に、$I \to I'$ も多数の同型が存在する可能性があります。そのうち 1 つだけが $\lambda$ を尊重します。

::: check chk:mnct-unit
1. @eq:mnct-kelly-left の証明で、$\alpha$ が同型であることはどこで使用されますか?
2. 1 つの要素を持つセット $I' = \{0\}$ の場合、$I = \{\ast\}$ から $I'$ への @prop:mnct-unit-unique のマップ $u$ は何ですか?
3. 通常のマップを $I = K$ とし、$\lambda'(c \otimes v) = 2cv$ および $\rho'(v \otimes c) = 2cv$ を $I' = K$ とし、$K$ の $2 \neq 0$ とします。 $I'$ の三角形を確認し、$u$ を見つけます。
:::
