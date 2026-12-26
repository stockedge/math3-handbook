---
title: 定義可能なセット
---

自由変数を含む数式は、要素について何かを示します。固定構造では、それが真であるタプルを選択します。このセクションでは、このようにして生じる集合について検討します。この章では、$\mathcal{L}$ は 1 次言語であり、$\varphi(x_1, \dots, x_n)$ で書かれた数式は $x_1, \dots, x_n$ の間に自由変数を持ちます。

## 定義

::: definition def:dfn-definable (定義可能なセット)
$\mathfrak{A}$ を $\mathcal{L}$ 構造、$n \geq 1$ および $B \subseteq A$ とします。次のような式 $\varphi(x_1, \dots, x_n, y_1, \dots, y_m)$ と要素 $b_1, \dots, b_m \in B$ がある場合、セット $X \subseteq A^n$ は、$B$ のパラメーターを使用して $\mathfrak{A}$ で**定義可能**です
$$
X = \{ (a_1, \dots, a_n) \in A^n : \mathfrak{A} \models \varphi[a_1, \dots, a_n, b_1, \dots, b_m] \} 。
$$
$b_j$ は *パラメータ* です。 $X$ が $m = 0$ に当てはまる場合、セット $X$ は *パラメーターなしで* 定義できます。次に、$X$ を $\varphi(\mathfrak{A})$ と書きます。要素 $a$ は、セット $\{a\}$ の場合に定義できます。
:::

::: lean def:dfn-definable
:::

$A$ 自体のパラメーターを使用して、各有限セットを定義できます。パラメーター $b_1, \dots, b_k$ を含む式 $x = y_1 \vee \dots \vee x = y_k$ は、$\{b_1, \dots, b_k\}$ を定義します。したがって、興味深い問題は、どのセットがパラメーターなしで定義できるか、またはパラメーターがほとんどない場合に定義できるかということです。

定義可能な集合は、接続詞と量化子が表す集合演算の下で閉じられます。 $\varphi$ が $X$ を定義し、$\psi$ が $Y$ を定義する場合、$\neg \varphi$ は $A^n \setminus X$ を定義し、$(\varphi \wedge \psi)$ は $X \cap Y$ を定義し、$(\varphi \vee \psi)$ は $X \cup Y$ を定義します。 $\varphi(x_1, \dots, x_{n + 1})$ が $X \subseteq A^{n + 1}$ を定義する場合、$\exists x_{n + 1} \, \varphi$ は最初の $n$ 座標への $X$ の投影を定義します。

## 例

::: example ex:dfn-n-order (定義可能な自然数の集合とその順序)
$\mathfrak{A} = (\mathbb{N}, <)$ にしましょう。式 $\delta_0(x) = \neg \exists y \, (y < x)$ は $\{0\}$ を定義します。式
$$
\演算子名{succ}(x, y) = (x < y \wedge \neg \exists z \, (x < z \wedge z < y))
$$
ペア $(n, n + 1)$ のセットを定義します。 $\delta_{k + 1}(x) = \exists y \, (\delta_k(y) \wedge \operatorname{succ}(y, x))$にしましょう。 $k$ の帰納法により、$\delta_k$ は $\{k\}$ を定義します。したがって、各数値はパラメーターなしで定義でき、$\mathbb{N}$ の各有限サブセットと 1 の各補数も同様です。

ただし、$\mathbb{N}$ のほとんどのサブセットは定義できません。 $\{<\}$ という言語は可算であるため、@lem:henk-formulas-countable のように可算数の式が存在します。したがって、パラメーターの選択肢は数え切れないほどあるため、パラメーターを使用した場合でも、$\mathbb{N}$ の数え切れないほど多くのサブセットを定義できます。セット $\mathcal{P}(\mathbb{N})$ は数えられません (@cor:card-power-nat-uncountable)。
:::

::: example ex:dfn-z-plus (加算を伴う整数)
$\mathfrak{A} = (\mathbb{Z}, +)$ にしましょう。式 $x + x = x$ は $\{0\}$ を定義します。式 $\exists y \, (x = y + y)$ は偶数のセットを定義します。式 $\exists y \, (x = y + y + y)$ は、合計が $(y + y) + y$ と読み取られ、$3$ の倍数を定義します。
:::

::: example ex:dfn-reals (本当のフィールド)
$\mathfrak{A} = (\mathbb{R}, +, \cdot, 0, 1)$ にしましょう。順序はパラメータなしで定義できます。
$$
x \leq y \quad \text{if and Only if} \quad \mathfrak{A} \models \exists z \, (y = x + z \cdot z) [x, y] ,
$$
$y - x \geq 0$ という数字はまさに正方形であるためです。したがって、実フィールドに関する式では $\leq$ と $<$ を略語として使用することがあります。平面では、閉じた単位円板は $\exists z \, (x \cdot x + y \cdot y + z \cdot z = 1)$ で定義され、放物線は $y = x \cdot x$ で定義され、対角線の下の半平面は $y \leq x$ で定義されます。 @fig:dfn-definable-sets は 3 つのセットを示します。
:::

::: figure fig:dfn-definable-sets {fig=f2-dfn-definable-sets width=0.95}
パラメータなしで実際のフィールドで定義できる $\mathbb{R}^2$ の 3 つのサブセット。左: $\exists z \, (x \cdot x + y \cdot y + z \cdot z = 1)$ によって定義された閉じたユニット ディスク。中央: 放物線 $y = x \cdot x$。右: $\exists z \, (x = y + z \cdot z)$ によって定義された半平面 $y \leq x$。各式では、記号 $+$、$\cdot$、$0$、$1$ のみを使用します。
:::

## 自己同型

集合が定義不可能であることをどのように証明すればよいでしょうか?公式は無限にあり、すべてを試すことはできません。構造はツールを与えます。 $\mathfrak{A}$ の *自己同型* は、@def:fol-isomorphism の意味で、$\mathfrak{A}$ から $\mathfrak{A}$ への同型です。

::: theorem thm:dfn-automorphism (自己同型は定義可能な集合を保持します)
$\pi$ を $\mathfrak{A}$ の自己同型とし、$X \subseteq A^n$ を $B$ (各 $b \in B$ の $\pi(b) = b$) のパラメーターで定義できるものとします。次に、すべての $a_1, \dots, a_n \in A$ について、
$$
(a_1, \dots, a_n) \in X \quad \text{if および if のみ} \quad (\pi(a_1), \dots, \pi(a_n)) \in X 。
$$
したがって、$\pi$ は $X$ を $X$ にマッピングします。
:::

::: proof
$\varphi(x_1, \dots, x_n, y_1, \dots, y_m)$ と $b_1, \dots, b_m \in B$ で $X$ を定義します。 $s$ を $s(x_i) = a_i$ および $s(y_j) = b_j$ との代入とします。 $\mathfrak{A} \models \varphi[\pi \circ s]$ の場合に限り、@thm:fol-isomorphism-invariance、$\mathfrak{A} \models \varphi[s]$ によって。割り当て $\pi \circ s$ は、$x_i$ を $\pi(a_i)$ に送信し、$y_j$ を $\pi(b_j) = b_j$ に送信します。つまり、$(\pi(a_1), \dots, \pi(a_n)) \in X$ のときはちょうど $(a_1, \dots, a_n) \in X$ になります。次に、$\pi(X) \subseteq X$、および各 $c \in X$ は、同じ等価性により $X$ にある $a = \pi^{-1}(c)$ の $\pi(a)$ です。ということで$\pi(X) = X$。
:::

::: lean thm:dfn-automorphism
:::

::: example ex:dfn-n-in-z (整数の中の自然数)
$(\mathbb{Z}, +)$ では、マップ $\pi(x) = -x$ は全単射であり、$\pi(x + y) = -x - y = \pi(x) + \pi(y)$ です。したがって、$\pi$ は自己同型です。 $1 \in \mathbb{N}$ を $-1 \notin \mathbb{N}$ にマッピングします。 @thm:dfn-automorphism では、パラメータなしで $(\mathbb{Z}, +)$ に $\mathbb{N}$ を定義することはできません。 @fig:dfn-automorphism に地図が表示されます。同様に、$(\mathbb{Z}, +)$ には $0$ 以外の要素は定義できません。
:::

::: figure fig:dfn-automorphism {fig=f2-dfn-automorphism width=0.9}
$(\mathbb{Z}, +)$ の自己同型 $x \mapsto -x$。 $0$ を固定したまま、$n$ を $-n$ と交換します。塗りつぶされた点で描画されたセット $\mathbb{N}$ は、それ自体にマッピングされないため、パラメーターのない式はそれを定義しません。偶数のセットは、$\exists y \, (x = y + y)$ で定義されているため、必然的にそれ自体にマッピングされます。
:::

::: example ex:dfn-q-order (合理性とその順序)
$(\mathbb{Q}, <)$ では、各 $a, b \in \mathbb{Q}$ のマップ $x \mapsto x + (b - a)$ は、$a$ を $b$ に送信する自己同型です。パラメータなしで定義可能なセット $X \subseteq \mathbb{Q}$ には、$a$ が含まれるとすぐに $b$ が含まれます。つまり、$X = \emptyset$または$X = \mathbb{Q}$です。 1 つのパラメータ $c$ を使用すると、$\{c\}$ や $x$ と $x < c$ の間隔など、より多くのセットが表示されます。 @sec:dfn-quantifier-elimination は、$\mathbb{Q}$ の定義可能なすべてのサブセットを検索します。
:::

この方法には限界があります。構造は $(\mathbb{N}, <)$ のように恒等性以外に自己同型を持たない可能性があり、その場合、定理は何も言いません。 $(\mathbb{N}, <)$ では、各数値が定義可能であることがわかりましたが、これによって各サブセットが定義可能になるわけではありません。このような構造には、@sec:dfn-ef-games のゲームと @sec:dfn-quantifier-elimination の量化子の除去など、他のツールが必要です。

::: check chk:dfn-definable
1. $(\mathbb{N}, <)$ で $\{1\}$ を定義する式をパラメーターなしで指定します。
2. $\{0\}$ はパラメータなしで $(\mathbb{Z}, +)$ で定義できますか? $\{1\}$ですか？
3. $\mathfrak{A}$ を、不可算宇宙 $A$ を持つ可算言語の構造体とします。 $A$ の一部の要素がパラメータなしでは定義できないことを示します。
:::
