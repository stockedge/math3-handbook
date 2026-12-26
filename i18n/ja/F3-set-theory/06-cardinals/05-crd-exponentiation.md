---
title: べき乗
---

$\lambda$ 要素のセットから $\kappa$ 要素のセットへの関数は、それぞれ $\kappa$ 値の間で $\lambda$ の選択を行います。有限集合の場合は、$\kappa^\lambda$ のような関数があります。このセクションでは、この方法で任意の 2 つの基数の累乗を定義し、法則を証明し、$\mathbb{R}$ のサイズを計算します。

## 定義

@prop:zrel-functions-set では、$B$ から $A$ までの機能がセットになっています。第2章は$A^B$と書きました。このセクションでは、$\kappa^\lambda$ が枢機卿にとって自由なままになるように、${}^{B}A$ と書きます。

このセクション以降、第 7 章で証明されている形式で選択公理を使用します。つまり、各セットには適切な順序があります。バイナリ シーケンスの集合 ${}^{\omega}2$ は $\mathbb{R}$ と等価であり、ZF はそれが正しい順序であることを証明しません。したがって、$\kappa = 2$ と $\lambda = \aleph_0$ であっても電力を選択する必要があります。

::: definition def:crd-power (枢機卿の力)
基数 $\kappa$ および $\lambda$ の場合、べき乗は $\kappa^\lambda = |{}^{\lambda}\kappa|$、つまり $\lambda$ から $\kappa$ までの関数セットのサイズです。この演算は**基数べき乗**です。
:::

::: lean def:crd-power
:::

合計と同様に、基数はセットに依存しません。$A \approx \kappa$ と $B \approx \lambda$ の場合は、$|{}^{B}A| = \kappa^\lambda$ になります。全単射 $g \colon A \to \kappa$ と全単射 $h \colon \lambda \to B$ は全単射 $f \mapsto g \circ f \circ h$ を与えます。

有限の $m$ および $n$ の場合、$n$ から $m$ までの関数は、$n$ 値のリストであり、それぞれが $m$ であるため、F1 と同様に、$m^n$ 個の値が存在します。 @fig:crd-exponent-tree は、$3$ から $2$ までの $2^3 = 8$ 関数を描画します。空の関数は $\emptyset$ の 1 つの関数であるため、$\lambda = 0$ の場合は $\kappa^0 = 1$ になります。 $\lambda \ge 1$の場合は$0^\lambda = 0$。

::: figure fig:crd-exponent-tree {fig=f3-crd-exponent-tree width=0.7}
$3$ から $2$ までは二分木の葉として機能します。ツリーは $f(0)$、次に $f(1)$、次に $f(2)$ を選択します。各リーフは、その値の文字列として記述された 1 つの関数です。 $2^3 = 8$の葉があります。
:::

## 冪集合

$A$ のサブセット $S$ は、その特性関数によって固定されます。つまり、$S$ 上の $1$ と、それからの $0$ です。 $S$ からその特性関数へのマップは、$\mathcal{P}(A)$ から ${}^{A}2$ への全単射です。それで

$$
|\数学{P}(A)| = 2^{|A|}。
$$

カントールの定理 @thm:cantor-power-set は、各基数 $\kappa$ に対して $\kappa < 2^\kappa$ となります。したがって、最大の基数は存在せず、べき乗セットによりますます大きな基数が得られます。ハートグスの定理により、次の基数 $\kappa^+$ と $\kappa^+ \le 2^\kappa$ が $2^\kappa > \kappa$ として与えられます。

::: pitfall
順序数として、$2^\omega = \omega$、第 5 章により。基数として、$2^{\aleph_0} > \aleph_0$、カントールの定理により。順序数 $2^\omega$ は、有限個を除くすべての箇所で $0$ である $\omega$ から $2$ までの関数をカウントします。枢機卿の力はすべての機能を考慮します。
:::

## 法律

::: proposition prop:crd-power-laws (権力の法則)
すべての枢機卿 $\kappa$、$\lambda$、および $\mu$:

1. $\kappa^{\lambda + \mu} = \kappa^\lambda \cdot \kappa^\mu$;
2. $(\kappa^\lambda)^\mu = \kappa^{\lambda \cdot \mu}$;
3. $(\kappa \cdot \lambda)^\mu = \kappa^\mu \cdot \lambda^\mu$;
4. $\kappa \le \kappa'$ および $\lambda \le \lambda'$ であり、$\kappa = \lambda = 0$ ではない場合は、$\kappa^\lambda \le \kappa'^{\lambda'}$。
:::

::: proof
1. $B$ と $C$ を素にしておきます。 $B \cup C$ の関数は、$B$ と $C$ の関数のペアです。マップ $f \mapsto (f \restriction B, f \restriction C)$ は、${}^{B \cup C}A$ から ${}^{B}A \times {}^{C}A$ への全単射です。
2. $C$ から ${}^{B}A$ への関数 $F$ は、$B \times C$ 上の関数 $(b, c) \mapsto F(c)(b)$ を与えます。 $B \times C$ の各関数は 1 つの $F$ から来ているため、これは ${}^{C}({}^{B}A)$ から ${}^{B \times C}A$ への全単射です。
3. $A \times A'$ への関数は、2 つの座標により、1 つは $A$ へ、もう 1 つは $A'$ への関数のペアです。
4. $\kappa = 0$ の場合は、$\lambda \ge 1$ と $\kappa^\lambda = 0$。それ以外の場合は、$a_0 \in \kappa$ を修正してください。 $f \in {}^{\lambda}\kappa$ を $\lambda'$ の関数、つまり $\lambda$ の $f$ および $\lambda$ の $a_0$ に送信します。 ${}^{\lambda'}\kappa'$への注入です。
:::

::: lean prop:crd-power-laws
:::

パート 2 は、2 つの変数の関数は、その値が関数である 1 つの変数の関数であるという F1 の規則です。プログラマーはこれをカリー化と呼びます。

## 実物のサイズ

::: proposition prop:crd-continuum (連続体の枢機卿)
$|\mathbb{R}| = 2^{\aleph_0} = \aleph_0^{\aleph_0}$。この基数は $\mathfrak{c}$ と書かれ、連続体の基数です。
:::

::: proof
それぞれの実際の$x$は、セットされた$\{q \in \mathbb{Q} : q < x\}$、$x$のカットによって固定されます。したがって、$\mathbb{R} \preceq \mathcal{P}(\mathbb{Q})$、および $|\mathcal{P}(\mathbb{Q})| = 2^{\aleph_0}$ は $|\mathbb{Q}| = \aleph_0$ となります。逆方向では、セット $S \subseteq \omega$ を実アドレスに送信します。

$$
x_S = \sum_{n \in S} \frac{2}{3^{n + 1}}。
$$

2 つの異なるセット $S$ と $T$ は異なる実数を与えます。 $n$ を一方のセットの最小要素とし、もう一方のセットでは最小要素としません (たとえば、$n \in S$)。 $n$ より前の条項は同意します。 $n$ の用語は $2/3^{n + 1}$ を $x_S$ に追加し、$x_T$ の後のすべての用語は最大で $1/3^{n + 1}$ を追加します。つまり、$x_S > x_T$、および$\mathcal{P}(\omega) \preceq \mathbb{R}$です。 @thm:schroeder-bernstein、$|\mathbb{R}| = 2^{\aleph_0}$ による。

2 番目の方程式は、$2 \le \aleph_0 \le 2^{\aleph_0}$ です。 @prop:crd-power-laws のパート 4 とパート 2 では、

$$
2^{\aleph_0} \le \aleph_0^{\aleph_0} \le (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0 \cdot \aleph_0} = 2^{\aleph_0},
$$

@sec:crd-arithmeticから$\aleph_0 \cdot \aleph_0 = \aleph_0$と。
:::

::: lean prop:crd-continuum
:::

同じ計算により、$n \ge 1$ および $|\mathbb{R}^{\omega}| = \mathfrak{c}^{\aleph_0} = \mathfrak{c}$ の $|\mathbb{R}^n| = \mathfrak{c}^n = 2^{\aleph_0 \cdot n} = \mathfrak{c}$ が得られます。したがって、平面とすべての実数列の空間には、線と同じ数の点があります。カントールは 1878 年にこれらの事実を最初に証明しました。

カントールの定理により、$\aleph_0 < \mathfrak{c}$ なので、$\aleph_1 \le \mathfrak{c}$ となります。連続体仮説では、$\mathfrak{c} = \aleph_1$ となります。第 8 章では、$\mathfrak{c} \ne \aleph_\omega$ について示します。これは、ZFC が $\mathfrak{c}$ の価値について証明している数少ないものの 1 つです。

::: example ex:crd-finite-powers ($\aleph_0^n$ と $n^{\aleph_0}$)
それぞれの自然な $n \ge 1$、$\aleph_0^n = \aleph_0$、@thm:crd-hessenberg ごとに。それぞれの自然な $n \ge 2$、$n^{\aleph_0} = 2^{\aleph_0}$、$2^{\aleph_0} \le n^{\aleph_0} \le (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0}$ として。 $0$ から $9$ までの数字のシーケンスは、バイナリ シーケンスと同じ数だけ存在します。
:::

::: check chk:crd-exponentiation
1. $3^2$、$2^3$、$1^{\aleph_0}$、および $\aleph_0^2$ を基数として計算します。
2. $(2^{\aleph_0})^{\aleph_1} = 2^{\aleph_1}$ を表示します。
3. 第 5 章の順序数 $2^\omega$ と基数 $2^{\aleph_0}$ はどちらが大きいですか?
:::
