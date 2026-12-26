---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cof-cofinality
1. 後継品なので$\operatorname{cf} (\omega \cdot 3 + 2) = 1$。 $\operatorname{cf} \omega^2 = \omega$、$\omega \cdot n$ の共同最終セット。 $\operatorname{cf} (\omega^\omega + \omega^2) = \omega$、$\omega^\omega + \omega \cdot n$ の共同最終セット。
2. $\omega$ を含むサブセット。
3. 両方とも共終的です。各数値は、より大きな偶数とより大きな素数の下にあります。
:::

::: answer chk:cof-regular
1. $\aleph_{17}$と$\aleph_{\omega + 5}$は後継枢機卿なのでレギュラーです。 $\operatorname{cf} \aleph_{\omega^2} = \operatorname{cf} \omega^2 = \omega$ なので、$\aleph_{\omega^2}$ は単数です。
2. $\operatorname{cf} \aleph_{\omega_1 + \omega} = \operatorname{cf} (\omega_1 + \omega) = \omega$。
3. ユニオン境界内で、各 $\gamma \in X$ から $\kappa$ への注入を選択します。
:::

::: answer chk:cof-konig
1. 列 $0$ のマークされた値は $0$ であるため、$d(0) = 1$ になります。列 $1$ のマークされた値は $0$ であるため、$d(1) = 1$ になります。つまり$d = (1, 1)$。
2. 和は$6$、積は$24$となります。
3. $d(i) \in L_i \setminus D_i$ を選択し、積 $P$ が空ではないことを利用して、$|S|$ と $|P|$ を比較します。
:::

::: answer chk:cof-corollaries
1. @cor:cof-cof-power、$\operatorname{cf} 2^{\aleph_1} > \aleph_1$ による。 @prop:cof-aleph-omega、$\operatorname{cf} \aleph_{\omega_1} = \operatorname{cf} \omega_1 = \aleph_1$ による。
2. いいえ: $\operatorname{cf} \aleph_{\omega_1} = \aleph_1 > \aleph_0$。
3. @thm:cof-power-cof、$\operatorname{cf} \aleph_\omega = \aleph_0$付き。
:::

::: answer chk:cof-continuum
1. はい: $\mathsf{CH}$ は、$\mathsf{GCH}$ の $\kappa = \aleph_0$ のケースです。
2. 1 つ目は両方の条件を満たします。つまり、減少することがなく、$\aleph_{n + 2}$ が通常であり、$\aleph_n$ を超えています。 2 番目の条件は減少するため、最初の条件は満たされません。
3. $\aleph_{\omega + 1}$。
:::

::: answer chk:cof-gch
1. パート 2 による $\aleph_\omega^{\aleph_0} = \aleph_{\omega + 1}$。パート 1 による $\aleph_\omega^{\aleph_\omega} = \aleph_{\omega + 1}$。パート 3 による $\aleph_1^{\aleph_0} = \aleph_1$ および $\aleph_{\omega_1}^{\aleph_0} = \aleph_{\omega_1}$ ($\aleph_0 < \aleph_1$ は両方の共終点を下回っているため)。
2. いいえ: $2^{\aleph_0} \ge \aleph_1$。
3. $\aleph_2^{\aleph_0} = \aleph_2 \cdot \aleph_1^{\aleph_0}$、および$\aleph_1^{\aleph_0} = \aleph_1 \cdot 2^{\aleph_0} = 2^{\aleph_0}$。つまり、$\aleph_2^{\aleph_0} = \aleph_2 \cdot 2^{\aleph_0}$。
:::

## 演習の解決策

::: solution exr:cof-small-ordinals
$0$、$1$、$1$、$\omega$、$\omega$、$\omega$、$\omega$、$\omega_1$。 $\omega_1 \cdot 2 = \omega_1 + \omega_1$ の場合、$\xi$ と $\omega_1 + \xi \in X$ のセットが $\omega_1$ で共同最終であるとき、サブセット $X$ はまさに共同最終です。ということで$\operatorname{cf} (\omega_1 \cdot 2) = \operatorname{cf} \omega_1 = \omega_1$。
:::

::: solution exr:cof-which-regular
枢機卿 $\aleph_0$、$\aleph_5$、$\aleph_{\omega + 1}$、$\aleph_{\omega_1 + 1}$ がレギュラーです。基数 $\aleph_\omega$ および $\aleph_{\omega \cdot 2}$ は単数で、共同ファイナリティ $\aleph_0$ です。基数 $\aleph_{\omega_1}$ は単数で、共同ファイナリティ $\aleph_1$ です。
:::

::: solution exr:cof-cofinal-subsets
$\{\omega + n^2 : n < \omega\}$ と $(\omega + \omega) \setminus \omega$ のみが共同最終です。要素 $\omega + 2$ は $\{\omega\}$ および $\{\omega + 1\}$ の上にあり、$\omega$ は各偶数の上にあります。
:::

::: solution exr:cof-finite-sums
1. $6 < 24$、および$0 < 1$。
2. どちらも$4$です。
3. 和は$\aleph_0$、積は$1$なので和の方が大きくなります。パート 2 と 3 では、$\kappa_i < \lambda_i$ が失敗します。
:::

::: solution exr:cof-cof-cof
$\theta = \operatorname{cf} \alpha$ と $\eta = \operatorname{cf} \theta$ を仮定し、$f : \theta \to \alpha$ と $g : \eta \to \theta$ を厳密に増加させて最終的に一致させます。マップ $f \circ g : \eta \to \alpha$ は厳密に増加しています。これは最終的なものです。$\beta < \alpha$ の場合、一部の $\xi < \theta$ には $f(\xi) \ge \beta$ が含まれ、一部の $\zeta < \eta$ には $g(\zeta) \ge \xi$ が含まれるため、$f(g(\zeta)) \ge f(\xi) \ge \beta$ になります。ということで$\theta \le \eta$。 $\operatorname{cf} \theta \le \theta$以降は$\eta \le \theta$でもあります。ということで$\eta = \theta$。
:::

::: solution exr:cof-aleph-indices
@prop:cof-aleph-omega によって: $\operatorname{cf} \omega_{\omega + \omega} = \operatorname{cf} (\omega + \omega) = \omega$、および $\operatorname{cf} \omega_{\omega_1} = \operatorname{cf} \omega_1 = \omega_1$。 $\operatorname{cf} \omega_{\omega_\omega} = \operatorname{cf} \omega_\omega = \omega$も。枢軸$\omega_{\omega_1 + 1}$は後継なのでレギュラー、そのコファイナリティは$\omega_{\omega_1 + 1}$です。
:::

::: solution exr:cof-konig-finite
$n = 0$ の場合、合計は $0$ で、積は $1$ です。 $\sum_{i < n} \kappa_i \le P - 1$、ここで $P = \prod_{i < n} \lambda_i \ge 1$ であるとします。それから、$\kappa_n \le \lambda_n - 1$、つまり
$$\sum_{i \le n} \kappa_i \le P + \lambda_n - 2 \le P \lambda_n - 1,$$
$P \lambda_n - P - \lambda_n + 1 = (P - 1)(\lambda_n - 1) \ge 0$以来。
:::

::: solution exr:cof-omega1-omega
$\omega_1 \cdot \omega$ は $\omega_1 \cdot n$ の上位であり、タイプ $\omega$ の最終セットを形成します。したがって、その共終点は $\omega$ です。次に、$\omega \cdot \omega_1$ は、$\xi < \omega_1$ を持つ $\omega \cdot \xi$ の上位です。これらはそれぞれ可算であるため、$\omega_1$ の下にあります。したがって、$\omega \cdot \omega_1 = \omega_1$、その共同ファイナリティは $\omega_1$ です。
:::

::: solution exr:cof-compute
1. それぞれのコファイナリティは $\omega$ です。 $\omega^2 \cdot 3$の場合: $\omega^2 \cdot 2$、$\omega^2 \cdot 2 + \omega$、$\omega^2 \cdot 2 + \omega \cdot 2$、$\omega^2 \cdot 2 + \omega \cdot 3$。 $\omega^3 + \omega$の場合: $\omega^3$、$\omega^3 + 1$、$\omega^3 + 2$、$\omega^3 + 3$。 $\omega^5$の場合: $0$、$\omega^4$、$\omega^4 \cdot 2$、$\omega^4 \cdot 3$。 $\omega^\omega$の場合: $1$、$\omega$、$\omega^2$、$\omega^3$。
2. $\omega^\omega$ より下の指数は自然数です。最後の指数が $0$ の場合、$\alpha$ は後続関数であり、その共終点は $1$ です。これが正の場合、$\alpha$ が制限値となり、@alg:cof-ordinal は $\omega$ タイプの cofinal シーケンスを与えます。
:::

::: solution exr:cof-strong-limits
1. $\aleph_0 < \aleph_1$、および$2^{\aleph_0} \ge \aleph_1$。
2. セクション 8.6 は、$\beth_\omega$ が強力な制限であることを示しています。 $\beth_n$ は $\beth_\omega$ で共同最終なので、$\operatorname{cf} \beth_\omega = \omega < \beth_\omega$ になります。
3. 各 $\lambda < \aleph_\omega$ は、最大でもいくつかの $\aleph_n$ および $2^{\aleph_n} = \aleph_{n + 1} < \aleph_\omega$ です。
:::

::: solution exr:cof-successor-countable
$X \subseteq \omega_1$ が可算で余剰であると仮定します。次に、$\omega_1 = \bigcup_{\gamma \in X} \gamma$、そしてそれぞれの $\gamma \in X$ は可算順序数です。 @prop:cho-countable-union により、この可算集合の可算和集合は可算になります。ただし、$\omega_1$ は数えられません。 @prop:cho-countable-union の証明では、可算選択を使用して、$\gamma \in X$ ごとに $\gamma$ の列挙を選択します。
:::

::: solution exr:cof-aleph-omega-power
1. 合計は最大 $\aleph_0 \cdot \aleph_\omega = \aleph_\omega$ です。少なくとも $|\bigcup_n \omega_n| = \aleph_\omega$ です。
2. ケーニッヒの定理により $\aleph_\omega = \sum_n \aleph_n < \prod_n \aleph_{n + 1} \le \prod_n \aleph_\omega = \aleph_\omega^{\aleph_0}$ が得られます。
3. @fig:cof-konig-piecesの駒$\omega_n$で、$\kappa = \aleph_\omega$の@thm:cof-power-cofの証明です。
:::

::: solution exr:cof-continuum-values
$\operatorname{cf} \aleph_{\omega + \omega} = \operatorname{cf} (\omega + \omega) = \omega$、および$\operatorname{cf} 2^{\aleph_0} > \omega$。一般に、結果は $\alpha = 0$ では $2^{\aleph_0} \ne \aleph_\alpha$、各制限では $\alpha$ と $\operatorname{cf} \alpha = \omega$ であることが証明されます。後続の $\alpha$、または数えられない共終性の極限 $\alpha$ の場合、@rem:cof-easton は $2^{\aleph_0} = \aleph_\alpha$ となるモデルを与えます。
:::

::: solution exr:cof-hausdorff-powers
1. $n$ の誘導により。 $n = 0$、$\aleph_0^{\aleph_0} = 2^{\aleph_0} = \aleph_0 \cdot 2^{\aleph_0}$用。続いて$\aleph_{n + 1}^{\aleph_0} = \aleph_{n + 1} \cdot \aleph_n^{\aleph_0} = \aleph_{n + 1} \cdot \aleph_n \cdot 2^{\aleph_0} = \aleph_{n + 1} \cdot 2^{\aleph_0}$。
2. 2 つの無限基数の積は、大きい方 (@prop:crd-max) になります。
3. $\mathsf{GCH}$、$\aleph_n \cdot 2^{\aleph_0} = \aleph_n \cdot \aleph_1$ の下。 @prop:cof-gch-powers のパート 1 またはパート 3 にあるように、これは $n = 0$ の場合は $\aleph_1$、$n \ge 1$ の場合は $\aleph_n$ です。
:::

::: solution exr:cof-two-to-aleph-omega
@cor:cof-cof-power と $\kappa = \aleph_\omega$ を組み合わせると、$\operatorname{cf} 2^{\aleph_\omega} > \aleph_\omega$ になります。ただし、$\operatorname{cf} \aleph_{\omega \cdot 2} = \aleph_0$ と $\operatorname{cf} \aleph_{\omega_1} = \aleph_1$、両方とも最大でも $\aleph_\omega$ です。
:::

::: solution exr:cof-konig-paper
$\lambda_n = \kappa_{n + 1}$を入れてください。次に、$\kappa_n < \lambda_n$、@thm:cof-konig は $\sum_n \kappa_n < \prod_n \kappa_{n + 1}$ になります。 $\kappa_0 \ge 1$ 以降、$0$ の場所にエントリ $0$ を追加するマップは、$\prod_n \kappa_{n + 1}$ を $\prod_n \kappa_n$ に注入したものになります。 $\kappa_0 = 0$の場合、製品$\prod_n \kappa_n$は$0$となります。 $\kappa_n = \aleph_n$ の場合、弱い形式では $\aleph_\omega = \sum_n \aleph_n < \prod_n \aleph_n \le \aleph_\omega^{\aleph_0}$ になります。リーディングパートには決まった答えはありません。
:::

::: solution exr:cof-hausdorff-paper
1. $L$ を選択して注文してください。再帰により、$x_\xi$ を、$L$ の順序で $\eta < \xi$ を含む各 $x_\eta$ より上の、整った順​​序で最小の要素とし、そのような要素が存在しない場合に停止します。 $x_\xi$ は $L$ で増加し、再帰が停止すると、$L$ の要素はすべての上にありません。
2. @lem:cof-any-map と @prop:cof-cof-cof の証明は、$\alpha$ の代わりに $L$ に対して機能します。
3. $\operatorname{cf} \mathbb{Q} = \operatorname{cf} \mathbb{R} = \omega$、共同最終セットは $\omega$。有限集合は有界です。 $\mathbb{Q}$ の後に $\omega_1$ が続くコファイナリティは、$\omega_1$ です。これは、コファイナル サブセットは、部分 $\omega_1$ でコファイナルである必要があるためです。
:::

::: solution exr:cof-easton-paper
1. $\kappa \le \lambda$ の場合、サイズ $\lambda$ のセットにはサイズ $\kappa$ のセットが含まれるため、$2^\kappa \le 2^\lambda$ になります。 2 番目の条件は @cor:cof-cof-power です。
2. $(\aleph_2, \aleph_2)$ は両方を満たします。 $(\aleph_3, \aleph_2)$ が減少します。 $(\aleph_{\omega_1}, \aleph_{\omega_1})$ では、$\aleph_1$ の値は共終性 $\aleph_1$ を持ち、これは $\aleph_1$ を超えません。 $(\aleph_{\omega_1}, \aleph_{\omega_1 + 1})$ は $\operatorname{cf} \aleph_{\omega_1} = \aleph_1 > \aleph_0$ の両方を満たし、$\aleph_{\omega_1 + 1}$ は正規です。
:::
