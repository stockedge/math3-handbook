---
title: 同じサイズ
---

ホールに人の数と同じ数の椅子があることを、数を数えずに確認するにはどうすればよいでしょうか?全員に座ってもらいます。各人が椅子を持っていて、空の椅子がない場合、その数は同じになります。要素をペアにして 2 つのセットを比較します。数値は決して使用しません。この組み合わせは、人々の集合から椅子の集合への全単射です。この考え方は、数えることができない無限集合にも当てはまります。

## 同数集合

::: definition def:equinumerous (同数集合)
全単射 $f \colon A \to B$ がある場合、2 つのセット $A$ と $B$ は **等数**、つまり同じサイズになります。 $A \approx B$と書きます。
:::

$A \approx B$ を証明するには、関数 $f \colon A \to B$ を見つけて、それが単射的および全射的であることを証明します。多くの場合、関数 $g \colon B \to A$ を見つけて、$g \circ f = \operatorname{id}_A$ と $f \circ g = \operatorname{id}_B$ を確認する方が簡単です。 $f$ は @thm:bijective-iff-inverse による全単射です。 $A \not\approx B$ を証明するには、$A$ から $B$ への関数が全単射ではないことを証明する必要があります。全単射ではない 1 つの関数は何も証明しません。

::: example ex:card-small-sets (有限の例)
1. 全単射による $\{a, b, c\} \approx \{1, 2, 3\}$、$a \mapsto 1$、$b \mapsto 2$、$c \mapsto 3$。これら 2 つのセットの間には $3 \cdot 2 \cdot 1 = 6$ 全単射があり、1 つで十分です。
2. $\{1, 2, 3\} \not\approx \{1, 2\}$。 $\{1, 2, 3\}$ から $\{1, 2\}$ への関数は、3 つの要素のうち 2 つに同じ値を与えるため、単射的ではありません。 @sec:finite-sets は、この種のステートメントを一般的に証明します。
3. 空関数で$\varnothing \approx \varnothing$、$\{1\}$から$\varnothing$までは関数がないので$\varnothing \not\approx \{1\}$。
:::

::: example ex:card-hilbert-hotel (シンボルの中にあるホテル)
$P = \{1, 2, 3, \dots\}$ を正の整数のセットとする。ヒルベルトのホテルの最初の動きは関数 $s \colon P \to P \setminus \{1\}$、$s(n) = n + 1$ です。 $n + 1 = n' + 1$ は $n = n'$ を与えるため、これは単射的です。各 $m \geq 2$ は $m - 1 \in P$ の $s(m - 1)$ であるため、これは全射的です。つまり$P \approx P \setminus \{1\}$。セット $P$ は、要素が 1 つ欠けているそれ自体の一部と同じサイズを持ちます。
:::

::: example ex:card-even-numbers (偶数)
$E = \{0, 2, 4, \dots\}$ を偶数の自然数の集合とする。関数 $d \colon \mathbb{N} \to E$、$d(n) = 2n$ は全単射です。その逆関数は $m \mapsto m / 2$ で、$E$ を $\mathbb{N}$ に送信します。つまり、$\mathbb{N} \approx E$ ですが、$E$ はすべての奇数を見逃します。
:::

::: example ex:card-integers (整数)
整数を $0, 1, -1, 2, -2, 3, -3, \dots$ の順序でリストします。リスト内の各整数の位置により、関数 $z \colon \mathbb{N} \to \mathbb{Z}$ が得られます。
$$ z(n) = \begin{cases} n/2 & \text{if } n \text{ is even}, \\ -(n + 1)/2 & \text{if } n \text{ is odd}. \end{cases} $$
つまり、$z(0) = 0$、$z(1) = -1$、$z(2) = 1$、$z(3) = -2$、$z(4) = 2$。偶数は整数 $\geq 0$ に入り、奇数は負の整数になります。 2 つの部分のそれぞれで、$z$ は逆関数を伴う線形関数です。$k \geq 0$ の場合は $k \mapsto 2k$、$k < 0$ の場合は $k \mapsto -2k - 1$ です。これらを組み合わせると、$z$ の逆数が得られるため、$z$ は全単射であり、$\mathbb{N} \approx \mathbb{Z}$ になります。
:::

各例では、無限セットはそれ自体の適切なサブセットと同じサイズを持ちます。 @sec:finite-sets が証明しているように、これは有限集合では起こり得ず、これがこの主題の最初の驚きです。

## インターバルとライン

実数のセット間の全単射は区間の長さを変えることができ、境界のある区間を線全体に伸ばすことさえできます。

::: example ex:card-intervals (2つのインターバル)
$a < b$ と $c < d$ を実数とする。関数 $f(x) = c + \frac{d - c}{b - a}(x - a)$ は、$f(a) = c$ と $f(b) = d$ の一次関数です。それは増加しており、$(a, b)$ を $(c, d)$ に送信し、その逆は $y \mapsto a + \frac{b - a}{d - c}(y - c)$ です。したがって、2 つの開いた区間は等数になります。たとえば、$x \mapsto 2x - 1$ の $(0, 1) \approx (-1, 1)$、$x \mapsto 100x$ の $(0, 1) \approx (0, 100)$ などです。
:::

::: example ex:card-interval-line (間隔とライン)
関数 $k \colon \mathbb{R} \to (-1, 1)$、$k(t) = \frac{t}{1 + \lvert t \rvert}$ は全単射です。まず、$\lvert k(t) \rvert = \frac{\lvert t \rvert}{1 + \lvert t \rvert} < 1$ なので、$k(t)$ は $(-1, 1)$ の中にあります。次に、$\lvert s \rvert < 1$ 以降に定義された $h \colon (-1, 1) \to \mathbb{R}$、$h(s) = \frac{s}{1 - \lvert s \rvert}$ とします。 $1 - \lvert k(t) \rvert = \frac{1}{1 + \lvert t \rvert}$ なので、次のようになります。
$$ h(k(t)) = \frac{t}{1 + \lvert t \rvert} \cdot (1 + \lvert t \rvert) = t . $$
同じように$1 + \lvert h(s) \rvert = \frac{1}{1 - \lvert s \rvert}$なので、$k(h(s)) = s$。したがって、$h$ は $k$ および $\mathbb{R} \approx (-1, 1)$ の逆になります。 @ex:card-intervals の場合、ライン $\mathbb{R}$ は各空き間隔と同じサイズになります。
:::

@fig:interval-to-line は、$(-1, 1)$ から $\mathbb{R}$ への異なる全単射の画像を提供します。区間を半円に曲げて、円の中心から直線上に投影します。間隔の終わりに近い点は、ラインに沿って遠くに出ます。

::: figure fig:interval-to-line {fig=f1-interval-to-line width=0.8}
射影による $(-1, 1)$ から $\mathbb{R}$ への全単射。区間の点 $s$ は、中心 $C = (0, 1)$ 、半径 1 の下半円の点 $P$ まで下がります。$C$ から $P$ までの光線は、$s / \sqrt{1 - s^2}$ でラインと交わります。線の各点は 1 回だけヒットします。
:::

## 同じ大きさというのは同値関係です

::: proposition prop:card-equinumerous-equivalence (同数とは同値関係です)
すべてのセット $A$、$B$、および $C$:

1. $A \approx A$;
2. $A \approx B$の場合は$B \approx A$。
3. $A \approx B$ と $B \approx C$ の場合は、$A \approx C$。
:::

::: proof
1. 恒等関数 $\operatorname{id}_A$ は、$A$ から $A$ への全単射です。
2. $f \colon A \to B$ を全単射とします。 @thm:bijective-iff-inverse によって、逆 $f^{-1} \colon B \to A$ が得られ、$f$ がその逆であるため、$f^{-1}$ は全単射になります。
3. $f \colon A \to B$ と $g \colon B \to C$ を全単射とする。次に、$g \circ f \colon A \to C$ は @cor:fun-comp-bijective による全単射です。
:::

::: lean prop:card-equinumerous-equivalence
:::

この命題は、$\approx$ が同値関係 (@def:equivalence-relation) の 3 つの性質を持つことを示しています。違いが 1 つあります。すべてのセット (@thm:russell) のセットは存在しないため、$\approx$ は特定の 1 つのセット上のリレーションではありません。実際には、この命題により、段階的に全単射を構築できます。 @ex:card-intervals と @ex:card-interval-line では、複合 $t \mapsto h(2t - 1)$ によって $(0, 1) \approx (-1, 1)$ と $(-1, 1) \approx \mathbb{R}$、つまり $(0, 1) \approx \mathbb{R}$ が見つかりました。

::: pitfall pit:card-one-map
$A \not\approx B$ を証明するには、$A$ から $B$ までの全単射ではない関数を 1 つ見つけるだけでは十分ではありません。 $\mathbb{N}$ から $\mathbb{N}$ への関数 $n \mapsto n + 1$ は単射であって全射ではなく、恒等式により $\mathbb{N} \approx \mathbb{N}$ になります。全単射が存在しないことを証明する必要があり、その証明には、@thm:no-injection-succ や @thm:cantor-diagonal のように、すべての関数に関する引数が必要です。
:::

::: pitfall pit:card-proper-subset
有限セットの場合、適切なサブセットの要素は少なくなります。無限セットの場合、このルールは失敗します。$E \subsetneq \mathbb{N}$ ですが、@ex:card-even-numbers の $E \approx \mathbb{N}$ です。無限集合に関する証明では、「部分が全体よりも小さい」を使用してはなりません。
:::

::: check chk:card-same-size
1. $\{1, 2, 3, \dots\}$ から $\mathbb{N}$ への全単射を行います。
2. $(0, 1)$ から $(3, 7)$ への全単射とその逆を与えます。
3. @ex:card-interval-line の関数として $k(3)$ と $h(-\frac12)$ を計算します。
:::
