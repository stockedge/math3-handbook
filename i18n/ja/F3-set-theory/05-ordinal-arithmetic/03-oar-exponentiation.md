---
title: べき乗
---

累乗は反復積であり、各限界に最高値があります。 $\omega$ の累乗が最も重要です。次のセクションでは、各順序数を $\omega$ の累乗の合計として記述します。このセクションでは、権限を定義し、それらに命令タイプを与え、それらの法則を証明します。

## 定義

::: definition def:oar-exponentiation (序数のべき乗)
順序数 $\alpha$ および $\beta$ の場合、べき乗 $\alpha^\beta$ は $\beta$ の再帰によって定義されます。

1. $\alpha^0 = 1$;
2. $\alpha^{\beta + 1} = \alpha^\beta \cdot \alpha$;
3. 極限順序数の場合は $\lambda$、$\alpha > 0$ の場合は $\alpha^\lambda = \sup \{\alpha^\beta : \beta < \lambda\}$、および $0^\lambda = 0$。

この演算は**順序数乗**です。
:::

::: lean def:oar-exponentiation
:::

ケース $\alpha = 0$ はケース 3 で特別です。最高値を使用すると、$0^\omega$ は $\sup \{1, 0, 0, \dots\} = 1$ になり、定義では代わりにそれを $0$ に設定するため、各 $\beta > 0$ に対して $0^\beta = 0$ になります。

自然数の場合、これは通常のべき乗です。ケース 3 では、最初に驚きます。

$$
2^\omega = \sup \{2^n : n < \omega\} = \omega 。
$$

各自然数 $n \ge 2$: $n^\omega = \omega$ についても同様です。 $\omega$ 自体の権限は、$\omega^2 = \omega \cdot \omega$、$\omega^3 = \omega^2 \cdot \omega$、$\omega^\omega = \sup \{\omega^n : n < \omega\}$ と成長します。第 3 章で $\omega^2$ と名付けられた辞書順の $\mathbb{N} \times \mathbb{N}$ のタイプは、@prop:oar-mul-type による $\omega \cdot \omega$ です。したがって、その名前も真の方程式です。

## 注文タイプとしての権限

べき乗のタイプは関数のセットです。 $\alpha$ と $\beta$ を順序数とします。関数 $f : \beta \to \alpha$ は、$f(x) \ne 0$ が有限個の $x \in \beta$ に対してのみ *有限サポート* します。これらの関数の集合を $F(\beta, \alpha)$ とします。 $F(\beta, \alpha)$ の $f \ne g$ の場合、集合 $\{x : f(x) \ne g(x)\}$ は有限で空ではないため、最大の要素 $x$ を持ちます。置く

$$
f < g \iff f(x) < g(x) \text{ 最大でも } x \text{ で } f(x) \ne g(x) です。
$$ {#eq:oar-finite-support}

これは厳密な線形順序です。数字で書かれた数字を比較します。2 つの数字が異なる最上位の桁によって、どちらが大きいかが決まります。ここで、$\beta$ は場所を示し、$\alpha$ は数字を示します。

::: proposition prop:oar-finite-support (有限サポートの関数としてのパワー)
順序数 $\alpha$ および $\beta$ の場合、次数 @eq:oar-finite-support の集合 $F(\beta, \alpha)$ は、タイプ $\alpha^\beta$ の適切な順序です。
:::

::: proof
順順序数と同型の線形順序は整順序であるため、型を見つけるだけで十分です。 $\alpha = 0$ の場合、$\beta = 0$ の場合、セット $F(\beta, 0)$ には 1 つの要素 (空の関数) があり、$\beta > 0$ の場合は要素がありません。これは、$0^0 = 1$ および $0^\beta = 0$ と一致します。 $\alpha > 0$にしましょう。 $\beta$では誘導を使用します。

1. セット $F(0, \alpha)$ には 1 つの要素と $\alpha^0 = 1$ があります。
2. 関数 $f \in F(\beta + 1, \alpha)$ は、値 $f(\beta)$ と $\beta$ への制限のペアです。 @eq:oar-finite-support の順序では、最初に $f(\beta)$ を比較し、次に制限を比較します。したがって、$F(\beta + 1, \alpha)$ は、@prop:oar-mul-type による $\alpha^\beta \cdot \alpha = \alpha^{\beta + 1}$ 型の $F(\beta, \alpha) \otimes \alpha$ と同型です。
3. $\lambda$を限界とする。 $\gamma < \lambda$ の場合、$I_\gamma$ を、各 $x \ge \gamma$ の $f(x) = 0$ を含む $f \in F(\lambda, \alpha)$ のセットとします。 $\gamma$ への制限は、$I_\gamma$ の $F(\gamma, \alpha)$ への同型写像です。セットされた $I_\gamma$ が初期セグメントです。というのは、$g < f$ と $f \in I_\gamma$、そして $x$ がそれらが異なる最大の場所であるとしましょう。次に、$f(x) > g(x) \ge 0$、したがって $x < \gamma$、そして $x$ より上の関数 $g$ は $f$ に等しく、これは $\gamma$ 以降の $0$ です。各 $f$ はいくつかの $I_\gamma$ 内にあります。そのサポートは有限であるため、最大の要素 $m$ および $m + 1 < \lambda$ を持ちます。 @lem:oar-union の場合、タイプは $\sup \{\alpha^\gamma : \gamma < \lambda\} = \alpha^\lambda$ です。
:::

$\beta = n$ 有限の場合、$F(n, \omega)$ の関数は、最後のエントリから比較された自然数のリスト $(k_0, \dots, k_{n - 1})$ です。したがって、$\omega^n$ は、この順序で $\mathbb{N}^n$ のタイプになります。 @fig:oar-finite-support は $\omega^3$ を引きます。 $\beta = \omega$ の場合、集合 $F(\omega, \omega)$ はどこかから $0$ となる自然数列を保持しており、その型は $\omega^\omega$ です。

::: figure fig:oar-finite-support {fig=f3-oar-finite-support width=0.95}
順序数 $\omega^3$ は、自然数の $(k_0, k_1, k_2)$ をリストし、最初に $k_2$、次に $k_1$、次に $k_0$ によって比較されます。各ブロックは、$k_2$ の 1 つの値を持つリストを保持します。ブロック内の各行には、$k_1$ の 1 つの値を持つリストが保持されます。行に沿って、$k_0$ がカウントアップします。最初の値のみが描画されます。
:::

## べき乗の法則

::: proposition prop:oar-exp-laws (べき乗の法則)
すべての順序数 $\alpha$、$\beta$、および $\gamma$ の場合:

1. $\beta > 0$ の場合は $\alpha^1 = \alpha$、$1^\beta = 1$、および $0^\beta = 0$。
2. $\alpha^{\beta + \gamma} = \alpha^\beta \cdot \alpha^\gamma$;
3. $(\alpha^\beta)^\gamma = \alpha^{\beta \cdot \gamma}$;
4. $\alpha > 1$ および $\beta < \gamma$ の場合は、$\alpha^\beta < \alpha^\gamma$。
5. $\alpha \le \alpha'$の場合は$\alpha^\beta \le \alpha'^\beta$。
6. $\alpha > 1$の場合は$\beta \le \alpha^\beta$。
7. $\alpha > 0$ の場合、順序数の空でない集合 $S$ の場合は $\alpha^{\sup S} = \sup \{\alpha^\beta : \beta \in S\}$。
:::

::: proof
パート 1 は、$\beta$ に関する短い紹介です。パート 4 の場合、定義のケース 2 と @prop:oar-mul-laws のパート 4 により、$\alpha^{\delta + 1} = \alpha^\delta \cdot \alpha > \alpha^\delta \cdot 1 = \alpha^\delta$ が得られます。次に、$\gamma$ の帰納法によって、$\beta < \gamma$ が $\alpha^\beta < \alpha^\gamma$ を暗黙的に示すことを証明します。 $\gamma = \delta + 1$の場合、$\beta \le \delta$、$\alpha^\beta \le \alpha^\delta < \alpha^{\delta + 1}$、$\beta < \delta$の場合の仮説によります。 $\gamma$ が制限の場合、$\beta + 1 < \gamma$、および $\alpha^\beta < \alpha^{\beta + 1} \le \alpha^\gamma$。

@prop:oar-add-laws のパート 7 がパート 3 の後に続くのと同様に、パート 7 はパート 4 の後に続きます。 $\alpha = 1$の場合は両側が$1$です。パート 6 は $\beta$ に関する帰納法です。$\beta \le \alpha^\beta$ の場合、パート 4 により $\beta < \alpha^{\beta + 1}$、つまり $\beta + 1 \le \alpha^{\beta + 1}$ になります。制限 $\lambda$ の場合、各 $\xi < \lambda$ には $\xi \le \alpha^\xi \le \alpha^\lambda$ があるため、$\lambda \le \alpha^\lambda$ になります。パート 5 は、@prop:oar-mul-laws のパート 4 と 6 を使用する $\beta$ の入門です。

パート 2 では、$\alpha > 0$ と $\beta$ を修正し、$\gamma$ で誘導を使用します。 $\gamma = 0$の場合は両側が$\alpha^\beta$となります。後継ステップとしては、

$$
\alpha^{\beta + \gamma + 1} = \alpha^{\beta + \gamma} \cdot \alpha = \alpha^\beta \cdot \alpha^\gamma \cdot \alpha = \alpha^\beta \cdot \alpha^{\gamma + 1} 、
$$

乗算の結合性によって。極限 $\lambda$ の場合、順序数 $\beta + \lambda$ は、@prop:oar-add-laws のパート 7 による、$\xi < \lambda$ を含む $\beta + \xi$ の上限です。次に、この命題のパート 7 と @prop:oar-mul-laws のパート 8 は次のようになります。

$$
\alpha^{\beta + \lambda} = \sup_{\xi < \lambda} \alpha^{\beta + \xi} = \sup_{\xi < \lambda} \alpha^\beta \cdot \alpha^\xi = \alpha^\beta \cdot \sup_{\xi < \lambda} \alpha^\xi = \alpha^\beta \cdot \alpha^\lambda 。
$$

$\alpha = 0$ の場合、パート 2 の両側は $0$ ですが、$\beta = \gamma = 0$ が両方とも $1$ である場合は除きます。パート 3 は同様に $\gamma$ の導入であり、パート 2 は後続のステップ $(\alpha^\beta)^{\gamma + 1} = \alpha^{\beta \cdot \gamma} \cdot \alpha^\beta = \alpha^{\beta \cdot \gamma + \beta} = \alpha^{\beta \cdot (\gamma + 1)}$ にあります。
:::

::: lean prop:oar-exp-laws
:::

パート 4 と 7 により、マップ $\beta \mapsto \alpha^\beta$ は $\alpha > 1$ の通常の関数になります。自然数の法則の 1 つが成り立ちません。$(\alpha \cdot \beta)^\gamma$ は $\alpha^\gamma \cdot \beta^\gamma$ である必要はありません。のために

$$
(\omega \cdot 2)^2 = \omega \cdot 2 \cdot \omega \cdot 2 = \omega \cdot (2 \cdot \omega) \cdot 2 = \omega \cdot \omega \cdot 2 = \omega^2 \cdot 2 、
$$

$\omega^2 \cdot 2^2 = \omega^2 \cdot 4$の間。

::: check chk:oar-exponentiation
1. $3^\omega$、$3^{\omega + 1}$、および $\omega^{1 + \omega}$ を計算します。
2. $F(3, \omega)$ のどの関数が順序数 $\omega^2 \cdot 4 + \omega \cdot 7 + 1$ を表しますか?
3. $(\omega^\omega)^\omega$ は $\omega^{\omega^2}$ または $\omega^{\omega^\omega}$ と等しいですか?
:::
