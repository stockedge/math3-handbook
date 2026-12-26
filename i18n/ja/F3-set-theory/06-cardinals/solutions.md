---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:crd-cardinals
1. 枢機卿は $7$ と $\omega$ です。順序数 $\omega + 7$、$\omega \cdot 2$、および $\omega^\omega$ は可算で、$\omega$ より大きいため、それぞれは小さい方の順序数 $\omega$ と等価です。
2. $|\omega^2 + 3| = \aleph_0$、$\omega^2 + 3$ は可算で無限です。 $|\{0, 2, 4, 6\}| = 4$。
3. $\omega \cdot 2$ の要素は、$n < \omega$ の $n$ と $\omega + n$ です。 $n$ を $2n$ に、$\omega + n$ を $2n + 1$ に送信します。
:::

::: answer chk:crd-hartogs
1. $h(\{a, b, c\}) = 4$。$0, 1, 2, 3$ は挿入しますが、$4$ は挿入しません。セット $\omega + 5$ は可算であるため、それに注入される順序数は可算順序数、および $h(\omega + 5) = \omega_1$ です。
2. これは順序数の集合であり、下向きに閉じているため推移的です。順序数の推移的なセットは、@def:wo-ordinal による順序数です。
3. いいえ: $\omega_\omega$ は $\omega_n$ の上位であり、各 $\omega_n$ には後継の枢機卿 $\omega_{n + 1} < \omega_\omega$ があります。はい: これは無限基数なので、@prop:crd-initial-limit による極限順順序数です。
:::

::: answer chk:crd-arithmetic
1. $3 + 4 = 7$、および $3 \cdot \aleph_0 = \aleph_0$、$\aleph_0 \le 3 \cdot \aleph_0 \le \aleph_0 \cdot \aleph_0 = \aleph_0$。同様に、次節の @prop:crd-max から $\aleph_0 + \aleph_1 = \aleph_1$ が続きます。
2. $(2, 3)$、$d = 5$の場合、場所は$15 + 3 = 18$です。 $z = 12$ の場合、$d(d + 1)/2 \le 12$ を含む最大の $d$ は $d = 4$ で、$10$ を含むので、$y = 2$、$x = 2$、そのペアは $(2, 2)$ になります。
3. $\alpha = \omega$。順序数和は $\omega + 1 \ne \omega$ で、基数和は $\aleph_0 + 1 = \aleph_0 = \omega$ です。
:::

::: answer chk:crd-hessenberg
1. $(0, 0)$、$(0, 1)$、$(1, 0)$、$(1, 1)$、$(0, 2)$、$(1, 2)$、$(2, 0)$、$(2, 1)$、$(2, 2)$、$(0, 3)$。
2. $m = \lfloor \sqrt{30} \rfloor = 5$と$r = 30 - 25 = 5$。 $r \ge m$ として、ペアは $(5, r - m) = (5, 0)$ です。
3. $\aleph_0 \cdot \aleph_1 = \aleph_1$ なので、最初の合計は $\aleph_2 + \aleph_1 = \aleph_2$ になります。そして$\aleph_\omega \cdot 5 = \aleph_\omega$。
:::

::: answer chk:crd-exponentiation
1. $3^2 = 9$、$2^3 = 8$、$1^{\aleph_0} = 1$、1つの要素のセットに1つの関数があるため、$\aleph_0^2 = \aleph_0 \cdot \aleph_0 = \aleph_0$。
2. @prop:crd-power-laws、$(2^{\aleph_0})^{\aleph_1} = 2^{\aleph_0 \cdot \aleph_1} = 2^{\aleph_1}$ のパート 2 による。
3. 枢機卿。順序数 $2^\omega$ は $\omega$ であり、可算セットですが、$2^{\aleph_0}$ は不可算です。
:::

::: answer chk:crd-sums-products
1. $n = 0$ という用語は何も加えず、その他は 0 以外なので、@prop:crd-sum-sup は $\sum_{n < \omega} n = \aleph_0 \cdot \aleph_0 = \aleph_0$ になります。 $\sum_{n < \omega} \aleph_1 = \aleph_0 \cdot \aleph_1 = \aleph_1$も。
2. 各 $i$ に対して、$\kappa$ から $A_i$ への 1 つのマップ $f_i$ を一度に選択します。ここでは、選択によって得られる $I \times \kappa$ の整った順序も使用します。
3. 製品 $\prod_{n < \omega} 2$ は、$\omega$ 上の関数 $f$ と $f(n) \in 2$、つまり $2^{\aleph_0}$ サイズの ${}^{\omega}2$ のセットです。
:::

::: answer chk:crd-beth
1. $|\mathcal{P}(\mathcal{P}(\mathbb{N}))| = 2^{2^{\aleph_0}} = \beth_2$。
2. 等しい。 $\mathbb{Q} \cap [0, 1]$ への制限は、サイズ $\mathfrak{c}^{\aleph_0} = \mathfrak{c}$ のセットへの注入であり、定数関数はそれらの $\mathfrak{c}$ を与えます。
3. 仮説の下では、$\alpha$ ごとに $\beth_\alpha = \aleph_\alpha$、したがって $\beth_3 = \aleph_3$ となります。
:::

## 演習

::: solution exr:crd-compute
1. $12$、$35$、$32$、$25$。
2. $\aleph_0 + 5 = \aleph_0$ および $\aleph_0 \cdot 5 = \aleph_0$、作成者: @prop:crd-max。 $5^{\aleph_0} = 2^{\aleph_0} = \mathfrak{c}$、作: @ex:crd-finite-powers。 $\aleph_0^5 = \aleph_0$、作: @thm:crd-hessenberg。
3. $\aleph_3$、$\aleph_3$、$\aleph_\omega$、作成者: @prop:crd-max。
4. $0^0 = 1$、空の関数は $\emptyset$ から $\emptyset$ までの 1 つの関数です。 $0^{\aleph_0} = 0$。空ではないセットから $\emptyset$ までの機能はありません。 $1^{\aleph_1} = 1$。
:::

::: solution exr:crd-familiar-sizes
- $|\mathbb{Z}| = \aleph_0$、F1 では $\mathbb{Z}$ を $0, 1, -1, 2, -2, \dots$ としてリストしました。
- $|\mathbb{Q} \times \mathbb{Q}| = \aleph_0 \cdot \aleph_0 = \aleph_0$、作: @ex:crd-rationals。
- $\omega$ の有限サブセット: $S$ を $\sum_{n \in S} 2^n$ に送信します。これはバイナリ表記による $\omega$ への全単射なので、$\aleph_0$ 個あります。
- $\kappa = |\mathbb{R} \setminus \mathbb{Q}|$ にしましょう。続いて$\mathfrak{c} = \aleph_0 + \kappa$。 $\kappa$ が最大 $\aleph_0$ の場合、合計は $\aleph_0$ になります。したがって、$\kappa$は無限であり、$\mathfrak{c} = \max(\aleph_0, \kappa) = \kappa$です。
- $|[0, 1]| = \mathfrak{c}$。これは $\mathbb{R}$ にあり、F1 が $\mathbb{R}$ と等価であることを示した区間 $(0, 1)$ が含まれています。
- $|{}^{\omega}\omega| = \aleph_0^{\aleph_0} = \mathfrak{c}$、作: @prop:crd-continuum。
- $|\mathcal{P}(\mathbb{Q})| = 2^{\aleph_0} = \mathfrak{c}$。
:::

::: solution exr:crd-which-cardinals
基数は、$0$、$1$、$100$、$\omega$、$\omega_1$、$\omega_2$、$\omega_\omega$です。順序数 $\omega + 1$、$\omega \cdot \omega$、$\omega^\omega$、$\varepsilon_0$ は可算で無限であり、基数は $\aleph_0$ です。順序数 $\omega_1 + \omega$ と $\omega_1 \cdot 2$ は、$\omega_1$ と $\omega_2$ の間にあるため、基数 $\aleph_1$ を持ちます。順序数 $\omega_1 + \omega$ は、サイズ $\aleph_1 + \aleph_0 = \aleph_1$ の $\omega_1$ のコピーと $\omega$ のコピーの素結合です。
:::

::: solution exr:crd-ordinal-or-cardinal
1. 順序数は $\omega \cdot 2$、基数は $\aleph_0$ です。
2. 順序数としては、$1 + \omega = \omega$ および $\omega + 1 > \omega$。基数として、両方の合計は $\aleph_0$ です。
3. 順序数としては、$\omega \cdot 2 = \omega + \omega$ および $2 \cdot \omega = \omega$。枢機卿としては、両方の製品は $\aleph_0$ です。
4. 順序数としては、$2^\omega = \omega$。枢機卿としては、$2^{\aleph_0} = \mathfrak{c} > \aleph_0$。
:::

::: solution exr:crd-double
$2 \le \kappa$ として、@prop:crd-laws のパート 5 は $\kappa \le \kappa + \kappa = 2 \cdot \kappa \le \kappa \cdot \kappa = \kappa$ を与えます。どちらも $\kappa \times 2$ のサイズなので、ここでは $\kappa + \kappa = 2 \cdot \kappa$ です。 2 番目のクレームについては、$|A| = \kappa$ とします。次に、$A \approx \kappa \approx \kappa \times 2$ を $2 \cdot \kappa = \kappa$ とします。 $g \colon \kappa \times 2 \to A$ を全単射とします。セット $g[\kappa \times \{0\}]$ と $g[\kappa \times \{1\}]$ は互いに素であり、それぞれのサイズは $\kappa$ であり、それらの和集合は $A$ です。
:::

::: solution exr:crd-aleph-zero-n
$n = 1$ の場合、証明できるものは何もありません。 $\aleph_0^n = \aleph_0$ の場合は、@prop:crd-power-laws のパート 1 とカントールのペアリング機能によって $\aleph_0^{n + 1} = \aleph_0^n \cdot \aleph_0 = \aleph_0 \cdot \aleph_0 = \aleph_0$ になります。ここで、$\aleph_0^{n + 1}$ は ${}^{n + 1}\omega$ のサイズであり、$n$ と最後の値への制限による ${}^{n + 1}\omega \approx {}^{n}\omega \times \omega$ です。 Cantor のペアリング機能の $C$ を使用すると、$(x, y, z) \mapsto C(C(x, y), z)$ は $\omega \times \omega \times \omega$ から $\omega$ への全単射になります。全単射$((x, y), z) \mapsto (C(x, y), z)$と$C$のコンポジットです。
:::

::: solution exr:crd-plane
1. $|\mathbb{R} \times \mathbb{R}| = \mathfrak{c} \cdot \mathfrak{c} = 2^{\aleph_0} \cdot 2^{\aleph_0} = 2^{\aleph_0 + \aleph_0} = 2^{\aleph_0} = \mathfrak{c}$、@prop:crd-power-laws のパート 1 による。
2. $(S, T)$ を $\{2n : n \in S\} \cup \{2n + 1 : n \in T\}$ に送信します。逆に、$U$ を $(\{n : 2n \in U\}, \{n : 2n + 1 \in U\})$ に送信します。つまり、$\mathcal{P}(\omega)^2 \approx \mathcal{P}(\omega)$、そして@prop:crd-continuumの$\mathbb{R} \approx \mathcal{P}(\omega)$、$\mathbb{R}^2 \approx \mathbb{R}$です。
:::

::: solution exr:crd-power-laws
1. セット $A$、$A'$、および $C$ の場合、$f \colon C \to A \times A'$ を $(p \circ f, p' \circ f)$ ペアに送信します。ここで、$p$ と $p'$ は 2 つの投影です。逆に $(g, g')$ を $c \mapsto (g(c), g'(c))$ に送信します。 2 つのマップは相互に元に戻すので、最初のマップは ${}^{C}(A \times A')$ から ${}^{C}A \times {}^{C}A'$ への全単射になります。
2. ここで、$\kappa^\lambda = 0^0 = 1$、$\kappa'^{\lambda'} = 0^1 = 0$、および $1 \le 0$ は false です。
3. $(2^2)^3 = 4^3 = 64$、一方、$2^{(2^3)} = 2^8 = 256$。
:::

::: solution exr:crd-pairings
1. Cantor のリストでは、前のペアの $d(d + 1)/2 = 55$ の後に、両方のペアが対角線 $d = 10$ 上にあります。したがって、$(7, 3)$ には $55 + 3 = 58$ が配置され、$(3, 7)$ には $55 + 7 = 62$ が配置されます。正規の順序では、$(7, 3)$ には $m = 7$ と $x = m$ があるため、その位置は $49 + 7 + 3 = 59$ になります。 $(3, 7)$ のペアには $x < m = 7$ があるため、その位置は $49 + 3 = 52$ になります。
2. Cantor のリストでは、$100$ には $91 \le 100 < 105$ として $d = 13$ があるため、$y = 9$ となり、そのペアは $(4, 9)$ になります。 $1000$ には $990 \le 1000 < 1035$ として $d = 44$ があるため、$y = 10$ となり、ペアは $(34, 10)$ になります。正規の順序では、$100$ には $m = 10$ と $r = 0 < m$ があるため、ペアは $(0, 10)$ になります。 $1000$ には $m = 31$ と $r = 39 \ge 31$ があるため、ペアは $(31, 8)$ になります。
3. $(0, 0)$、$(0, 3)$、および $(2, 1)$ のペアと、$0$、$9$、および $7$ の位置。
:::

::: solution exr:crd-hartogs-bound
$\alpha < h(A)$ の場合、$F(\alpha)$ をリレーション $R \subseteq A \times A$ のセットとし、$R$ がタイプ $\alpha$ のフィールド $B \subseteq A$ の順序が適切であるようにします。それぞれの $R$ は $\mathcal{P}(A \times A)$ 内にあるため、$F(\alpha) \in \mathcal{P}(\mathcal{P}(A \times A))$ になります。 $\alpha < h(A)$として、$\alpha$から$A$へのインジェクションがあり、$\alpha$の順序を$R$に運ぶので、$F(\alpha) \ne \emptyset$になります。適切な順序には 1 つの順序タイプがあるため、セット $F(\alpha)$ はペアごとに素です。 2 つの素な空でない集合は異なるため、$F$ は単射的です。ステップは何も選択しません: $F(\alpha)$ は $\alpha$ から分離して定義されます。
:::

::: solution exr:crd-omega-one-square
1. $(\beta, \gamma) \in \omega_1 \times \omega_1$ と $\delta = \max(\beta, \gamma)$ とします。その前身は、@prop:crd-canonical-order による $(\delta + 1) \times (\delta + 1)$ にあります。集合 $\delta + 1$ は可算であるため、その 2 乗は $\aleph_0 \cdot \aleph_0 = \aleph_0$ のように可算です。注文のタイプを $\theta$ とします。各 $\xi < \theta$ は、あるペアの前任者のタイプであるため、数えることができ、$\xi < \omega_1$ となります。つまり$\theta \le \omega_1$。マップ $\beta \mapsto (\beta, \beta)$ は順序を維持しているため、$\theta \ge \omega_1$ になります。
2. 第 5 章 $\omega_1 \cdot \omega_1 \ge \omega_1 \cdot 2 = \omega_1 + \omega_1 > \omega_1$ まで。セットとして、$\omega_1 \cdot \omega_1$ は $\omega_1 \times \omega_1$ の注文のタイプであるため、その基数は $\aleph_1 \cdot \aleph_1 = \aleph_1$ です。
:::

::: solution exr:crd-monotone
$f$ を非減少とします。各 $x$ には、左限界 $f(x^-)$ と右限界 $f(x^+)$ があり、$f(x^-) \le f(x) \le f(x^+)$ があります。不連続点で、$f(x^-) < f(x^+)$。このようなさまざまな $x$ の開区間 $(f(x^-), f(x^+))$ は互いに素であり、それぞれが有理数を保持するため、これらの点の集合 $D_f$ は可算です。各 $x \notin D_f$ で、$f(x)$ は、有理数 $q \to x$ の $f(q)$ の限界です。したがって、$f$ は $f \restriction \mathbb{Q}$ と $f \restriction D_f$ によって修正されます。関数 $f \restriction D_f$ は $\mathbb{R}^2$ の可算部分集合であり、@exr:crd-countable-subsets と $\mathbb{R}^2 \approx \mathbb{R}$ により、そのうちの $\mathfrak{c}$ があります。したがって、そのような関数は最大でも $\mathfrak{c}^{\aleph_0} \cdot \mathfrak{c} = \mathfrak{c}$ しかありません。定数関数はそのうちの $\mathfrak{c}$ を与えます。
:::

::: solution exr:crd-countable-subsets
1. $\mathbb{R}$ の空ではない可算サブセットはそれぞれ、シーケンス $\omega \to \mathbb{R}$ の範囲です。 $\mathfrak{c}^{\aleph_0} = \mathfrak{c}$ シーケンスがあるため、最大で $\mathfrak{c}$ 個の可算サブセットが存在します。シングルトンはそのうちの $\mathfrak{c}$ を与えます。
2. 同様に、$\omega_1$ および $\aleph_1^{\aleph_0} \le (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0}$ の可算サブセットは、$\aleph_1 \le 2^{\aleph_0}$ として最大で $\aleph_1^{\aleph_0}$ 個存在します。 $\omega$ の各サブセットは $\omega_1$ の可算サブセットであり、そのうちの $2^{\aleph_0}$ が得られます。
:::

::: solution exr:crd-aleph-omega-power
$\omega$ から $\omega_\omega$ までの関数が $\xi < \omega_\omega$ の $g_\xi$ であるとします。各 $n$ について、セット $\{g_\xi(n) : \xi < \omega_n\}$ には最大でも $\aleph_n$ 要素が含まれますが、これは $\aleph_\omega$ よりも少ないです。したがって、それは $\omega_\omega$ のすべてではなく、$h(n)$ をその外側の $\omega_\omega$ の最小要素とします。各 $\xi < \omega_\omega$ は、いくつかの $\omega_n$ の下にあり、その下に $h(n) \ne g_\xi(n)$ があるため、$h \ne g_\xi$ になります。したがって、$h$ はリストにありませんが、これは誤りです。したがって、$\aleph_\omega^{\aleph_0} \ne \aleph_\omega$。 $\aleph_\omega \le \aleph_\omega^{\aleph_0}$としてはパワーが大きいです。第 8 章では、この証明をケーニッヒの定理に変えます。
:::

::: solution exr:crd-aleph-fixed-point
1. 帰納法により、$\kappa_n < \kappa_{n + 1}$: $\kappa_0 = \omega < \omega_\omega = \kappa_1$、$\kappa_n < \kappa_{n + 1}$ の場合は $\omega_{\kappa_n} < \omega_{\kappa_{n + 1}}$ となります。したがって、$\kappa$ は極限順序であり、$\kappa_n$ はその中での共同最終です。 @def:crd-aleph、$\omega_\kappa = \sup_{\alpha < \kappa} \omega_\alpha = \sup_n \omega_{\kappa_n} = \sup_n \kappa_{n + 1} = \kappa$のケース3による。
2. $\aleph_\mu = \mu$ にしましょう。続いて$\mu = \aleph_\mu \ge \omega = \kappa_0$。 $\mu \ge \kappa_n$の場合は$\mu = \omega_\mu \ge \omega_{\kappa_n} = \kappa_{n + 1}$。したがって、$n$、および $\mu \ge \kappa$ ごとに $\mu \ge \kappa_n$ になります。
3. セットでは $\kappa = \bigcup_n \kappa_n$、それぞれの $\kappa_n$ は小さい枢機卿です。
:::

::: solution exr:crd-hessenberg-paper
これは読書の練習です。ヘッセンベルクがペアに付けた順序と、特定のペアの下にあるペアのセットが $\aleph_\alpha$ より小さいことが示されるステップを探します。 @thm:crd-hessenberg では、そのステップは @prop:crd-canonical-order の平方 $(\delta + 1) \times (\delta + 1)$ と、より小さいアレフの帰納仮説です。
:::

::: solution exr:crd-hartogs-paper
これは読書の練習です。 Hartogs は、順序数の代わりに、指定されたセットの整然としたサブセットから整整したセットを構築し、それがそれぞれのセットよりも大きいことを示します。 2 番目の結果では、$A$ をセットとします。仮説によれば、$A \preceq h(A)$ または $h(A) \preceq A$。 2 番目は、@thm:crd-hartogs による false です。したがって、$f \colon A \to h(A)$という注射があります。 $f(a) < f(b)$の場合は$A$に$a < b$を定義します。この場合、$f$ は順序数 $h(A)$ の部分集合に対する同型写像であり、$A$ は順序が整っています。
:::

::: solution exr:crd-cantor-1878
これは読書の練習です。この論文は、正方形の点が線分の点と 1 対 1 に対応することができることを示しています。難しいのは、$0.1000\dots$ などの実数も $0.0999\dots$ であるため、数字をインターリーブしても一度に全単射が得られないことです。この論文がこれを扱う方法を、実数の桁を使用しない @prop:crd-continuum と @exr:crd-plane で比較してください。
:::
