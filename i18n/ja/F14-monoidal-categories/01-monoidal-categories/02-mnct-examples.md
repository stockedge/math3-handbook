---
title: 定義とその例
---

F6 での定義を思い出し、11 の例を見てみましょう。そのうちの 3 つは、バイモジュール、表現、および段階的空間です。

## 定義

モノイダル圏 (@def:mcc-monoidal) は、関手 $\otimes \colon \mathcal{C} \times \mathcal{C} \to \mathcal{C}$、単位オブジェクト $I$ および自然同型を持つ圏 $\mathcal{C}$ です。
$$ \alpha_{A, B, C} \colon (A \otimes B) \otimes C \to A \otimes (B \otimes C) , \qquad \lambda_A \colon I \otimes A \to A , \qquad \rho_A \colon A \otimes I \to A . $$
アソシエーター $\alpha$ とユニット マップ $\lambda$ および $\rho$ は 2 つの方程式を満たします。五角形 @eq:mcc-pentagon は、$((A \otimes B) \otimes C) \otimes D$ から $A \otimes (B \otimes (C \otimes D))$ までの 2 つのルートを比較します。三角形 @eq:mcc-triangle は次のように述べています。
$$ (1_A \otimes \lambda_B) \circ \alpha_{A, I, B} = \rho_A \otimes 1_B . $$

$A$ の識別には $1_A$ と書き、オブジェクトが明確な場合は $1$ と書きます。リスト全体 $(\mathcal{C}, \otimes, I, \alpha, \lambda, \rho)$ に対して $\mathcal{C}$ と書くことがよくあります。 $\otimes$ が関手であるということは、$1_A \otimes 1_B = 1_{A \otimes B}$ と
$$ (f' \circ f) \otimes (g' \circ g) = (f' \otimes g') \circ (f \otimes g) . $$ {#eq:mnct-interchange}
これが*為替法*です。 2 か所に ID がある場合、$f \otimes g = (f \otimes 1) \circ (1 \otimes g) = (1 \otimes g) \circ (f \otimes 1)$ になります。

## 11の例

表には最初の 10 があり、空間またはグループを生成する要素のマップが示されています。

|圏 |製品 |単位 | $\alpha$ | $\lambda$ および $\rho$ |
| --- | --- | --- | --- | --- |
|セット | $X \times Y$ | $\{\ast\}$ | | $(\ast, x) \mapsto x$、$(x, \ast) \mapsto x$ |
|セット | $X + Y$ | $\varnothing$ |ラベルを移動します。@ex:mnct-union | を参照してください。ラベルを削除します |
| $K$-スペース | $V \otimes W$ | | | $c \otimes v \mapsto cv$、$v \otimes c \mapsto cv$ |
| $R$ モジュール、$R$ 可換 | | |同じ |同じ |
| $(R, R)$-bimodules | $M \otimes_R N$ | |同じ | $r \otimes m \mapsto rm$、$m \otimes r \mapsto mr$ |
|関手$F \circ G$ | |アイデンティティ |アイデンティティ |
| $G$の表現 | $V \otimes W$ | | $K$スペースについては | $K$スペースについては |
| $G$ グレード空間 | $V \otimes W$ | $K$ 度 $1$ | $K$スペースについては | $K$スペースについては |
|行列 | $m \cdot n$ | $1$ |アイデンティティ |アイデンティティ |
|関係 | $X \times Y$ | $\{\ast\}$ |セットの $\alpha$ のグラフ | $\lambda$、$\rho$のセットのグラフ |

11番目は小さいです。各モノイド $M$ は、そのオブジェクトが $M$ の積を持つ $M$ の要素であり、射が恒等式のみであるモノイダル圏です。 $\alpha$、$\lambda$、$\rho$ が単位となるモノイド範疇を厳密と呼びます。

F6 は、セット、スペース、関手、行列 (@sec:mcc-monoidal) を含む行をチェックします。他の人たちも見てみましょう。

::: example ex:mnct-union (素結合の単位マップ)
$X + Y$ を、$(0, x)$ と $x \in X$ および $(1, y)$ と $y \in Y$ のペアのセットとする。アソシエータ $(X + Y) + Z \to X + (Y + Z)$ は、
$$ (0, (0, x)) \mapsto (0, x) , \qquad (0, (1, y)) \mapsto (1, (0, y)) , \qquad (1, z) \mapsto (1, (1, z)) . $$
単位は空集合です。セット $\varnothing + X$ には、要素 $(1, x)$ のみと $\lambda_X(1, x) = x$ が含まれます。セット $X + \varnothing$ には要素 $(0, x)$ および $\rho_X(0, x) = x$ があります。三角形の場合は、$(X + \varnothing) + Y$ の要素に従います。 $\alpha$、次に $1_X + \lambda_Y$ の下で、
$$ (0, (0, x)) \mapsto (0, x) \mapsto (0, x) , \qquad (1, y) \mapsto (1, (1, y)) \mapsto (1, y) , $$
および $\rho_X + 1_Y$ は同じ値です。五角形では、両方のルートが 4 つのセットのうちの 1 つの要素を、$X + (Y + (Z + T))$ のラベルを持つ同じ要素に送信します。
:::

*バイモジュール。* $R$ をリングとします。 $(R, R)$ バイモジュール $M$ および $N$ の場合、グループ $M \otimes_R N$ は $r(m \otimes n)s = rm \otimes ns$ (@prop:tnsm-bimodule) を持つバイモジュールです。アソシエータを定義するには、$p \in P$ を修正します。マップ $(m, n) \mapsto m \otimes (n \otimes p)$ は、$m$ と $n$ で加算され、$(mr, n)$ と $(m, rn)$ を同じ要素に送信します。したがって、準同型 $M \otimes_R N \to M \otimes_R (N \otimes_R P)$ (@thm:tnsm-universal) が得られます。 $p$ では加算的であり、$nr \otimes p = n \otimes rp$ 以降、$(t r, p)$ と $(t, rp)$ を $t = m \otimes n$ の同じ要素に取り込みます。同じ定理により、$(M \otimes_R N) \otimes_R P$ で $\alpha$ が得られます。逆も同様に構築されます。 $r$ は $m$ に対してのみ動作し、$s$ は $p$ に対してのみ動作するため、マップ $\alpha$ はバイモジュールの 1 つです。それは自然なことです。$M$、$N$、および $P$ 上の射 $f$、$g$、および $h$ の場合、二乗の両方向に $(m \otimes n) \otimes p$ が $f(m) \otimes (g(n) \otimes h(p))$ に送信されます。 $(m \otimes r) \otimes n$ などの要素の五角形と三角形をチェックするだけで十分で、そこには三角形が $m \otimes rn = mr \otimes n$ と表示されます。可換リング $R$ の場合、各 $R$ モジュールは $mr = rm$ を持つバイモジュールであるため、これは $R$ モジュールの行もカバーします。

*関係* カテゴリ $\mathsf{Rel}$ はオブジェクトとして集合を持ち、射 $X \to Y$ は部分集合 $S \subseteq X \times Y$ です。 $S \subseteq X \times Y$ と $T \subseteq Y \times Z$ の複合は、一部の $y$ が $(x, y) \in S$ と $(y, z) \in T$ を持つペア $(x, z)$ のセットです。マップはグラフを介した関係です。 $S \subseteq X \times Y$ および $S' \subseteq X' \times Y'$ の場合、$S \otimes S'$ を $((x, x'), (y, y'))$ と $(x, y) \in S$ および $(x', y') \in S'$ のペアのセットとします。 2 つの中間要素 $y$ および $y'$ は 1 つの中間要素 $(y, y')$ と同じであるため、交換則が成り立ちます。セットの $\alpha$、$\lambda$、および $\rho$ のグラフは、正方形の両方向で同じエントリを比較するため、すべての関係にとって自然です。五角形と三角形は地図のグラフ間の方程式であり、そこでは成立します。

## 表現

A8 の表現を思い出しますが、グループを無限にすることができます。

::: definition def:mnct-rep (表現のカテゴリー)
$G$ をグループ、$K$ をフィールドとします。カテゴリ $\operatorname{Rep}_K(G)$ は、オブジェクトとして $K$ 上の $G$ の有限次元表現を持ちます。射 $f \colon V \to W$ は、すべての $g \in G$ および $v \in V$ に対する $f(gv) = g f(v)$ の線形写像です。積 $V \otimes W$ は、次の空間のテンソル積です。
$$ g(v \otimes w) = gv \otimes gw , $$
ユニット オブジェクトは、すべての $g \in G$ および $c \in K$ に対して $gc = c$ を持つ $K$ です。 $\alpha$、$\lambda$、$\rho$ のマップはベクトル空間のマップです。
:::

$f$ と $f'$ が射である場合、$(f \otimes f')(gv \otimes gw) = g f(v) \otimes g f'(w)$ なので、$f \otimes f'$ は 1 になります。マップ $\alpha$、$\lambda$、および $\rho$ は、$G$ と交換する必要があります。 $\alpha$ の場合は両方の方法で $gu \otimes (gv \otimes gw)$ を与えます。 $\lambda$には$\lambda(gc \otimes gv) = c \cdot gv = g(cv)$があります。五角形と三角形が成り立つのは、それらがベクトル空間で成り立つからです。この議論は、オブジェクトに構造を追加するたびに機能します。つまり、マップが構造を尊重する場合、方程式は無料で得られます。

## Graded spaces

::: definition def:mnct-graded (Graded vector spaces)
$G$ を中立要素 $1$ を持つグループとする。 $G$ 等級ベクトル空間は、$V = \bigoplus_{a \in G} V_a$ のように、各 $a \in G$ に 1 つずつ、部分空間 $V_a$ を持つベクトル空間 $V$ です。 $V_a$ の要素の次数は $a$ です。射 $f \colon V \to W$ は、すべての $a$ に対して $f(V_a) \subseteq W_a$ を持つ線形写像です。このカテゴリは$\mathsf{Vect}_K(G)$です。 It is monoidal with
$$ (V \otimes W)_c = \bigoplus_{ab = c} V_a \otimes W_b , $$
$(a, b)$ と $ab = c$、次数 $1$ のユニット オブジェクト $K$、およびベクトル空間のマップ $\alpha$、$\lambda$、および $\rho$ を含むすべてのペアの合計。
:::

次数 $a$、$b$、および $c$ の $u$、$v$、および $w$ の場合、ベクトル $(u \otimes v) \otimes w$ と $u \otimes (v \otimes w)$ は次数 $(ab)c$ と $a(bc)$ を持ち、これらは等しいです。したがって、$G$ の積は結合的であるため、$\alpha$ は射です。

$K_a$ を次数 $a$ のフィールド $K$ とし、他のすべての次数では $0$ とします。マップ $c \otimes d \mapsto cd$ は同型 $K_a \otimes K_b \to K_{ab}$ です。したがって、オブジェクト $K_a$ はグループの要素として乗算されます。それぞれの段階的な空間は、そのようなオブジェクトの直接和です。

::: example ex:mnct-basis (2 つの項を持つベクトルのアソシエーター)
$U$、$V$、$W$ のベースが $e_1, e_2$、$f_1, f_2$、$g_1, g_2$ であるとします。アソシエータは基底ベクトル $(e_i \otimes f_j) \otimes g_k$ を $e_i \otimes (f_j \otimes g_k)$ に送信します。 By linearity
$$ (e_1 \otimes f_2 + 2 e_2 \otimes f_1) \otimes g_1 \mapsto e_1 \otimes (f_2 \otimes g_1) + 2 e_2 \otimes (f_1 \otimes g_1) . $$
左側の最初の因子は $u \otimes v$ の形式ではないため、括弧を移動する前にベクトルを合計として書き込みます。ここで、$x$ を 4 番目の空間のベクトルとする。五角形の短いルートは、$((e_1 \otimes f_2) \otimes g_1) \otimes x$ を $(e_1 \otimes f_2) \otimes (g_1 \otimes x)$ に送信し、次に $e_1 \otimes (f_2 \otimes (g_1 \otimes x))$ に送信します。長いルートは $(e_1 \otimes (f_2 \otimes g_1)) \otimes x$ と $e_1 \otimes ((f_2 \otimes g_1) \otimes x)$ を訪れ、同じベクトルで終わります。
:::

@fig:mnct-examples は例を地図上に置きます。どの意味で関手が積を尊重するかは、@sec:mnct-functors の問題です。

::: figure fig:mnct-examples {fig=f14-mnct-examples width=0.95}
8 つの例とそれらの間の関手。実線の矢印は積を同型に保ちます。破線の矢印には、$U(V) \times U(W)$ から $U(V \otimes W)$ までのマップ $(v, w) \mapsto v \otimes w$ のみがあります。集合から空間への関手は、この集合を基底として空間に集合を送り、関係への関手はマップをそのグラフに送ります。バイモジュール $M$ は、左の $R$ モジュールから関手 $M \otimes_R -$ を自分自身に与えます。
:::

## 線形モノイダル範疇

多くの例では、射を追加し、フィールドからの数値を乗算することができます。

::: definition def:mnct-linear (Linear monoidal category)
$K$ をフィールドとします。各セット $\operatorname{Hom}(A, B)$ が $K$ 上のベクトル空間であり、合成が双線形である場合、カテゴリは $K$ 線形です。 $K$ 上の **線形モノイダル圏** は、$K$ 線形であり、$\otimes$ が射法上で双線形であるモノイダル圏 $\mathcal{C}$ です。
$$ (cf + f') \otimes g = c (f \otimes g) + f' \otimes g , \qquad f \otimes (cg + g') = c (f \otimes g) + f \otimes g' $$
すべての $c \in K$ とすべての射 $f, f' \colon A \to B$ および $g, g' \colon C \to D$ に対して。
:::

ベクトル空間、表現、段階的空間、行列は線形モノイド カテゴリです。 $K$ 線形カテゴリは前加法 (@def:abc-preadditive) です。 $\otimes$ の条件は 2 番目の条件です。積 $V \oplus W$ を持つ複素ベクトル空間は、モノイドおよび $\mathbb{C}$ 線形圏を形成しますが、$g \neq 0$ の場合は $2f \oplus g \neq 2 (f \oplus g)$ になります。

::: check chk:mnct-examples
1. $\mathsf{Rel}$ の単位は $I = \{\ast\}$ です。射 $I \to I$ をリストし、それらを合成します。
2. $G = \mathbb{Z}/2$ とし、$V$ に $0$ 度の寸法 $2$ と、$1$ 度の寸法 $1$ を持たせます。 $V \otimes V$ の 2 つの部分の寸法を求めます。
3. $V$ を、寸法 $1$ の $\operatorname{Rep}_K(G)$ 内の $G$ の表現とします。次に、準同型 $\chi \colon G \to K^\times$ の場合は $gv = \chi(g) v$ です。 $W$ の次元が $1$ で、準同型が $\psi$ である場合、$V \otimes W$ に属する準同型はどれですか?
:::
