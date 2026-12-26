---
title: 演習
---

::: exercise exr:crd-compute {level=1}
各基数を計算します。

1. $5 + 7$、$5 \cdot 7$、$2^5$、$5^2$
2. $\aleph_0 + 5$、$\aleph_0 \cdot 5$、$5^{\aleph_0}$、$\aleph_0^5$
3. $\aleph_1 + \aleph_3$、$\aleph_1 \cdot \aleph_3$、$\aleph_\omega + \aleph_2$
4. $0^0$、$0^{\aleph_0}$、$1^{\aleph_1}$
:::

::: exercise exr:crd-familiar-sizes {level=1}
各セットの基数を見つけます: $\mathbb{Z}$; $\mathbb{Q} \times \mathbb{Q}$; $\omega$ の有限サブセットのセット。 $\mathbb{R} \setminus \mathbb{Q}$;間隔 $[0, 1]$。自然数列の集合${}^{\omega}\omega$。 $\mathcal{P}(\mathbb{Q})$。
:::

::: exercise exr:crd-which-cardinals {level=1}
これらの順序数のうち枢機数はどれですか?そうでないものごとに、その基数を指定します。

$0$、$1$、$100$、$\omega$、$\omega + 1$、$\omega \cdot \omega$、$\omega^\omega$、$\varepsilon_0$、$\omega_1$、$\omega_1 + \omega$、$\omega_1 \cdot 2$、$\omega_2$、$\omega_\omega$。
:::

::: exercise exr:crd-ordinal-or-cardinal {level=1}
各ペアについて、第 5 章の順序数とこの章の基数を計算します。

1. $\omega + \omega$ および $\aleph_0 + \aleph_0$
2. $1 + \omega$、$\omega + 1$、および $1 + \aleph_0$、$\aleph_0 + 1$
3. $\omega \cdot 2$、$2 \cdot \omega$、および $\aleph_0 \cdot 2$、$2 \cdot \aleph_0$
4. $2^\omega$ および $2^{\aleph_0}$
:::

::: exercise exr:crd-double {level=2}
$\kappa$ を無限基数とします。 $\kappa + \kappa = \kappa$ を証明するには、@prop:crd-max ではなく $\kappa \cdot \kappa = \kappa$ を使用してください。次に、サイズ $\kappa$ の各セットが、サイズ $\kappa$ の 2 つの素なセットの和集合であることを示します。
:::

::: exercise exr:crd-aleph-zero-n {level=2}
カントールのペア関数を使用し、@thm:crd-hessenberg を使用せず、$n$ に対する帰納法により、各自然数 $n \ge 1$ に対する $\aleph_0^n = \aleph_0$ を証明します。 $\omega \times \omega \times \omega$ から $\omega$ への明示的な全単射を与えます。
:::

::: exercise exr:crd-plane {level=2}
$|\mathbb{R} \times \mathbb{R}| = |\mathbb{R}|$ を 2 つの方法で証明します。

1. @prop:crd-continuum と @prop:crd-power-laws の法則によります。
2. $\mathcal{P}(\omega) \times \mathcal{P}(\omega)$ から $\mathcal{P}(\omega)$ への明示的な全単射を使用します。
:::

::: exercise exr:crd-power-laws {level=2}
1. @prop:crd-power-laws のパート 3 の全単射を書き出して、それが全単射であることを証明します。
2. パート 4 が $\kappa = \lambda = \kappa' = 0$ と $\lambda' = 1$ で失敗することを示します。
3. 有限基数を使用して、$(\kappa^\lambda)^\mu$ と $\kappa^{(\lambda^\mu)}$ が異なる可能性があることを示します。
:::

::: exercise exr:crd-pairings {level=2 compute=true}
`examples/F3/pairing` パッケージを使用するか、手動で計算します。

1. Cantor のリストおよび正規の順序で $(7, 3)$ と $(3, 7)$ の場所を見つけます。
2. 各順序で $100$ と $1000$ の場所にあるペアを見つけます。
3. $(x, y)$ と $x, y \le 4$ のペアが両方の順序で同じ位置にあるのはどれですか?
:::

::: exercise exr:crd-hartogs-bound {level=3}
$A$をセットとします。公理を選択せず​​に、$h(A)$ から $\mathcal{P}(\mathcal{P}(A \times A))$ に注入します。ヒント: $\alpha$ を、タイプ $\alpha$ の整次 $R \subseteq A \times A$ のセットに送信します。
:::

::: exercise exr:crd-omega-one-square {level=3}
1. $\omega_1 \times \omega_1$ の正規順序が $\omega_1$ 型であることを直接示します。各ペアには数えられるほど多くの先行順序があります。
2. 第5章の順序積$\omega_1 \cdot \omega_1$は$\omega_1$より大きく、その基数は$\aleph_1$であることを示せ。
:::

::: exercise exr:crd-monotone {level=3}
$\mathbb{R}$ から $\mathbb{R}$ までの非減少関数のセットのサイズが $\mathfrak{c}$ であることを証明します。このような関数には多くても数えられるほど多くの不連続点があり、$\mathbb{Q}$ およびそれらの点の値によって固定されることを使用します。
:::

::: exercise exr:crd-countable-subsets {level=3}
1. $\mathbb{R}$ には正確に $\mathfrak{c}$ 個の可算サブセットがあることを証明します。
2. $\omega_1$ には正確に $2^{\aleph_0}$ 個の可算サブセットがあることを証明します。
:::

::: exercise exr:crd-aleph-omega-power {level=3}
$\aleph_\omega^{\aleph_0} > \aleph_\omega$ を対角論法で証明してください。 $(g_\xi)_{\xi < \omega_\omega}$ に $\omega$ から $\omega_\omega$ までの関数がリストされているとします。各 $\xi < \omega_n$ の $h(n)$ が $g_\xi(n)$ と異なるように、$\omega$ から $\omega_\omega$ までの関数 $h$ を構築します。
:::

::: exercise exr:crd-aleph-fixed-point {level=3}
$\kappa_0 = \omega$、$\kappa_{n + 1} = \omega_{\kappa_n}$、$\kappa = \sup_n \kappa_n$ とします。

1. $\aleph_\kappa = \kappa$ を証明してください。
2. $\aleph_\kappa = \kappa$ を使用して、$\kappa$ が最も基数が少ないことを証明します。
3. サイズ $\kappa$ のセットが、可算数の小さいサイズのセットの和集合であることを示します。
:::

::: exercise exr:crd-hessenberg-paper {level=4 source=hessenberg1906}
ヘッセンベルクの *Grundbegriffe der Mengenlehre* [@hessenberg1906] の、アレフとそれ自体の積を扱う部分を読んでください。ヘッセンベルクは $\aleph_\alpha \cdot \aleph_\alpha = \aleph_\alpha$ をどのように証明しましたか?彼はペアのどの順序を使用していますか?また、それは @def:crd-canonical-order の標準順序および @thm:crd-hessenberg の証明とどのように比較されますか?
:::

::: exercise exr:crd-hartogs-paper {level=4 source=hartogs1915}
ハートグスの 1915 年の論文 [@hartogs1915] を読んでください。ハートグスにはフォン・ノイマン順序数も置換公理もありませんでした。特定のセットに注入されずに、整然としたセットを構築するにはどうすればよいでしょうか?次に、2 番目の結果を証明します。いずれかの 2 つのセットが $\preceq$ の下で比較される場合、各セットは順序が正しいことになります。 @thm:crd-hartogsを使用してください。
:::

::: exercise exr:crd-cantor-1878 {level=4 source=cantor1878}
1878 年 [@cantor1878] のカントールの論文を読んでください。正方形と線分が同じ力を持っていることはどのようにして示されるのでしょうか? 2 つの実数の桁をインターリーブする証明は、2 つの展開を持つ実数を処理する必要があります。新聞はこれをどのように扱っていますか？その結果を @prop:crd-continuum および @exr:crd-plane と比較します。
:::
